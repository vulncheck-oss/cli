package packageintel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

func init() { i18n.Init() }

const (
	log4jRow = `{"purl":"pkg:maven/org.apache.logging.log4j/log4j-core","ecosystem":"maven","kind":"language",` +
		`"name":"log4j-core","namespace":"org.apache.logging.log4j","status":"affected","fixed_version":null,"affected_range":null,"remediations":[],"source":"ghsa","inherited_from":null}`
	debRow = `{"purl":"pkg:deb/debian/apache-log4j2","ecosystem":"debian","kind":"os",` +
		`"name":"apache-log4j2","namespace":"debian","status":"affected","fixed_version":null,"affected_range":null,"remediations":[],"source":"ghsa","inherited_from":null}`
	coverage = `[{"ecosystem":"maven","covered":true,"source_packages":1},` +
		`{"ecosystem":"debian","covered":true,"source_packages":1},` +
		`{"ecosystem":"vcpkg","covered":false,"source_packages":null}]`
)

// page is one response body: rows, the next cursor (or null) and the coverage.
func page(next string, rows ...string) string {
	cursor := "null"
	if next != "" {
		cursor = fmt.Sprintf("%q", next)
	}
	return fmt.Sprintf(`{"_benchmark":0.5,"_meta":{"timestamp":"2026-12-08T00:00:00Z","query":{"id":"CVE-2021-44228","binary":false},`+
		`"total_documents":%d,"next_cursor":%s,"coverage":%s},"data":[%s]}`,
		len(rows), cursor, coverage, strings.Join(rows, ","))
}

// run executes `vulnerabilities packages <args>` against a fake API and returns stdout and
// stderr. The fake is reached through the command's connector, so no
// process-wide state changes and tests run in parallel.
func run(t *testing.T, handler http.HandlerFunc, args ...string) (string, string, error) {
	t.Helper()
	return runWith(t, output.Options{Mode: output.ModeJSON}, handler, args...)
}

// runWith is run with the renderer's options, such as text mode or quiet.
func runWith(t *testing.T, opts output.Options, handler http.HandlerFunc, args ...string) (string, string, error) {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	var stdout, stderr bytes.Buffer
	opts.Stdout, opts.Stderr = &stdout, &stderr
	renderer := output.New(opts)

	cmd := vulnerabilityPackages(func(ctx context.Context) *sdk.Client {
		return sdk.Connect(srv.URL, "vulncheck_test_token").WithContext(ctx)
	})
	cmd.SetArgs(args)
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	err := cmd.ExecuteContext(output.WithContext(context.Background(), renderer))
	return stdout.String(), stderr.String(), err
}

// queries records every query string the fake API receives, in order.
type queries struct {
	mu  sync.Mutex
	got []string
}

func (q *queries) add(r *http.Request) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.got = append(q.got, r.URL.RawQuery)
}

func TestCommandStructure(t *testing.T) {
	t.Parallel()

	var names []string
	for _, cmd := range Commands() {
		names = append(names, cmd.Name())
		assert.Equal(t, GroupID, cmd.GroupID, cmd.Name())
		assert.Empty(t, cmd.Aliases, cmd.Name())
		assert.False(t, cmd.Hidden, cmd.Name())
	}
	assert.Equal(t, []string{"ecosystems", "packages", "files", "vulnerabilities"}, names)

	sub, rest, err := root().Find([]string{"vulnerabilities", "packages"})
	require.NoError(t, err)
	assert.Empty(t, rest)
	assert.Equal(t, "packages", sub.Name())
	assert.Equal(t, "vulnerabilities", sub.Parent().Name())
	assert.Empty(t, sub.Aliases)
	assert.NotEmpty(t, sub.Short)
	assert.NotEmpty(t, sub.Example)
}

// --release and --binary only ever change distro rows. The help says so,
// or a language-ecosystem user reads an unchanged result as a bug.
func TestDistroOnlyFlagsSayDistrosOnly(t *testing.T) {
	t.Parallel()

	cmd := vulnerabilityPackages(connect)
	for _, name := range []string{"release", "binary"} {
		flag := cmd.Flags().Lookup(name)
		require.NotNil(t, flag, name)
		assert.Contains(t, flag.Usage, "distros only", name)
	}
}

