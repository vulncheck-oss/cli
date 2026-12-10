package packageintel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

// seen is what the fake API received.
type seen struct {
	method, path, query, contentType, body string
}

// stub serves status and body for every request and records the last one.
func stub(t *testing.T, status int, body string) (*Client, func() seen) {
	t.Helper()
	var (
		mu   sync.Mutex
		last seen
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ := io.ReadAll(r.Body)
		mu.Lock()
		last = seen{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Get("Content-Type"), string(got)}
		mu.Unlock()
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return New(sdk.Connect(srv.URL, "tok")), func() seen {
		mu.Lock()
		defer mu.Unlock()
		return last
	}
}

const reversePage = `{"_benchmark":0.5,"_meta":{"timestamp":"t","query":{"id":"CVE-2021-44228","binary":false},` +
	`"total_documents":1,"next_cursor":"tok123","coverage":[` +
	`{"ecosystem":"maven","covered":true,"source_packages":1},{"ecosystem":"vcpkg","covered":false,"source_packages":null}]},` +
	`"data":[{"purl":"pkg:maven/org.apache.logging.log4j/log4j-core","ecosystem":"maven","kind":"language","status":"affected",` +
	`"fixed_version":"2.15.0","affected_range":null,"remediations":[],"source":"ghsa","inherited_from":null}]}`

func TestRoutes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name  string
		body  string
		call  func(*Client) (any, error)
		want  seen
		check func(*testing.T, any)
	}{
		{
			name: "ListEcosystems",
			body: `{"_meta":{"timestamp":"t","total_documents":1},"data":[{"id":"debian","kind":"os","purl_types":["deb"],` +
				`"features":{"package_lookup":true,"reverse_lookup":true,"browse":true},"entitled":true,` +
				`"releases":[{"id":"12","distro":"debian-12"}]}]}`,
			call: func(c *Client) (any, error) { return c.ListEcosystems(ctx, EcosystemKindOS) },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems", query: "kind=os"},
			check: func(t *testing.T, resp any) {
				r := resp.(*Envelope[Meta, []Ecosystem])
				require.Len(t, r.Data, 1)
				assert.Equal(t, EcosystemKindOS, r.Data[0].Kind)
				assert.Equal(t, []Release{{ID: "12", Distro: "debian-12"}}, r.Data[0].Releases)
			},
		},
		{
			name: "GetEcosystem",
			body: `{"_meta":{"timestamp":"t"},"data":{"id":"npm","kind":"language"}}`,
			call: func(c *Client) (any, error) { return c.GetEcosystem(ctx, "npm") },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems/npm"},
		},
		{
			name: "GetEcosystemBackup",
			body: `{"_meta":{"timestamp":"t"},"data":{"ecosystem":"npm","generated_at":"g",` +
				`"parts":[{"name":"n","filename":"f","url":"u","url_expires":"e","sha256":"abc","date_added":"d"}]}}`,
			call: func(c *Client) (any, error) { return c.GetEcosystemBackup(ctx, "npm") },
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems/npm/backup"},
			check: func(t *testing.T, resp any) {
				r := resp.(*BackupResponse)
				require.Len(t, r.Data.Parts, 1)
				assert.Equal(t, "abc", r.Data.Parts[0].SHA256)
			},
		},
		{
			name: "BrowsePackages",
			body: `{"_meta":{"timestamp":"t","ecosystem":"npm","total_documents":1,"limit":2,"next_cursor":"c2"},` +
				`"data":[{"name":"lodash","version":"4.17.11","purl":["pkg:npm/lodash@4.17.11"],"extra":1}]}`,
			call: func(c *Client) (any, error) {
				return c.BrowsePackages(ctx, "npm", BrowsePackagesParams{Limit: 2, CVE: "CVE-2019-10744"})
			},
			want: seen{method: "GET", path: "/package-intel/v1/ecosystems/npm/packages", query: "cve=CVE-2019-10744&limit=2"},
			check: func(t *testing.T, resp any) {
				r := resp.(*BrowsePageResponse)
				assert.Equal(t, "c2", r.Meta.NextCursor)
				require.Len(t, r.Data, 1)
				assert.Equal(t, []string{"pkg:npm/lodash@4.17.11"}, r.Data[0].PURL)
			},
		},
		{
			name: "GetPackage",
			body: `{"_meta":{"timestamp":"t","query":{"purl_canonical":"pkg:npm/lodash@4.17.11"},"match":"exact","decided":true,"undetermined":[]},` +
				`"data":[{"purl":"pkg:npm/lodash@4.17.11","vulnerabilities":[{"id":"CVE-2019-10744","status":"affected"}],"reputation":{"eol":{"ids":["x"],"source":"s"}}}]}`,
			call: func(c *Client) (any, error) {
				return c.GetPackage(ctx, GetPackageParams{
					PURL:         "pkg:npm/lodash@4.17.11",
					Status:       []string{"affected", "fixed"},
					Entitlements: []string{"ubuntu-pro", "freexian-elts"},
				})
			},
			want: seen{method: "GET", path: "/package-intel/v1/packages",
				query: "entitlements=ubuntu-pro%2Cfreexian-elts&purl=pkg%3Anpm%2Flodash%404.17.11&status=affected%2Cfixed"},
			check: func(t *testing.T, resp any) {
				r := resp.(*PackageLookupResponse)
				assert.Equal(t, "pkg:npm/lodash@4.17.11", r.Meta.Query.PURLCanonical)
				require.Len(t, r.Data, 1)
				assert.Equal(t, VulnerabilityStatusAffected, r.Data[0].Vulnerabilities[0].Status)
				require.NotNil(t, r.Data[0].Reputation.EOL)
			},
		},
		{
			name: "BatchPackages",
			body: `{"_meta":{"timestamp":"t","total_submitted":2,"matched":1,"unmatched":["pkg:npm/nope@1"]},"data":[]}`,
			call: func(c *Client) (any, error) {
				return c.BatchPackages(ctx, PackageBatchRequest{
					PURLs:        []string{"pkg:npm/lodash@4.17.11", "pkg:npm/nope@1"},
					Status:       []string{"all"},
					Entitlements: []string{"ubuntu-pro", "freexian-elts"},
				})
			},
			want: seen{method: "POST", path: "/package-intel/v1/packages/batch", contentType: "application/json",
				body: `{"purls":["pkg:npm/lodash@4.17.11","pkg:npm/nope@1"],"status":"all","entitlements":"ubuntu-pro,freexian-elts"}`},
			check: func(t *testing.T, resp any) {
				assert.Equal(t, []string{"pkg:npm/nope@1"}, resp.(*PackageBatchResponse).Meta.Unmatched)
			},
		},
		{
			name: "GetFiles",
			body: `{"_meta":{"timestamp":"t","tiers":["fix-commit"]},"data":[{"sha1":"a","git_blob_sha1":"b","sha256":"c","size":1,"matches":[]}]}`,
			call: func(c *Client) (any, error) {
				return c.GetFiles(ctx, GetFilesParams{CVE: "CVE-2021-44228", Tier: []string{"fix-commit", "distro-patch"}})
			},
			want: seen{method: "GET", path: "/package-intel/v1/files", query: "cve=CVE-2021-44228&tier=fix-commit%2Cdistro-patch"},
			check: func(t *testing.T, resp any) {
				r := resp.(*FileLookupResponse)
				require.Len(t, r.Data, 1)
				assert.Equal(t, "b", r.Data[0].GitBlobSHA1)
			},
		},
		{
			name: "BatchFiles sends [] for no hashes",
			body: `{"_meta":{"timestamp":"t","tiers":[],"unmatched":[]},"data":[]}`,
			call: func(c *Client) (any, error) { return c.BatchFiles(ctx, FileBatchRequest{}) },
			want: seen{method: "POST", path: "/package-intel/v1/files/batch", contentType: "application/json", body: `{"hashes":[]}`},
		},
		{
			name: "BatchFiles sends tier as one string",
			body: `{"_meta":{"timestamp":"t","tiers":[],"unmatched":[]},"data":[]}`,
			call: func(c *Client) (any, error) {
				return c.BatchFiles(ctx, FileBatchRequest{Hashes: []string{"a"}, Tier: []string{"fix-commit", "distro-patch"}})
			},
			want: seen{method: "POST", path: "/package-intel/v1/files/batch", contentType: "application/json",
				body: `{"hashes":["a"],"tier":"fix-commit,distro-patch"}`},
		},
		{
			name: "ListVulnerabilityPackages",
			body: reversePage,
			call: func(c *Client) (any, error) {
				return c.ListVulnerabilityPackages(ctx, "CVE-2021-44228", ListVulnerabilityPackagesParams{
					Ecosystem: []string{"maven", "pypi"},
					Status:    []string{"all"},
					Binary:    true,
					Limit:     5,
					Cursor:    "abc",
				})
			},
			want: seen{method: "GET", path: "/package-intel/v1/vulnerabilities/CVE-2021-44228/packages",
				query: "binary=true&cursor=abc&ecosystem=maven%2Cpypi&limit=5&status=all"},
			check: func(t *testing.T, resp any) {
				r := resp.(*ReverseLookupResponse)
				assert.InDelta(t, 0.5, r.Benchmark, 0)
				require.NotNil(t, r.Meta.NextCursor)
				assert.Equal(t, "tok123", *r.Meta.NextCursor)
				require.Len(t, r.Meta.Coverage, 2)
				assert.Nil(t, r.Meta.Coverage[1].SourcePackages)
				require.Len(t, r.Data, 1)
				assert.Equal(t, VulnerabilityStatusAffected, r.Data[0].Status)
				require.NotNil(t, r.Data[0].FixedVersion)
				assert.Equal(t, "2.15.0", *r.Data[0].FixedVersion)
			},
		},
		{
			name: "ListVulnerabilityPackages escapes the id into one segment",
			body: reversePage,
			call: func(c *Client) (any, error) {
				return c.ListVulnerabilityPackages(ctx, "CVE-1/../../x?y", ListVulnerabilityPackagesParams{})
			},
			want: seen{method: "GET", path: "/package-intel/v1/vulnerabilities/CVE-1%2F..%2F..%2Fx%3Fy/packages"},
		},
		{
			name: "GetStatus",
			body: `{"_meta":{"timestamp":"t"},"data":{"status":"degraded","degraded_by":["npm"],` +
				`"datasets":[{"ecosystem":"npm","status":"stale","unavailable_modes":["browse"]}]}}`,
			call: func(c *Client) (any, error) { return c.GetStatus(ctx) },
			want: seen{method: "GET", path: "/package-intel/v1/status"},
			check: func(t *testing.T, resp any) {
				r := resp.(*Envelope[Meta, Status])
				assert.Equal(t, ProductHealthDegraded, r.Data.Status)
				assert.Equal(t, []DatasetStatus{{Ecosystem: "npm", Status: DatasetHealthStale, UnavailableModes: []string{"browse"}}}, r.Data.Datasets)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, last := stub(t, http.StatusOK, tt.body)
			resp, err := tt.call(c)
			require.NoError(t, err)
			got := last()
			if tt.want.body != "" {
				assert.JSONEq(t, tt.want.body, got.body)
				got.body, tt.want.body = "", ""
			}
			assert.Equal(t, tt.want, got)
			if tt.check != nil {
				tt.check(t, resp)
			}
		})
	}
}

