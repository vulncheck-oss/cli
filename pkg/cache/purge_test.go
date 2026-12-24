package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSafeIndexName(t *testing.T) {
	for _, name := range []string{"vulncheck-kev", "npm", "alpine-purls", "a.b"} {
		if !safeIndexName(name) {
			t.Errorf("%q rejected", name)
		}
	}
	for _, name := range []string{"", ".", "..", "../..", "a/b", `a\b`, "/etc", "x\x00y"} {
		if safeIndexName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}

func TestPurgeOwnedLeavesOtherFilesAlone(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"data.db", "sync_info.yaml", "npm.zip", "half.zip.part", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "family-photos"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := purgeOwned(dir); err != nil {
		t.Fatal(err)
	}

	for _, gone := range []string{"data.db", "sync_info.yaml", "npm.zip", "half.zip.part"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Errorf("%s survived the purge", gone)
		}
	}
	for _, kept := range []string{"notes.txt", "family-photos"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("%s was deleted: %v", kept, err)
		}
	}
}
