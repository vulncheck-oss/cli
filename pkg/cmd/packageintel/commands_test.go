package packageintel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

// request is what the fake API received.
type request struct {
	path, query, body string
}

// fakeAPI records every request and answers each with respond.
type fakeAPI struct {
	mu   sync.Mutex
	got  []request
	srv  *httptest.Server
	stub func(r request) (int, string)
}

func newFakeAPI(t *testing.T, respond func(r request) (int, string)) *fakeAPI {
	t.Helper()
	f := &fakeAPI{stub: respond}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		req := request{r.URL.EscapedPath(), r.URL.RawQuery, string(body)}
		f.mu.Lock()
		f.got = append(f.got, req)
		f.mu.Unlock()
		status, out := f.stub(req)
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, out)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// answer serves body with a 200 for every request.
func answer(body string) func(request) (int, string) {
	return func(request) (int, string) { return http.StatusOK, body }
}

// catalog is a /v4/package/ecosystem answer that covers npm and pypi.
const catalog = `{"_meta":{"timestamp":"t"},"data":[{"id":"npm","kind":"language","purl_types":["npm"]},{"id":"pypi","kind":"language","purl_types":["PyPI"]}]}`

// withCatalog answers the catalog route with catalog and the rest with respond.
func withCatalog(respond func(request) (int, string)) func(request) (int, string) {
	return func(r request) (int, string) {
		if r.path == "/v4/package/ecosystem" {
			return http.StatusOK, catalog
		}
		return respond(r)
	}
}

// batches is the batch requests, without the catalog lookup.
func (f *fakeAPI) batches() []request {
	all := f.requests()
	out := make([]request, 0, len(all))
	for _, r := range all {
		if strings.HasSuffix(r.path, "/batch") {
			out = append(out, r)
		}
	}
	return out
}

func (f *fakeAPI) requests() []request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.got)
}

func (f *fakeAPI) connect(ctx context.Context) *sdk.Client {
	return sdk.Connect(f.srv.URL, "vulncheck_test_token").WithContext(ctx)
}

// execute runs cmd with args and returns stdout and stderr.
func execute(t *testing.T, cmd *cobra.Command, mode output.Mode, args ...string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	renderer := output.New(output.Options{Mode: mode, Stdout: &stdout, Stderr: &stderr})
	cmd.SetArgs(args)
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	err := cmd.ExecuteContext(output.WithContext(context.Background(), renderer))
	return stdout.String(), stderr.String(), err
}

// root is a root that holds Commands, as the CLI's does.
func root() *cobra.Command {
	root := &cobra.Command{Use: "vulncheck"}
	root.AddGroup(&cobra.Group{ID: GroupID, Title: "Package Intelligence Commands"})
	root.AddCommand(Commands()...)
	return root
}

func TestEveryRouteHasACommand(t *testing.T) {
	t.Parallel()

	for _, path := range [][]string{
		{"ecosystems", "list"},
		{"ecosystems", "get"},
		{"ecosystems", "packages"},
		{"ecosystems", "backup"},
		{"packages", "get"},
		{"packages", "batch"},
		{"files", "get"},
		{"files", "batch"},
		{"vulnerabilities", "packages"},
	} {
		cmd, rest, err := root().Find(path)
		require.NoError(t, err, path)
		assert.Empty(t, rest, path)
		assert.Equal(t, path[len(path)-1], cmd.Name(), path)
		assert.NotEmpty(t, cmd.Short, path)
	}
}

// The ecosystems subcommands call different routes, so each one's help
// names its own: the group's cannot, and a user reproducing one with curl
// must not guess /v4/package/ecosystem/{eco}/packages, which v4 answers 404.
func TestEcosystemsHelpNamesEachRoute(t *testing.T) {
	t.Parallel()

	for sub, route := range map[string]string{
		"list":     "GET /v4/package/ecosystem",
		"get":      "GET /v4/package/ecosystem/{eco}",
		"packages": "GET /v4/package/list",
		"backup":   "GET /v4/backup/{eco}-packages",
	} {
		cmd, _, err := root().Find([]string{"ecosystems", sub})
		require.NoError(t, err, sub)
		assert.Contains(t, cmd.Short+"\n"+cmd.Long, route, sub)
	}

	group, _, err := root().Find([]string{"ecosystems"})
	require.NoError(t, err)
	assert.NotContains(t, group.Short, "/v4/package/ecosystem")
}

func TestEcosystemsList(t *testing.T) {
	t.Parallel()

	t.Run("--kind reaches the wire and stdout holds the catalog", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(`{"_meta":{"timestamp":"t","total_documents":1},"data":[{"id":"debian","kind":"os"}]}`))
		stdout, stderr, err := execute(t, ecosystemsList(api.connect), output.ModeJSON, "--kind", "os")
		require.NoError(t, err)
		assert.Equal(t, []request{{path: "/v4/package/ecosystem", query: "kind=os"}}, api.requests())
		assert.JSONEq(t, `[{"id":"debian","kind":"os"}]`, stdout)
		assert.Contains(t, stderr, "1 ecosystems")
	})

	t.Run("an unknown --kind is refused without a request", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(`{}`))
		_, _, err := execute(t, ecosystemsList(api.connect), output.ModeJSON, "--kind", "distro")
		require.ErrorContains(t, err, "--kind must be one of language, os")
		assert.Empty(t, api.requests())
	})
}

