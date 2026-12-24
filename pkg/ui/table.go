package ui

import (
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"os"
	"strings"

	"github.com/package-url/packageurl-go"
	"github.com/vulncheck-oss/cli/pkg/cache"
	"github.com/vulncheck-oss/cli/pkg/utils"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	ltable "github.com/charmbracelet/lipgloss/table"
	"github.com/vulncheck-oss/cli/pkg/models"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"golang.org/x/term"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#6667ab"))

type tableModel struct {
	table       table.Model
	selectedID  string
	quitting    bool
	createEntry bool
}

func (m tableModel) Init() tea.Cmd { return nil }

func (m tableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			os.Exit(0)
			return m, tea.Quit
		case "enter":
			m.selectedID = m.table.SelectedRow()[0]
			return m, tea.Quit
		case "c":
			if m.createEntry {
				m.selectedID = "createEntry"
				return m, tea.Quit
			}
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m tableModel) View() string {
	return baseStyle.Render(m.table.View())
}

// indexMatches reports whether search is empty or in the index's name or title.
func indexMatches(index sdk.IndicesMeta, search string) bool {
	return search == "" || strings.Contains(index.Name, search) || strings.Contains(index.Title, search)
}

// MatchingIndices returns the indices whose name or title contains search, in order:
// every index when search is empty. They are the API's entries as they came, so --json
// output keeps every field (description too, with --view full).
func MatchingIndices(indices []sdk.IndicesMeta, search string) []sdk.IndicesMeta {
	matches := []sdk.IndicesMeta{}
	for _, index := range indices {
		if indexMatches(index, search) {
			matches = append(matches, index)
		}
	}
	return matches
}

func IndicesRows(indices []sdk.IndicesMeta, search string) []table.Row {
	var rows []table.Row
	for _, index := range MatchingIndices(indices, search) {
		rows = append(rows, table.Row{
			index.Name,
			index.Title,
			index.Href,
		})
	}
	return rows
}

func IndicesBrowse(indices []sdk.IndicesMeta, search string) (string, error) {
	columns := []table.Column{
		{Title: i18n.C.ColName, Width: 20},
		{Title: i18n.C.ColTitle, Width: TermWidth() - 52},
		{Title: "URL", Width: 20},
	}

	rows := IndicesRows(indices, search)

	m := newTableModel(columns, rows, false)

	p := tea.NewProgram(m)
	finalModel, err := p.Run()

	if err != nil {
		return "", fmt.Errorf("error running program: %v", err)
	}

	if finalModel, ok := finalModel.(tableModel); ok {
		if finalModel.quitting {
			return "", nil
		}
		return finalModel.selectedID, nil
	}

	return "", fmt.Errorf("unexpected model type")
}

func TokensRows(tokens []sdk.TokenData) []table.Row {
	var rows []table.Row
	for _, token := range tokens {
		rows = append(rows, table.Row{
			token.ID,
			token.GetSourceLabel(),
			token.GetLocationString(),
			token.GetHumanUpdatedAt(),
		})
	}
	return rows
}

func newTableModel(columns []table.Column, rows []table.Row, createEntry bool) tableModel {
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(TermHeight()-11),
		table.WithWidth(TermWidth()-5),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#6667ab")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#34d399")).
		Bold(false)
	t.SetStyles(s)

	return tableModel{table: t, createEntry: createEntry}
}

func TokensBrowse(tokens []sdk.TokenData) (string, error) {
	columns := []table.Column{
		{Title: "ID", Width: 10},
		{Title: i18n.C.ColSource, Width: 30},
		{Title: i18n.C.ColLocation, Width: TermWidth() - 67},
		{Title: i18n.C.ColLastActivity, Width: 15},
	}

	rows := TokensRows(tokens)

	m := newTableModel(columns, rows, true)
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("error running program: %v", err)
	}

	if finalModel, ok := finalModel.(tableModel); ok {
		if finalModel.quitting {
			return "", nil
		}
		return finalModel.selectedID, nil
	}

	return "", fmt.Errorf("unexpected model type")
}

func TokensList(tokens []sdk.TokenData) error {

	t := ltable.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers("ID", i18n.C.ColSource, i18n.C.ColLocation, i18n.C.ColLastActivity).Width(TermWidth())

	for _, token := range tokens {
		t.Row(token.ID, token.GetSourceLabel(), token.GetLocationString(), token.GetHumanUpdatedAt())
	}

	fmt.Println(t)
	return nil
}

