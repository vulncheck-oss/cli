package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifySHA256(t *testing.T) {
	content := []byte("backup bytes")
	sum := sha256.Sum256(content)
	good := hex.EncodeToString(sum[:])

	write := func(t *testing.T) string {
		t.Helper()
		file := filepath.Join(t.TempDir(), "backup.zip")
		if err := os.WriteFile(file, content, 0o644); err != nil {
			t.Fatal(err)
		}
		return file
	}

	t.Run("matching checksum, any case", func(t *testing.T) {
		file := write(t)
		if err := VerifySHA256(file, strings.ToUpper(good)); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(file); err != nil {
			t.Fatal("a verified file was removed")
		}
	})

	t.Run("mismatch removes the file", func(t *testing.T) {
		file := write(t)
		err := VerifySHA256(file, strings.Repeat("0", 64))
		if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatalf("err = %v", err)
		}
		if _, statErr := os.Stat(file); !os.IsNotExist(statErr) {
			t.Fatal("a file that failed verification was left in place")
		}
	})

	t.Run("no checksum from the API is not an error", func(t *testing.T) {
		file := write(t)
		if err := VerifySHA256(file, ""); err != nil {
			t.Fatal(err)
		}
	})
}
