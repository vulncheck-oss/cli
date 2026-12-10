package sdk

import (
	"net/url"
)

// PackageVersion is one package version as GET /packages and
// POST /packages/batch return it.
type PackageVersion struct {
	Purl            string                 `json:"purl"`
	Ecosystem       string                 `json:"ecosystem"`
	EcosystemDetail *EcosystemDetail       `json:"ecosystem_detail,omitempty"`
	Kind            string                 `json:"kind"`
	Name            string                 `json:"name"`
	Namespace       string                 `json:"namespace"`
	Version         string                 `json:"version"`
	PublishedAt     *string                `json:"published_at"`
	UpdatedAt       *string                `json:"updated_at"`
	Licenses        []string               `json:"licenses"`
	Artifacts       []PackageArtifact      `json:"artifacts"`
	Vulnerabilities []PackageVulnerability `json:"vulnerabilities"`
	Upgrade         []PackageUpgrade       `json:"upgrade"`
	// Reputation is null when no research flag applies.
	Reputation *PackageReputation `json:"reputation"`
}

// EcosystemDetail is a distro package's place in its release.
type EcosystemDetail struct {
	Release string `json:"release"`
	// PackageType is source or binary.
	PackageType   string `json:"package_type"`
	SourcePackage string `json:"source_package,omitempty"`
	BinaryCount   int    `json:"binary_count,omitempty"`
}

// PackageArtifact is one file the version ships, with the registry's checksums.
type PackageArtifact struct {
	// Kind is binary or source.
	Kind     string `json:"kind"`
	Filename string `json:"filename,omitempty"`
	URL      string `json:"url,omitempty"`
	// Hashes is keyed by algorithm: md5, sha1, sha256, sha512, blake2b-256.
	Hashes    map[string]string `json:"hashes"`
	Reference string            `json:"reference,omitempty"`
	// Matched marks the artifact a hash= lookup matched.
	Matched bool `json:"matched,omitempty"`
}

// PackageVulnerability is one vulnerability on a package version.
type PackageVulnerability struct {
	ID      string   `json:"id"`
	Aliases []string `json:"aliases"`
	// Status is affected, fixed, not_affected or under_investigation.
	Status        string               `json:"status"`
	FixedVersion  *string              `json:"fixed_version"`
	AffectedRange *AffectedRange       `json:"affected_range"`
	Remediations  []PackageRemediation `json:"remediations"`
	Source        string               `json:"source"`
	InheritedFrom *string              `json:"inherited_from"`
}

// AffectedRange is the range that decided a status, as the source states it.
type AffectedRange struct {
	Introduced string `json:"introduced"`
	// Fixed is null when the range is open.
	Fixed        *string `json:"fixed"`
	LastAffected string  `json:"last_affected,omitempty"`
}

// PackageRemediation is one way out of a vulnerability.
type PackageRemediation struct {
	// Category is vendor_fix, none_available or no_fix_planned.
	Category    string     `json:"category"`
	Version     string     `json:"version,omitempty"`
	Advisory    *string    `json:"advisory,omitempty"`
	Entitlement *string    `json:"entitlement,omitempty"`
	PublishedAt *string    `json:"published_at,omitempty"`
	ParentFix   *ParentFix `json:"parent_fix,omitempty"`
	Reason      string     `json:"reason,omitempty"`
}

// ParentFix is a fix the parent distro shipped.
type ParentFix struct {
	Distro   string `json:"distro"`
	Version  string `json:"version"`
	Advisory string `json:"advisory,omitempty"`
}

// PackageUpgrade is a version to move to and what it resolves.
type PackageUpgrade struct {
	Version     string  `json:"version"`
	Entitlement *string `json:"entitlement"`
	Resolves    int     `json:"resolves"`
	Remaining   int     `json:"remaining"`
}

