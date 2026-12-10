package sdk

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Ecosystem is one catalog entry of GET /ecosystems and GET /ecosystems/{eco}.
type Ecosystem struct {
	ID            string             `json:"id"`
	Kind          string             `json:"kind"`
	PurlTypes     []string           `json:"purl_types"`
	Features      EcosystemFeatures  `json:"features"`
	Entitled      bool               `json:"entitled"`
	Entitlements  []string           `json:"entitlements,omitempty"`
	LastPublished string             `json:"last_published,omitempty"`
	PackageCount  int                `json:"package_count,omitempty"`
	Releases      []EcosystemRelease `json:"releases,omitempty"`
}

// EcosystemFeatures says which lookups an ecosystem answers.
type EcosystemFeatures struct {
	PackageLookup bool `json:"package_lookup"`
	ReverseLookup bool `json:"reverse_lookup"`
	Browse        bool `json:"browse"`
}

// EcosystemRelease is a distro release the release= parameter accepts.
type EcosystemRelease struct {
	ID string `json:"id"`
}

// EcosystemsResponse is GET /ecosystems.
type EcosystemsResponse = PackageIntelResponse[PackageIntelMeta, []Ecosystem]

// EcosystemResponse is GET /ecosystems/{eco}.
type EcosystemResponse = PackageIntelResponse[PackageIntelMeta, Ecosystem]

// GetEcosystems lists the catalog. kind filters to "language" or "os"; empty
// lists both. Any token may read the catalog.
//
// GET /package-intel/v1/ecosystems
func (c *Client) GetEcosystems(kind string) (*EcosystemsResponse, error) {
	query := url.Values{}
	if kind != "" {
		query.Set("kind", kind)
	}
	return packageIntelGet[PackageIntelMeta, []Ecosystem](c, "/ecosystems", query)
}

// GetEcosystem returns one catalog entry by id or alias.
//
// GET /package-intel/v1/ecosystems/{eco}
func (c *Client) GetEcosystem(eco string) (*EcosystemResponse, error) {
	path, err := ecosystemPath(eco)
	if err != nil {
		return nil, err
	}
	return packageIntelGet[PackageIntelMeta, Ecosystem](c, path, nil)
}

// ecosystemPath is /ecosystems/{eco}. An empty or dot id would name a
// different route, so it is refused.
func ecosystemPath(eco string) (string, error) {
	switch eco {
	case "", ".", "..":
		return "", fmt.Errorf("invalid ecosystem id %q", eco)
	}
	return "/ecosystems/" + url.PathEscape(eco), nil
}

// BrowseParams are the query parameters of GET /ecosystems/{eco}/packages. A
// zero value is not sent.
type BrowseParams struct {
	Cursor    string
	Limit     int
	Name      string
	Namespace string
	Cve       string
	Release   string
	Arch      string
	// UpdatedSince is an RFC 3339 time.
	UpdatedSince string
}

func (p BrowseParams) values() url.Values {
	v := url.Values{}
	setNonEmpty(v, "cursor", p.Cursor)
	setPositive(v, "limit", p.Limit)
	setNonEmpty(v, "name", p.Name)
	setNonEmpty(v, "namespace", p.Namespace)
	setNonEmpty(v, "cve", p.Cve)
	setNonEmpty(v, "release", p.Release)
	setNonEmpty(v, "arch", p.Arch)
	setNonEmpty(v, "updated_since", p.UpdatedSince)
	return v
}

// BrowseMeta is the _meta of GET /ecosystems/{eco}/packages.
type BrowseMeta struct {
	Timestamp      string `json:"timestamp"`
	Ecosystem      string `json:"ecosystem"`
	TotalDocuments int    `json:"total_documents"`
	Limit          int    `json:"limit"`
	NextCursor     string `json:"next_cursor,omitempty"`
	Truncated      bool   `json:"truncated,omitempty"`
}

