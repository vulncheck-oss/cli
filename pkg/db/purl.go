package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/package-url/packageurl-go"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	_ "modernc.org/sqlite"
	dversion "pault.ag/go/debian/version"
)

type PurlEntry struct {
	Name               string                      `json:"name"`
	Version            string                      `json:"version"`
	Purl               []string                    `json:"purl"`
	CVEs               []string                    `json:"cves"`
	Vulnerabilities    []sdk.PurlVulnerability     `json:"vulnerabilities"`
	ResearchAttributes *sdk.PurlResearchAttributes `json:"research_attributes,omitempty"`
}

// Malicious reports whether VulnCheck research flags this package version as
// malicious.
func (e PurlEntry) Malicious() bool {
	return e.ResearchAttributes != nil && e.ResearchAttributes.IsMalicious
}

// purlKeyColumn holds each row's package identity (see purlKey), so a lookup
// is an index seek instead of a LIKE across every row's purl array.
const purlKeyColumn = "purl_key"

// purlKey identifies a package independent of version, qualifiers and
// subpath. Lowercased because the LIKE matching it narrows is
// case-insensitive.
func purlKey(instance packageurl.PackageURL) string {
	return strings.ToLower(packageurl.PackageURL{
		Type:      instance.Type,
		Namespace: instance.Namespace,
		Name:      instance.Name,
	}.String())
}

// purlKeyFromJSON derives a row's key from the first parseable entry of its
// purl array. Every purl in a row names the same package; they differ only in
// qualifiers (e.g. arch and distro in OS indices).
func purlKeyFromJSON(raw json.RawMessage) interface{} {
	var purls []string
	if json.Unmarshal(raw, &purls) != nil {
		return nil
	}
	for _, p := range purls {
		if instance, err := packageurl.FromString(p); err == nil {
			return purlKey(instance)
		}
	}
	return nil
}

// tableLayout records which of the columns added since the original layout a
// purl table was built with.
type tableLayout struct {
	keyed    bool // has purlKeyColumn
	research bool // has research_attributes
}

// layouts caches each table's layout.
var (
	layoutsMu sync.Mutex
	layouts   = map[string]tableLayout{}
)

func layoutOf(db *sql.DB, tableName string) (tableLayout, error) {
	layoutsMu.Lock()
	defer layoutsMu.Unlock()

	if layout, ok := layouts[tableName]; ok {
		return layout, nil
	}
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, tableName)
	if err != nil {
		return tableLayout{}, fmt.Errorf("failed to inspect table %s: %w", tableName, err)
	}
	defer func() { _ = rows.Close() }()

	var layout tableLayout
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return tableLayout{}, fmt.Errorf("failed to inspect table %s: %w", tableName, err)
		}
		switch name {
		case purlKeyColumn:
			layout.keyed = true
		case "research_attributes":
			layout.research = true
		}
	}
	if err := rows.Err(); err != nil {
		return tableLayout{}, fmt.Errorf("failed to inspect table %s: %w", tableName, err)
	}
	layouts[tableName] = layout
	return layout, nil
}

// forgetLayout drops the cached layout of a table that has just been rebuilt.
func forgetLayout(tableName string) {
	layoutsMu.Lock()
	defer layoutsMu.Unlock()
	delete(layouts, tableName)
}

// queryPurlRows returns the rows for instance's package whose purl array
// matches pattern. Tables synced by an older CLI lack some columns; those read
// as NULL until the next `offline sync` rebuilds the table.
func queryPurlRows(db *sql.DB, tableName string, instance packageurl.PackageURL, pattern string) (*sql.Rows, error) {
	layout, err := layoutOf(db, tableName)
	if err != nil {
		return nil, err
	}

	research := "NULL"
	if layout.research {
		research = "research_attributes"
	}

	if !layout.keyed {
		// No key to seek on, so this reads the whole table.
		query := fmt.Sprintf("SELECT name, version, purl, cves, vulnerabilities, %s FROM `%s` WHERE purl LIKE ?", research, tableName)
		return db.Query(query, pattern)
	}

	query := fmt.Sprintf("SELECT name, version, purl, cves, vulnerabilities, %s FROM `%s` WHERE %s = ? AND purl LIKE ?", research, tableName, purlKeyColumn)
	return db.Query(query, purlKey(instance), pattern)
}

func PURLSearch(indexName string, instance packageurl.PackageURL) ([]PurlEntry, *Stats, error) {
	// OS distribution indices (alpine-purls, ubuntu-purls, …) store one advisory
	// row per (package version, distro release). Matching them by installed
	// version is unreliable: the complete secdb for a package is spread across
	// rows keyed to *other* versions, and the rows keyed to the installed
	// version carry only a truncated/inconsistent subset. Instead we mirror the
	// API (see vulncheck/api pkg/purl): match every advisory row for the package
	// by name, then keep a CVE only when the installed version is below its
	// fixed version. Language ecosystem indices (npm, cargo, …) keep the simpler
	// per-version matching.

	if strings.HasSuffix(indexName, "-purls") {
		return purlSearchOS(indexName, instance)
	}
	return purlSearchExact(indexName, instance)
}