func TestArgs(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		args    []string
		wantErr bool
	}{
		"no CVE":           {nil, true},
		"one CVE":          {[]string{"CVE-2021-44228"}, false},
		"two CVEs":         {[]string{"CVE-2021-44228", "CVE-2023-0286"}, true},
		"three values":     {[]string{"a", "b", "c"}, true},
		"a lower-case CVE": {[]string{"cve-2021-44228"}, false},
		"a five-digit CVE": {[]string{"CVE-2024-12345"}, false},
		"a GHSA id":        {[]string{"GHSA-jfh8-c2jp-5v3q"}, true},
		"an empty id":      {[]string{""}, true},
		"a dot id":         {[]string{"."}, true},
		"a dot-dot id":     {[]string{".."}, true},
		"a path":           {[]string{"CVE-2021-44228/../x"}, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cmd := vulnerabilityPackages(connect)
			err := cmd.Args(cmd, tt.args)
			if !tt.wantErr {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, errs.KindValidation, errs.Classify(err).Kind)
		})
	}
}

func TestFlagsReachTheWire(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		args      []string
		wantQuery string
	}{
		"no flags send nothing": {
			nil, "",
		},
		"ecosystems repeated and comma-separated are joined": {
			[]string{"--ecosystem", "maven,pypi", "--ecosystem", "debian"}, "ecosystem=maven%2Cpypi%2Cdebian",
		},
		"status, limit and cursor are sent unchanged": {
			[]string{"--status", "all", "--limit", "5", "--cursor", "abc"}, "cursor=abc&limit=5&status=all",
		},
		"binary and release are sent as binary and release": {
			[]string{"--ecosystem", "debian", "--release", "12", "--binary"}, "binary=true&ecosystem=debian&release=12",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var gotPath, gotQuery string
			_, _, err := run(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
				_, _ = fmt.Fprint(w, page("", log4jRow))
			}, append([]string{"CVE-2021-44228"}, tt.args...)...)
			require.NoError(t, err)
			assert.Equal(t, "/v4/package/vulnerability/CVE-2021-44228", gotPath)
			assert.Equal(t, tt.wantQuery, gotQuery)
		})
	}
}

func TestOutput(t *testing.T) {
	t.Parallel()

	t.Run("stdout holds only the rows; stderr the count, cursor and coverage", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, err := run(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, page("tok123", log4jRow, debRow))
		}, "CVE-2021-44228")
		require.NoError(t, err)

		assert.JSONEq(t, "["+log4jRow+","+debRow+"]", stdout)
		assert.Contains(t, stderr, "2 packages")
		assert.Contains(t, stderr, "Next page: --cursor tok123")
		assert.Contains(t, stderr, "Coverage: 2 of 3 ecosystems covered")
		assert.Contains(t, stderr, "Not covered: vcpkg")
	})

	t.Run("text mode keeps the status lines off stdout", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, err := runWith(t, output.Options{Mode: output.ModeText}, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, page("tok123", log4jRow))
		}, "CVE-2021-44228")
		require.NoError(t, err)
		assert.JSONEq(t, "["+log4jRow+"]", stdout)
		assert.Contains(t, stderr, "1 packages")
	})

	t.Run("quiet still warns about ecosystems not covered", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, err := runWith(t, output.Options{Mode: output.ModeJSON, Quiet: true}, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, page("", log4jRow))
		}, "CVE-2021-44228")
		require.NoError(t, err)
		assert.JSONEq(t, "["+log4jRow+"]", stdout)
		assert.NotContains(t, stderr, "1 packages")
		assert.Contains(t, stderr, "Not covered: vcpkg")
	})

	t.Run("--full puts the whole response on stdout", func(t *testing.T) {
		t.Parallel()
		body := page("tok123", log4jRow)
		stdout, _, err := run(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, body)
		}, "CVE-2021-44228", "--full")
		require.NoError(t, err)
		assert.JSONEq(t, body, stdout)
	})

	t.Run("an empty page is an empty array", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, err := run(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, page(""))
		}, "CVE-2021-44228")
		require.NoError(t, err)
		assert.JSONEq(t, "[]", stdout)
		assert.Contains(t, stderr, "0 packages")
		assert.NotContains(t, stderr, "Next page")
	})
}

