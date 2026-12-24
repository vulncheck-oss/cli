package packageintel

import (
	"context"
	"net/url"
)

// ListVulnerabilityPackagesParams are the query parameters of
// GET /vulnerabilities/{id}/packages. A zero value is not sent, so the API's
// defaults apply: statuses affected and under_investigation, 100 rows per
// page, one row per source package.
type ListVulnerabilityPackagesParams struct {
	// Ecosystem are catalog ids or aliases (maven, pypi, debian, ...). Each
	// one is reported in _meta.coverage, covered or not.
	Ecosystem []string
	// Release is a distro release as GetEcosystem lists it.
	Release string
	// Status are the statuses to list, or "all".
	Status []string
	// Entitlements are the paid channels the caller installs from; their
	// fixes then count toward fixed_version.
	Entitlements []string
	// Binary asks for one row per binary package instead of per source
	// package. Distros only.
	Binary bool
	Cursor string
	Limit  int
}

func (p ListVulnerabilityPackagesParams) values() url.Values {
	return url.Values(query{}.
		setList("ecosystem", p.Ecosystem).
		set("release", p.Release).
		setList("status", p.Status).
		setList("entitlements", p.Entitlements).
		setBool("binary", p.Binary).
		set("cursor", p.Cursor).
		setInt("limit", p.Limit))
}

// ReverseEntry is one package a vulnerability affects.
type ReverseEntry struct {
	PURL            string           `json:"purl"`
	Ecosystem       string           `json:"ecosystem"`
	EcosystemDetail *EcosystemDetail `json:"ecosystem_detail,omitempty"`
	Kind            EcosystemKind    `json:"kind"`
	Name            string           `json:"name"`
	Namespace       string           `json:"namespace"`
	// Binaries are the binaries a source package's range is limited to;
	// absent when it covers all of them, and on a binary row.
	Binaries      []string            `json:"binaries,omitempty"`
	Status        VulnerabilityStatus `json:"status"`
	FixedVersion  *string             `json:"fixed_version"`
	AffectedRange *AffectedRange      `json:"affected_range"`
	Remediations  []Remediation       `json:"remediations"`
	Source        string              `json:"source"`
	InheritedFrom *string             `json:"inherited_from"`
}

// ReverseMeta is the _meta of GET /vulnerabilities/{id}/packages.
type ReverseMeta struct {
	Timestamp      string       `json:"timestamp"`
	Query          ReverseQuery `json:"query"`
	TotalDocuments int          `json:"total_documents"`
	// NextCursor is nil on the last page.
	NextCursor *string           `json:"next_cursor"`
	Coverage   []ReverseCoverage `json:"coverage"`
}

// ReverseQuery is the query as the API read it.
type ReverseQuery struct {
	ID     string `json:"id"`
	Binary bool   `json:"binary"`
}

// ReverseCoverage is one ecosystem asked for: whether its reverse index
// exists, and how many source packages it holds for the vulnerability across
// every page. SourcePackages is nil for an ecosystem that is not covered.
type ReverseCoverage struct {
	Ecosystem      string `json:"ecosystem"`
	Covered        bool   `json:"covered"`
	SourcePackages *int   `json:"source_packages"`
}

// ReverseLookupResponse is one page of GET /vulnerabilities/{id}/packages.
type ReverseLookupResponse = Envelope[ReverseMeta, []ReverseEntry]

// ListVulnerabilityPackages lists the packages a vulnerability affects,
// across every ecosystem with a reverse index.
//
// GET /package-intel/v1/vulnerabilities/{id}/packages
func (c *Client) ListVulnerabilityPackages(ctx context.Context, id string, p ListVulnerabilityPackagesParams) (*ReverseLookupResponse, error) {
	segment, err := pathSegment("vulnerability id", id)
	if err != nil {
		return nil, err
	}
	path := "/vulnerabilities/" + segment + "/packages"
	return get[ReverseMeta, []ReverseEntry](ctx, c, path, p.values())
}
