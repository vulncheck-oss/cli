package utils

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/vulncheck-oss/cli/internal/build"
)

// NormalizeString normalizes a string by converting it to lowercase and replacing spaces and underscores with hyphens.
func NormalizeString(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")

	return s
}

// ExtractFile extracts the file name from a URL string from an index backup.
func ExtractFile(urlStr string) (string, error) {

	parsedUrl, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}

	path := strings.TrimPrefix(parsedUrl.Path, "/")
	if !strings.HasSuffix(path, ".zip") {
		return "", fmt.Errorf("invalid file format")
	}

	return path, nil
}

// ExtractFileBasename extracts the base file name from a URL string from an index backup.
func ExtractFileBasename(urlStr string) (string, error) {
	name, err := ExtractFile(urlStr)
	if err != nil {
		return "", err
	}
	return filepath.Base(name), nil
}

// BackupFilename derives the local filename to save an index backup under.
// Unlike ExtractFile it makes no assumption about the archive format: most
// indices ship a zip, but target-intel ships a bare Avro container file.
func BackupFilename(urlStr string) (string, error) {
	parsedUrl, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}

	// filepath.Base trims a trailing separator, so "/latest/" would otherwise
	// resolve to the directory name "latest" rather than being rejected.
	path := strings.TrimPrefix(parsedUrl.Path, "/")
	if path == "" || strings.HasSuffix(path, "/") {
		return "", fmt.Errorf("could not determine a filename from backup URL")
	}

	name := filepath.Base(path)
	if name == "." || name == ".." || name == string(os.PathSeparator) {
		return "", fmt.Errorf("could not determine a filename from backup URL")
	}

	return name, nil
}

// ParseDate parses a date string in RFC3339 format and returns a formatted string.
func ParseDate(date string) string {
	dateAdded, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s, %s, %s",
		dateAdded.Format("January 2, 2006"), // Format date
		dateAdded.Format("3:04:05 pm"),      // Format time (lowercase pm)
		dateAdded.Format("MST"),             // Format timezone
	)
}

func GetSizeHuman(size uint64) string {
	return humanize.Bytes(size)
}

func GetDateHuman(date time.Time) string {
	return humanize.Time(date)
}

func FormatCVE(bareCve string) string {
	// Convert to uppercase
	c := strings.ToUpper(bareCve)

	// Replace all special characters with a dash
	re := regexp.MustCompile(`[^A-Z0-9]`)
	c = re.ReplaceAllString(c, "-")

	// Check if it starts with "CVE-"
	if !strings.HasPrefix(c, "CVE-") {
		c = "CVE-" + c
	}

	// Ensure the format is "CVE-YYYY-NNNN"
	re = regexp.MustCompile(`CVE-(\d{4})-(\d{4,})`)
	matches := re.FindStringSubmatch(c)
	if len(matches) == 3 {
		year := matches[1]
		number := matches[2]
		c = fmt.Sprintf("CVE-%s-%04s", year, number)
	}

	return c
}

func SuggestFor(typed string, candidates []string) []string {
	var suggestions []string
	for _, c := range candidates {
		dist := levenshtein(typed, c)
		if dist <= 2 || strings.HasPrefix(strings.ToLower(c), strings.ToLower(typed)) {
			suggestions = append(suggestions, c)
		}
	}
	return suggestions
}

// levenshtein returns the edit distance between a and b (case-insensitive).
// Edit distance is the minimum number of single-character insertions, deletions,
// or substitutions needed to transform one string into the other.
func levenshtein(a, b string) int {
	ra := []rune(strings.ToLower(a))
	rb := []rune(strings.ToLower(b))

	// matrix[i][j] is the edit distance between the first i runes of ra and
	// the first j runes of rb. Row 0 and column 0 represent the empty string:
	// transforming "" into rb[:j] costs j insertions; ra[:i] into "" costs i deletions.
	matrix := make([][]int, len(ra)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(rb)+1)
		matrix[i][0] = i
	}
	for j := range matrix[0] {
		matrix[0][j] = j
	}

	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			if ra[i-1] == rb[j-1] {
				// Runes match — carry the diagonal cost unchanged.
				matrix[i][j] = matrix[i-1][j-1]
			} else {
				// Pick the cheapest of: delete from ra, insert from rb, or substitute.
				matrix[i][j] = 1 + min(matrix[i-1][j], matrix[i][j-1], matrix[i-1][j-1])
			}
		}
	}

	return matrix[len(ra)][len(rb)]
}

func TrimVersionString(version ...string) string {
	if len(version) > 0 && version[0] != "" {
		return strings.TrimPrefix(version[0], "v")
	}
	return strings.TrimPrefix(build.Version, "v")
}

func GetPlatformAssetName(version string) (string, error) {
	var os, arch, ext string

	switch runtime.GOOS {
	case "darwin":
		os = "macOS"
		ext = "zip"
	case "linux":
		os = "linux"
		ext = "tar.gz"
	case "windows":
		os = "windows"
		ext = "zip"
	default:
		return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	switch runtime.GOARCH {
	case "amd64":
		arch = "amd64"
	case "arm64":
		arch = "arm64"
	default:
		return "", fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}

	return fmt.Sprintf("vulncheck_%s_%s_%s.%s", version, os, arch, ext), nil
}

// Printable drops control characters from s, keeping newlines and tabs. Use it
// on text that came from outside the CLI (an SBOM, a scanned repository, a
// server's error body) before writing it to a terminal: escape sequences in
// such text can otherwise recolour, overwrite or hide what the user is shown.
// It also drops the bidirectional overrides, which reorder text on screen.
func Printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r < 0x20, r >= 0x7f && r <= 0x9f:
			return -1
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, s)
}

// WriteFileNoFollow writes data to filename like os.WriteFile, except that it
// will not write through a symbolic link to another file. Output files are
// often written inside a directory someone else controls, such as a checked
// out repository, where a link planted under the expected name would redirect
// the write onto any file the user can modify. The link itself is replaced.
// Links to devices and pipes such as /dev/stdout are still followed.
func WriteFileNoFollow(filename string, data []byte, perm os.FileMode) error {
	if err := unlinkFileSymlink(filename); err != nil {
		return err
	}
	return os.WriteFile(filename, data, perm)
}

// CreateNoFollow is os.Create with the same rule as WriteFileNoFollow.
func CreateNoFollow(filename string) (*os.File, error) {
	if err := unlinkFileSymlink(filename); err != nil {
		return nil, err
	}
	return os.Create(filename)
}

// unlinkFileSymlink removes filename if it is a symbolic link that leads to a
// regular file, a directory or nowhere.
func unlinkFileSymlink(filename string) error {
	info, err := os.Lstat(filename)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return nil
	}
	if target, err := os.Stat(filename); err == nil && !target.Mode().IsRegular() && !target.IsDir() {
		return nil
	}
	return os.Remove(filename)
}
