package live

import (
	"net"
	"os"
	"testing"

	"tyd/internal/protocol"
)

// Attached writes must read a.pty under the agent lock: shellExit clears the
// field under that lock, so an unlocked read is a data race.
func TestAttachedWriteReadsPTYUnderLock(t *testing.T) {
	p1, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer p1.Close()
	p2, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()

	a := &agent{
		dir:       t.TempDir(),
		rows:      24,
		cols:      80,
		cmdDone:   make(chan struct{}),
		shellDone: make(chan struct{}),
		sendQueue: make(chan *sendJob, 8),
		pty:       p1,
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	connCh := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			connCh <- c
		}
	}()
	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server := <-connCh
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.handleAttach(server, protocol.Frame{Type: protocol.TypeAttach})
		_ = server.Close()
	}()
	if err := protocol.WriteFrame(client, protocol.Frame{Type: protocol.TypeAttach}); err != nil {
		t.Fatal(err)
	}
	if f, err := protocol.ReadFrame(client); err != nil || f.Type != protocol.TypeAttached {
		t.Fatalf("attach reply = %q, %v", f.Type, err)
	}

	for i := 0; i < 200; i++ {
		if err := protocol.WriteFrame(client, protocol.Frame{Type: protocol.TypeWrite, Data: []byte("x")}); err != nil {
			t.Fatal(err)
		}
		// Swap the pty under the lock, the way shellExit clears it.
		a.mu.Lock()
		if i%2 == 0 {
			a.pty = p2
		} else {
			a.pty = p1
		}
		a.mu.Unlock()
	}
	_ = client.Close()
	<-done
}
