package packageintel

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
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
