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
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vulncheck-oss/cli/internal/output"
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

func TestEveryRouteHasACommand(t *testing.T) {
	t.Parallel()

	for _, path := range [][]string{
		{"ecosystems", "list"},
		{"ecosystems", "get"},
		{"ecosystems", "packages"},
		{"ecosystems", "backup"},
		{"vulnerabilities", "packages"},
		{"status"},
		{"openapi"},
	} {
		cmd, rest, err := Command().Find(path)
		require.NoError(t, err, path)
		assert.Empty(t, rest, path)
		assert.Equal(t, path[len(path)-1], cmd.Name(), path)
		assert.NotEmpty(t, cmd.Short, path)
	}
}

func TestEcosystemsList(t *testing.T) {
	t.Parallel()

	t.Run("--kind reaches the wire and stdout holds the catalog", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(`{"_meta":{"timestamp":"t","total_documents":1},"data":[{"id":"debian","kind":"os"}]}`))
		stdout, stderr, err := execute(t, ecosystemsList(api.connect), output.ModeJSON, "--kind", "os")
		require.NoError(t, err)
		assert.Equal(t, []request{{path: "/package-intel/v1/ecosystems", query: "kind=os"}}, api.requests())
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
		assert.Equal(t, "/package-intel/v1/ecosystems/a%2Fb", api.requests()[0].path)
	})
}

