package sdk

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seen is what a stub server received.
type seen struct {
	method, path, query, contentType, body string
}

// stubPackageIntel serves body with status and records the request.
func stubPackageIntel(t *testing.T, status int, body string) (*Client, *seen) {
	t.Helper()
	got := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*got = seen{
			method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery,
			contentType: r.Header.Get("Content-Type"), body: string(b),
		}
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return Connect(srv.URL, "tok"), got
}

const (
	ecosystemJSON = `{"id":"debian","kind":"os","purl_types":["deb"],` +
		`"features":{"package_lookup":true,"reverse_lookup":true,"browse":true},` +
		`"entitled":true,"package_count":42,"releases":[{"id":"12"}]}`

	packageVersionJSON = `{"purl":"pkg:npm/lodash@4.17.11","ecosystem":"npm","kind":"language",` +
		`"name":"lodash","namespace":"","version":"4.17.11","published_at":"2018-09-12T00:00:00Z","updated_at":null,` +
		`"licenses":["MIT"],"artifacts":[{"kind":"binary","hashes":{"sha512":"ab"},"matched":true}],` +
		`"vulnerabilities":[{"id":"CVE-2019-10744","aliases":["GHSA-jf85-cpcp-j695"],"status":"affected",` +
		`"fixed_version":"4.17.12","affected_range":{"introduced":"0","fixed":"4.17.12"},` +
		`"remediations":[{"category":"vendor_fix","version":"4.17.12"}],"source":"vulncheck","inherited_from":null}],` +
		`"upgrade":[{"version":"4.17.21","entitlement":null,"resolves":5,"remaining":0}],` +
		`"reputation":{"malicious":{"ids":["MAL-1"],"source":"ossf"}}}`

	fileRecordJSON = `{"sha1":"aa","git_blob_sha1":"bb","sha256":"cc","size":12,"matched_as":"sha256",` +
		`"matches":[{"ecosystem":"maven","purl":"pkg:maven/org.apache.logging.log4j/log4j-core@2.14.1",` +
		`"path":"org/apache/logging/log4j/core/lookup/JndiLookup.class",` +
		`"vulnerabilities":[{"id":"CVE-2021-44228","aliases":[],"status":"affected","fixed_version":"2.15.0"}],` +
		`"evidence":{"method":"fix-commit","kind":"class","path_match":"exact"}}]}`
)

func TestPackageIntelRoutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		call func(*Client) (any, error)
		want seen
		// check asserts on the decoded response.
		check func(t *testing.T, resp any)
	}{
		{
			name: "GetEcosystems",
			body: `{"_benchmark":0.1,"_meta":{"timestamp":"t","total_documents":1},"data":[` + ecosystemJSON + `]}`,
			call: func(c *Client) (any, error) { return c.GetEcosystems("os") },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems", query: "kind=os"},
			check: func(t *testing.T, resp any) {
				r := resp.(*EcosystemsResponse)
				assert.InDelta(t, 0.1, r.Benchmark, 1e-9)
				require.Len(t, r.Data, 1)
				assert.Equal(t, "debian", r.Data[0].ID)
				assert.True(t, r.Data[0].Features.ReverseLookup)
				assert.Equal(t, []EcosystemRelease{{ID: "12"}}, r.Data[0].Releases)
			},
		},
		{
			name: "GetEcosystems sends no kind when empty",
			body: `{"_meta":{"timestamp":"t"},"data":[]}`,
			call: func(c *Client) (any, error) { return c.GetEcosystems("") },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems"},
		},
		{
			name: "GetEcosystem escapes the id",
			body: `{"_meta":{"timestamp":"t"},"data":` + ecosystemJSON + `}`,
			call: func(c *Client) (any, error) { return c.GetEcosystem("a/b") },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems/a%2Fb"},
			check: func(t *testing.T, resp any) {
				assert.Equal(t, 42, resp.(*EcosystemResponse).Data.PackageCount)
			},
		},
		{
			name: "GetEcosystemPackages",
			body: `{"_meta":{"timestamp":"t","ecosystem":"npm","total_documents":2,"limit":2,"next_cursor":"n1"},` +
				`"data":[{"name":"a","version":"1","purl":["pkg:npm/a@1"],"extra":true},{"name":"b","version":"2","purl":["pkg:npm/b@2"]}]}`,
			call: func(c *Client) (any, error) {
				return c.GetEcosystemPackages("npm", BrowseParams{Limit: 2, Cursor: "c0", Name: "a", UpdatedSince: "2026-01-01T00:00:00Z"})
			},
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems/npm/packages",
				query: "cursor=c0&limit=2&name=a&updated_since=2026-01-01T00%3A00%3A00Z"},
			check: func(t *testing.T, resp any) {
				r := resp.(*BrowseResponse)
				assert.Equal(t, "n1", r.Meta.NextCursor)
				require.Len(t, r.Data, 2)
				assert.JSONEq(t, `{"name":"a","version":"1","purl":["pkg:npm/a@1"],"extra":true}`, string(r.Data[0]))
			},
		},
		{
			name: "GetEcosystemBackup",
			body: `{"_meta":{"timestamp":"t"},"data":{"ecosystem":"npm","generated_at":"g","parts":[` +
				`{"name":"npm","filename":"npm.zip","url":"https://x/npm.zip","sha256":"s","date_added":"d","url_expires":"e"}]}}`,
			call: func(c *Client) (any, error) { return c.GetEcosystemBackup("npm") },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems/npm/backup"},
			check: func(t *testing.T, resp any) {
				r := resp.(*EcosystemBackupResponse)
				require.Len(t, r.Data.Parts, 1)
				assert.Equal(t, "npm.zip", r.Data.Parts[0].Filename)
			},
		},
		{
			name: "GetPackages by purl",
			body: `{"_meta":{"timestamp":"t","total_documents":1,"query":{"purl_input":"pkg:npm/lodash@4.17.11"},` +
				`"match":"exact","decided":true,"undetermined":[]},"data":[` + packageVersionJSON + `]}`,
			call: func(c *Client) (any, error) {
				return c.GetPackages(PackageLookupParams{Purl: "pkg:npm/lodash@4.17.11", Status: "all"})
			},
			want: seen{method: "GET", path: "/package-intel/v1/packages", query: "purl=pkg%3Anpm%2Flodash%404.17.11&status=all"},
			check: func(t *testing.T, resp any) {
				r := resp.(*PackageLookupResponse)
				assert.Equal(t, "exact", r.Meta.Match)
				require.Len(t, r.Data, 1)
				v := r.Data[0]
				assert.Nil(t, v.UpdatedAt)
				require.Len(t, v.Vulnerabilities, 1)
				require.NotNil(t, v.Vulnerabilities[0].FixedVersion)
				assert.Equal(t, "4.17.12", *v.Vulnerabilities[0].FixedVersion)
				require.NotNil(t, v.Reputation)
				require.NotNil(t, v.Reputation.Malicious)
				assert.Equal(t, "ossf", v.Reputation.Malicious.Source)
				assert.Nil(t, v.Reputation.Typosquat)
				assert.True(t, v.Artifacts[0].Matched)
			},
		},
		{
			name: "GetPackages by hash",
			body: `{"_meta":{"timestamp":"t","total_documents":0,"query":{},"match":"none","decided":true,"undetermined":[]},"data":[]}`,
			call: func(c *Client) (any, error) {
				return c.GetPackages(PackageLookupParams{Hash: "abc", Algorithm: "sha1"})
			},
			want: seen{method: "GET", path: "/package-intel/v1/packages", query: "algorithm=sha1&hash=abc"},
		},
		{
			name: "PostPackagesBatch",
			body: `{"_meta":{"timestamp":"t","total_documents":1,"total_submitted":2,"matched":1,` +
				`"unmatched":["pkg:npm/nope@1"],"undetermined":{"pkg:npm/lodash@4.17.11":["CVE-1"]}},"data":[` + packageVersionJSON + `]}`,
			call: func(c *Client) (any, error) {
				return c.PostPackagesBatch(PackageBatchRequest{Purls: []string{"pkg:npm/lodash@4.17.11", "pkg:npm/nope@1"}})
			},
			want: seen{method: "POST", path: "/package-intel/v1/packages/batch", contentType: "application/json",
				body: `{"purls":["pkg:npm/lodash@4.17.11","pkg:npm/nope@1"]}`},
			check: func(t *testing.T, resp any) {
				r := resp.(*PackageBatchResponse)
				assert.Equal(t, []string{"pkg:npm/nope@1"}, r.Meta.Unmatched)
				assert.Equal(t, map[string][]string{"pkg:npm/lodash@4.17.11": {"CVE-1"}}, r.Meta.Undetermined)
				require.Len(t, r.Data, 1)
			},
		},
		{
			name: "GetFiles by cve",
			body: `{"_meta":{"timestamp":"t","total_documents":1,"tiers":["fix-commit"],"next_cursor":"n"},"data":[` + fileRecordJSON + `]}`,
			call: func(c *Client) (any, error) {
				return c.GetFiles(FileLookupParams{Cve: "CVE-2021-44228", Ecosystem: "maven", Limit: 10})
			},
			want: seen{method: "GET", path: "/package-intel/v1/files", query: "cve=CVE-2021-44228&ecosystem=maven&limit=10"},
			check: func(t *testing.T, resp any) {
				r := resp.(*FileLookupResponse)
				require.Len(t, r.Data, 1)
				require.Len(t, r.Data[0].Matches, 1)
				assert.Equal(t, "fix-commit", r.Data[0].Matches[0].Evidence.Method)
				assert.Equal(t, "n", r.Meta.NextCursor)
			},
		},
		{
			name: "PostFilesBatch",
			body: `{"_meta":{"timestamp":"t","total_documents":1,"total_submitted":1,"matched":1,"unmatched":[],"tiers":[]},` +
				`"data":[` + fileRecordJSON + `]}`,
			call: func(c *Client) (any, error) {
				return c.PostFilesBatch(FileBatchRequest{Hashes: []string{"cc"}})
			},
			want: seen{method: "POST", path: "/package-intel/v1/files/batch", contentType: "application/json",
				body: `{"hashes":["cc"]}`},
			check: func(t *testing.T, resp any) {
				assert.Equal(t, 1, resp.(*FileBatchResponse).Meta.Matched)
			},
		},
		{
			name: "PostFilesBatch sends [] for no hashes",
			body: `{"_meta":{"timestamp":"t","total_documents":0,"total_submitted":0,"matched":0,"unmatched":[],"tiers":[]},"data":[]}`,
			call: func(c *Client) (any, error) { return c.PostFilesBatch(FileBatchRequest{}) },
			want: seen{method: "POST", path: "/package-intel/v1/files/batch", contentType: "application/json",
				body: `{"hashes":[]}`},
		},
		{
			name: "GetPackageIntelStatus",
			body: `{"_meta":{"timestamp":"t"},"data":{"status":"degraded","degraded_by":["npm"],` +
				`"datasets":[{"ecosystem":"npm","status":"stale"}]}}`,
			call: func(c *Client) (any, error) { return c.GetPackageIntelStatus() },
			want: seen{method: "GET", path: "/package-intel/v1/status"},
			check: func(t *testing.T, resp any) {
				r := resp.(*PackageIntelStatusResponse)
				assert.Equal(t, "degraded", r.Data.Status)
				assert.Equal(t, []PackageIntelDatasetStatus{{Ecosystem: "npm", Status: "stale"}}, r.Data.Datasets)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, got := stubPackageIntel(t, http.StatusOK, tt.body)
			resp, err := tt.call(c)
			require.NoError(t, err)
			assert.Equal(t, tt.want, *got)
			if tt.check != nil {
				tt.check(t, resp)
			}
		})
	}
}