func TestEcosystemIDs(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"", ".", ".."} {
		t.Run(fmt.Sprintf("%q is refused without a request", id), func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, answer(`{}`))
			_, _, err := execute(t, ecosystemsGet(api.connect), output.ModeJSON, id)
			require.Error(t, err)
			assert.Empty(t, api.requests())
		})
	}

	t.Run("an id is one escaped path segment", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(`{"_meta":{},"data":{"id":"a/b"}}`))
		_, _, err := execute(t, ecosystemsGet(api.connect), output.ModeJSON, "a/b")
		require.NoError(t, err)
		assert.Equal(t, "/v4/package/ecosystem/a%2Fb", api.requests()[0].path)
	})
}

// browsePage is one /v4/package/list page.
func browsePage(next string, truncated bool, names ...string) string {
	rows := make([]string, 0, len(names))
	for _, n := range names {
		rows = append(rows, fmt.Sprintf(`{"name":%q,"version":"1","purl":["pkg:npm/%s@1"]}`, n, n))
	}
	cursor := ""
	if next != "" {
		cursor = fmt.Sprintf(`,"next_cursor":%q`, next)
	}
	return fmt.Sprintf(`{"_meta":{"timestamp":"t","ecosystem":"npm","total_documents":%d,"limit":2,"truncated":%t%s},"data":[%s]}`,
		len(rows), truncated, cursor, strings.Join(rows, ","))
}

