package server

import (
	"crypto/ed25519"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"

	"tyd/internal/auth"
	"tyd/internal/protocol"
	"tyd/internal/session"
	"tyd/internal/transport"
)

func TestConcurrentCreatesRespectSessionLimit(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(nil)
	trust := auth.NewStore()
	trust.Add("admin", pub, auth.AllGlobal)
	mgr := session.NewManager()
	s := NewWithConfig(Config{Mgr: mgr, Trust: trust, MaxSessionsTotal: 1})
	s.grantRequesterAttach("unused")

	var okCount atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		c1, c2 := net.Pipe()
		go func() { _, _ = io.Copy(io.Discard, c1); _ = c1.Close() }()
		st := &connState{conn: c2, info: transport.Info{Transport: transport.KindUnix}, principal: &auth.Principal{Name: "admin", Pub: pub}}
		st.principal.Global = map[auth.Cap]bool{auth.CapCreate: true}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer c2.Close()
			if err := s.dispatch(st, protocol.Frame{Type: protocol.TypeCreate, Shell: "/bin/sh"}); err == nil {
				okCount.Add(1)
			}
		}()
	}
	wg.Wait()
	mgr.CloseAll()
	if got := okCount.Load(); got != 1 {
		t.Fatalf("%d concurrent creates passed MaxSessionsTotal=1; want 1", got)
	}
}
