package upgrade

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/vulncheck-oss/cli/pkg/utils"
)

func getLatestRelease() (*Release, error) {
	resp, err := httpClient.Get("https://api.github.com/repos/vulncheck-oss/cli/releases/latest")
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}

	return &release, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := in.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close source file: %v\n", closeErr)
		}
	}()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close destination file: %v\n", closeErr)
		}
	}()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	return out.Sync()
}

func getSpecificRelease(version string) (*Release, error) {
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}

	url := fmt.Sprintf("https://api.github.com/repos/vulncheck-oss/cli/releases/tags/%s", version)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("release %s not found", version)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}

	return &release, nil
}

func canWriteToBinaryDir(binaryPath string) error {
	binaryDir := filepath.Dir(binaryPath)

	// Check if we can create a temporary file in the directory. CreateTemp
	// picks an unused name and refuses to open an existing one, so a link
	// planted under a predictable name cannot make an upgrade run with sudo
	// truncate some other file.
	f, err := os.CreateTemp(binaryDir, ".vulncheck-upgrade-test-*")
	if err != nil {
		return err
	}
	tempFile := f.Name()
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close temp file: %v\n", closeErr)
		}
		if removeErr := os.Remove(tempFile); removeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove temp file: %v\n", removeErr)
		}
	}()
	return nil
}

func getPermissionErrorMessage(binaryPath string) string {
	binaryDir := filepath.Dir(binaryPath)

	if runtime.GOOS == "windows" {
		return fmt.Sprintf("❌ Permission denied: The vulncheck binary is located in %s which requires administrator privileges.\n\n"+
			"Please run this command as Administrator or install vulncheck to a user-writable location.", binaryDir)
	}

	return fmt.Sprintf("❌ Permission denied: The vulncheck binary is located in %s which requires elevated privileges.\n\n"+
		"Please run this command with sudo:\n  sudo vulncheck upgrade\n\n"+
		"Or install vulncheck to a user-writable location such as ~/bin", binaryDir)
}

func downloadAndInstall(downloadURL, filename, expectedSHA256, currentVersion string) error {
	currentExe, err := os.Executable()
	if err != nil {
		return err
	}

	currentExe, err = filepath.EvalSymlinks(currentExe)
	if err != nil {
		return err
	}

	if err := canWriteToBinaryDir(currentExe); err != nil {
		return fmt.Errorf("%s", getPermissionErrorMessage(currentExe))
	}

	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "vulncheck-upgrade-*")
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := os.RemoveAll(tempDir); removeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove temp directory: %v\n", removeErr)
		}
	}()

	// Download file
	fmt.Printf(i18n.C.UpgradeDownloading, filename)
	resp, err := httpClient.Get(downloadURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	tempFile := filepath.Join(tempDir, filename)
	out, err := os.Create(tempFile)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close temp file: %v\n", closeErr)
		}
	}()

	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(out, hash), io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return err
	}
	if written > maxArchiveBytes {
		return fmt.Errorf("%s is larger than any release archive (%d bytes); refusing to continue", filename, maxArchiveBytes)
	}

	if got := hex.EncodeToString(hash.Sum(nil)); !strings.EqualFold(got, expectedSHA256) {
		return fmt.Errorf("checksum mismatch for %s: expected %s, got %s", filename, expectedSHA256, got)
	}
	fmt.Print(i18n.C.UpgradeChecksumVerified)

	fmt.Printf(i18n.C.UpgradeExtracting, filename)
	binaryPath, err := extractArchive(tempFile, tempDir)
	if err != nil {
		return err
	}

	fmt.Print(i18n.C.UpgradeInstalling)

	if runtime.GOOS == "windows" {
		// Create backup of current binary
		backupFilename := fmt.Sprintf("vulncheck.backup.v%s.%s",
			currentVersion,
			time.Now().Format("20060102.150405"))
		backupPath := filepath.Join(filepath.Dir(currentExe), backupFilename)
		if err := copyFile(currentExe, backupPath); err != nil {
			return fmt.Errorf("failed to create backup: %v", err)
		}
		fmt.Printf(i18n.C.UpgradeBackupCreated, backupPath)

		// On Windows, use the atomic rename approach since file locking is different
		tempBinary := currentExe + ".tmp"
		if err := copyFile(binaryPath, tempBinary); err != nil {
			return fmt.Errorf("failed to copy new binary to temp location: %v", err)
		}

		if err := os.Rename(tempBinary, currentExe); err != nil {
			if removeErr := os.Remove(tempBinary); removeErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to remove temp binary: %v\n", removeErr)
			}
			if restoreErr := copyFile(backupPath, currentExe); restoreErr != nil {
				fmt.Fprintf(os.Stderr, "Critical: failed to restore backup: %v\n", restoreErr)
			}
			return fmt.Errorf("failed to install new binary: %v", err)
		}

		// Remove backup file after successful installation
		if removeErr := os.Remove(backupPath); removeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove backup file: %v\n", removeErr)
		}

		return nil
	}

	// On Unix a running binary can be replaced by renaming over it: the
	// process keeps its open inode, and the rename is atomic, so the target is
	// either the old binary or the new one, never half-written. No backup is
	// needed.
	if err := replaceBinary(binaryPath, currentExe); err != nil {
		return fmt.Errorf("failed to install new binary: %v", err)
	}

	return nil
}