// browsePage is one /ecosystems/{eco}/packages page.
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
		assert.Equal(t, "/package-intel/v1/ecosystems/debian/packages", api.requests()[0].path)
		assert.Equal(t, "arch=amd64&cve=CVE-2023-0286&limit=5&name=openssl&release=12&updated_since=2026-12-01T00%3A00%3A00Z",
			api.requests()[0].query)
	})

	t.Run("--all walks past a truncated empty page and --full counts every row", func(t *testing.T) {
		t.Parallel()
		pages := map[string]string{
			"":   browsePage("p2", false, "a", "b"),
			"p2": browsePage("p3", true),
			"p3": browsePage("", false, "c"),
		}
		api := newFakeAPI(t, func(r request) (int, string) {
			cursor := strings.TrimPrefix(r.query, "cursor=")
			return http.StatusOK, pages[cursor]
		})
		stdout, stderr, err := execute(t, ecosystemsPackages(api.connect), output.ModeJSON, "npm", "--all", "--full")
		require.NoError(t, err)
		require.Len(t, api.requests(), 3)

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

func backupBody(parts ...string) string {
	return fmt.Sprintf(`{"_meta":{"timestamp":"t"},"data":{"ecosystem":"npm","generated_at":"2026-12-17T00:00:00Z","parts":[%s]}}`,
		strings.Join(parts, ","))
}

func part(name, filename, url, sha string) string {
	return fmt.Sprintf(`{"name":%q,"filename":%q,"url":%q,"url_expires":"x","sha256":%q,"date_added":"x"}`, name, filename, url, sha)
}

func TestEcosystemsBackup(t *testing.T) {
	t.Parallel()

	t.Run("downloads every part into --dir and checks each", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		api := newFakeAPI(t, answer(backupBody(
			part("records", "npm-records.jsonl.gz", "https://x/1", sum("one")),
			part("index", "nested/../npm-index.sqlite", "https://x/2", sum("two")),
		)))
		cmd := ecosystemsBackup(api.connect, fakeDownload(map[string]string{"https://x/1": "one", "https://x/2": "two"}))
		stdout, _, err := execute(t, cmd, output.ModeJSON, "npm", "--dir", dir)
		require.NoError(t, err)
		assert.Equal(t, "/package-intel/v1/ecosystems/npm/backup", api.requests()[0].path)

		for file, content := range map[string]string{"npm-records.jsonl.gz": "one", "npm-index.sqlite": "two"} {
			got, err := os.ReadFile(filepath.Join(dir, file))
			require.NoError(t, err, file)
			assert.Equal(t, content, string(got))
		}
		var summary struct {
			Complete bool
			Checked  bool
			Files    []struct{ File string }
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &summary))
		assert.True(t, summary.Complete)
		assert.True(t, summary.Checked)
		require.Len(t, summary.Files, 2)
		assert.Equal(t, filepath.Join(dir, "npm-index.sqlite"), summary.Files[1].File, "only the file name the API sent is kept")
	})

	t.Run("a part whose sha256 differs fails the command and keeps the file already there", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "npm.gz"), []byte("earlier"), 0o600))
		api := newFakeAPI(t, answer(backupBody(part("records", "npm.gz", "https://x/1", sum("expected")))))
		cmd := ecosystemsBackup(api.connect, fakeDownload(map[string]string{"https://x/1": "tampered"}))
		_, _, err := execute(t, cmd, output.ModeJSON, "npm", "--dir", dir)
		require.ErrorContains(t, err, "is unchanged")
		got, err := os.ReadFile(filepath.Join(dir, "npm.gz"))
		require.NoError(t, err)
		assert.Equal(t, "earlier", string(got))
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Len(t, entries, 1, "no temporary file is left")
	})

	t.Run("a backup with no parts fails", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(backupBody()))
		_, _, err := execute(t, ecosystemsBackup(api.connect, fakeDownload(nil)), output.ModeJSON, "npm", "--dir", t.TempDir())
		require.ErrorContains(t, err, "no parts")
	})

	t.Run("two parts whose names differ in case alone fail before any download", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(backupBody(
			part("a", "Data.gz", "https://x/1", sum("one")),
			part("b", "data.gz", "https://x/2", sum("two")),
		)))
		cmd := ecosystemsBackup(api.connect, func(context.Context, *output.Renderer, string, string) error {
			t.Error("downloaded a colliding part")
			return nil
		})
		_, _, err := execute(t, cmd, output.ModeJSON, "npm", "--dir", t.TempDir())
		require.ErrorContains(t, err, "two backup parts named")
	})

	t.Run("two parts with one file name fail before any download", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(backupBody(
			part("a", "a/data.gz", "https://x/1", sum("one")),
			part("b", "b/data.gz", "https://x/2", sum("two")),
		)))
		cmd := ecosystemsBackup(api.connect, func(context.Context, *output.Renderer, string, string) error {
			t.Error("downloaded a colliding part")
			return nil
		})
		_, _, err := execute(t, cmd, output.ModeJSON, "npm", "--dir", t.TempDir())
		require.ErrorContains(t, err, "two backup parts named data.gz")
	})

	t.Run("a link at the target is replaced, not written through", func(t *testing.T) {
		t.Parallel()
		dir, outside := t.TempDir(), filepath.Join(t.TempDir(), "outside")
		require.NoError(t, os.WriteFile(outside, []byte("keep"), 0o600))
		require.NoError(t, os.Symlink(outside, filepath.Join(dir, "npm.gz")))
		api := newFakeAPI(t, answer(backupBody(part("records", "npm.gz", "https://x/1", sum("one")))))
		_, _, err := execute(t, ecosystemsBackup(api.connect, fakeDownload(map[string]string{"https://x/1": "one"})), output.ModeJSON, "npm", "--dir", dir)
		require.NoError(t, err)
		got, err := os.ReadFile(outside)
		require.NoError(t, err)
		assert.Equal(t, "keep", string(got))
		info, err := os.Lstat(filepath.Join(dir, "npm.gz"))
		require.NoError(t, err)
		assert.True(t, info.Mode().IsRegular())
	})

	t.Run("text mode keeps stdout empty and says when a part was not checked", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(backupBody(part("records", "npm.gz", "https://x/1", ""))))
		stdout, stderr, err := execute(t, ecosystemsBackup(api.connect, fakeDownload(map[string]string{"https://x/1": "one"})), output.ModeText, "npm", "--dir", t.TempDir())
		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "was not checked")
		assert.NotContains(t, stderr, "Downloaded and checked")
	})

	t.Run("--urls prints the backup without downloading", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(backupBody(part("records", "npm.gz", "https://x/1", sum("one")))))
		cmd := ecosystemsBackup(api.connect, func(context.Context, *output.Renderer, string, string) error {
			t.Error("downloaded with --urls")
			return nil
		})
		stdout, _, err := execute(t, cmd, output.ModeJSON, "npm", "--urls")
		require.NoError(t, err)
		assert.Contains(t, stdout, `"url": "https://x/1"`)
	})
}

func TestStatus(t *testing.T) {
	t.Parallel()

	t.Run("a product that is down prints its body and warns", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, func(request) (int, string) {
			return http.StatusServiceUnavailable, `{"_meta":{"timestamp":"t"},"data":{"status":"down","degraded_by":["npm"],"datasets":[]}}`
		})
		stdout, stderr, err := execute(t, status(api.connect), output.ModeJSON)
		require.NoError(t, err)
		assert.Contains(t, stdout, `"status": "down"`)
		assert.Contains(t, stderr, "Package Intelligence is down: npm")
	})

	t.Run("openapi prints the document", func(t *testing.T) {
		t.Parallel()
		api := newFakeAPI(t, answer(`{"openapi":"3.1.0"}`))
		stdout, _, err := execute(t, openAPI(api.connect), output.ModeText)
		require.NoError(t, err)
		assert.JSONEq(t, `{"openapi":"3.1.0"}`, stdout)
		assert.Equal(t, "/package-intel/v1/openapi.json", api.requests()[0].path)
	})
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

func TestPartFile(t *testing.T) {
	t.Parallel()

	got, err := partFile("dir", "../../etc/passwd")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("dir", "passwd"), got)

	for _, bad := range []string{"", ".", ".."} {
		_, err := partFile("dir", bad)
		assert.Error(t, err, bad)
	}
}
