package main

import (
	"path/filepath"
	"testing"

	"tyd/internal/peers"
)

func TestRecordPairingDropsDuplicateNickname(t *testing.T) {
	dir := t.TempDir()
	pairedPath := filepath.Join(dir, "paired.json")
	opts := options{peers: filepath.Join(dir, "peers.json"), paired: pairedPath}
	if err := recordPairing(opts, peers.PairedPeer{ID: "a", PublicKey: "k1", Nickname: "box"}); err != nil {
		t.Fatal(err)
	}
	if err := recordPairing(opts, peers.PairedPeer{ID: "b", PublicKey: "k2", Nickname: "box"}); err != nil {
		t.Fatal(err)
	}
	f, err := peers.LoadPaired(pairedPath)
	if err != nil {
		t.Fatal(err)
	}
	pb, err := f.Find("b")
	if err != nil {
		t.Fatal(err)
	}
	if pb.Nickname != "" {
		t.Fatalf("second peer kept duplicate nickname %q", pb.Nickname)
	}
	pa, _ := f.Find("a")
	if pa.Nickname != "box" {
		t.Fatalf("first peer lost its nickname: %q", pa.Nickname)
	}
}
