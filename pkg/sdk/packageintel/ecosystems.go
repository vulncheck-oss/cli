package packageintel

import (
	"context"
	"errors"
	"net/url"
)

// EcosystemKind is language or os.
type EcosystemKind string

// The ecosystem kinds.
const (
	EcosystemKindLanguage EcosystemKind = "language"
	EcosystemKindOS       EcosystemKind = "os"
)

// Ecosystem is one catalog entry.
type Ecosystem struct {
	ID            string        `json:"id"`
	Kind          EcosystemKind `json:"kind"`
	PURLTypes     []string      `json:"purl_types"`
	Features      Features      `json:"features"`
	Entitled      bool          `json:"entitled"`
	Entitlements  []string      `json:"entitlements,omitempty"`
	LastPublished string        `json:"last_published,omitempty"`
	PackageCount  int           `json:"package_count,omitempty"`
	// Releases are the distro releases the records cover; never on a
	// language ecosystem.
	Releases []Release `json:"releases,omitempty"`
}

// Features says which lookups an ecosystem answers.
type Features struct {
	PackageLookup bool `json:"package_lookup"`
	ReverseLookup bool `json:"reverse_lookup"`
	Browse        bool `json:"browse"`
	// Backup is whether the ecosystem's backup has a dataset to hand out.
	Backup bool `json:"backup"`
}

// Release is one distro release the records cover, as the release
// parameters take it.
type Release struct {
	ID string `json:"id"`
	// Distro is the purl distro= qualifier that places a package in this
	// release. Absent on a rolling release.
	Distro string `json:"distro,omitempty"`
}

// ListEcosystems lists the catalog. An empty kind lists both kinds. Any
// token may read the catalog.
//
// GET /v4/package/ecosystem
func (c *Client) ListEcosystems(ctx context.Context, kind EcosystemKind) (*Envelope[Meta, []Ecosystem], error) {
	q := query{}.set("kind", string(kind))
	return get[Meta, []Ecosystem](ctx, c, "/ecosystem", url.Values(q))
}

// GetEcosystem returns one catalog entry by id or alias.
//
// GET /v4/package/ecosystem/{eco}
func (c *Client) GetEcosystem(ctx context.Context, eco string) (*Envelope[Meta, Ecosystem], error) {
	segment, err := pathSegment("ecosystem", eco)
	if err != nil {
		return nil, err
	}
	return get[Meta, Ecosystem](ctx, c, "/ecosystem/"+segment, nil)
}

// Backup is one dataset's offline copy.
type Backup struct {
	Ecosystem   string       `json:"ecosystem"`
	GeneratedAt string       `json:"generated_at"`
	Parts       []BackupPart `json:"parts"`
}

// BackupPart is one downloadable file of a backup.
type BackupPart struct {
	Name          string `json:"name"`
	Filename      string `json:"filename"`
	URL           string `json:"url"`
	URLCloudFront string `json:"url_cloudfront,omitempty"`
	URLExpires    string `json:"url_expires"`
	SHA256        string `json:"sha256"`
	DateAdded     string `json:"date_added"`
}

// BackupResponse is GET /package-intel/v1/ecosystems/{eco}/backup.
type BackupResponse = Envelope[Meta, Backup]

// GetEcosystemBackup returns signed download URLs for one ecosystem's
// dataset. It still calls the v1 route; see v1BasePath.
//
// GET /package-intel/v1/ecosystems/{eco}/backup
func (c *Client) GetEcosystemBackup(ctx context.Context, eco string) (*BackupResponse, error) {
	segment, err := pathSegment("ecosystem", eco)
	if err != nil {
		return nil, err
	}
	return getFrom[Meta, Backup](ctx, c, v1BasePath, "/ecosystems/"+segment+"/backup", nil)
}

// BrowsePackagesParams are the query parameters of GET /v4/package/list
// besides the ecosystem, which BrowsePackages takes on its own. A zero value
// is not sent.
type BrowsePackagesParams struct {
	Cursor    string
	Limit     int
	Name      string
	Namespace string
	CVE       string
	Release   string
	Arch      string
	// UpdatedSince is an RFC 3339 time.
	UpdatedSince string
}

func (p BrowsePackagesParams) values(eco string) url.Values {
	return url.Values(query{}.
		set("ecosystem", eco).
		set("cursor", p.Cursor).
		setInt("limit", p.Limit).
		set("name", p.Name).
		set("namespace", p.Namespace).
		set("cve", p.CVE).
		set("release", p.Release).
		set("arch", p.Arch).
		set("updated_since", p.UpdatedSince))
}

// BrowseMeta is the _meta of GET /v4/package/list.
type BrowseMeta struct {
	Timestamp      string `json:"timestamp"`
	Ecosystem      string `json:"ecosystem"`
	TotalDocuments int    `json:"total_documents"`
	Limit          int    `json:"limit"`
	// NextCursor is absent once the walk is over.
	NextCursor string `json:"next_cursor,omitempty"`
	// Truncated is true when the page holds fewer records than Limit but
	// more follow.
	Truncated bool `json:"truncated,omitempty"`
}

// StoredPackage is one package version as the dataset stores it. Datasets
// may add fields beyond these.
type StoredPackage struct {
	Timestamp string `json:"_timestamp,omitempty"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	// PURL is every spelling the dataset stores; the first is canonical.
	PURL            []string              `json:"purl"`
	PublishedDate   string                `json:"published_date,omitempty"`
	Licenses        []string              `json:"licenses,omitempty"`
	CVEs            []string              `json:"cves,omitempty"`
	Artifacts       map[string]any        `json:"artifacts,omitempty"`
	Vulnerabilities []StoredVulnerability `json:"vulnerabilities,omitempty"`
}

// StoredVulnerability is a stored package's fix for one CVE, as the dataset
// states it.
type StoredVulnerability struct {
	// Detection is the CVE id.
	Detection    string `json:"detection,omitempty"`
	FixedVersion string `json:"fixed_version,omitempty"`
	Arch         string `json:"arch,omitempty"`
	// Remediation is why there is no fix: wontfix, deferred or investigating.
	Remediation string `json:"remediation,omitempty"`
	// Subscription is the paid channel that ships the fix.
	Subscription string `json:"subscription,omitempty"`
}

// BrowsePageResponse is one page of GET /v4/package/list.
type BrowsePageResponse = Envelope[BrowseMeta, []StoredPackage]

// errNoEcosystem refuses a browse without an ecosystem. The API requires
// one, and an empty value is not sent at all.
var errNoEcosystem = errors.New("packageintel: an ecosystem is required")

// BrowsePackages pages through one ecosystem's stored packages. eco is an
// ecosystem id or alias, sent as the ecosystem query parameter.
//
// GET /v4/package/list?ecosystem={eco}
func (c *Client) BrowsePackages(ctx context.Context, eco string, p BrowsePackagesParams) (*BrowsePageResponse, error) {
	if eco == "" {
		return nil, errNoEcosystem
	}
	return get[BrowseMeta, []StoredPackage](ctx, c, "/list", p.values(eco))
}
