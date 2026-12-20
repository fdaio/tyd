package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestReadSendStdinBounds(t *testing.T) {
	ok := bytes.Repeat([]byte("a"), maxSendStdin)
	got, err := readSendStdin(bytes.NewReader(ok))
	if err != nil || len(got) != len(ok) {
		t.Fatalf("input at the limit: len=%d err=%v", len(got), err)
	}
	over := bytes.Repeat([]byte("a"), maxSendStdin+1)
	if _, err := readSendStdin(bytes.NewReader(over)); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("oversized input error = %v, want a size error", err)
	}
}

func TestReadRejectsNegativeMaxBytes(t *testing.T) {
	opts := options{rest: []string{"read", "sess1", "--max-bytes", "-1"}}
	err := runSessionRead(opts)
	if err == nil || !strings.Contains(err.Error(), "must not be negative") {
		t.Fatalf("runSessionRead(--max-bytes -1) = %v, want a negative-value error", err)
	}
}