func TestEcosystemsPackages(t *testing.T) {
	t.Parallel()

	t.Run("flags reach the wire", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(browsePage("", false)))
		_, _, err := execute(t, ecosystemsPackages(api.connect), output.ModeJSON, "debian",
			"--name", "openssl", "--release", "12", "--arch", "amd64", "--cve", "CVE-2023-0286",
			"--updated-since", "2026-12-01T00:00:00Z", "--limit", "5")
		require.NoError(t, err)
		assert.Equal(t, "/v4/package/list", api.requests()[0].path)
		assert.Equal(t, "arch=amd64&cve=CVE-2023-0286&ecosystem=debian&limit=5&name=openssl&release=12&updated_since=2026-12-01T00%3A00%3A00Z",
			api.requests()[0].query)
	})

	t.Run("an empty ecosystem is refused without a request", func(t *testing.T) {
		t.Parallel()
		for _, id := range []string{"", " "} {
			api := newFakeAPI(t, answer(browsePage("", false)))
			_, _, err := execute(t, ecosystemsPackages(api.connect), output.ModeJSON, id)
			require.Error(t, err, id)
			assert.Empty(t, api.requests(), id)
		}
	})

	t.Run("an alias is sent as the ecosystem parameter", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(browsePage("", false)))
		_, _, err := execute(t, ecosystemsPackages(api.connect), output.ModeJSON, "rhel")
		require.NoError(t, err)
		assert.Equal(t, request{path: "/v4/package/list", query: "ecosystem=rhel"}, api.requests()[0])
	})

	t.Run("--all walks past a truncated empty page and --full counts every row", func(t *testing.T) {
		t.Parallel()
		pages := map[string]string{
			"":   browsePage("p2", false, "a", "b"),
			"p2": browsePage("p3", true),
			"p3": browsePage("", false, "c"),
		}
		api := newFakeAPI(t, func(r request) (int, string) {
			q, _ := url.ParseQuery(r.query)
			return http.StatusOK, pages[q.Get("cursor")]
		})
		stdout, stderr, err := execute(t, ecosystemsPackages(api.connect), output.ModeJSON, "npm", "--all", "--full")
		require.NoError(t, err)
		require.Len(t, api.requests(), 3)
		for _, r := range api.requests() {
			q, _ := url.ParseQuery(r.query)
			assert.Equal(t, "npm", q.Get("ecosystem"), "every page names the ecosystem")
		}

		var got struct {
			Meta struct {
				TotalDocuments int    `json:"total_documents"`
				NextCursor     string `json:"next_cursor"`
			} `json:"_meta"`
			Data []struct{ Name string } `json:"data"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &got))
		assert.Equal(t, 3, got.Meta.TotalDocuments)
		assert.Empty(t, got.Meta.NextCursor)
		require.Len(t, got.Data, 3)
		assert.Equal(t, "c", got.Data[2].Name)
		assert.Contains(t, stderr, "3 packages across 3 pages")
		assert.NotContains(t, stderr, "Stopped early")
	})

	for name, args := range map[string][]string{
		"a bad --cve":           {"npm", "--cve", "log4shell"},
		"a bad --updated-since": {"npm", "--updated-since", "yesterday"},
		"a --limit over 1000":   {"npm", "--limit", "1001"},
	} {
		t.Run(name+" is refused without a request", func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, answer(`{}`))
			_, _, err := execute(t, ecosystemsPackages(api.connect), output.ModeJSON, args...)
			require.Error(t, err)
			assert.Empty(t, api.requests())
		})
	}
}

func sum(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}

// fakeDownload writes contents[url] to file.
func fakeDownload(contents map[string]string) downloader {
	return func(_ context.Context, _ *output.Renderer, url, file string) error {
		return os.WriteFile(file, []byte(contents[url]), 0o600)
	}
}

// backupAPI answers the catalog lookup of an ecosystem with id, and
// GET /v4/backup/{id}-packages with status and body.
func backupAPI(t *testing.T, id string, status int, body string) *fakeAPI {
	t.Helper()
	return newFakeAPI(t, func(r request) (int, string) {
		if strings.HasPrefix(r.path, "/v4/package/ecosystem/") {
			return http.StatusOK, fmt.Sprintf(`{"_meta":{"timestamp":"t"},"data":{"id":%q,"kind":"os"}}`, id)
		}
		return status, body
	})
}

// backupBody is a /v4/backup/{feed} answer, the regional URLs included.
func backupBody(feed, url, sha string) string {
	return fmt.Sprintf(`{"feed":%q,"available":true,"url":%q,"url_us-east-1":"https://use1/x.zip","url_eu-west-2":"https://euw2/x.zip",`+
		`"url_ap-southeast-2":"https://apse2/x.zip","url_expires":"2026-12-01T22:11:53Z","url_ttl_minutes":15,"sha256":%q}`, feed, url, sha)
}

// signedURL is a signed backup URL: the file name is its path's last
// segment, never its query string.
const signedURL = "https://serve.vulncheck.com/latest/redhat-1796067326068993251.zip?Expires=1&Signature=a%2Fb.zip&x-vc-req-id=r"

// noDownload fails the test if the command downloads.
func noDownload(t *testing.T) downloader {
	return func(context.Context, *output.Renderer, string, string) error {
		t.Error("downloaded")
		return nil
	}
}

func TestEcosystemsBackup(t *testing.T) {
	t.Parallel()

	t.Run("an alias resolves to the catalog id, and one file downloads into --dir", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		api := backupAPI(t, "redhat", http.StatusOK, backupBody("redhat-packages", signedURL, sum("zip")))
		cmd := ecosystemsBackup(api.connect, fakeDownload(map[string]string{signedURL: "zip"}))
		stdout, _, err := execute(t, cmd, output.ModeJSON, "rhel", "--dir", dir)
		require.NoError(t, err)
		// The backup service takes no alias: rhel-packages would be a 404.
		assert.Equal(t, []request{
			{path: "/v4/package/ecosystem/rhel"},
			{path: "/v4/backup/redhat-packages"},
		}, api.requests())

		file := filepath.Join(dir, "redhat-1796067326068993251.zip")
		got, err := os.ReadFile(file)
		require.NoError(t, err)
		assert.Equal(t, "zip", string(got))
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Len(t, entries, 1, "no temporary file is left")

		want, err := json.Marshal(map[string]any{
			"ecosystem": "redhat",
			"feed":      "redhat-packages",
			"file":      file,
			"sha256":    sum("zip"),
			"checked":   true,
		})
		require.NoError(t, err)
		assert.JSONEq(t, string(want), stdout)
	})

	t.Run("--urls prints the backup response as sent, without downloading", func(t *testing.T) {
		t.Parallel()
		body := backupBody("npm-packages", signedURL, sum("zip"))
		api := backupAPI(t, "npm", http.StatusOK, body)
		stdout, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, "npm", "--urls")
		require.NoError(t, err)
		assert.JSONEq(t, body, stdout)
		assert.Contains(t, stdout, "url_eu-west-2", "the fields the SDK does not model are kept")
	})

	t.Run("available:false is a not-found, with or without --urls", func(t *testing.T) {
		t.Parallel()
		for _, args := range [][]string{{"npm", "--dir", t.TempDir()}, {"npm", "--urls"}} {
			api := backupAPI(t, "npm", http.StatusOK, `{"feed":"npm-packages","available":false}`)
			stdout, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, args...)
			require.Error(t, err, args)
			assert.Empty(t, stdout, args)
			classified := errs.Classify(err)
			assert.Equal(t, errs.KindNotFound, classified.Kind, args)
			assert.Contains(t, classified.Message, "npm has no published backup yet", args)
		}
	})

	t.Run("a 404 from the backup service is a not-found that points to ecosystems list", func(t *testing.T) {
		t.Parallel()
		api := backupAPI(t, "go", http.StatusNotFound, `{"error":true,"errors":["feed not found"]}`)
		_, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, "go", "--dir", t.TempDir())
		require.Error(t, err)
		classified := errs.Classify(err)
		assert.Equal(t, errs.KindNotFound, classified.Kind)
		assert.Equal(t, http.StatusNotFound, classified.HTTPStatus)
		assert.Contains(t, classified.Message, "go-packages")
		assert.Equal(t, i18n.C.PackageIntelBackupListHint, classified.Hint)
	})

	t.Run("a 402 from the backup service, with no code, gets the role hint", func(t *testing.T) {
		t.Parallel()
		api := backupAPI(t, "npm", http.StatusPaymentRequired, `{"error":true,"errors":["payment required"]}`)
		_, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, "npm", "--urls")
		require.Error(t, err)
		classified := errs.Classify(err)
		assert.Equal(t, http.StatusPaymentRequired, classified.HTTPStatus)
		assert.Equal(t, i18n.C.PackageIntelHintRoleRequired, classified.Hint)
		assert.Contains(t, classified.Hint, "subscription or trial")
	})

	t.Run("a 401 from the backup service is an invalid token", func(t *testing.T) {
		t.Parallel()
		api := backupAPI(t, "npm", http.StatusUnauthorized, `{"error":true,"errors":["unauthorized"]}`)
		_, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, "npm", "--urls")
		require.Error(t, err)
		assert.Equal(t, errs.KindAuthInvalid, errs.Classify(err).Kind)
	})

	t.Run("a failed lookup is its own error and asks for no backup", func(t *testing.T) {
		t.Parallel()
		for status, body := range map[int]string{
			http.StatusNotFound:        `{"error":true,"errors":["no ecosystem nope"],"code":"not_found"}`,
			http.StatusPaymentRequired: `{"error":true,"errors":["role required"],"code":"role_required"}`,
		} {
			want := map[int]errs.Kind{http.StatusNotFound: errs.KindNotFound, http.StatusPaymentRequired: errs.KindAuthInvalid}[status]
			api := newFakeAPI(t, func(request) (int, string) { return status, body })
			_, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, "nope", "--urls")
			require.Error(t, err, status)
			classified := errs.Classify(err)
			assert.Equal(t, want, classified.Kind, status)
			if status == http.StatusPaymentRequired {
				assert.Equal(t, i18n.C.PackageIntelHintRoleRequired, classified.Hint)
			}
			assert.Equal(t, []request{{path: "/v4/package/ecosystem/nope"}}, api.requests(), status)
		}
	})

	t.Run("a sha256 mismatch fails the command and keeps the file already there", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		target := filepath.Join(dir, "redhat-1796067326068993251.zip")
		require.NoError(t, os.WriteFile(target, []byte("earlier"), 0o600))
		api := backupAPI(t, "redhat", http.StatusOK, backupBody("redhat-packages", signedURL, sum("expected")))
		cmd := ecosystemsBackup(api.connect, fakeDownload(map[string]string{signedURL: "tampered"}))
		_, _, err := execute(t, cmd, output.ModeJSON, "redhat", "--dir", dir)
		require.ErrorContains(t, err, "is unchanged")
		got, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, "earlier", string(got))
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Len(t, entries, 1, "no temporary file is left")
	})

	t.Run("a link at the target is replaced, not written through", func(t *testing.T) {
		t.Parallel()
		dir, outside := t.TempDir(), filepath.Join(t.TempDir(), "outside")
		require.NoError(t, os.WriteFile(outside, []byte("keep"), 0o600))
		require.NoError(t, os.Symlink(outside, filepath.Join(dir, "npm.zip")))
		url := "https://x/npm.zip"
		api := backupAPI(t, "npm", http.StatusOK, backupBody("npm-packages", url, sum("zip")))
		_, _, err := execute(t, ecosystemsBackup(api.connect, fakeDownload(map[string]string{url: "zip"})), output.ModeJSON, "npm", "--dir", dir)
		require.NoError(t, err)
		got, err := os.ReadFile(outside)
		require.NoError(t, err)
		assert.Equal(t, "keep", string(got))
		info, err := os.Lstat(filepath.Join(dir, "npm.zip"))
		require.NoError(t, err)
		assert.True(t, info.Mode().IsRegular())
	})

	t.Run("text mode keeps stdout empty and says when the file was not checked", func(t *testing.T) {
		t.Parallel()
		url := "https://x/npm.zip"
		api := backupAPI(t, "npm", http.StatusOK, backupBody("npm-packages", url, ""))
		stdout, stderr, err := execute(t, ecosystemsBackup(api.connect, fakeDownload(map[string]string{url: "zip"})), output.ModeText, "npm", "--dir", t.TempDir())
		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "was not checked")
		assert.NotContains(t, stderr, "Downloaded and checked")
	})

	t.Run("an id from the API that is not one path segment fails", func(t *testing.T) {
		t.Parallel()
		api := backupAPI(t, "../etc", http.StatusOK, backupBody("x", signedURL, ""))
		_, _, err := execute(t, ecosystemsBackup(api.connect, noDownload(t)), output.ModeJSON, "npm", "--urls")
		require.ErrorContains(t, err, `"../etc"`)
		assert.Len(t, api.requests(), 1, "no backup is asked for")
	})
}

func TestBackupFileName(t *testing.T) {
	t.Parallel()

	for signed, want := range map[string]string{
		signedURL:                          "redhat-1796067326068993251.zip",
		"https://x/a/b/npm-1.zip":          "npm-1.zip",
		"https://x/":                       "npm-packages.zip",
		"https://x":                        "npm-packages.zip",
		"https://x/?file=evil.zip":         "npm-packages.zip",
		"https://x/..":                     "npm-packages.zip",
		"https://x/a%2F..%2F..%2Fevil.zip": "evil.zip",
		`https://x/..%5Cevil.zip`:          "npm-packages.zip",
		"https://x/.hidden.zip":            "npm-packages.zip",
		"://not a url":                     "npm-packages.zip",
	} {
		assert.Equal(t, want, backupFileName(signed, "npm-packages"), signed)
	}
}

const lodash = `{"purl":"pkg:npm/lodash@4.17.20","ecosystem":"npm","kind":"language","name":"lodash","namespace":"","version":"4.17.20",` +
	`"published_at":null,"updated_at":null,"licenses":[],"artifacts":[],"upgrade":[],"reputation":null,` +
	`"vulnerabilities":[{"id":"CVE-2021-23337","aliases":[],"status":"affected","fixed_version":"4.17.21","affected_range":null,"remediations":[],"source":"ghsa","inherited_from":null}]}`

func lookupBody(decided bool, match string, rows ...string) string {
	return fmt.Sprintf(`{"_meta":{"timestamp":"t","total_documents":%d,"query":{},"match":%q,"decided":%t,"undetermined":[]},"data":[%s]}`,
		len(rows), match, decided, strings.Join(rows, ","))
}

func TestPackagesGet(t *testing.T) {
	t.Parallel()

	t.Run("a purl and a hash reach the wire as purl= and hash=", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(lookupBody(true, "exact")))
		_, _, err := execute(t, packagesGet(api.connect), output.ModeJSON, "pkg:npm/lodash@4.17.20", "--status", "all")
		require.NoError(t, err)
		_, _, err = execute(t, packagesGet(api.connect), output.ModeJSON, "ABCDEF", "--algorithm", "sha256")
		require.NoError(t, err)
		got := api.requests()
		assert.Equal(t, "purl=pkg%3Anpm%2Flodash%404.17.20&status=all", got[0].query)
		assert.Equal(t, "algorithm=sha256&hash=ABCDEF", got[1].query)
	})

	t.Run("an undecided answer warns that empty is not clean", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(lookupBody(false, "none")))
		stdout, stderr, err := execute(t, packagesGet(api.connect), output.ModeJSON, "pkg:npm/definitely-not-real@1.0.0")
		require.NoError(t, err)
		assert.JSONEq(t, `[]`, stdout)
		assert.Contains(t, stderr, "Not decided (match: none)")
	})

	t.Run("an undetermined CVE warns", func(t *testing.T) {
		t.Parallel()
		body := strings.Replace(lookupBody(true, "exact"), `"undetermined":[]`, `"undetermined":["CVE-2024-1"]`, 1)
		api := newFakeAPI(t, answer(body))
		_, stderr, err := execute(t, packagesGet(api.connect), output.ModeText, "pkg:npm/a@1")
		require.NoError(t, err)
		assert.Contains(t, stderr, "Undetermined, never clean: CVE-2024-1")
	})

	t.Run("a malicious package warns", func(t *testing.T) {
		t.Parallel()
		flagged := strings.Replace(lodash, `"reputation":null`, `"reputation":{"malicious":{"ids":["MAL-1"],"source":"osv"}}`, 1)
		api := newFakeAPI(t, answer(lookupBody(true, "exact", flagged)))
		_, stderr, err := execute(t, packagesGet(api.connect), output.ModeJSON, "pkg:npm/lodash@4.17.20")
		require.NoError(t, err)
		assert.Contains(t, stderr, "pkg:npm/lodash@4.17.20 is flagged malicious by osv")
	})

	t.Run("text output is a table of vulnerabilities", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(lookupBody(true, "exact", lodash)))
		stdout, _, err := execute(t, packagesGet(api.connect), output.ModeText, "pkg:npm/lodash@4.17.20")
		require.NoError(t, err)
		for _, want := range []string{"pkg:npm/lodash@4.17.20", "CVE-2021-23337", "affected", "4.17.21"} {
			assert.Contains(t, stdout, want)
		}
	})

	t.Run("--full keeps _meta", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(lookupBody(true, "exact")))
		stdout, _, err := execute(t, packagesGet(api.connect), output.ModeText, "pkg:npm/lodash@4.17.20", "--full")
		require.NoError(t, err)
		assert.Contains(t, stdout, `"decided": true`)
		assert.Contains(t, stdout, `"data": []`)
	})

	t.Run("a bad --package-type is refused without a request", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(`{}`))
		_, _, err := execute(t, packagesGet(api.connect), output.ModeJSON, "pkg:deb/debian/openssl@3", "--package-type", "src")
		require.Error(t, err)
		assert.Empty(t, api.requests())
	})
}

