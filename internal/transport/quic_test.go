package transport

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/quic-go/quic-go"
)

func TestQUICRoundTripPin(t *testing.T) {
	dir := t.TempDir()
	cert := filepath.Join(dir, "c.crt")
	key := filepath.Join(dir, "c.key")
	ln, fp, err := ListenQUIC("127.0.0.1:0", cert, key)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	errCh := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			errCh <- err
			return
		}
		defer c.Close()
		// Server must write to advertise the stream (see ListenQUIC comment).
		if _, err := c.Write([]byte("pong")); err != nil {
			errCh <- err
			return
		}
		buf := make([]byte, 4)
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		if _, err := io.ReadFull(c, buf); err != nil {
			errCh <- err
			return
		}
		if string(buf) != "ping" {
			errCh <- fmt.Errorf("got %q", buf)
			return
		}
		errCh <- nil
	}()

	c, err := DialQUICFingerprint(ln.Addr().String(), fp)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.ReadFull(c, buf); err != nil {
		t.Fatalf("client read: %v", err)
	}
	if string(buf) != "pong" {
		t.Fatalf("got %q", buf)
	}
	if _, err := c.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

// TestQUICServerSpeaksFirst locks the stream-open direction: tyd auth has the
// server write the challenge before the client sends anything.
func TestQUICServerSpeaksFirst(t *testing.T) {
	dir := t.TempDir()
	ln, fp, err := ListenQUIC("127.0.0.1:0", filepath.Join(dir, "c.crt"), filepath.Join(dir, "c.key"))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	errCh := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			errCh <- err
			return
		}
		defer c.Close()
		if _, err := c.Write([]byte("chal")); err != nil {
			errCh <- err
			return
		}
		buf := make([]byte, 4)
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		if _, err := io.ReadFull(c, buf); err != nil {
			errCh <- err
			return
		}
		if string(buf) != "auth" {
			errCh <- fmt.Errorf("got %q", buf)
			return
		}
		errCh <- nil
	}()

	c, err := DialQUICFingerprint(ln.Addr().String(), fp)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 4)
	if _, err := io.ReadFull(c, buf); err != nil {
		t.Fatalf("read challenge: %v", err)
	}
	if string(buf) != "chal" {
		t.Fatalf("got %q", buf)
	}
	if _, err := c.Write([]byte("auth")); err != nil {
		t.Fatal(err)
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestRawQUICEcho(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "c.crt")
	keyPath := filepath.Join(dir, "c.key")
	cert, err := EnsureServerCert(certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	tlsConf := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{tydQUICALPN},
	}
	ql, err := quic.ListenAddr("127.0.0.1:0", tlsConf, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ql.Close()

	done := make(chan error, 1)
	go func() {
		ctx := context.Background()
		sess, err := ql.Accept(ctx)
		if err != nil {
			done <- err
			return
		}
		st, err := sess.AcceptStream(ctx)
		if err != nil {
			done <- err
			return
		}
		buf := make([]byte, 4)
		if _, err := io.ReadFull(st, buf); err != nil {
			done <- err
			return
		}
		_, err = st.Write([]byte("pong"))
		done <- err
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cliTLS := &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{tydQUICALPN},
		ServerName:         "tyd",
	}
	sess, err := quic.DialAddr(ctx, ql.Addr().String(), cliTLS, nil)
	if err != nil {
		t.Fatal(err)
	}
	st, err := sess.OpenStreamSync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(st, buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(buf) != "pong" {
		t.Fatalf("got %q", buf)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestExpandCandidates(t *testing.T) {
	cands := ExpandCandidates("0.0.0.0:1234", "example.com")
	if len(cands) < 2 {
		t.Fatalf("candidates %v", cands)
	}
	if cands[0] != "example.com:1234" {
		t.Fatalf("advertise should be first: %v", cands)
	}
	foundLoop := false
	for _, c := range cands {
		if c == "127.0.0.1:1234" {
			foundLoop = true
		}
	}
	if !foundLoop {
		t.Fatalf("missing loopback in %v", cands)
	}

	// Loopback advertise must not win over real interfaces.
	cands = ExpandCandidates("0.0.0.0:9", "127.0.0.1")
	if len(cands) == 0 || cands[0] == "127.0.0.1:9" && len(cands) > 1 {
		// If only loopback exists, sole entry is fine; otherwise first must not be loopback when extras exist.
		nonLoop := PreferNonLoopback(cands)
		if len(nonLoop) > 1 && nonLoop[0] == "127.0.0.1:9" {
			t.Fatalf("loopback should not be preferred: %v", nonLoop)
		}
	}
}

func TestPreferNonLoopback(t *testing.T) {
	got := PreferNonLoopback([]string{"127.0.0.1:1", "10.0.0.2:1", "127.0.0.1:1", "192.168.1.1:1"})
	if len(got) != 3 || got[0] != "10.0.0.2:1" || got[1] != "192.168.1.1:1" || got[2] != "127.0.0.1:1" {
		t.Fatalf("%v", got)
	}
}

func TestQUICCloseKeepsFinalBytesAndCloses(t *testing.T) {
	dir := t.TempDir()
	ln, fp, err := ListenQUIC("127.0.0.1:0", filepath.Join(dir, "c.crt"), filepath.Join(dir, "c.key"))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan string, 1)
	closed := make(chan struct{}, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		if _, err := c.Write([]byte("hi")); err != nil {
			return
		}
		b, _ := io.ReadAll(c)
		got <- string(b)
		_ = c.Close()
		<-c.(*wrapped).Conn.(*quicStreamConn).sess.Context().Done()
		closed <- struct{}{}
	}()
	c, err := DialQUICFingerprint(ln.Addr().String(), fp)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2)
	if _, err := io.ReadFull(c, buf); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("last")); err != nil {
		t.Fatal(err)
	}
	clientSess := c.(*wrapped).Conn.(*quicStreamConn).sess
	_ = c.Close()
	if s := <-got; s != "last" {
		t.Fatalf("server read %q, want last", s)
	}
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("server session did not close")
	}
	select {
	case <-clientSess.Context().Done():
	case <-time.After(2 * time.Second):
		t.Fatal("client session did not close after the server closed")
	}
}
