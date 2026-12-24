package ui

import (
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	ltable "github.com/charmbracelet/lipgloss/table"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

// AdvisoryFeedRow is one /v4/advisory/list entry joined with its backup
// availability. It is a superset of the API's entry: name, title and href, and
// description with view=full, each carried through as the API sent it.
type AdvisoryFeedRow struct {
	Name string `json:"name"`
	// Title and Description are omitted when the API leaves them out: a feed only
	// v4 serves has neither, and description comes only with view=full.
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	// Href is carried through from the API payload rather than dropped, so this
	// row stays a superset of what /v4/advisory/list returned.
	Href string `json:"href"`
	// Available is nil when the backup join was unavailable, so a consumer can
	// tell "no backup" apart from "we could not find out".
	// No omitempty on either: v4 backup is a separate entitlement from v4
	// advisory, so omitting them would make the JSON shape depend on the
	// caller's token tier. The keys are always present, and a null Available
	// means the backup list could not be read.
	Available       *bool  `json:"available"`
	BackupWrittenAt string `json:"backup_written_at"`
}

// AdvisoryFeeds joins the feed catalogue with backup availability.
//
// backups may be nil: v4 backup is a separate entitlement from v4 advisory (a
// trial grants the latter but not the former), so the join is best-effort and
// the caller passes nil when /v4/backup was refused. Rendering then degrades to
// the name column rather than failing a discovery command the user is entitled
// to run.
func AdvisoryFeeds(feeds []sdk.AdvisoryFeedMeta, backups []sdk.AdvisoryBackupMeta, search string) []AdvisoryFeedRow {
	available := make(map[string]sdk.AdvisoryBackupMeta, len(backups))
	for _, b := range backups {
		available[b.Name] = b
	}

	rows := make([]AdvisoryFeedRow, 0, len(feeds))
	for _, feed := range feeds {
		if search != "" && !strings.Contains(feed.Name, search) && !strings.Contains(feed.Title, search) {
			continue
		}
		row := AdvisoryFeedRow{Name: feed.Name, Title: feed.Title, Description: feed.Description, Href: feed.Href}
		if backup, ok := available[feed.Name]; ok {
			hasBackup := backup.Available
			row.Available = &hasBackup
			row.BackupWrittenAt = sdk.ShortDate(backup.BackupWrittenAt)
		}
		rows = append(rows, row)
	}
	return rows
}

// AdvisoryFeedsList prints the feeds as a table. With full (view=full) it adds
// the Description column.
func AdvisoryFeedsList(rows []AdvisoryFeedRow, withBackups, full bool) error {
	headers := []string{i18n.C.ColName, i18n.C.ColTitle}
	if full {
		headers = append(headers, i18n.C.ColDescription)
	}
	if withBackups {
		headers = append(headers, i18n.C.ColBackup, i18n.C.ColWritten)
	}

	t := ltable.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(headers...).Width(TermWidth())

	for _, row := range rows {
		cells := []string{row.Name, row.Title}
		if full {
			cells = append(cells, row.Description)
		}
		if withBackups {
			cells = append(cells, yesNo(row.Available), row.BackupWrittenAt)
		}
		t.Row(cells...)
	}

	fmt.Println(t)
	return nil
}

func AdvisoryList(records []sdk.AdvisoryRecordView) error {
	t := ltable.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(i18n.C.ColFeed, "CVE", i18n.C.ColTitle, "CVSS", i18n.C.ColAffected, i18n.C.ColRefs, i18n.C.ColUpdated).Width(TermWidth())

	for _, r := range records {
		t.Row(r.Feed, r.CveID, r.Title, r.CVSS, strconv.Itoa(r.Affected), strconv.Itoa(r.References), r.Updated)
	}

	fmt.Println(t)
	return nil
}

// yesNo renders a tri-state backup flag: unknown when the join was refused.
func yesNo(value *bool) string {
	switch {
	case value == nil:
		return ""
	case *value:
		return i18n.C.CellYes
	default:
		return i18n.C.CellNo
	}
}

// AdvisoryBackupsList prints the v4 backups (GET /v4/backup) as a table. With
// full (view=full) it adds the Description column.
func AdvisoryBackupsList(backups []sdk.AdvisoryBackupMeta, full bool) error {
	headers := []string{i18n.C.ColFeed, i18n.C.ColTitle}
	if full {
		headers = append(headers, i18n.C.ColDescription)
	}
	headers = append(headers, i18n.C.ColAvailable, i18n.C.ColWritten)

	t := ltable.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(headers...).Width(TermWidth())

	for _, b := range backups {
		available := i18n.C.CellNo
		if b.Available {
			available = i18n.C.CellYes
		}
		cells := []string{b.Name, b.Title}
		if full {
			cells = append(cells, b.Description)
		}
		t.Row(append(cells, available, sdk.ShortDate(b.BackupWrittenAt))...)
	}

	fmt.Println(t)
	return nil
}

// BackupsList renders the v3 backup catalogue (GET /v3/backup).
//
// Href is deliberately not a column: it is api.vulncheck.com/v3/backup/<name>
// for every row, so it spends a third of the terminal width restating the name.
// --json still carries it. With full (view=full) it adds the Description column.
func BackupsList(backups []sdk.BackupsMeta, full bool) error {
	headers := []string{i18n.C.ColName, i18n.C.ColTitle}
	if full {
		headers = append(headers, i18n.C.ColDescription)
	}

	t := ltable.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(headers...).Width(TermWidth())

	for _, b := range backups {
		if full {
			t.Row(b.Name, b.Title, b.Description)
		} else {
			t.Row(b.Name, b.Title)
		}
	}

	fmt.Println(t)
	return nil
}