// batchBody answers a /packages/batch request: one record per purl, the
// hashes unmatched.
func batchBody(r request) (int, string) {
	var req struct {
		PURLs  []string `json:"purls"`
		Hashes []string `json:"hashes"`
	}
	_ = json.Unmarshal([]byte(r.body), &req)
	rows := make([]string, 0, len(req.PURLs))
	for _, p := range req.PURLs {
		rows = append(rows, fmt.Sprintf(`{"purl":%q}`, p))
	}
	unmatched, _ := json.Marshal(nonNil(req.Hashes))
	return http.StatusOK, fmt.Sprintf(
		`{"_benchmark":1,"_meta":{"timestamp":"t","total_documents":%d,"total_submitted":%d,"matched":%d,"unmatched":%s},"data":[%s]}`,
		len(rows), len(req.PURLs)+len(req.Hashes), len(rows), unmatched, strings.Join(rows, ","))
}

func TestPackagesBatch(t *testing.T) {
	t.Parallel()

	t.Run("inputs go 100 purls or 1,000 hashes a request and merge into one answer", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(batchBody))
		args := []string{"--status", "affected,fixed", "--full"}
		for i := range 150 {
			args = append(args, fmt.Sprintf("pkg:npm/p%d@1", i))
		}
		args = append(args, "aaaa", "bbbb")

		stdout, stderr, err := execute(t, packagesBatch(api.connect), output.ModeJSON, args...)
		require.NoError(t, err)

		got := api.batches()
		require.Len(t, got, 3)
		for i, want := range []int{100, 50, 0} {
			var body struct {
				PURLs  []string `json:"purls"`
				Hashes []string `json:"hashes"`
				Status string   `json:"status"`
			}
			require.NoError(t, json.Unmarshal([]byte(got[i].body), &body))
			assert.Len(t, body.PURLs, want)
			assert.Equal(t, "affected,fixed", body.Status)
		}

		var out struct {
			Benchmark float64 `json:"_benchmark"`
			Meta      struct {
				TotalDocuments int      `json:"total_documents"`
				TotalSubmitted int      `json:"total_submitted"`
				Matched        int      `json:"matched"`
				Unmatched      []string `json:"unmatched"`
			} `json:"_meta"`
			Data []struct{ PURL string } `json:"data"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &out))
		assert.Equal(t, 3.0, out.Benchmark)
		assert.Equal(t, 150, out.Meta.TotalDocuments)
		assert.Equal(t, 152, out.Meta.TotalSubmitted)
		assert.Equal(t, 150, out.Meta.Matched)
		assert.Equal(t, []string{"aaaa", "bbbb"}, out.Meta.Unmatched)
		assert.Equal(t, "pkg:npm/p149@1", out.Data[149].PURL)
		assert.Contains(t, stderr, "150 of 152 inputs matched")
		assert.Contains(t, stderr, "2 inputs unmatched")
	})

	t.Run("a repeat is sent once", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(batchBody))
		args := []string{"--full"}
		for i := range 100 {
			args = append(args, fmt.Sprintf("pkg:npm/p%d@1", i))
		}
		args = append(args, "pkg:npm/p0@1")
		stdout, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, args...)
		require.NoError(t, err)
		require.Len(t, api.batches(), 1)
		var out struct {
			Meta struct {
				TotalSubmitted int `json:"total_submitted"`
			} `json:"_meta"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &out))
		assert.Equal(t, 100, out.Meta.TotalSubmitted)
	})

	t.Run("--full keeps fields the CLI does not know", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(answer(`{"_benchmark":2,"_meta":{"timestamp":"t","total_documents":1,"total_submitted":1,"matched":1,"unmatched":[],"extra":"kept"},"data":[{"purl":"pkg:npm/a@1","new_field":{"x":1},"licenses":null}]}`)))
		stdout, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "--full", "pkg:npm/a@1")
		require.NoError(t, err)
		assert.JSONEq(t, `{"_benchmark":2,"_meta":{"timestamp":"t","total_documents":1,"total_submitted":1,"matched":1,"unmatched":[],"extra":"kept"},"data":[{"purl":"pkg:npm/a@1","new_field":{"x":1},"licenses":null}]}`, stdout)
	})

	t.Run("text mode keeps the counts off stdout", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(batchBody))
		stdout, stderr, err := execute(t, packagesBatch(api.connect), output.ModeText, "--full", "pkg:npm/a@1", "abcd")
		require.NoError(t, err)
		assert.True(t, json.Valid([]byte(stdout)), stdout)
		assert.Contains(t, stderr, "1 of 2 inputs matched")
	})

	t.Run("--from-file is read", func(t *testing.T) {
		t.Parallel()
		file := filepath.Join(t.TempDir(), "purls.txt")
		require.NoError(t, os.WriteFile(file, []byte("# deps\npkg:npm/a@1\n\npkg:npm/b@2\n"), 0o600))
		api := newFakeAPI(t, withCatalog(batchBody))
		stdout, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "--from-file", file)
		require.NoError(t, err)
		assert.JSONEq(t, `[{"purl":"pkg:npm/a@1"},{"purl":"pkg:npm/b@2"}]`, stdout)
	})

	t.Run("a refused request fails the command", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(func(request) (int, string) {
			return http.StatusUnprocessableEntity, `{"error":true,"code":"purl_invalid","errors":["pkg:npm/zlib@1"]}`
		}))
		_, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "pkg:npm/zlib@1")
		require.Error(t, err)
	})

	t.Run("a purl whose type no ecosystem covers is not sent and counts unmatched", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(batchBody))
		stdout, stderr, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "--full",
			"pkg:generic/x@1", "pkg:npm/a@1", "pkg:pypi/requests@2")
		require.NoError(t, err)
		require.Len(t, api.batches(), 1)
		assert.Contains(t, api.batches()[0].body, `"purls":["pkg:npm/a@1","pkg:pypi/requests@2"]`)
		assert.Contains(t, stderr, "Not sent, 1 purls")
		var out struct {
			Meta struct {
				TotalSubmitted int      `json:"total_submitted"`
				Unmatched      []string `json:"unmatched"`
			} `json:"_meta"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &out))
		assert.Equal(t, 3, out.Meta.TotalSubmitted)
		assert.Equal(t, []string{"pkg:generic/x@1"}, out.Meta.Unmatched)
	})

	t.Run("only uncovered purls send nothing and answer all unmatched", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(batchBody))
		stdout, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "--full", "pkg:generic/x@1")
		require.NoError(t, err)
		assert.Empty(t, api.batches())
		assert.JSONEq(t, `{"_benchmark":0,"_meta":{"total_documents":0,"total_submitted":1,"matched":0,"unmatched":["pkg:generic/x@1"]},"data":[]}`, stdout)
	})

	t.Run("unmatched lists the purls as submitted, then the hashes", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(func(r request) (int, string) {
			if strings.Contains(r.body, `"hashes"`) {
				return http.StatusOK, `{"_meta":{"timestamp":"t","total_submitted":1,"matched":0,"unmatched":["abcdef0123"]},"data":[]}`
			}
			return http.StatusOK, `{"_meta":{"timestamp":"t","total_submitted":2,"matched":1,"unmatched":["pkg:npm/b@1"]},"data":[{"purl":"pkg:npm/a@1"}]}`
		}))
		stdout, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "--full",
			"pkg:npm/b@1", "abcdef0123", "pkg:generic/x@1", "pkg:npm/a@1")
		require.NoError(t, err)
		var out struct {
			Meta struct {
				Unmatched []string `json:"unmatched"`
			} `json:"_meta"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &out))
		assert.Equal(t, []string{"pkg:npm/b@1", "pkg:generic/x@1", "abcdef0123"}, out.Meta.Unmatched)
	})

	t.Run("arguments are trimmed", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(batchBody))
		_, _, err := execute(t, packagesBatch(api.connect), output.ModeJSON, " pkg:npm/a@1 ", "")
		require.NoError(t, err)
		require.Len(t, api.batches(), 1)
		assert.Contains(t, api.batches()[0].body, `"purls":["pkg:npm/a@1"]`)
		assert.NotContains(t, api.batches()[0].body, `"hashes":[`)
	})

	t.Run("an undetermined purl warns", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, withCatalog(answer(`{"_meta":{"timestamp":"t","total_documents":0,"total_submitted":1,"matched":0,"unmatched":[],"undetermined":{"pkg:npm/a@1":["CVE-2024-1"]}},"data":[]}`)))
		_, stderr, err := execute(t, packagesBatch(api.connect), output.ModeJSON, "pkg:npm/a@1")
		require.NoError(t, err)
		assert.Contains(t, stderr, "pkg:npm/a@1: undetermined, never clean: CVE-2024-1")
	})
}

