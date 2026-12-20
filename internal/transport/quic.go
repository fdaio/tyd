package transport

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/quic-go/quic-go"
)

const tydQUICALPN = "tyd"

// ListenQUIC listens for QUIC. Accept returns a server-opened bidirectional
// stream so the peer can speak first (challenge/auth) without a client write.
func ListenQUIC(addr, certPath, keyPath string) (net.Listener, string, error) {
	cert, err := EnsureServerCert(certPath, keyPath)
	if err != nil {
		return nil, "", err
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return nil, "", err
	}
	fp := Fingerprint(leaf)
	tlsConf := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{tydQUICALPN},
	}
	ql, err := quic.ListenAddr(addr, tlsConf, &quic.Config{
		MaxIdleTimeout: 2 * time.Minute,
	})
	if err != nil {
		return nil, "", err
	}
	return &quicListener{ql: ql, fp: fp}, fp, nil
}

type quicListener struct {
	ql *quic.Listener
	fp string
}

func (l *quicListener) Accept() (net.Conn, error) {
	ctx := context.Background()
	sess, err := l.ql.Accept(ctx)
	if err != nil {
		return nil, err
	}
	// Server opens the stream so tyd can send the auth challenge first.
	// (Client-opened streams stay invisible to AcceptStream until the client
	// writes, which deadlocks a server-speaks-first protocol.)
	stream, err := sess.OpenStreamSync(ctx)
	if err != nil {
		_ = sess.CloseWithError(0, "open stream failed")
		return nil, err
	}
	return Wrap(&quicStreamConn{stream: stream, sess: sess}, Info{
		Transport: KindQUIC,
		TLS:       true,
		CertFP:    ShortFP(l.fp),
	}), nil
}

func (l *quicListener) Close() error   { return l.ql.Close() }
func (l *quicListener) Addr() net.Addr { return l.ql.Addr() }

// defaultHandshakeIdle is quic-go's own default, kept as a floor.
//
// A caller with a short budget keeps the old behaviour rather than being made worse
// off: the point is to stop the budget being silently *truncated*, not to shorten it.
const defaultHandshakeIdle = 5 * time.Second

// handshakeIdleFor is the handshake timer for a dial that must finish within dctx.
//
// For TLS and unix the whole window — dial, handshake and auth — shares one deadline.
// For QUIC the handshake alone was getting less than that, which is the inconsistency
// this removes. The post-handshake steps then share whatever is left, which is the
// arrangement the other transports already have.
//
// Two quic-go rules make the arithmetic safe: the attempt is also aborted at twice this
// value, and dctx cancels first either way, so the budget is still the budget.
func handshakeIdleFor(dctx context.Context) time.Duration {
	deadline, ok := dctx.Deadline()
	if !ok {
		return defaultHandshakeIdle
	}
	budget := time.Until(deadline)
	if budget <= defaultHandshakeIdle {
		return defaultHandshakeIdle
	}
	return budget
}

// DialQUICFingerprint dials QUIC and pins the server by SHA-256 cert fingerprint (hex).
func DialQUICFingerprint(addr, certFP string) (Conn, error) {
	return DialQUICFingerprintContext(context.Background(), addr, certFP)
}

// DialQUICFingerprintContext is DialQUICFingerprint with cancellation.
func DialQUICFingerprintContext(ctx context.Context, addr, certFP string) (Conn, error) {
	wantFP := strings.ToLower(strings.TrimSpace(certFP))
	if wantFP == "" {
		return nil, fmt.Errorf("quic: empty certificate fingerprint")
	}
	tlsConf := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true,
		NextProtos:         []string{tydQUICALPN},
		ServerName:         "tyd",
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if len(rawCerts) == 0 {
				return fmt.Errorf("quic: no server certificates")
			}
			cert, err := x509.ParseCertificate(rawCerts[0])
			if err != nil {
				return err
			}
			got := Fingerprint(cert)
			if got != wantFP {
				return fmt.Errorf("quic: untrusted server certificate (fp %s)", ShortFP(got))
			}
			return nil
		},
	}
	if ctx == nil {
		ctx = context.Background()
	}
	dctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	sess, err := quic.DialAddr(dctx, addr, tlsConf, &quic.Config{
		MaxIdleTimeout: 2 * time.Minute,
		// Derived from the dial context, so the transport honours whatever budget the
		// caller allocated instead of quic-go's default.
		//
		// Without this the handshake gets 5 seconds — quic-go's default when
		// HandshakeIdleTimeout is zero — and that silently truncates the per-address
		// budget the client documents as 12s for "dial + handshake + auth". A QUIC peer
		// that completes its handshake at 6s is reported unreachable while a TLS peer at
		// 6s succeeds, which is not a decision anyone made: it is a library default
		// standing in for one.
		HandshakeIdleTimeout: handshakeIdleFor(dctx),
	})
	if err != nil {
		return nil, fmt.Errorf("dial quic %s: %w", addr, err)
	}
	stream, err := sess.AcceptStream(dctx)
	if err != nil {
		_ = sess.CloseWithError(0, "stream accept failed")
		return nil, fmt.Errorf("quic accept stream %s: %w", addr, err)
	}
	return Wrap(&quicStreamConn{stream: stream, sess: sess}, Info{
		Transport: KindQUIC,
		TLS:       true,
		CertFP:    ShortFP(wantFP),
	}), nil
}

func (c *quicStreamConn) Write(b []byte) (int, error) { return c.stream.Write(b) }

// closeGrace bounds how long Close waits for the peer's FIN before it aborts
// the session. Aborting earlier can drop the last stream bytes in flight.
var closeGrace = time.Second

type quicStreamConn struct {
	stream   *quic.Stream
	sess     *quic.Conn
	closed   atomic.Bool
	readEOF  atomic.Bool
	abortOne sync.Once
}

func (c *quicStreamConn) abort() {
	c.abortOne.Do(func() {
		_ = c.sess.CloseWithError(0, "closed")
	})
}

func (c *quicStreamConn) Read(b []byte) (int, error) {
	n, err := c.stream.Read(b)
	if err == io.EOF {
		c.readEOF.Store(true)
		if c.closed.Load() {
			c.abort()
		}
	}
	return n, err
}
func (c *quicStreamConn) Close() error {
	err := c.stream.Close()
	c.closed.Store(true)
	if c.readEOF.Load() {
		c.abort()
		return err
	}
	// Each connection uses one stream. Close the session once the peer has
	// had a moment to read the FIN and close its side, or its socket stays
	// open until the idle timeout.
	time.AfterFunc(closeGrace, c.abort)
	return err
}
func (c *quicStreamConn) LocalAddr() net.Addr                { return c.sess.LocalAddr() }
func (c *quicStreamConn) RemoteAddr() net.Addr               { return c.sess.RemoteAddr() }
func (c *quicStreamConn) SetDeadline(t time.Time) error      { return c.stream.SetDeadline(t) }
func (c *quicStreamConn) SetReadDeadline(t time.Time) error  { return c.stream.SetReadDeadline(t) }
func (c *quicStreamConn) SetWriteDeadline(t time.Time) error { return c.stream.SetWriteDeadline(t) }
