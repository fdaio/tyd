package server

import (
	"crypto/ed25519"
	"strings"
	"testing"
	"time"

	"tyd/internal/auth"
	"tyd/internal/transport"
)

func testPub(t *testing.T, seed byte) ed25519.PublicKey {
	t.Helper()
	priv := ed25519.NewKeyFromSeed([]byte{seed, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31})
	return priv.Public().(ed25519.PublicKey)
}

func testPubString(t *testing.T, seed byte) string {
	t.Helper()
	return auth.EncodePublic(testPub(t, seed))
}

func TestLeaseCoversTerminalOps(t *testing.T) {
	s := NewWithConfig(Config{})
	pub := testPubString(t, 1)
	other := testPubString(t, 2)
	s.grantLease("sess", pub, "peer", time.Minute)
	for _, op := range []string{opAttach, opWatch, opRead, opSend} {
		if !s.hasLease("sess", pub, op) {
			t.Errorf("lease did not cover %s", op)
		}
	}
	if s.hasLease("sess", pub, opCreate) || s.hasLease("sess", pub, "close") {
		t.Error("lease covered a non-terminal operation")
	}
	if s.hasLease("sess", other, opRead) {
		t.Error("lease leaked to another principal")
	}
	if s.hasLease("other", pub, opRead) {
		t.Error("lease leaked to another session")
	}
	if s.hasLease("sess", "", opRead) {
		t.Error("an empty public key matched a lease")
	}
}

func TestLeaseExpires(t *testing.T) {
	s := NewWithConfig(Config{})
	pub := testPubString(t, 1)
	s.grantLease("sess", pub, "peer", time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	if s.hasLease("sess", pub, opRead) {
		t.Fatal("expired lease still allowed a read")
	}
	if _, ok := s.leases[leaseKey("sess", pub)]; ok {
		t.Fatal("expired lease was not removed")
	}
}

func TestGateAttachAcceptsALeaseWithoutPending(t *testing.T) {
	s := NewWithConfig(Config{ApprovalMode: "pre"})
	st := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.2:1"},
		principal: &auth.Principal{Name: "peer", Pub: testPub(t, 1)},
	}
	s.grantLease("sess", gatePub(st.principal), st.principal.Name, time.Minute)
	if err := s.gateAttach(st, "sess", opRead, 0); err != nil {
		t.Fatalf("gated read with a lease: %v", err)
	}
	if len(s.pendingFor("sess")) != 0 {
		t.Fatal("a lease produced a pending request")
	}
}

func TestLeaseListAndRevoke(t *testing.T) {
	s := NewWithConfig(Config{})
	pubA := testPubString(t, 1)
	pubB := testPubString(t, 2)
	s.grantLease("sess", pubA, "peer-a", time.Minute)
	s.grantLease("sess", pubB, "peer-b", time.Minute)
	s.grantLease("other", pubA, "peer-a", time.Minute)

	got := s.leasesFor("sess")
	if len(got) != 2 {
		t.Fatalf("leasesFor = %+v, want two", got)
	}
	if got[0].Principal != "peer-a" || got[1].Principal != "peer-b" {
		t.Errorf("principals = %q, %q", got[0].Principal, got[1].Principal)
	}
	if len(got[0].Ops) == 0 {
		t.Error("the listing has no operations")
	}

	if n := s.revokeLeases("sess"); n != 2 {
		t.Errorf("revokeLeases = %d, want 2", n)
	}
	if got := s.leasesFor("sess"); len(got) != 0 {
		t.Errorf("leases remain after revoke: %+v", got)
	}
	if got := s.leasesFor("other"); len(got) != 1 {
		t.Error("revoke touched another session")
	}
}

func TestPendingPrincipal(t *testing.T) {
	s := NewWithConfig(Config{})
	s.pending["k"] = &pendingAttach{sessionID: "sess", principal: "peer", principalPub: "pub-1", digest: "abc"}
	if pub, name := s.pendingPrincipal("sess", "abc"); pub != "pub-1" || name != "peer" {
		t.Errorf("pendingPrincipal = (%q, %q), want (pub-1, peer)", pub, name)
	}
	if pub, name := s.pendingPrincipal("sess", "other"); pub != "" || name != "" {
		t.Errorf("pendingPrincipal for a wrong digest = (%q, %q)", pub, name)
	}
}

