package utils

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrintable(t *testing.T) {
	tests := map[string]string{
		"pkg:npm/left-pad@1.0.0":      "pkg:npm/left-pad@1.0.0",
		"line one\n\tline two":        "line one\n\tline two",
		"\x1b[2J\x1b[31mclean\x1b[0m": "[2J[31mclean[0m",
		"title\x1b]0;spoofed\x07":     "title]0;spoofed",
		"carriage\rreturn":            "carriagereturn",
		"c1 \u009b31m csi":            "c1 31m csi",
		"bidi \u202egnp.exe\u202c":    "bidi gnp.exe",
		"日本語 and émoji 🎉 stay":        "日本語 and émoji 🎉 stay",
	}
	for in, want := range tests {
		if got := Printable(in); got != want {
			t.Errorf("Printable(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteFileNoFollow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim.txt")
	if err := os.WriteFile(victim, []byte("precious"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("a link to another file is replaced, not written through", func(t *testing.T) {
		out := filepath.Join(dir, "output.json")
		if err := os.Symlink(victim, out); err != nil {
			t.Fatal(err)
		}
		if err := WriteFileNoFollow(out, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(victim); string(got) != "precious" {
			t.Fatalf("victim was overwritten: %q", got)
		}
		if info, _ := os.Lstat(out); info.Mode()&os.ModeSymlink != 0 {
			t.Fatal("output is still a symlink")
		}
		if got, _ := os.ReadFile(out); string(got) != "{}" {
			t.Fatalf("output = %q", got)
		}
	})

	t.Run("a dangling link does not create its target", func(t *testing.T) {
		target := filepath.Join(dir, "created-elsewhere")
		out := filepath.Join(dir, "dangling.json")
		if err := os.Symlink(target, out); err != nil {
			t.Fatal(err)
		}
		f, err := CreateNoFollow(out)
		if err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		if _, err := os.Stat(target); !os.IsNotExist(err) {
			t.Fatal("the link's target was created")
		}
	})

	t.Run("an ordinary file is overwritten", func(t *testing.T) {
		out := filepath.Join(dir, "plain.json")
		_ = os.WriteFile(out, []byte("old"), 0o644)
		if err := WriteFileNoFollow(out, []byte("new"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(out); string(got) != "new" {
			t.Fatalf("output = %q", got)
		}
	})

	t.Run("a link to a device is still followed", func(t *testing.T) {
		if _, err := os.Stat("/dev/null"); err != nil {
			t.Skip("no /dev/null")
		}
		out := filepath.Join(dir, "sink")
		if err := os.Symlink("/dev/null", out); err != nil {
			t.Fatal(err)
		}
		if err := WriteFileNoFollow(out, []byte("discard"), 0o644); err != nil {
			t.Fatal(err)
		}
		if info, _ := os.Lstat(out); info.Mode()&os.ModeSymlink == 0 {
			t.Fatal("the link to /dev/null was replaced")
		}
	})
}
