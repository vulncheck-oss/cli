package packageintel

import (
	"context"
	"encoding/json"
	"net/url"
)

// VulnerabilityStatus is a vulnerability's status on a package, one of the
// OpenVEX values.
type VulnerabilityStatus string

// The vulnerability statuses.
const (
	VulnerabilityStatusAffected           VulnerabilityStatus = "affected"
	VulnerabilityStatusFixed              VulnerabilityStatus = "fixed"
	VulnerabilityStatusNotAffected        VulnerabilityStatus = "not_affected"
	VulnerabilityStatusUnderInvestigation VulnerabilityStatus = "under_investigation"
)

// HashAlgorithm is an artifact checksum's algorithm, as the registries name
// it.
type HashAlgorithm string

// The hash algorithms.
const (
	HashAlgorithmMD5        HashAlgorithm = "md5"
	HashAlgorithmSHA1       HashAlgorithm = "sha1"
	HashAlgorithmSHA256     HashAlgorithm = "sha256"
	HashAlgorithmSHA512     HashAlgorithm = "sha512"
	HashAlgorithmBLAKE2b256 HashAlgorithm = "blake2b-256"
)

// PackageVersion is one package version as a lookup returns it.
type PackageVersion struct {
	PURL            string           `json:"purl"`
	Ecosystem       string           `json:"ecosystem"`
	EcosystemDetail *EcosystemDetail `json:"ecosystem_detail,omitempty"`
	Kind            EcosystemKind    `json:"kind"`
	Name            string           `json:"name"`
	Namespace       string           `json:"namespace"`
	Version         string           `json:"version"`
	PublishedAt     *string          `json:"published_at"`
	UpdatedAt       *string          `json:"updated_at"`
	Licenses        []string         `json:"licenses"`
	Artifacts       []Artifact       `json:"artifacts"`
	Vulnerabilities []Vulnerability  `json:"vulnerabilities"`
	Upgrade         []Upgrade        `json:"upgrade"`
	// Reputation is nil when no research flag applies.
	Reputation *Reputation `json:"reputation"`
}

// EcosystemDetail is a distro package's place in its release.
type EcosystemDetail struct {
	Release string `json:"release"`
	// PackageType is source or binary.
	PackageType   string `json:"package_type"`
	SourcePackage string `json:"source_package,omitempty"`
	BinaryCount   int    `json:"binary_count,omitempty"`
}

// Artifact is one file a version ships, with the registry's checksums.
type Artifact struct {
	// Kind is binary or source.
	Kind     string `json:"kind"`
	Filename string `json:"filename,omitempty"`
	URL      string `json:"url,omitempty"`
	// Hashes is keyed by algorithm.
	Hashes    map[HashAlgorithm]string `json:"hashes"`
	Reference string                   `json:"reference,omitempty"`
	// Matched marks the artifact a hash lookup matched.
	Matched bool `json:"matched,omitempty"`
}

// Vulnerability is one vulnerability on a package version.
type Vulnerability struct {
	ID            string              `json:"id"`
	Aliases       []string            `json:"aliases"`
	Status        VulnerabilityStatus `json:"status"`
	FixedVersion  *string             `json:"fixed_version"`
	AffectedRange *AffectedRange      `json:"affected_range"`
	Remediations  []Remediation       `json:"remediations"`
	Source        string              `json:"source"`
	InheritedFrom *string             `json:"inherited_from"`
}

// AffectedRange is the range that decided a status, as the source states
// it.
type AffectedRange struct {
	Introduced string `json:"introduced"`
	// Fixed is nil when the range is open.
	Fixed        *string `json:"fixed"`
	LastAffected string  `json:"last_affected,omitempty"`
}

// Remediation is one way out of a vulnerability.
type Remediation struct {
	// Category is vendor_fix, none_available or no_fix_planned.
	Category string `json:"category"`
	// Version is the fixed version, on a vendor_fix only.
	Version  string  `json:"version,omitempty"`
	Advisory *string `json:"advisory,omitempty"`
	// Entitlement is the paid channel the fix ships in; nil for the free
	// archive.
	Entitlement *string    `json:"entitlement,omitempty"`
	PublishedAt *string    `json:"published_at,omitempty"`
	ParentFix   *ParentFix `json:"parent_fix,omitempty"`
	// Reason is why there is no fix, as the distro states it.
	Reason string `json:"reason,omitempty"`
}

// ParentFix is a fix the parent distro shipped.
type ParentFix struct {
	Distro   string `json:"distro"`
	Version  string `json:"version"`
	Advisory string `json:"advisory,omitempty"`
}

// Upgrade is a version to move to and what it resolves.
type Upgrade struct {
	Version     string  `json:"version"`
	Entitlement *string `json:"entitlement"`
	Resolves    int     `json:"resolves"`
	Remaining   int     `json:"remaining"`
}

