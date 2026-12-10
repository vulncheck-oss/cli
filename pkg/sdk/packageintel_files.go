package sdk

import (
	"net/url"
)

// FileRecord is one file, by content hash, and the vulnerable packages it
// appears in.
type FileRecord struct {
	Sha1        string `json:"sha1"`
	GitBlobSha1 string `json:"git_blob_sha1"`
	Sha256      string `json:"sha256"`
	Size        int64  `json:"size"`
	// MatchedAs is the hash the query matched: sha1, git_blob_sha1 or sha256.
	MatchedAs string      `json:"matched_as,omitempty"`
	Matches   []FileMatch `json:"matches"`
}

// FileMatch is one package path a file was found at.
type FileMatch struct {
	Ecosystem       string              `json:"ecosystem"`
	Purl            string              `json:"purl"`
	Path            string              `json:"path"`
	Vulnerabilities []FileVulnerability `json:"vulnerabilities"`
	Evidence        FileEvidence        `json:"evidence"`
}

// FileVulnerability is a vulnerability a file match carries.
type FileVulnerability struct {
	ID           string   `json:"id"`
	Aliases      []string `json:"aliases"`
	Status       string   `json:"status"`
	FixedVersion string   `json:"fixed_version,omitempty"`
}

// FileEvidence is how a file was tied to a vulnerability.
type FileEvidence struct {
	// Method is fix-commit, distro-patch, version-diff or whole-release.
	Method     string `json:"method"`
	Kind       string `json:"kind"`
	Commit     string `json:"commit,omitempty"`
	CommitPath string `json:"commit_path,omitempty"`
	// PathMatch is exact, root or suffix.
	PathMatch string `json:"path_match,omitempty"`
}

// FileDataset describes the file dataset that answered.
type FileDataset struct {
	Name        string   `json:"name"`
	GeneratedAt string   `json:"generated_at"`
	Rows        int64    `json:"rows"`
	Tiers       []string `json:"tiers"`
	Ecosystems  []string `json:"ecosystems"`
}

// FileLookupMeta is the _meta of GET /files.
type FileLookupMeta struct {
	Timestamp      string       `json:"timestamp"`
	TotalDocuments int          `json:"total_documents"`
	Tiers          []string     `json:"tiers"`
	Dataset        *FileDataset `json:"dataset,omitempty"`
	Limit          int          `json:"limit,omitempty"`
	NextCursor     string       `json:"next_cursor,omitempty"`
}

// FileLookupResponse is GET /files.
type FileLookupResponse = PackageIntelResponse[FileLookupMeta, []FileRecord]

// FileLookupParams are the query parameters of GET /files. Set one of Hash,
// Purl or Cve. A zero value is not sent.
type FileLookupParams struct {
	Hash      string
	Algorithm string
	Purl      string
	Cve       string
	// Ecosystem narrows a Cve lookup.
	Ecosystem string
	// Tier is a comma-separated list of evidence methods.
	Tier   string
	Cursor string
	Limit  int
}

func (p FileLookupParams) values() url.Values {
	v := url.Values{}
	setNonEmpty(v, "hash", p.Hash)
	setNonEmpty(v, "algorithm", p.Algorithm)
	setNonEmpty(v, "purl", p.Purl)
	setNonEmpty(v, "cve", p.Cve)
	setNonEmpty(v, "ecosystem", p.Ecosystem)
	setNonEmpty(v, "tier", p.Tier)
	setNonEmpty(v, "cursor", p.Cursor)
	setPositive(v, "limit", p.Limit)
	return v
}

// GetFiles looks up vulnerable files by hash, by the package that ships
// them, or by CVE.
//
// GET /package-intel/v1/files
func (c *Client) GetFiles(p FileLookupParams) (*FileLookupResponse, error) {
	return packageIntelGet[FileLookupMeta, []FileRecord](c, "/files", p.values())
}

// FileBatchRequest is the body of POST /files/batch.
type FileBatchRequest struct {
	Hashes []string `json:"hashes"`
	Tier   string   `json:"tier,omitempty"`
}

// FileBatchMeta is the _meta of POST /files/batch.
type FileBatchMeta struct {
	Timestamp      string       `json:"timestamp"`
	TotalDocuments int          `json:"total_documents"`
	TotalSubmitted int          `json:"total_submitted"`
	Matched        int          `json:"matched"`
	Unmatched      []string     `json:"unmatched"`
	Tiers          []string     `json:"tiers"`
	Dataset        *FileDataset `json:"dataset,omitempty"`
}

// FileBatchResponse is POST /files/batch.
type FileBatchResponse = PackageIntelResponse[FileBatchMeta, []FileRecord]

// PostFilesBatch looks up many file hashes at once.
//
// POST /package-intel/v1/files/batch
func (c *Client) PostFilesBatch(req FileBatchRequest) (*FileBatchResponse, error) {
	// hashes is required: send [] for none, never null.
	if req.Hashes == nil {
		req.Hashes = []string{}
	}
	return packageIntelPost[FileBatchMeta, []FileRecord](c, "/files/batch", req)
}