// BrowseResponse is one page of GET /ecosystems/{eco}/packages. The rows are
// the dataset's stored records, whose fields vary by ecosystem, so they stay
// raw JSON.
type BrowseResponse = PackageIntelResponse[BrowseMeta, []json.RawMessage]

// GetEcosystemPackages pages through one ecosystem's stored packages.
//
// GET /package-intel/v1/ecosystems/{eco}/packages
func (c *Client) GetEcosystemPackages(eco string, p BrowseParams) (*BrowseResponse, error) {
	path, err := ecosystemPath(eco)
	if err != nil {
		return nil, err
	}
	return packageIntelGet[BrowseMeta, []json.RawMessage](c, path+"/packages", p.values())
}

// PackageIntelBackup is the data of GET /ecosystems/{eco}/backup: one
// dataset's offline copy.
type PackageIntelBackup struct {
	Ecosystem   string                   `json:"ecosystem"`
	GeneratedAt string                   `json:"generated_at"`
	Parts       []PackageIntelBackupPart `json:"parts"`
}

// PackageIntelBackupPart is one downloadable file of a backup.
type PackageIntelBackupPart struct {
	Name          string `json:"name"`
	Filename      string `json:"filename"`
	URL           string `json:"url"`
	URLCloudfront string `json:"url_cloudfront,omitempty"`
	URLExpires    string `json:"url_expires"`
	Sha256        string `json:"sha256"`
	DateAdded     string `json:"date_added"`
}

// EcosystemBackupResponse is GET /ecosystems/{eco}/backup.
type EcosystemBackupResponse = PackageIntelResponse[PackageIntelMeta, PackageIntelBackup]

// GetEcosystemBackup returns signed download URLs for one ecosystem's dataset.
//
// GET /package-intel/v1/ecosystems/{eco}/backup
func (c *Client) GetEcosystemBackup(eco string) (*EcosystemBackupResponse, error) {
	path, err := ecosystemPath(eco)
	if err != nil {
		return nil, err
	}
	return packageIntelGet[PackageIntelMeta, PackageIntelBackup](c, path+"/backup", nil)
}

// PackageIntelStatus is the data of GET /status.
type PackageIntelStatus struct {
	// Status is ok, degraded or down.
	Status     string                      `json:"status"`
	DegradedBy []string                    `json:"degraded_by"`
	Datasets   []PackageIntelDatasetStatus `json:"datasets"`
}

// PackageIntelDatasetStatus is one dataset's health.
type PackageIntelDatasetStatus struct {
	Ecosystem string `json:"ecosystem"`
	// Status is ok, stale, missing, unknown or planned.
	Status        string `json:"status"`
	LastPublished string `json:"last_published,omitempty"`
}

// PackageIntelStatusResponse is GET /status.
type PackageIntelStatusResponse = PackageIntelResponse[PackageIntelMeta, PackageIntelStatus]

// GetPackageIntelStatus reports the product's and each dataset's health. It
// needs no token. A product that is down answers 503 with the same body, so
// that is a response with Status "down", not an error.
//
// GET /package-intel/v1/status
func (c *Client) GetPackageIntelStatus() (*PackageIntelStatusResponse, error) {
	return packageIntelGet[PackageIntelMeta, PackageIntelStatus](c, "/status", nil,
		http.StatusOK, http.StatusServiceUnavailable)
}

// GetPackageIntelOpenAPI returns the served OpenAPI document as sent. It
// needs no token.
//
// GET /package-intel/v1/openapi.json
func (c *Client) GetPackageIntelOpenAPI() (json.RawMessage, error) {
	const path = "/openapi.json"
	resp, err := packageIntelSend(c, path, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var doc json.RawMessage
	if err := json.NewDecoder(LimitedBody(resp.Body)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("decoding %s response: %w", path, err)
	}
	return doc, nil
}

func setNonEmpty(v url.Values, key, value string) {
	if value != "" {
		v.Set(key, value)
	}
}

func setPositive(v url.Values, key string, value int) {
	if value > 0 {
		v.Set(key, strconv.Itoa(value))
	}
}
