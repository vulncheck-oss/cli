package packageintel

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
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

// requiredID refuses an empty id. An id sent as a query parameter cannot
// reach another route, but an empty one is not sent at all.
func requiredID(what, id string) error {
	if strings.TrimSpace(id) == "" {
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

// isPURL reports whether an input is a purl; anything else is a hash.
func isPURL(input string) bool {
	return strings.HasPrefix(strings.ToLower(input), "pkg:")
}

// distinct is items without repeats, in first-seen order and as submitted,
// hashes compared without case. The API counts a repeat once per request,
// so a repeat split across two requests would count twice.
func distinct(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		key := item
		if !isPURL(item) {
			key = strings.ToLower(item)
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

// purlType is a purl's type, lowercased: npm for pkg:npm/lodash@4.17.20.
func purlType(purl string) string {
	rest := strings.TrimPrefix(strings.ToLower(purl), "pkg:")
	rest = strings.TrimLeft(rest, "/")
	if i := strings.IndexAny(rest, "/@?#"); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// chunks splits items into runs of at most size.
func chunks(items []string, size int) [][]string {
	var out [][]string
	for len(items) > size {
		out = append(out, items[:size])
		items = items[size:]
	}
	if len(items) > 0 {
		out = append(out, items)
	}
	return out
}

// stdinIfPiped is stdin when it is not a terminal, so a batch read never
// blocks on one.
func stdinIfPiped() io.Reader {
	if output.IsTTY(os.Stdin) {
		return nil
	}
	return os.Stdin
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