func TestGetPackageIntelOpenAPI(t *testing.T) {
	t.Parallel()
	c, got := stubPackageIntel(t, http.StatusOK, `{"openapi":"3.1.0","paths":{}}`)
	doc, err := c.GetPackageIntelOpenAPI()
	require.NoError(t, err)
	assert.Equal(t, "/package-intel/v1/openapi.json", got.path)
	assert.JSONEq(t, `{"openapi":"3.1.0","paths":{}}`, string(doc))
}

func TestPackageIntelErrors(t *testing.T) {
	t.Parallel()

	t.Run("a body that does not decode is an error", func(t *testing.T) {
		t.Parallel()
		c, _ := stubPackageIntel(t, http.StatusOK, `{"_meta":{"timestamp":"t"},"data":{"not":"a list"}}`)
		_, err := c.PostPackagesBatch(PackageBatchRequest{Purls: []string{"pkg:npm/a@1"}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "/packages/batch")
	})

	t.Run("the error code reaches the caller", func(t *testing.T) {
		t.Parallel()
		c, _ := stubPackageIntel(t, http.StatusUnprocessableEntity,
			`{"error":true,"errors":["ecosystem not covered: generic"],"code":"ecosystem_not_covered","details":{"purl":"pkg:generic/x@1"}}`)
		_, err := c.PostPackagesBatch(PackageBatchRequest{Purls: []string{"pkg:generic/x@1"}})
		var reqErr ReqError
		require.True(t, errors.As(err, &reqErr))
		assert.Equal(t, http.StatusUnprocessableEntity, reqErr.StatusCode)
		assert.Equal(t, "ecosystem_not_covered", reqErr.Reason.Code)
	})

	t.Run("402 carries role_required", func(t *testing.T) {
		t.Parallel()
		c, _ := stubPackageIntel(t, http.StatusPaymentRequired,
			`{"error":true,"errors":["the package role is required"],"code":"role_required"}`)
		_, err := c.GetPackages(PackageLookupParams{Purl: "pkg:npm/a@1"})
		var reqErr ReqError
		require.True(t, errors.As(err, &reqErr))
		assert.Equal(t, ErrorCodeRoleRequired, reqErr.Reason.Code)
	})
}

func TestGetPackageIntelStatusDown(t *testing.T) {
	t.Parallel()
	c, _ := stubPackageIntel(t, http.StatusServiceUnavailable,
		`{"_meta":{"timestamp":"t"},"data":{"status":"down","degraded_by":["catalog"],`+
			`"datasets":[{"ecosystem":"npm","status":"missing"}]}}`)
	r, err := c.GetPackageIntelStatus()
	require.NoError(t, err)
	assert.Equal(t, "down", r.Data.Status)
	assert.Equal(t, []string{"catalog"}, r.Data.DegradedBy)
	assert.Len(t, r.Data.Datasets, 1)
}

func TestPackageIntelQueryDoesNotLeak(t *testing.T) {
	t.Parallel()
	c, got := stubPackageIntel(t, http.StatusOK, `{"_meta":{"timestamp":"t","total_documents":0,"tiers":[]},"data":[]}`)

	_, err := c.GetFiles(FileLookupParams{Cve: "CVE-2021-44228", Limit: 10})
	require.NoError(t, err)
	require.NotEmpty(t, got.query)

	// A legacy method that sends c.Values without resetting them first.
	resp, err := c.Request(http.MethodGet, "/v3/backup/npm")
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Empty(t, got.query)
}

func TestEcosystemIDIsChecked(t *testing.T) {
	t.Parallel()
	for _, eco := range []string{"", ".", ".."} {
		t.Run(fmt.Sprintf("%q", eco), func(t *testing.T) {
			t.Parallel()
			c, got := stubPackageIntel(t, http.StatusOK, `{}`)
			_, err := c.GetEcosystem(eco)
			require.Error(t, err)
			_, err = c.GetEcosystemPackages(eco, BrowseParams{})
			require.Error(t, err)
			_, err = c.GetEcosystemBackup(eco)
			require.Error(t, err)
			assert.Empty(t, got.method, "no request is sent")
		})
	}
}