const fileRecord = `{"sha1":"s1","git_blob_sha1":"g1","sha256":"abc","size":1,"matches":[` +
	`{"ecosystem":"maven","purl":"pkg:maven/org.apache.logging.log4j/log4j-core@2.14.1","path":"JndiLookup.class",` +
	`"vulnerabilities":[{"id":"CVE-2021-44228","aliases":[],"status":"affected"}],"evidence":{"method":"fix-commit","kind":"x"}}]}`

func filesPage(next string, rows ...string) string {
	cursor := ""
	if next != "" {
		cursor = fmt.Sprintf(`,"next_cursor":%q`, next)
	}
	return fmt.Sprintf(`{"_meta":{"timestamp":"t","total_documents":%d,"tiers":["fix-commit"]%s},"data":[%s]}`,
		len(rows), cursor, strings.Join(rows, ","))
}

func TestFilesGet(t *testing.T) {
	t.Parallel()

	for name, args := range map[string][]string{
		"no lookup":                {},
		"--hash with --purl":       {"--hash", "a", "--purl", "pkg:npm/a@1"},
		"--limit with --hash":      {"--hash", "a", "--limit", "10"},
		"--all with --purl":        {"--purl", "pkg:npm/a@1", "--cve", "CVE-2021-44228", "--all"},
		"a bad --cve":              {"--cve", "log4shell"},
		"an unknown --algorithm":   {"--hash", "a", "--algorithm", "crc32"},
		"--all with --cursor":      {"--cve", "CVE-2021-44228", "--all", "--cursor", "x"},
		"a --limit below 0":        {"--cve", "CVE-2021-44228", "--limit", "-1"},
		"a positional hash":        {"abc"},
		"--cursor with --purl":     {"--purl", "pkg:npm/a@1", "--cursor", "x"},
		"--limit over 1000 by cve": {"--cve", "CVE-2021-44228", "--limit", "5000"},
	} {
		t.Run(name+" is refused without a request", func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, answer(`{}`))
			_, _, err := execute(t, filesGet(api.connect), output.ModeJSON, args...)
			require.Error(t, err)
			assert.Empty(t, api.requests())
		})
	}

	t.Run("--cve --all walks every page", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, func(r request) (int, string) {
			if strings.Contains(r.query, "cursor=p2") {
				return http.StatusOK, filesPage("", fileRecord)
			}
			return http.StatusOK, filesPage("p2", fileRecord)
		})
		stdout, stderr, err := execute(t, filesGet(api.connect), output.ModeJSON, "--cve", "CVE-2021-44228", "--tier", "all", "--all")
		require.NoError(t, err)
		got := api.requests()
		require.Len(t, got, 2)
		assert.Equal(t, "cve=CVE-2021-44228&tier=all", got[0].query)
		var records []json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(stdout), &records))
		assert.Len(t, records, 2)
		assert.Contains(t, stderr, "2 files across 2 pages")
	})

	t.Run("text output is a table of matches", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(filesPage("", fileRecord)))
		stdout, _, err := execute(t, filesGet(api.connect), output.ModeText, "--hash", "abc")
		require.NoError(t, err)
		for _, want := range []string{"abc", "log4j-core@2.14.1", "JndiLookup.class", "CVE-2021-44228", "fix-commit"} {
			assert.Contains(t, stdout, want)
		}
	})
}