// replaceBinary atomically replaces target with newBinary. It stages the copy
// in target's directory so the final rename stays on one filesystem.
func replaceBinary(newBinary, target string) error {
	mode := os.FileMode(0o755)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm() | 0o100
	}

	tmp, err := os.CreateTemp(filepath.Dir(target), ".vulncheck-upgrade-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		if removeErr := os.Remove(tmpPath); removeErr != nil && !os.IsNotExist(removeErr) {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove temp binary: %v\n", removeErr)
		}
	}

	in, err := os.Open(newBinary)
	if err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	_, copyErr := io.Copy(tmp, in)
	_ = in.Close()
	if copyErr == nil {
		copyErr = tmp.Sync()
	}
	if closeErr := tmp.Close(); copyErr == nil {
		copyErr = closeErr
	}
	if copyErr == nil {
		copyErr = os.Chmod(tmpPath, mode)
	}
	if copyErr != nil {
		cleanup()
		return copyErr
	}

	if err := os.Rename(tmpPath, target); err != nil {
		cleanup()
		return err
	}
	return nil
}

// isArchivedBinary reports whether an archive entry is THE release binary.
//
// The release archives ship the executable at `bin/<binaryName>` (from
// goreleaser's builds.binary). Other files in the archive (bash completion
// script, man pages) can share the basename `vulncheck` too — we must
// disambiguate by requiring the parent directory to be `bin`, otherwise
// the extract picks whichever colliding entry the archive iterator hits
// first and installs it as the binary.
//
// Accepts both forward and backward slashes so it works for both zip
// (Windows-flavoured paths allowed) and tar (Unix paths).
func isArchivedBinary(entryPath, binaryName string) bool {
	// Normalise to forward slashes so the check works on both zip
	// (may contain \) and tar (always /) headers on all platforms.
	entryPath = strings.ReplaceAll(entryPath, "\\", "/")
	if filepath.Base(entryPath) != binaryName {
		return false
	}
	parent := filepath.Base(filepath.Dir(entryPath))
	return parent == "bin"
}

func extractArchive(archivePath, destDir string) (string, error) {
	var binaryName string
	if runtime.GOOS == "windows" {
		binaryName = "vulncheck.exe"
	} else {
		binaryName = "vulncheck"
	}

	if strings.HasSuffix(archivePath, ".zip") {
		return extractZip(archivePath, destDir, binaryName)
	} else if strings.HasSuffix(archivePath, ".tar.gz") {
		return extractTarGz(archivePath, destDir, binaryName)
	}

	return "", fmt.Errorf("unsupported archive format")
}

func extractZip(zipPath, destDir, binaryName string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := r.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close zip reader: %v\n", closeErr)
		}
	}()

	for _, f := range r.File {
		if !isArchivedBinary(f.Name, binaryName) {
			continue
		}
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer func() {
			if closeErr := rc.Close(); closeErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to close zip entry: %v\n", closeErr)
			}
		}()

		binaryPath := filepath.Join(destDir, binaryName)
		outFile, err := os.OpenFile(binaryPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return "", err
		}
		defer func() {
			if closeErr := outFile.Close(); closeErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to close output file: %v\n", closeErr)
			}
		}()

		if err := copyCapped(outFile, rc); err != nil {
			return "", err
		}

		return binaryPath, nil
	}

	return "", fmt.Errorf("binary %s not found in zip archive", binaryName)
}