// Reputation holds the research flags on a package. A nil flag does not
// apply.
type Reputation struct {
	Abandoned  *ReputationFlag `json:"abandoned,omitempty"`
	EOL        *ReputationFlag `json:"eol,omitempty"`
	Hijackable *ReputationFlag `json:"hijackable,omitempty"`
	Malicious  *ReputationFlag `json:"malicious,omitempty"`
	Typosquat  *ReputationFlag `json:"typosquat,omitempty"`
}

// ReputationFlag is one research finding and where it came from.
type ReputationFlag struct {
	IDs    []string `json:"ids"`
	Source string   `json:"source"`
	Target string   `json:"target,omitempty"`
}

// LookupMeta is the _meta of GET /packages.
type LookupMeta struct {
	Timestamp      string `json:"timestamp"`
	TotalDocuments int    `json:"total_documents"`
	Query          Query  `json:"query"`
	// Match is exact, package or none.
	Match        string    `json:"match"`
	Decided      bool      `json:"decided"`
	Undetermined []string  `json:"undetermined"`
	Coverage     *Coverage `json:"coverage,omitempty"`
}

// Query is the lookup's query as the API read it.
type Query struct {
	PURLInput         string        `json:"purl_input,omitempty"`
	PURLCanonical     string        `json:"purl_canonical,omitempty"`
	Hash              string        `json:"hash,omitempty"`
	Algorithm         HashAlgorithm `json:"algorithm,omitempty"`
	IgnoredQualifiers []string      `json:"ignored_qualifiers,omitempty"`
	StrippedSubpath   string        `json:"stripped_subpath,omitempty"`
}

// Coverage says whether the ecosystem, and the release, is covered.
type Coverage struct {
	Ecosystem string `json:"ecosystem"`
	Release   string `json:"release,omitempty"`
	Covered   bool   `json:"covered"`
}

// PackageLookupResponse is GET /packages.
type PackageLookupResponse = Envelope[LookupMeta, []PackageVersion]

// GetPackageParams are the query parameters of GET /packages. Set one of
// PURL and Hash. A zero value is not sent.
type GetPackageParams struct {
	PURL string
	Hash string
	// Algorithm names Hash's algorithm when its length is ambiguous.
	Algorithm HashAlgorithm
	Release   string
	Arch      string
	// PackageType is source or binary.
	PackageType string
	// Status are the statuses to list, or "all". Empty is affected and
	// under_investigation.
	Status []string
	// Entitlements are the paid channels the caller installs from; their
	// fixes then count toward fixed_version and upgrade.
	Entitlements []string
}

func (p GetPackageParams) values() url.Values {
	return url.Values(query{}.
		set("purl", p.PURL).
		set("hash", p.Hash).
		set("algorithm", string(p.Algorithm)).
		set("release", p.Release).
		set("arch", p.Arch).
		set("package_type", p.PackageType).
		setList("status", p.Status).
		setList("entitlements", p.Entitlements))
}

// GetPackage looks up one package version by purl or artifact hash.
//
// GET /package-intel/v1/packages
func (c *Client) GetPackage(ctx context.Context, p GetPackageParams) (*PackageLookupResponse, error) {
	return get[LookupMeta, []PackageVersion](ctx, c, "/packages", p.values())
}

// PackageBatchRequest is the body of POST /packages/batch. Set PURLs or
// Hashes.
type PackageBatchRequest struct {
	PURLs     []string      `json:"purls,omitempty"`
	Hashes    []string      `json:"hashes,omitempty"`
	Algorithm HashAlgorithm `json:"algorithm,omitempty"`
	// Status and Entitlements are GetPackageParams', applied to every purl
	// and hash.
	Status       []string `json:"-"`
	Entitlements []string `json:"-"`
}

// MarshalJSON sends Status and Entitlements as the comma-separated strings
// the API takes.
func (r PackageBatchRequest) MarshalJSON() ([]byte, error) {
	type plain PackageBatchRequest
	return json.Marshal(struct {
		plain
		Status       joined `json:"status,omitempty"`
		Entitlements joined `json:"entitlements,omitempty"`
	}{plain(r), r.Status, r.Entitlements})
}

// BatchMeta is the _meta of POST /packages/batch.
type BatchMeta struct {
	Timestamp      string `json:"timestamp"`
	TotalDocuments int    `json:"total_documents"`
	TotalSubmitted int    `json:"total_submitted"`
	Matched        int    `json:"matched"`
	// Unmatched are the submitted purls or hashes with no record.
	Unmatched []string `json:"unmatched"`
	// Undetermined maps a submitted purl to the vulnerabilities whose
	// status could not be decided for it.
	Undetermined map[string][]string `json:"undetermined,omitempty"`
}

// PackageBatchResponse is POST /packages/batch.
type PackageBatchResponse = Envelope[BatchMeta, []PackageVersion]

// BatchPackages looks up many package versions at once.
//
// POST /package-intel/v1/packages/batch
func (c *Client) BatchPackages(ctx context.Context, req PackageBatchRequest) (*PackageBatchResponse, error) {
	return post[BatchMeta, []PackageVersion](ctx, c, "/packages/batch", req)
}
