//go:build !windows

package i18n

// systemLocale returns "": on Linux and macOS the terminal sets LANG (or LC_ALL /
// LC_MESSAGES), which Detect reads first.
func systemLocale() string {
	return ""
}
