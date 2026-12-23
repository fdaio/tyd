// Package cpclient talks to a tyd Control Panel over HTTP.
package cpclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tyd/internal/controlpanel"
)

// ErrNoPlatform is returned when a request has no Control Panel URL. There is
// no hosted default: callers pass --platform or use a saved registration.
var ErrNoPlatform = errors.New("no Control Panel URL configured: pass --platform <url>")

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// cpTransport is a clone of the default transport with a wider idle pool. A
// daemon polls its Control Panel on a timer and holds no traffic in between, so
// a second idle connection is the difference between reusing the TLS session
// and paying for a handshake on every tick. The default pool of two per host is
// the right size for a request/response client and the wrong size for a
// poller that is also the only client of its own connection.
var cpTransport = func() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConnsPerHost = 4
	return t
}()

// maxResponseBody bounds a Control Panel response, matching the CP's own
// request limit. A response past the limit is an error, not a partial read.
const maxResponseBody = 1 << 20

func readResponse(res *http.Response) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseBody {
		return nil, fmt.Errorf("cp response exceeds %d bytes", maxResponseBody)
	}
	return body, nil
}

func New(baseURL string) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Transport: cpTransport,
			Timeout:   15 * time.Second,
		},
	}
}

// NewWithTimeout is New with a different whole-request timeout. A daemon
// maintenance round can wait; an interactive dial cannot hold a terminal while
// an unreachable Control Panel times out.
func NewWithTimeout(baseURL string, timeout time.Duration) *Client {
	c := New(baseURL)
	if timeout > 0 {
		c.HTTPClient.Timeout = timeout
	}
	return c
}

func (c *Client) Register(publicKey, approvalMode string) (*controlpanel.RegisterResponse, error) {
	return c.RegisterOpts(publicKey, approvalMode, false)
}

