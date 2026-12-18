package sdk

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// PackageIntelBasePath is the Package Intelligence API prefix. It sits beside
// /v3 and carries its own version.
const PackageIntelBasePath = "/package-intel/v1"

// ErrorCodeRoleRequired is the code a /package-intel/v1 route answers with
// (HTTP 402) when the token lacks the Package Intelligence entitlement.
const ErrorCodeRoleRequired = "role_required"

// ReverseParams are the query parameters of
// GET /package-intel/v1/vulnerabilities/{id}/packages. A zero value is not
// sent, so the API's defaults apply: statuses affected and
// under_investigation, 100 rows per page, one row per source package.
type ReverseParams struct {
	// Ecosystems are catalog ids or aliases (maven, pypi, debian, ...).
	Ecosystems []string
	// Status is a comma-separated list of statuses, or "all".
	Status string
	// Release is a distro release as GET /ecosystems/{eco} lists it.
	Release string
	Cursor  string
	Limit   int
	// PerBinary asks for one row per binary package instead of per source
	// package. Distros only: language records have no binaries.
	PerBinary bool
	// Entitlements are the paid channels the caller installs from
	// (ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts, ...); their fixes then
	// count toward fixed_version.
	Entitlements []string
}

func (p ReverseParams) values() url.Values {
	v := url.Values{}
	if len(p.Ecosystems) > 0 {
		v.Set("ecosystem", strings.Join(p.Ecosystems, ","))
	}
	if p.Status != "" {
		v.Set("status", p.Status)
	}
	if p.Release != "" {
		v.Set("release", p.Release)
	}
	if p.Cursor != "" {
		v.Set("cursor", p.Cursor)
	}
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.PerBinary {
		v.Set("binary", "true")
	}
	if len(p.Entitlements) > 0 {
		v.Set("entitlements", strings.Join(p.Entitlements, ","))
	}
	return v
}

// ReverseCoverage is one ecosystem in _meta.coverage: whether its reverse
// index exists, and how many source packages it holds for the CVE across
// every page. SourcePackages is null for an ecosystem that is not covered.
type ReverseCoverage struct {
	Ecosystem      string `json:"ecosystem"`
	Covered        bool   `json:"covered"`
	SourcePackages *int   `json:"source_packages"`
}

// ReverseMeta is the reverse lookup's _meta.
type ReverseMeta struct {
	Timestamp      string            `json:"timestamp"`
	TotalDocuments int               `json:"total_documents"`
	NextCursor     *string           `json:"next_cursor"`
	Coverage       []ReverseCoverage `json:"coverage"`
}

// VulnerabilityPackagesResponse is one page of the reverse lookup.
//
// The rows are kept as raw JSON, as AdvisoryResponse and IndexResponse keep
// theirs: the CLI emits them verbatim, so new fields reach the caller
// without an SDK change.
type VulnerabilityPackagesResponse struct {
	// fields holds every top-level field but data, as sent, so Envelope can
	// rebuild the response without the SDK knowing each field.
	fields map[string]json.RawMessage

	Meta ReverseMeta
	Data []json.RawMessage
}

// Envelope returns the response's top-level fields as the server sent them,
// _meta included, with data set to rows and _meta.total_documents set to
// len(rows). Pass GetData() for the page as sent, or the rows of several pages
// to emit them under one _meta; the rest of _meta is this page's.
func (r *VulnerabilityPackagesResponse) Envelope(rows []json.RawMessage) (map[string]json.RawMessage, error) {
	data, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	envelope := maps.Clone(r.fields)
	if envelope == nil {
		envelope = map[string]json.RawMessage{}
	}
	envelope["data"] = data
	if raw, ok := envelope["_meta"]; ok {
		meta, err := withTotal(raw, len(rows))
		if err != nil {
			return nil, err
		}
		envelope["_meta"] = meta
	}
	return envelope, nil
}

// withTotal returns meta with total_documents set to n, its other fields as sent.
func withTotal(meta json.RawMessage, n int) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(meta, &fields); err != nil {
		return nil, fmt.Errorf("decoding _meta: %w", err)
	}
	if fields == nil { // "_meta": null
		fields = map[string]json.RawMessage{}
	}
	total, err := json.Marshal(n)
	if err != nil {
		return nil, err
	}
	fields["total_documents"] = total
	return json.Marshal(fields)
}

// GetData returns the rows, never nil, so an empty page marshals as [].
func (r *VulnerabilityPackagesResponse) GetData() []json.RawMessage {
	if r.Data == nil {
		return []json.RawMessage{}
	}
	return r.Data
}

// Next returns the cursor of the next page, or "" on the last.
func (r *VulnerabilityPackagesResponse) Next() string {
	if r.Meta.NextCursor == nil {
		return ""
	}
	return *r.Meta.NextCursor
}

// GetVulnerabilityPackages lists the packages a CVE affects, across every
// ecosystem with a reverse index.
//
// GET /package-intel/v1/vulnerabilities/{id}/packages
func (c *Client) GetVulnerabilityPackages(id string, p ReverseParams) (*VulnerabilityPackagesResponse, error) {
	// An empty or dot id would name a different route.
	switch id {
	case "", ".", "..":
		return nil, fmt.Errorf("invalid vulnerability id %q", id)
	}
	// The query is cleared after the call, so it does not reach the
	// client's next request.
	c.ResetQuery()
	defer c.ResetQuery()
	values := p.values()
	c.Values = &values

	path := PackageIntelBasePath + "/vulnerabilities/" + url.PathEscape(id) + "/packages"
	resp, err := c.Request(http.MethodGet, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	// One pass over the body: the top-level fields are split as they are
	// read, then _meta and data are decoded from their own pieces. data is
	// dropped from fields once decoded, so the rows are held once.
	var fields map[string]json.RawMessage
	if err := json.NewDecoder(LimitedBody(resp.Body)).Decode(&fields); err != nil {
		return nil, fmt.Errorf("decoding %s response: %w", path, err)
	}

	response := &VulnerabilityPackagesResponse{fields: fields}
	if meta, ok := fields["_meta"]; ok {
		if err := json.Unmarshal(meta, &response.Meta); err != nil {
			return nil, fmt.Errorf("decoding %s _meta: %w", path, err)
		}
	}
	if data, ok := fields["data"]; ok {
		if err := json.Unmarshal(data, &response.Data); err != nil {
			return nil, fmt.Errorf("decoding %s data: %w", path, err)
		}
		delete(fields, "data")
	}
	return response, nil
}