// purlSearchExact matches language ecosystem indices (npm, cargo, nuget, …)
// each row already describes the vulnerabilities affecting a specific package version.
func purlSearchExact(indexName string, instance packageurl.PackageURL) ([]PurlEntry, *Stats, error) {
	startTime := time.Now()

	db, err := DB()
	if err != nil {
		return nil, nil, err
	}

	tableName := strings.ReplaceAll(indexName, "-", "_")

	searchPURL := packageurl.PackageURL{
		Type:      instance.Type,
		Namespace: instance.Namespace,
		Name:      instance.Name,
		Version:   instance.Version,
		Subpath:   instance.Subpath,
	}.String()

	// Anchor on JSON string quotes so "1.0.1" doesn't bleed into rows storing
	// "1.0.10". When the caller supplies a versionless PURL, match any version
	// for that package by anchoring on "@" instead of a closing quote.
	pattern := `%"` + searchPURL + `"%`
	if instance.Version == "" {
		pattern = `%"` + searchPURL + `@%"%`
	}

	rows, err := queryPurlRows(db, tableName, instance, pattern)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			_ = err
		}
	}()

	var results []PurlEntry
	for rows.Next() {
		result, err := scanPurlRow(rows)
		if err != nil {
			return nil, nil, err
		}
		if len(result.Vulnerabilities) == 0 && !result.Malicious() {
			continue
		}
		results = append(results, *result)
	}

	stats := &Stats{Duration: time.Since(startTime)}

	return results, stats, nil
}

// purlSearchOS matches OS distribution indices by package name (ignoring the
// installed version) and returns the CVEs whose fixed version is greater than
// the installed version - i.e. the package is still affected.
func purlSearchOS(indexName string, instance packageurl.PackageURL) ([]PurlEntry, *Stats, error) {
	startTime := time.Now()

	db, err := DB()
	if err != nil {
		return nil, nil, err
	}

	tableName := strings.ReplaceAll(indexName, "-", "_")

	// Match every advisory row for the package, regardless of version, e.g.
	// "pkg:apk/alpine/busybox@%".
	searchPrefix := packageurl.PackageURL{
		Type:      instance.Type,
		Namespace: instance.Namespace,
		Name:      instance.Name,
		Subpath:   instance.Subpath,
	}.String()

	rows, err := queryPurlRows(db, tableName, instance, "%"+searchPrefix+"@%")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			_ = err
		}
	}()

	// Deduplicate by CVE: the same advisory appears in many per-release rows.
	seen := make(map[string]struct{})
	var vulns []sdk.PurlVulnerability
	var cves []string

	for rows.Next() {
		result, err := scanPurlRow(rows)
		if err != nil {
			return nil, nil, err
		}

		for _, v := range result.Vulnerabilities {
			if v.FixedVersion == "" {
				continue
			}
			if _, exists := seen[v.Detection]; exists {
				continue
			}
			if !isAffectedVersion(instance.Version, v.FixedVersion) {
				continue
			}
			seen[v.Detection] = struct{}{}
			vulns = append(vulns, v)
			cves = append(cves, v.Detection)
		}
	}

	stats := &Stats{Duration: time.Since(startTime)}

	if len(vulns) == 0 {
		return nil, stats, nil
	}

	// Report against the installed package/version, matching the online API.
	return []PurlEntry{{
		Name:            instance.Name,
		Version:         instance.Version,
		CVEs:            cves,
		Vulnerabilities: vulns,
	}}, stats, nil
}

// scanPurlRow scans a single alpine/npm/… style row into a PurlEntry.
func scanPurlRow(rows *sql.Rows) (*PurlEntry, error) {
	var result PurlEntry
	var purlJSON, cvesJSON, vulnerabilitiesJSON, researchJSON sql.NullString

	if err := rows.Scan(
		&result.Name,
		&result.Version,
		&purlJSON,
		&cvesJSON,
		&vulnerabilitiesJSON,
		&researchJSON,
	); err != nil {
		return nil, fmt.Errorf("failed to scan row: %w", err)
	}

	if purlJSON.Valid {
		if err := json.Unmarshal([]byte(purlJSON.String), &result.Purl); err != nil {
			return nil, fmt.Errorf("failed to unmarshal purl: %w", err)
		}
	}
	if cvesJSON.Valid {
		if err := json.Unmarshal([]byte(cvesJSON.String), &result.CVEs); err != nil {
			return nil, fmt.Errorf("failed to unmarshal cves: %w", err)
		}
	}
	if vulnerabilitiesJSON.Valid {
		if err := json.Unmarshal([]byte(vulnerabilitiesJSON.String), &result.Vulnerabilities); err != nil {
			return nil, fmt.Errorf("failed to unmarshal vulnerabilities: %w", err)
		}
	}
	if researchJSON.Valid {
		if err := json.Unmarshal([]byte(researchJSON.String), &result.ResearchAttributes); err != nil {
			return nil, fmt.Errorf("failed to unmarshal research attributes: %w", err)
		}
	}

	return &result, nil
}

// versionReleaseSuffix removes underscores (and any digits following them) so
// versions like "1.0.0_4", ".el8_4", and "1.2.4_git20230717-r6" parse cleanly
// under Debian semver - the parser rejects "_". An optional preceding ".elN"
// tag is captured and kept via the $1 backref, so "1.0.0.el8_4" → "1.0.0.el8"
// rather than "1.0.0". The "-rN" apk revision is untouched. See
// TestIsAffectedVersion for the cases this is verified against. Mirrors the
// vulncheck/api purl-matching behaviour, including its limitation that RPM
// errata bumps within the same upstream (e.g. .el8_3 vs .el8_5) collapse to
// equal.
var versionReleaseSuffix = regexp.MustCompile(`(.el\d)*_\d*`)

// isAffectedVersion reports whether the installed version is below the fixed
// version Mirrors IsAffectedVersion in the vulncheck/api purl package
func isAffectedVersion(current, fixed string) bool {
	current = versionReleaseSuffix.ReplaceAllString(current, "$1")
	fixed = versionReleaseSuffix.ReplaceAllString(fixed, "$1")

	currentVersion, err1 := dversion.Parse(current)
	fixedVersion, err2 := dversion.Parse(fixed)
	if err1 != nil || err2 != nil {
		return false
	}
	return dversion.Compare(currentVersion, fixedVersion) < 0
}
