package packageintel

import (
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
)

// oneArg accepts exactly one argument, named what in the error.
func oneArg(what string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return errs.Validation("expected one %s, got %d\n\nUsage:\n  %s", what, len(args), cmd.UseLine())
		}
		return nil
	}
}

// pathID refuses an id that would not stay one path segment: empty, . or ..
// would reach another route once escaped into the URL.
func pathID(what, id string) error {
	switch strings.TrimSpace(id) {
	case "", ".", "..":
		return errs.Validation("expected %s, got %q", what, id)
	}
	return nil
}

// checkLimit refuses a --limit the API would refuse. 0 is unset.
func checkLimit(limit int) error {
	if limit < 0 || limit > maxLimit {
		return errs.Validation("--limit must be 1 to %d, got %d", maxLimit, limit)
	}
	return nil
}

// checkCVE refuses a set value that is not a CVE id.
func checkCVE(flag, value string) error {
	if value != "" && !cveID.MatchString(value) {
		return errs.Validation("%s expects a CVE id such as CVE-2021-44228, got %q", flag, value)
	}
	return nil
}

// checkOneOf refuses a set value outside allowed.
func checkOneOf(flag, value string, allowed ...string) error {
	if value == "" {
		return nil
	}
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return errs.Validation("%s must be one of %s, got %q", flag, strings.Join(allowed, ", "), value)
}

// checkTime refuses a set value that is not an RFC 3339 time.
func checkTime(flag, value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		return errs.Validation("%s expects an RFC 3339 time such as 2026-12-01T00:00:00Z, got %q", flag, value)
	}
	return nil
}

// walkPages follows a cursor from first and returns every page read, first
// included. fetch asks for the page after a cursor, cursorOf reads a page's
// next cursor ("" on the last page) and empty says a page has no rows. It
// stops before asking for a cursor it has already asked for, so a cursor
// that repeats or cycles cannot loop it, and after an empty page; when it
// stops early the last page's cursor is still set.
func walkPages[P any](first P, cursorOf func(P) string, empty func(P) bool, fetch func(cursor string) (P, error)) ([]P, error) {
	pages := []P{first}
	asked := map[string]struct{}{}
	last := first
	for cursor := cursorOf(last); cursor != ""; cursor = cursorOf(last) {
		if _, again := asked[cursor]; again {
			break
		}
		asked[cursor] = struct{}{}
		page, err := fetch(cursor)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
		last = page
		if empty(page) {
			break
		}
	}
	return pages, nil
}
