package bill

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anchore/syft/syft/sbom"
)

// arMember appends one member to an ar archive. size is written verbatim into
// the header's 10-byte size field so tests can forge headers that disagree
// with the payload.
func arMember(buf *bytes.Buffer, name, size string, data []byte) {
	fmt.Fprintf(buf, "%-16s%-12s%-6s%-6s%-8s%-10s`\n", name, "0", "0", "0", "100644", size)
	buf.Write(data)
	if len(data)%2 == 1 {
		buf.WriteByte('\n')
	}
}

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func validDeb(t *testing.T, name, version string) []byte {
	t.Helper()
	control := tarGz(t, map[string]string{
		"./control": fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: all\nMaintainer: Test <test@example.com>\nDescription: test package\n", name, version),
	})
	data := tarGz(t, map[string]string{})

	var buf bytes.Buffer
	buf.WriteString("!<arch>\n")
	arMember(&buf, "debian-binary", "4", []byte("2.0\n"))
	arMember(&buf, "control.tar.gz", fmt.Sprint(len(control)), control)
	arMember(&buf, "data.tar.gz", fmt.Sprint(len(data)), data)
	return buf.Bytes()
}

// negativeSizeDeb is a .deb whose control member declares a negative size.
// An ar reader that trusts the field ends up slicing the caller's buffer with
// a negative bound and panics.
func negativeSizeDeb() []byte {
	var buf bytes.Buffer
	buf.WriteString("!<arch>\n")
	arMember(&buf, "debian-binary", "4", []byte("2.0\n"))
	arMember(&buf, "control.tar.gz", "-1000000", bytes.Repeat([]byte{0}, 64))
	return buf.Bytes()
}

func writeFile(t *testing.T, dir, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func debPackages(t *testing.T, dir string) (map[string]string, *sbom.SBOM) {
	t.Helper()
	sbm, err := GetSBOM(dir, SBOMOptions{})
	if err != nil {
		t.Fatalf("GetSBOM: %v", err)
	}
	found := map[string]string{}
	for p := range sbm.Artifacts.Packages.Enumerate() {
		if p.Type == "deb" {
			found[p.Name] = p.Version
		}
	}
	return found, sbm
}

func TestGetSBOMReadsDebArchive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "vc-test_1.2.3_all.deb", validDeb(t, "vc-test", "1.2.3"))

	found, _ := debPackages(t, dir)
	if found["vc-test"] != "1.2.3" {
		t.Fatalf("expected vc-test 1.2.3 from the .deb archive, got %v", found)
	}
}

func TestGetSBOMSurvivesNegativeSizeDebArchive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "evil_1.0_all.deb", negativeSizeDeb())
	writeFile(t, dir, "vc-test_1.2.3_all.deb", validDeb(t, "vc-test", "1.2.3"))

	found, sbm := debPackages(t, dir)
	if found["vc-test"] != "1.2.3" {
		t.Fatalf("a malformed .deb next to a valid one should not lose the valid package, got %v", found)
	}
	if _, ok := found["evil"]; ok {
		t.Fatalf("malformed .deb should not produce a package, got %v", found)
	}

	// syft recovers parser panics and records them as unknowns, so a panicking
	// ar reader would not fail the scan. Check the reason recorded for the
	// malformed file: it must be a header error, not a recovered panic.
	var reasons []string
	for coords, msgs := range sbm.Artifacts.Unknowns {
		if strings.HasSuffix(coords.RealPath, "evil_1.0_all.deb") {
			reasons = append(reasons, msgs...)
		}
	}
	if len(reasons) == 0 {
		t.Fatalf("expected the malformed .deb to be recorded as unknown, got %v", sbm.Artifacts.Unknowns)
	}
	for _, r := range reasons {
		if strings.Contains(r, "panic") {
			t.Fatalf("reading the malformed .deb panicked inside the ar reader: %s", r)
		}
	}
}