func TestFilesBatch(t *testing.T) {
	t.Parallel()

	api := newFakeAPI(t, func(r request) (int, string) {
		var req struct {
			Hashes []string `json:"hashes"`
			Tier   string   `json:"tier"`
		}
		_ = json.Unmarshal([]byte(r.body), &req)
		return http.StatusOK, fmt.Sprintf(`{"_meta":{"timestamp":"t","total_documents":0,"total_submitted":%d,"matched":0,"unmatched":[],"tiers":[%q]},"data":[]}`,
			len(req.Hashes), req.Tier)
	})
	args := []string{"--tier", "all", "--full"}
	for i := range 1001 {
		args = append(args, fmt.Sprintf("h%d", i))
	}
	stdout, _, err := execute(t, filesBatch(api.connect), output.ModeJSON, args...)
	require.NoError(t, err)
	require.Len(t, api.requests(), 2)
	assert.Contains(t, api.requests()[1].body, `"hashes":["h1000"]`)
	assert.Contains(t, stdout, `"total_submitted": 1001`)
	assert.Contains(t, stdout, `"tiers": [`)
}

func TestDistinct(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{}, distinct(nil))
	assert.Equal(t, []string{"b", "a", "c"}, distinct([]string{"b", "a", "b", "c", "a"}))
	assert.Equal(t, []string{"ABCD", "pkg:npm/A@1", "pkg:npm/a@1"}, distinct([]string{"ABCD", "abcd", "pkg:npm/A@1", "pkg:npm/a@1"}), "hashes ignore case; purls keep it; the first is kept as submitted")
}