// A lease belongs to a public key. The name is display metadata: a different
// key with the same name must not pass, and a rename must not lose the lease.
func TestLeaseBindsToPublicKeyNotName(t *testing.T) {
	s := NewWithConfig(Config{ApprovalMode: "pre"})
	pubA := testPub(t, 1)
	pubB := testPub(t, 2)
	stA := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.2:1"},
		principal: &auth.Principal{Name: "shared", Pub: pubA},
	}
	stB := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.3:1"},
		principal: &auth.Principal{Name: "shared", Pub: pubB},
	}
	s.grantLease("sess", gatePub(stA.principal), stA.principal.Name, time.Minute)

	if err := s.gateAttach(stA, "sess", opRead, 0); err != nil {
		t.Fatalf("lease did not cover its own public key: %v", err)
	}
	err := s.gateAttach(stB, "sess", opRead, 0)
	if err == nil || !strings.Contains(err.Error(), "pending approval") {
		t.Fatalf("a different key with the same name reused the lease: %v", err)
	}
}

func TestLeaseSurvivesRenameAndListsGrantName(t *testing.T) {
	s := NewWithConfig(Config{ApprovalMode: "pre"})
	pub := testPub(t, 1)
	s.grantLease("sess", auth.EncodePublic(pub), "old-name", time.Minute)
	st := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.2:1"},
		principal: &auth.Principal{Name: "new-name", Pub: pub},
	}
	if err := s.gateAttach(st, "sess", opRead, 0); err != nil {
		t.Fatalf("rename lost the lease: %v", err)
	}
	got := s.leasesFor("sess")
	if len(got) != 1 || got[0].Principal != "old-name" {
		t.Fatalf("leasesFor = %+v, want the name recorded at grant", got)
	}
}

// The approve flow records the requester public key on the pending request,
// and the lease granted from it follows that key.
func TestApprovalLeaseUsesRequesterPublicKey(t *testing.T) {
	s := NewWithConfig(Config{ApprovalMode: "pre"})
	pubA := testPub(t, 1)
	pubB := testPub(t, 2)
	stA := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.2:1"},
		principal: &auth.Principal{Name: "shared", Pub: pubA},
	}
	stB := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.3:1"},
		principal: &auth.Principal{Name: "shared", Pub: pubB},
	}
	digest := approvalDigest(opRead, "sess", 0)
	if err := s.gateAttach(stA, "sess", opRead, 0); err == nil {
		t.Fatal("the first read should wait for approval")
	}
	leasePub, leaseName := s.pendingPrincipal("sess", digest)
	if leasePub != gatePub(stA.principal) || leaseName != "shared" {
		t.Fatalf("pendingPrincipal = (%q, %q)", leasePub, leaseName)
	}
	if n := s.decideOnePending("sess", digest, true); n != 1 {
		t.Fatalf("approved %d requests, want 1", n)
	}
	s.grantLease("sess", leasePub, leaseName, time.Minute)

	if err := s.gateAttach(stA, "sess", opRead, 0); err != nil {
		t.Fatalf("approver's own key was not covered: %v", err)
	}
	if err := s.gateAttach(stB, "sess", opRead, 0); err == nil {
		t.Fatal("another key with the same name used the lease")
	}
}

func TestEmptyPublicKeyCannotObtainLease(t *testing.T) {
	s := NewWithConfig(Config{ApprovalMode: "pre"})
	s.grantLease("sess", "", "peer", time.Minute)
	if len(s.leases) != 0 {
		t.Fatalf("empty public key granted a lease: %+v", s.leases)
	}
	st := &connState{
		info:      transport.Info{Transport: transport.KindTLS, RemoteAddr: "10.0.0.2:1"},
		principal: &auth.Principal{Name: "peer"},
	}
	if err := s.gateAttach(st, "sess", opRead, 0); err == nil || !strings.Contains(err.Error(), "pending approval") {
		t.Fatalf("a principal with no public key passed the gate: %v", err)
	}
}
