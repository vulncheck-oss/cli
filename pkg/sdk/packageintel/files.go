package packageintel

import (
	"context"
	"encoding/json"
	"net/url"
)

// FileRecord is one file, by content hash, and the vulnerable packages it
// appears in.
type FileRecord struct {
	SHA1        string `json:"sha1"`
	GitBlobSHA1 string `json:"git_blob_sha1"`
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size"`
	// MatchedAs is the hash the query matched: sha1, git_blob_sha1 or sha256.
	MatchedAs string      `json:"matched_as,omitempty"`
	Matches   []FileMatch `json:"matches"`
}

// FileMatch is one package path a file was found at.
type FileMatch struct {
	Ecosystem       string              `json:"ecosystem"`
	PURL            string              `json:"purl"`
	Path            string              `json:"path"`
	Vulnerabilities []FileVulnerability `json:"vulnerabilities"`
	Evidence        Evidence            `json:"evidence"`
}

// FileVulnerability is a vulnerability a file match carries.
type FileVulnerability struct {
	ID           string              `json:"id"`
	Aliases      []string            `json:"aliases"`
	Status       VulnerabilityStatus `json:"status"`
	FixedVersion string              `json:"fixed_version,omitempty"`
}

// Evidence is how a file was tied to a vulnerability.
type Evidence struct {
	// Method is the evidence tier: fix-commit, distro-patch, version-diff or
	// whole-release.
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

// FileLookupMeta is the _meta of GET /v4/package/file.
type FileLookupMeta struct {
	Timestamp      string       `json:"timestamp"`
	TotalDocuments int          `json:"total_documents"`
	Tiers          []string     `json:"tiers"`
	Dataset        *FileDataset `json:"dataset,omitempty"`
	Limit          int          `json:"limit,omitempty"`
	NextCursor     string       `json:"next_cursor,omitempty"`
}

// FileLookupResponse is GET /v4/package/file.
type FileLookupResponse = Envelope[FileLookupMeta, []FileRecord]

// GetFilesParams are the query parameters of GET /v4/package/file. Set
// Hash, PURL or CVE; CVE with Hash or PURL narrows their matches. A zero
// value is not sent.
type GetFilesParams struct {
	Hash      string
	Algorithm HashAlgorithm
	PURL      string
	CVE       string
	// Ecosystem keeps only the matches in this ecosystem.
	Ecosystem string
	// Tier are the evidence tiers to read. Empty is fix-commit and
	// distro-patch.
	Tier   []string
	Cursor string
	Limit  int
}

func (p GetFilesParams) values() url.Values {
	return url.Values(query{}.
		set("hash", p.Hash).
		set("algorithm", string(p.Algorithm)).
		set("purl", p.PURL).
		set("cve", p.CVE).
		set("ecosystem", p.Ecosystem).
		setList("tier", p.Tier).
		set("cursor", p.Cursor).
		setInt("limit", p.Limit))
}

// GetFiles looks up vulnerable files by hash, by the package that ships
// them, or by CVE.
//
// GET /v4/package/file
func (c *Client) GetFiles(ctx context.Context, p GetFilesParams) (*FileLookupResponse, error) {
	return get[FileLookupMeta, []FileRecord](ctx, c, "/file", p.values())
}

// FileBatchRequest is the body of POST /v4/package/file/batch.
type FileBatchRequest struct {
	Hashes []string `json:"hashes"`
	// Tier is GetFilesParams'.
	Tier []string `json:"-"`
}

// MarshalJSON sends Tier as the comma-separated string the API takes, and
// nil Hashes as [], since the API requires the field.
func (r FileBatchRequest) MarshalJSON() ([]byte, error) {
	hashes := r.Hashes
	if hashes == nil {
		hashes = []string{}
	}
	return json.Marshal(struct {
		Hashes []string `json:"hashes"`
		Tier   joined   `json:"tier,omitempty"`
	}{hashes, r.Tier})
}

// FileBatchMeta is the _meta of POST /v4/package/file/batch.
type FileBatchMeta struct {
	Timestamp      string       `json:"timestamp"`
	TotalDocuments int          `json:"total_documents"`
	TotalSubmitted int          `json:"total_submitted"`
	Matched        int          `json:"matched"`
	Unmatched      []string     `json:"unmatched"`
	Tiers          []string     `json:"tiers"`
	Dataset        *FileDataset `json:"dataset,omitempty"`
}

// FileBatchResponse is POST /v4/package/file/batch.
type FileBatchResponse = Envelope[FileBatchMeta, []FileRecord]

// BatchFiles looks up many file hashes at once.
//
// POST /v4/package/file/batch
func (c *Client) BatchFiles(ctx context.Context, req FileBatchRequest) (*FileBatchResponse, error) {
	return post[FileBatchMeta, []FileRecord](ctx, c, "/file/batch", req)
}
