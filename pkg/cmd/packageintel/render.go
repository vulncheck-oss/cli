package packageintel

import (
	"encoding/json"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
)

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