func extractTarGz(tarPath, destDir, binaryName string) (string, error) {
	file, err := os.Open(tarPath)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close tar file: %v\n", closeErr)
		}
	}()

	gzr, err := gzip.NewReader(file)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := gzr.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close gzip reader: %v\n", closeErr)
		}
	}()

	tr := tar.NewReader(gzr)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		if header.Typeflag == tar.TypeReg && isArchivedBinary(header.Name, binaryName) {
			binaryPath := filepath.Join(destDir, binaryName)
			outFile, err := os.Create(binaryPath)
			if err != nil {
				return "", err
			}
			defer func() {
				if closeErr := outFile.Close(); closeErr != nil {
					fmt.Fprintf(os.Stderr, "Warning: failed to close output file: %v\n", closeErr)
				}
			}()

			if err := copyCapped(outFile, tr); err != nil {
				return "", err
			}

			return binaryPath, nil
		}
	}

	return "", fmt.Errorf("binary %s not found in tar.gz archive", binaryName)
}

// maxArchiveBytes caps a release archive download and the binary unpacked
// from it. Releases are tens of megabytes; this only stops a runaway stream
// or a decompression bomb from filling the disk.
const maxArchiveBytes = 1 << 30

// copyCapped copies src to dst, failing once it exceeds maxArchiveBytes.
func copyCapped(dst io.Writer, src io.Reader) error {
	n, err := io.Copy(dst, io.LimitReader(src, maxArchiveBytes+1))
	if err != nil {
		return err
	}
	if n > maxArchiveBytes {
		return fmt.Errorf("archive entry is larger than %d bytes; refusing to unpack it", maxArchiveBytes)
	}
	return nil
}

// maxChecksumManifest caps the checksum manifest download.
const maxChecksumManifest = 64 << 10

func checksumsAssetName(version string) string {
	return fmt.Sprintf("vulncheck_%s_checksums.txt", version)
}

func findAsset(release *Release, name string) (string, bool) {
	for _, asset := range release.Assets {
		if asset.Name == name {
			return asset.BrowserDownloadURL, true
		}
	}
	return "", false
}

// parseChecksum finds filename's SHA-256 in a `shasum -a 256` manifest.
func parseChecksum(manifest, filename string) (string, error) {
	for _, line := range strings.Split(manifest, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if strings.TrimPrefix(fields[1], "*") != filename {
			continue
		}
		sum := strings.ToLower(fields[0])
		if decoded, err := hex.DecodeString(sum); err != nil || len(decoded) != sha256.Size {
			return "", fmt.Errorf("checksum for %s is not a valid SHA-256", filename)
		}
		return sum, nil
	}
	return "", fmt.Errorf("checksum manifest has no entry for %s", filename)
}

// fetchExpectedChecksum downloads the release's checksum manifest and returns
// the SHA-256 for assetName. A release without a manifest can't be verified,
// so it isn't installed.
func fetchExpectedChecksum(release *Release, version, assetName string) (string, error) {
	manifestURL, ok := findAsset(release, checksumsAssetName(version))
	if !ok {
		return "", fmt.Errorf("release %s has no checksum manifest, so it can't be verified; install it manually from https://github.com/vulncheck-oss/cli/releases/tag/%s", release.TagName, release.TagName)
	}

	resp, err := httpClient.Get(manifestURL)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("checksum manifest download failed with status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumManifest+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxChecksumManifest {
		return "", fmt.Errorf("checksum manifest is too large")
	}

	return parseChecksum(string(body), assetName)
}

// installRelease downloads this platform's archive from release, verifies it
// against the release's checksum manifest and installs it.
func installRelease(release *Release, version, currentVersion string) error {
	assetName, err := utils.GetPlatformAssetName(version)
	if err != nil {
		return fmt.Errorf(i18n.C.UpgradePlatformAssetFailed, err)
	}

	downloadURL, ok := findAsset(release, assetName)
	if !ok {
		return fmt.Errorf(i18n.C.UpgradeAssetNotFound, assetName, release.TagName)
	}

	expected, err := fetchExpectedChecksum(release, version, assetName)
	if err != nil {
		return err
	}

	if err := downloadAndInstall(downloadURL, assetName, expected, currentVersion); err != nil {
		return fmt.Errorf(i18n.C.UpgradeInstallFailed, err)
	}
	return nil
}
