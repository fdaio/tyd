package protocol

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"testing"
)

func TestReadFrameDoesNotPreallocateDeclaredLength(t *testing.T) {
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], MaxFrame)
	r := bytes.NewReader(hdr[:]) // declares 1 MiB, sends none, then EOF
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := ReadFrame(r)
	runtime.ReadMemStats(&after)
	if err == nil {
		t.Fatal("expected EOF")
	}
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 64<<10 {
		t.Fatalf("ReadFrame allocated %d bytes before any body arrived", grew)
	}
}