func TestPURLType(t *testing.T) {
	t.Parallel()

	for purl, want := range map[string]string{
		"pkg:npm/lodash@4.17.20":          "npm",
		"pkg:PyPI/requests":               "pypi",
		"pkg:deb/debian/openssl@3?arch=x": "deb",
		"pkg://maven/org.a/b@1":           "maven",
		"pkg:generic":                     "generic",
	} {
		assert.Equal(t, want, purlType(purl), purl)
	}
}

func TestChunks(t *testing.T) {
	t.Parallel()

	assert.Nil(t, chunks(nil, 2))
	assert.Equal(t, [][]string{{"a", "b"}, {"c"}}, chunks([]string{"a", "b", "c"}, 2))
	assert.Equal(t, [][]string{{"a", "b"}}, chunks([]string{"a", "b"}, 2))
}

func TestWalkPagesStopsOnACycle(t *testing.T) {
	t.Parallel()

	next := map[string]string{"start": "a", "a": "b", "b": "a"}
	fetched := 0
	pages, err := walkPages("start",
		func(p string) string { return next[p] },
		func(string) bool { return false },
		func(cursor string) (string, error) { fetched++; return cursor, nil })
	require.NoError(t, err)
	assert.Equal(t, []string{"start", "a", "b"}, pages)
	assert.Equal(t, 2, fetched)
}