// IndicesList prints the indices as a table. With full (view=full) it adds
// the Description column.
func IndicesList(indices []sdk.IndicesMeta, search string, full bool) error {
	headers := []string{i18n.C.ColName, i18n.C.ColTitle, "Href"}
	if full {
		headers = []string{i18n.C.ColName, i18n.C.ColTitle, i18n.C.ColDescription, "Href"}
	}

	t := ltable.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(headers...).Width(TermWidth())

	for _, index := range indices {
		if !indexMatches(index, search) {
			continue
		}
		if full {
			t.Row(index.Name, index.Title, index.Description, index.Href)
		} else {
			t.Row(index.Name, index.Title, index.Href)
		}
	}

	fmt.Println(t)
	return nil
}

func TermWidth() int {
	width, _, _ := term.GetSize(0)
	return width
}

func TermHeight() int {
	_, height, _ := term.GetSize(0)
	return height
}

func CpeMeta(cpe sdk.CpeMeta) error {
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(i18n.C.ColPart, i18n.C.ColVendor, i18n.C.ColProduct, i18n.C.ColVersion, i18n.C.ColUpdate, i18n.C.ColEdition).
		Row(cpe.Part, cpe.Vendor, cpe.Product, cpe.Version, cpe.Update, cpe.Edition).Width(TermWidth())
	fmt.Println(t)
	return nil
}

func PurlMeta(purl sdk.PurlMeta) error {
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(i18n.C.ColType, i18n.C.ColNamespace, i18n.C.ColName, i18n.C.ColVersion, i18n.C.ColQualifiers, i18n.C.ColSubpath).
		Row(purl.Type, purl.Namespace, purl.Name, purl.Version, strings.Join(purl.Qualifiers, ","), purl.Subpath).
		Width(TermWidth())
	fmt.Println(t)
	return nil
}

func PurlInstance(purl packageurl.PackageURL) error {
	qualifiers := make([]string, 0, len(purl.Qualifiers))
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(i18n.C.ColType, i18n.C.ColNamespace, i18n.C.ColName, i18n.C.ColVersion, i18n.C.ColQualifiers, i18n.C.ColSubpath).
		Row(purl.Type, purl.Namespace, purl.Name, purl.Version, strings.Join(qualifiers, ","), purl.Subpath).
		Width(TermWidth())
	fmt.Println(t)
	return nil
}

func PurlVulns(vulns []sdk.PurlVulnerability) error {
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(i18n.C.ColDetection, i18n.C.ColFixedVersion).
		Width(TermWidth())

	for _, vuln := range vulns {
		t.Row(vuln.Detection, vuln.FixedVersion)
	}

	fmt.Println(t)
	return nil
}

func ScanResults(results []models.ScanResultVulnerabilities, hideScores bool) error {
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab")))

	if hideScores {
		t = t.Headers("CVE", i18n.C.ColName, i18n.C.ColVersion, i18n.C.ColFixed)
	} else {
		t = t.Headers("CVE", i18n.C.ColName, i18n.C.ColVersion, "VulnCheck KEV", i18n.C.ColCVSSBase, i18n.C.ColCVSSTemporal, i18n.C.ColFixed)
	}

	t = t.Width(TermWidth())

	for _, result := range results {
		if hideScores {
			t.Row(result.CVE, result.Name, result.Version, result.FixedVersions)
		} else {
			inKev := lipgloss.NewStyle().Foreground(lipgloss.Color("#34d399")).Render("✔")
			if !result.InKEV {
				inKev = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000")).Render("✘")
			}
			t.Row(result.CVE, result.Name, result.Version, inKev, result.CVSSBaseScore, result.CVSSTemporalScore, result.FixedVersions)
		}
	}

	fmt.Println(t)
	return nil
}

func CacheResults(results []cache.IndexInfo) error {
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(i18n.C.ColIndex, i18n.C.ColLastSync, i18n.C.ColSize).
		Width(TermWidth())

	for _, result := range results {
		t.Row(result.Name, utils.GetDateHuman(result.LastSync), utils.GetSizeHuman(result.Size))
	}

	fmt.Println(t)
	return nil
}

func SingleColumnResults(results []string, title string) error {
	t := ltable.New().
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))).
		Headers(title).
		Width(TermWidth())

	for _, result := range results {
		t.Row(result)
	}

	fmt.Println(t)
	return nil
}
