package auth

import "testing"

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