func (c *Client) RegisterOpts(publicKey, approvalMode string, force bool) (*controlpanel.RegisterResponse, error) {
	var out controlpanel.RegisterResponse
	if err := c.post("/v1/register", controlpanel.RegisterRequest{
		PublicKey:    publicKey,
		ApprovalMode: approvalMode,
		Force:        force,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecoverRegistration re-reads this daemon's registration from the CP by
// public key, without stating an approval mode, so the recorded mode survives.
// Used when the local peers.json is lost or unreadable.
func (c *Client) RecoverRegistration(publicKey string) (*controlpanel.RegisterResponse, error) {
	return c.RegisterOpts(publicKey, "", false)
}

func (c *Client) Restore(req controlpanel.RestoreRequest) (*controlpanel.RegisterResponse, error) {
	var out controlpanel.RegisterResponse
	if err := c.post("/v1/restore", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateInvite(daemonID, publicKey string) (*controlpanel.CreateInviteResponse, error) {
	var out controlpanel.CreateInviteResponse
	if err := c.post("/v1/invites", controlpanel.CreateInviteRequest{
		DaemonID:  daemonID,
		PublicKey: publicKey,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Accept(token, publicKey, nickname string) (*controlpanel.AcceptResponse, error) {
	var out controlpanel.AcceptResponse
	if err := c.post("/v1/accept", controlpanel.AcceptRequest{
		Token:     token,
		PublicKey: publicKey,
		Nickname:  nickname,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Endpoint is a published dial record. It is the Control Panel's copy, which is
// why the signature travels with it: a client checks the record against the key
// it pinned at pairing and ignores the fields it cannot verify.
type Endpoint = controlpanel.EndpointResponse

// AcceptProof is the acceptor's half of a pairing record. The Control Panel
// relays it to the inviter and cannot forge one: the MAC is keyed by an invite
// secret it never sees.
type AcceptProof struct {
	InviteID    string `json:"token"`
	PublicKey   string `json:"public_key"`
	AcceptorSig string `json:"acceptor_sig"`
	AcceptorMAC string `json:"acceptor_mac"`
	InviterPub  string `json:"inviter_pub"`
}

// SubmitAcceptProof hands the acceptor's half to the Control Panel.
func (c *Client) SubmitAcceptProof(p AcceptProof) error {
	return c.post("/v1/accept/proof", p, nil)
}

func (c *Client) ListPeers(daemonID, publicKey string) ([]controlpanel.Peer, error) {
	if c.BaseURL == "" {
		return nil, ErrNoPlatform
	}
	u := c.BaseURL + "/v1/daemons/" + url.PathEscape(daemonID) + "/peers?public_key=" + url.QueryEscape(publicKey)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := readResponse(res)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("cp list peers: %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	var wrap struct {
		Peers []controlpanel.Peer `json:"peers"`
	}
	if err := json.Unmarshal(body, &wrap); err != nil {
		return nil, err
	}
	return wrap.Peers, nil
}

func (c *Client) PublishEndpoint(daemonID, publicKey, addr, certFP string, ttl time.Duration) error {
	return c.PublishEndpointFull(daemonID, controlpanel.PublishEndpointRequest{
		PublicKey: publicKey,
		Addr:      addr,
		CertFP:    certFP,
		TTLSeconds: func() int {
			if ttl > 0 {
				return int(ttl / time.Second)
			}
			return 0
		}(),
	})
}

func (c *Client) PublishEndpointFull(daemonID string, req controlpanel.PublishEndpointRequest) error {
	var out controlpanel.EndpointResponse
	return c.put("/v1/daemons/"+url.PathEscape(daemonID)+"/endpoint", req, &out)
}

// Sync publishes this daemon's endpoint and takes the peer list in the same
// request. A daemon needs both on every maintenance round, so one round trip
// instead of two halves what a fleet asks of a Control Panel.
//
// It reports 404 for two different things, and the caller has to tell them
// apart: an unknown registration (this Control Panel lost us) and a Control
// Panel with no /sync route at all (one older than this daemon). ListPeers is
// what separates them.
func (c *Client) Sync(daemonID string, req controlpanel.PublishEndpointRequest) (*controlpanel.SyncResponse, error) {
	var out controlpanel.SyncResponse
	if err := c.put("/v1/daemons/"+url.PathEscape(daemonID)+"/sync", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetEndpoint(daemonID string) (addr, certFP string, err error) {
	ep, err := c.GetEndpointFull(daemonID)
	if err != nil {
		return "", "", err
	}
	return ep.Addr, ep.CertFP, nil
}

func (c *Client) GetEndpointFull(daemonID string) (*controlpanel.EndpointResponse, error) {
	if c.BaseURL == "" {
		return nil, ErrNoPlatform
	}
	u := c.BaseURL + "/v1/daemons/" + url.PathEscape(daemonID) + "/endpoint"
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := readResponse(res)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("cp get endpoint: %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	var out controlpanel.EndpointResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RevokeInvite(token, daemonID, publicKey string) error {
	return c.post("/v1/invites/revoke", controlpanel.RevokeInviteRequest{
		Token:     token,
		DaemonID:  daemonID,
		PublicKey: publicKey,
	}, nil)
}

func (c *Client) RevokePeer(daemonID, publicKey, peerID string) error {
	if c.BaseURL == "" {
		return ErrNoPlatform
	}
	u := c.BaseURL + "/v1/daemons/" + url.PathEscape(daemonID) + "/peers/" + url.PathEscape(peerID) +
		"?public_key=" + url.QueryEscape(publicKey)
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return err
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := readResponse(res)
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("cp revoke peer: %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

func (c *Client) put(path string, in, out any) error {
	if c.BaseURL == "" {
		return ErrNoPlatform
	}
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPut, c.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := readResponse(res)
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("cp %s: %s: %s", path, res.Status, strings.TrimSpace(string(body)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}

func (c *Client) post(path string, in, out any) error {
	if c.BaseURL == "" {
		return ErrNoPlatform
	}
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	res, err := c.HTTPClient.Post(c.BaseURL+path, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := readResponse(res)
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("cp %s: %s: %s", path, res.Status, strings.TrimSpace(string(body)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}
