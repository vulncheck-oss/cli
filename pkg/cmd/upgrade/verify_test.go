package upgrade

import (
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleManifest = `0f3c1a2b4c5d6e7f8091a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d5e6f7  vulncheck_1.4.1_linux_amd64.tar.gz
aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899 *vulncheck_1.4.1_macOS_arm64.zip
`

func TestParseChecksum(t *testing.T) {
	sum, err := parseChecksum(sampleManifest, "vulncheck_1.4.1_linux_amd64.tar.gz")
	require.NoError(t, err)
	assert.Equal(t, "0f3c1a2b4c5d6e7f8091a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d5e6f7", sum)

	sum, err = parseChecksum(sampleManifest, "vulncheck_1.4.1_macOS_arm64.zip")
	require.NoError(t, err)
	assert.Equal(t, "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899", sum)

	_, err = parseChecksum(sampleManifest, "vulncheck_1.4.1_windows_amd64.zip")
	assert.ErrorContains(t, err, "no entry")

	_, err = parseChecksum("nothex  vulncheck_1.4.1_linux_amd64.tar.gz\n", "vulncheck_1.4.1_linux_amd64.tar.gz")
	assert.ErrorContains(t, err, "not a valid SHA-256")

	// A filename that only shares a prefix must not match.
	_, err = parseChecksum(sampleManifest, "vulncheck_1.4.1_linux_amd64.tar")
	assert.Error(t, err)
}

func TestFetchExpectedChecksum(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleManifest))
	}))
	t.Cleanup(srv.Close)

	release := &Release{TagName: "v1.4.1", Assets: []Asset{
		{Name: "vulncheck_1.4.1_linux_amd64.tar.gz", BrowserDownloadURL: srv.URL + "/archive"},
		{Name: "vulncheck_1.4.1_checksums.txt", BrowserDownloadURL: srv.URL + "/checksums"},
	}}
	sum, err := fetchExpectedChecksum(release, "1.4.1", "vulncheck_1.4.1_linux_amd64.tar.gz")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(sum, "0f3c1a2b"))

	// Releases before 1.2.0 have no manifest: refuse rather than install unverified.
	old := &Release{TagName: "v1.1.0", Assets: []Asset{
		{Name: "vulncheck_1.1.0_linux_amd64.tar.gz", BrowserDownloadURL: srv.URL + "/archive"},
	}}
	_, err = fetchExpectedChecksum(old, "1.1.0", "vulncheck_1.1.0_linux_amd64.tar.gz")
	assert.ErrorContains(t, err, "no checksum manifest")
}

func TestDownloadAndInstallRejectsChecksumMismatch(t *testing.T) {
	payload := []byte("tampered archive")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	t.Cleanup(srv.Close)

	exe, err := os.Executable()
	require.NoError(t, err)
	exe, err = filepath.EvalSymlinks(exe)
	require.NoError(t, err)
	before, err := os.ReadFile(exe)
	require.NoError(t, err)

	wrong := strings.Repeat("0", 64)
	err = downloadAndInstall(srv.URL, "vulncheck_9.9.9_linux_amd64.tar.gz", wrong, "1.0.0")
	require.ErrorContains(t, err, "checksum mismatch")

	after, err := os.ReadFile(exe)
	require.NoError(t, err)
	assert.Equal(t, sha256.Sum256(before), sha256.Sum256(after), "binary must be untouched")
}

func TestReplaceBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix replacement path")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "vulncheck")
	require.NoError(t, os.WriteFile(target, []byte("old"), 0o750))
	newBin := filepath.Join(t.TempDir(), "vulncheck")
	require.NoError(t, os.WriteFile(newBin, []byte("new"), 0o600))

	// A path with shell metacharacters must be treated literally.
	weird := filepath.Join(dir, "$(touch pwned) `x` $HOME")
	require.NoError(t, os.MkdirAll(weird, 0o755))
	weirdTarget := filepath.Join(weird, "vulncheck")
	require.NoError(t, os.WriteFile(weirdTarget, []byte("old"), 0o755))

	for _, tgt := range []string{target, weirdTarget} {
		require.NoError(t, replaceBinary(newBin, tgt))
		got, err := os.ReadFile(tgt)
		require.NoError(t, err)
		assert.Equal(t, "new", string(got))
		info, err := os.Stat(tgt)
		require.NoError(t, err)
		assert.NotZero(t, info.Mode().Perm()&0o100, "must stay executable")
	}
	assert.Equal(t, os.FileMode(0o750), mustMode(t, target), "keeps the original permissions")

	_, err := os.Stat(filepath.Join(dir, "pwned"))
	assert.True(t, os.IsNotExist(err))

	// No staging files left behind.
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, e := range entries {
		assert.False(t, strings.HasPrefix(e.Name(), ".vulncheck-upgrade-"), e.Name())
	}
}

func mustMode(t *testing.T, p string) os.FileMode {
	t.Helper()
	info, err := os.Stat(p)
	require.NoError(t, err)
	return info.Mode().Perm()
}