// PackageReputation holds the research flags on a package. A nil flag does
// not apply.
type PackageReputation struct {
	Abandoned  *ReputationFlag `json:"abandoned,omitempty"`
	Eol        *ReputationFlag `json:"eol,omitempty"`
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

// PackageLookupMeta is the _meta of GET /packages.
type PackageLookupMeta struct {
	Timestamp      string             `json:"timestamp"`
	TotalDocuments int                `json:"total_documents"`
	Query          PackageLookupQuery `json:"query"`
	// Match is exact, package or none.
	Match        string                 `json:"match"`
	Decided      bool                   `json:"decided"`
	Undetermined []string               `json:"undetermined"`
	Coverage     *PackageLookupCoverage `json:"coverage,omitempty"`
}

// PackageLookupQuery is the query as the API read it.
type PackageLookupQuery struct {
	PurlInput         string   `json:"purl_input,omitempty"`
	PurlCanonical     string   `json:"purl_canonical,omitempty"`
	Hash              string   `json:"hash,omitempty"`
	Algorithm         string   `json:"algorithm,omitempty"`
	IgnoredQualifiers []string `json:"ignored_qualifiers,omitempty"`
	StrippedSubpath   string   `json:"stripped_subpath,omitempty"`
}

// PackageLookupCoverage says whether the ecosystem, and release, is covered.
type PackageLookupCoverage struct {
	Ecosystem string `json:"ecosystem"`
	Release   string `json:"release,omitempty"`
	Covered   bool   `json:"covered"`
}

// PackageLookupResponse is GET /packages.
type PackageLookupResponse = PackageIntelResponse[PackageLookupMeta, []PackageVersion]

// PackageLookupParams are the query parameters of GET /packages. Exactly one
// of Purl and Hash is set. A zero value is not sent.
type PackageLookupParams struct {
	Purl string
	Hash string
	// Algorithm names Hash's algorithm when its length is ambiguous.
	Algorithm string
	Release   string
	Arch      string
	// PackageType is source or binary.
	PackageType string
	// Status is a comma-separated list of statuses, or "all". Empty is
	// affected and under_investigation.
	Status       string
	Entitlements string
}

func (p PackageLookupParams) values() url.Values {
	v := url.Values{}
	setNonEmpty(v, "purl", p.Purl)
	setNonEmpty(v, "hash", p.Hash)
	setNonEmpty(v, "algorithm", p.Algorithm)
	setNonEmpty(v, "release", p.Release)
	setNonEmpty(v, "arch", p.Arch)
	setNonEmpty(v, "package_type", p.PackageType)
	setNonEmpty(v, "status", p.Status)
	setNonEmpty(v, "entitlements", p.Entitlements)
	return v
}

// GetPackages looks up one package version by purl or artifact hash.
//
// GET /package-intel/v1/packages
func (c *Client) GetPackages(p PackageLookupParams) (*PackageLookupResponse, error) {
	return packageIntelGet[PackageLookupMeta, []PackageVersion](c, "/packages", p.values())
}

// PackageBatchRequest is the body of POST /packages/batch. Set Purls or
// Hashes; the API takes up to 100.
type PackageBatchRequest struct {
	Purls        []string `json:"purls,omitempty"`
	Hashes       []string `json:"hashes,omitempty"`
	Algorithm    string   `json:"algorithm,omitempty"`
	Status       string   `json:"status,omitempty"`
	Entitlements string   `json:"entitlements,omitempty"`
}

// PackageBatchMeta is the _meta of POST /packages/batch.
type PackageBatchMeta struct {
	Timestamp      string `json:"timestamp"`
	TotalDocuments int    `json:"total_documents"`
	TotalSubmitted int    `json:"total_submitted"`
	Matched        int    `json:"matched"`
	// Unmatched are the submitted purls or hashes with no record.
	Unmatched []string `json:"unmatched"`
	// Undetermined maps a submitted purl to the vulnerabilities whose status
	// could not be decided for it.
	Undetermined map[string][]string `json:"undetermined,omitempty"`
}

// PackageBatchResponse is POST /packages/batch.
type PackageBatchResponse = PackageIntelResponse[PackageBatchMeta, []PackageVersion]

// PostPackagesBatch looks up many package versions at once.
//
// POST /package-intel/v1/packages/batch
func (c *Client) PostPackagesBatch(req PackageBatchRequest) (*PackageBatchResponse, error) {
	return packageIntelPost[PackageBatchMeta, []PackageVersion](c, "/packages/batch", req)
}