func TestAll(t *testing.T) {
	t.Parallel()

	t.Run("walks every page and emits one array", func(t *testing.T) {
		t.Parallel()
		var q queries
		stdout, stderr, err := run(t, func(w http.ResponseWriter, r *http.Request) {
			q.add(r)
			if r.URL.Query().Get("cursor") == "" {
				_, _ = fmt.Fprint(w, page("p2", log4jRow))
				return
			}
			_, _ = fmt.Fprint(w, page("", debRow))
		}, "CVE-2021-44228", "--all", "--ecosystem", "maven,debian")
		require.NoError(t, err)

		assert.JSONEq(t, "["+log4jRow+","+debRow+"]", stdout)
		assert.Equal(t, []string{"ecosystem=maven%2Cdebian", "cursor=p2&ecosystem=maven%2Cdebian"}, q.got,
			"every page keeps the filters")
		assert.Contains(t, stderr, "2 packages across 2 pages")
		assert.NotContains(t, stderr, "Next page")
	})

	t.Run("--full keeps the envelope, with every row and the last page's _meta", func(t *testing.T) {
		t.Parallel()
		stdout, _, err := run(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") == "" {
				_, _ = fmt.Fprint(w, page("p2", log4jRow))
				return
			}
			_, _ = fmt.Fprint(w, page("", debRow))
		}, "CVE-2021-44228", "--all", "--full")
		require.NoError(t, err)

		want := strings.Replace(page("", debRow), `"data":[`+debRow+`]`, `"data":[`+log4jRow+","+debRow+`]`, 1)
		want = strings.Replace(want, `"total_documents":1`, `"total_documents":2`, 1)
		assert.JSONEq(t, want, stdout)
	})

	// Each bad shape keeps every row it was sent, asks for no cursor twice, and
	// warns that the walk stopped with a cursor left.
	stops := map[string]struct {
		handler  http.HandlerFunc
		requests int
	}{
		"a page that hands back its own cursor": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("cursor") == "" {
					_, _ = fmt.Fprint(w, page("s", log4jRow))
					return
				}
				_, _ = fmt.Fprint(w, page("s", debRow))
			},
			requests: 2,
		},
		"cursors that cycle": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Query().Get("cursor") {
				case "":
					_, _ = fmt.Fprint(w, page("a", log4jRow))
				case "a":
					_, _ = fmt.Fprint(w, page("b", debRow))
				default:
					_, _ = fmt.Fprint(w, page("a", `{"purl":"pkg:npm/cycle","ecosystem":"npm","kind":"language","status":"affected"}`))
				}
			},
			requests: 3,
		},
		"an empty page with a cursor": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Query().Get("cursor") {
				case "":
					_, _ = fmt.Fprint(w, page("p2", log4jRow))
				case "p2":
					_, _ = fmt.Fprint(w, page("p3", debRow))
				default:
					_, _ = fmt.Fprint(w, page("p4"))
				}
			},
			requests: 3,
		},
	}
	for name, tt := range stops {
		t.Run("stops on "+name, func(t *testing.T) {
			t.Parallel()
			var q queries
			stdout, stderr, err := run(t, func(w http.ResponseWriter, r *http.Request) {
				q.add(r)
				tt.handler(w, r)
			}, "CVE-2021-44228", "--all")
			require.NoError(t, err)
			assert.Len(t, q.got, tt.requests)
			assert.Equal(t, 1, strings.Count(stdout, "pkg:maven/org.apache.logging.log4j/log4j-core"))
			assert.Equal(t, 1, strings.Count(stdout, "pkg:deb/debian/apache-log4j2"))
			assert.Contains(t, stderr, "Stopped early")
		})
	}

	t.Run("a finished walk does not warn", func(t *testing.T) {
		t.Parallel()
		_, stderr, err := run(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") == "" {
				_, _ = fmt.Fprint(w, page("p2", log4jRow))
				return
			}
			_, _ = fmt.Fprint(w, page("", debRow))
		}, "CVE-2021-44228", "--all")
		require.NoError(t, err)
		assert.NotContains(t, stderr, "Stopped early")
	})

	t.Run("cannot be combined with --cursor", func(t *testing.T) {
		t.Parallel()
		called := false
		_, _, err := run(t, func(http.ResponseWriter, *http.Request) { called = true },
			"CVE-2021-44228", "--all", "--cursor", "abc")
		require.ErrorContains(t, err, "[all cursor] were all set")
		assert.False(t, called, "a rejected flag combination makes no request")
	})
}

func TestErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		status   int
		body     string
		wantKind errs.Kind
		wantHint bool
	}{
		"402 role_required says the entitlement is missing": {
			http.StatusPaymentRequired,
			`{"error":true,"errors":["the Package Intelligence role is required"],"code":"role_required"}`,
			errs.KindAuthInvalid, true,
		},
		"402 without the code carries the entitlement hint": {
			http.StatusPaymentRequired,
			`{"error":true,"errors":["payment required"]}`,
			errs.KindAuthInvalid, true,
		},
		"422 id_invalid is a bad request": {
			http.StatusUnprocessableEntity,
			`{"error":true,"errors":["\"GHSA-x\" is not a CVE id"],"code":"id_invalid"}`,
			errs.KindBadRequest, false,
		},
		"400 query_invalid is a bad request": {
			http.StatusBadRequest,
			`{"error":true,"errors":["release \"bookworm\": want one of 11, 12, 13"],"code":"query_invalid"}`,
			errs.KindBadRequest, false,
		},
		"404 not_found is not found": {
			http.StatusNotFound,
			`{"error":true,"errors":["no vulnerability CVE-1999-0001"],"code":"not_found"}`,
			errs.KindNotFound, false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, _, err := run(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = fmt.Fprint(w, tt.body)
			}, "CVE-2021-44228")
			require.Error(t, err)

			classified := errs.Classify(err)
			assert.Equal(t, tt.wantKind, classified.Kind)
			assert.Equal(t, tt.status, classified.HTTPStatus)
			if tt.wantHint {
				assert.Equal(t, i18n.C.PackageIntelHintRoleRequired, classified.Hint)
			} else {
				assert.Empty(t, classified.Hint)
			}
		})
	}

	t.Run("a role_required on a later page keeps the hint", func(t *testing.T) {
		t.Parallel()
		_, _, err := run(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") == "" {
				_, _ = fmt.Fprint(w, page("p2", log4jRow))
				return
			}
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = fmt.Fprint(w, `{"error":true,"errors":["role required"],"code":"role_required"}`)
		}, "CVE-2021-44228", "--all")
		require.Error(t, err)
		assert.Equal(t, i18n.C.PackageIntelHintRoleRequired, errs.Classify(err).Hint)
	})
}

func TestInputs(t *testing.T) {
	t.Parallel()

	t.Run("ecosystems and entitlements are trimmed", func(t *testing.T) {
		t.Parallel()
		var q queries
		_, _, err := run(t, func(w http.ResponseWriter, r *http.Request) {
			q.add(r)
			_, _ = fmt.Fprint(w, page("", log4jRow))
		}, "CVE-2021-44228", "--ecosystem", "maven, pypi", "--entitlements", " ubuntu-pro ,freexian-elts")
		require.NoError(t, err)
		assert.Equal(t, []string{"ecosystem=maven%2Cpypi&entitlements=ubuntu-pro%2Cfreexian-elts"}, q.got)
	})

	for _, limit := range []string{"-1", "1001"} {
		t.Run("--limit "+limit+" is refused without a request", func(t *testing.T) {
			t.Parallel()
			called := false
			_, _, err := run(t, func(http.ResponseWriter, *http.Request) { called = true },
				"CVE-2021-44228", "--limit", limit)
			require.Error(t, err)
			assert.Equal(t, errs.KindValidation, errs.Classify(err).Kind)
			assert.False(t, called)
		})
	}
}

// The output is the server's JSON, not the SDK's re-encoding: a field the
// SDK does not model and an explicit null reach stdout unchanged.
func TestOutputPassesTheResponseThrough(t *testing.T) {
	t.Parallel()

	row := `{"purl":"pkg:npm/a","ecosystem":"npm","kind":"language","status":"affected","fixed_version":null,` +
		`"remediations":[{"category":"vendor_fix","version":"2","advisory":null}],"new_field":{"x":1}}`
	body := `{"_benchmark":0.5,"_new_top":true,"_meta":{"timestamp":"t","query":{"id":"CVE-2021-44228","new_query":1},` +
		`"total_documents":1,"next_cursor":null,"coverage":[],"new_meta":"m"},"data":[` + row + `]}`

	t.Run("rows", func(t *testing.T) {
		t.Parallel()
		stdout, _, err := run(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, body) }, "CVE-2021-44228")
		require.NoError(t, err)
		assert.JSONEq(t, "["+row+"]", stdout)
	})

	t.Run("--full", func(t *testing.T) {
		t.Parallel()
		stdout, _, err := run(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, body) }, "CVE-2021-44228", "--full")
		require.NoError(t, err)
		assert.JSONEq(t, body, stdout)
	})

	t.Run("--all --full keeps the last page's fields and counts every row", func(t *testing.T) {
		t.Parallel()
		first := `{"_meta":{"total_documents":1,"next_cursor":"p2","coverage":[]},"data":[` + row + `]}`
		stdout, _, err := run(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") == "p2" {
				_, _ = fmt.Fprint(w, body)
				return
			}
			_, _ = fmt.Fprint(w, first)
		}, "CVE-2021-44228", "--all", "--full")
		require.NoError(t, err)
		want := strings.Replace(strings.Replace(body, `"total_documents":1`, `"total_documents":2`, 1), `"data":[`+row+`]`, `"data":[`+row+`,`+row+`]`, 1)
		assert.JSONEq(t, want, stdout)
	})
}

func TestRawEnvelopeOnANullMeta(t *testing.T) {
	t.Parallel()

	got, err := rawEnvelope(json.RawMessage(`{"_meta":null,"data":[1]}`), []json.RawMessage{json.RawMessage(`1`)}, nil)
	require.NoError(t, err)
	out, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, `{"_meta":{"total_documents":1},"data":[1]}`, string(out))
}
