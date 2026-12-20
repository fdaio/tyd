package live

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// writeUintFile must replace the file atomically, not truncate it in place.
func TestWriteUintFileReplacesInode(t *testing.T) {
	p := filepath.Join(t.TempDir(), outputSeqFile)
	if err := os.WriteFile(p, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeUintFile(p, 2); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if before.Sys().(*syscall.Stat_t).Ino == after.Sys().(*syscall.Stat_t).Ino {
		t.Fatal("writeUintFile truncated the file in place instead of replacing it")
	}
}
