package version

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateCheckCacheIsPrivate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeCache("v1.2.3")
	p := filepath.Join(home, ".tyd", checkCacheFile)
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Fatalf("cache mode = %o, want 600", got)
	}
	di, err := os.Stat(filepath.Dir(p))
	if err != nil {
		t.Fatal(err)
	}
	if got := di.Mode().Perm(); got != 0o700 {
		t.Fatalf("state dir mode = %o, want 700", got)
	}
}