func TestGetStatusDown(t *testing.T) {
	t.Parallel()
	c, _ := stub(t, http.StatusServiceUnavailable,
		`{"_meta":{"timestamp":"t"},"data":{"status":"down","degraded_by":["catalog"],"datasets":[]}}`)
	r, err := c.GetStatus(context.Background())
	require.NoError(t, err)
	assert.Equal(t, ProductHealthDown, r.Data.Status)
	assert.Equal(t, []string{"catalog"}, r.Data.DegradedBy)
}

func TestGetStatusDownWithoutABody(t *testing.T) {
	t.Parallel()
	c, _ := stub(t, http.StatusServiceUnavailable, `<html>503 Service Unavailable</html>`)
	_, err := c.GetStatus(context.Background())
	var reqErr sdk.ReqError
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusServiceUnavailable, reqErr.StatusCode)
}

func TestGetOpenAPI(t *testing.T) {
	t.Parallel()
	c, last := stub(t, http.StatusOK, `{"openapi":"3.1.0"}`)
	doc, err := c.GetOpenAPI(context.Background())
	require.NoError(t, err)
	assert.JSONEq(t, `{"openapi":"3.1.0"}`, string(doc))
	assert.Equal(t, "/package-intel/v1/openapi.json", last().path)
}

func TestSendsTheClientsTokenAndUserAgent(t *testing.T) {
	t.Parallel()
	var auth, agent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, agent = r.Header.Get("Authorization"), r.Header.Get("User-Agent")
		_, _ = fmt.Fprint(w, reversePage)
	}))
	t.Cleanup(srv.Close)

	c := New(sdk.Connect(srv.URL, "tok").SetUserAgent("vulncheck-cli/test"))
	_, err := c.ListVulnerabilityPackages(context.Background(), "CVE-2021-44228", ListVulnerabilityPackagesParams{})
	require.NoError(t, err)
	assert.Equal(t, "Bearer tok", auth)
	assert.Equal(t, "vulncheck-cli/test", agent)
}

func TestErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("a body that does not decode is an error", func(t *testing.T) {
		t.Parallel()
		c, _ := stub(t, http.StatusOK, `<html>gateway</html>`)
		_, err := c.ListVulnerabilityPackages(ctx, "CVE-2021-44228", ListVulnerabilityPackagesParams{})
		require.ErrorContains(t, err, "decoding /vulnerabilities/CVE-2021-44228/packages response")
	})

	t.Run("a 401 is sdk.ErrorUnauthorized", func(t *testing.T) {
		t.Parallel()
		c, _ := stub(t, http.StatusUnauthorized, `{"error":true,"errors":["unauthorized"],"code":"unauthorized"}`)
		_, err := c.GetPackage(ctx, GetPackageParams{PURL: "pkg:npm/a@1"})
		require.ErrorIs(t, err, sdk.ErrorUnauthorized)
	})

	cases := map[string]struct {
		status int
		body   string
		code   string
	}{
		"a token without the role is a 402 role_required": {http.StatusPaymentRequired,
			`{"error":true,"errors":["the Package Intelligence role is required"],"code":"role_required"}`, ErrorCodeRoleRequired},
		"an id that is not a CVE is a 422 id_invalid": {http.StatusUnprocessableEntity,
			`{"error":true,"errors":["\"GHSA-x\" is not a CVE id"],"code":"id_invalid","details":{"id":"GHSA-x"}}`, "id_invalid"},
		"an unindexed CVE is a 404 not_found": {http.StatusNotFound,
			`{"error":true,"errors":["no vulnerability CVE-1999-0001"],"code":"not_found"}`, "not_found"},
		"a status down is an error on any other route": {http.StatusServiceUnavailable,
			`{"error":true,"errors":["unavailable"],"code":"dataset_unavailable"}`, "dataset_unavailable"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, _ := stub(t, tc.status, tc.body)
			_, err := c.ListVulnerabilityPackages(ctx, "CVE-2021-44228", ListVulnerabilityPackagesParams{})
			var reqErr sdk.ReqError
			require.True(t, errors.As(err, &reqErr), "got %T", err)
			assert.Equal(t, tc.status, reqErr.StatusCode)
			assert.Equal(t, tc.code, reqErr.Reason.Code)
			assert.NotEmpty(t, reqErr.Reason.Errors)
		})
	}
}

func TestRawIsTheBodyAsSent(t *testing.T) {
	t.Parallel()

	body := `{"_meta":{"timestamp":"t","total_documents":0,"new":null},"data":[],"_extra":1}`
	client, _ := stub(t, http.StatusOK, body)
	resp, err := client.ListEcosystems(context.Background(), "")
	require.NoError(t, err)
	assert.JSONEq(t, body, string(resp.Raw))
}
