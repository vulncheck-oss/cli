package packageintel

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	ltable "github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

// nonNil is s, never nil, so an empty list is written as [].
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// emitData writes body's data, as the server sent it.
func emitData(cmd *cobra.Command, body json.RawMessage) error {
	data, err := rawData(body)
	if err != nil {
		return err
	}
	return output.FromCmd(cmd).JSON(data)
}

// emitRows writes the rows of every page, as the server sent them, and the
// count and cursor to stderr. With full the rows go under last's envelope,
// _meta.total_documents counting every row.
func emitRows(r *output.Renderer, bodies []json.RawMessage, last json.RawMessage, pages int, cursor string, all, full bool, found, foundAll string) error {
	rows, err := rawRows(bodies...)
	if err != nil {
		return err
	}
	reportPages(r, len(rows), pages, cursor, all, found, foundAll)
	if !full {
		return r.JSON(rows)
	}
	envelope, err := rawEnvelope(last, rows, nil)
	if err != nil {
		return err
	}
	return r.JSON(envelope)
}

// emitBatch writes the rows of every batch answer, as the server sent them.
// With full they go under the last answer's envelope, with meta's merged
// counts in its _meta and benchmark as the summed _benchmark. With no
// answer, nothing was sent: the envelope is meta's alone.
func emitBatch(r *output.Renderer, bodies []json.RawMessage, full bool, benchmark float64, meta map[string]any) error {
	rows, err := rawRows(bodies...)
	if err != nil {
		return err
	}
	if !full {
		return r.JSON(rows)
	}
	last := json.RawMessage("null")
	if len(bodies) > 0 {
		last = bodies[len(bodies)-1]
	}
	envelope, err := rawEnvelope(last, rows, meta)
	if err != nil {
		return err
	}
	if envelope["_benchmark"], err = json.Marshal(benchmark); err != nil {
		return err
	}
	return r.JSON(envelope)
}

// firstErr is the first non-nil error.
func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// reportPages writes the row count, and the next cursor or a stopped walk,
// to stderr.
func reportPages(r *output.Renderer, rows, pages int, cursor string, all bool, found, foundAll string) {
	if !all {
		note(r, found, rows)
		if cursor != "" {
			note(r, i18n.C.PackageIntelNextCursor, cursor)
		}
		return
	}
	note(r, foundAll, rows, pages)
	if cursor != "" {
		r.Warn(i18n.C.PackageIntelWalkStopped, cursor)
	}
}

// reportReputation warns about every research flag on versions, so a
// malicious or typosquatted package is never only a field in the JSON.
func reportReputation(r *output.Renderer, versions []pkgintel.PackageVersion) {
	for _, v := range versions {
		if v.Reputation == nil {
			continue
		}
		for _, f := range []struct {
			name string
			flag *pkgintel.ReputationFlag
		}{
			{"malicious", v.Reputation.Malicious},
			{"typosquat", v.Reputation.Typosquat},
			{"hijackable", v.Reputation.Hijackable},
			{"abandoned", v.Reputation.Abandoned},
			{"eol", v.Reputation.EOL},
		} {
			if f.flag != nil {
				r.Warn(i18n.C.PackageIntelReputation, v.PURL, f.name, f.flag.Source)
			}
		}
	}
}

func newTable(headers ...string) *ltable.Table {
	return ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(headers...).
		Width(ui.TermWidth())
}

// versionsTable writes one row per vulnerability on each version, or one
// row for a version with none.
func versionsTable(w io.Writer, versions []pkgintel.PackageVersion) error {
	t := newTable("Package", "Vulnerability", "Status", "Fixed version", "Source")
	for _, v := range versions {
		if len(v.Vulnerabilities) == 0 {
			t.Row(v.PURL, "-", "-", "-", "-")
			continue
		}
		for _, vuln := range v.Vulnerabilities {
			t.Row(v.PURL, vuln.ID, string(vuln.Status), deref(vuln.FixedVersion), vuln.Source)
		}
	}
	_, err := fmt.Fprintln(w, t)
	return err
}

// filesTable writes one row per package path each file was found at.
func filesTable(w io.Writer, records []pkgintel.FileRecord) error {
	t := newTable("SHA-256", "Package", "Path", "Vulnerabilities", "Evidence")
	for _, rec := range records {
		for _, m := range rec.Matches {
			ids := make([]string, 0, len(m.Vulnerabilities))
			for _, v := range m.Vulnerabilities {
				ids = append(ids, v.ID)
			}
			slices.Sort(ids)
			t.Row(rec.SHA256, m.PURL, m.Path, strings.Join(slices.Compact(ids), ", "), m.Evidence.Method)
		}
	}
	_, err := fmt.Fprintln(w, t)
	return err
}

func deref(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}
