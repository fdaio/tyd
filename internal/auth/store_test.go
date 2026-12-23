package auth

import (
	"path/filepath"
	"testing"
)

func TestSetPeerTracksExistingPrincipalForDrop(t *testing.T) {
	pub, _, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	s := NewStore()
	s.Add("local", pub, AllGlobal)
	s.SetPeer("peer", pub, []Cap{CapList})
	s.DropUnlistedPeers(nil)
	if s.Has(EncodePublic(pub)) {
		t.Fatal("principal seeded before SetPeer was not dropped when unlisted")
	}
}

// Session restore calls EnsurePeer for each session owner. When the owner is
// the local principal from trusted.json, the trust sync that follows must not
// drop it, or every local command fails with "untrusted public key".
func TestEnsurePeerKeepsTrustFilePrincipal(t *testing.T) {
	local, _, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "trusted.json")
	if err := WriteBootstrapTrust(path, "local", local); err != nil {
		t.Fatal(err)
	}
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	// A restored owner that is not in the trust file is still droppable.
	remote, _, err := Generate()
	if err != nil {
		t.Fatal(err)
	}

	p := s.EnsurePeer("local", local, nil)
	if err := s.Grant(local, "s1", OwnerCaps...); err != nil {
		t.Fatal(err)
	}
	s.EnsurePeer("remote", remote, nil)
	s.DropUnlistedPeers(nil)

	if !s.Has(EncodePublic(local)) {
		t.Fatal("principal from the trust file was dropped after session restore")
	}
	if !s.Allow(p, CapCreate, "") || !s.Allow(p, CapRead, "s1") || !s.Allow(p, CapWrite, "s1") {
		t.Fatal("principal from the trust file lost capabilities")
	}
	if s.Has(EncodePublic(remote)) {
		t.Fatal("unlisted restored owner outside the trust file is still trusted")
	}
}
