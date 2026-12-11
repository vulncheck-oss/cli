package root

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/i18n"
)

func Test_AuthCommand(t *testing.T) {
	actual, root := setRootActual("auth")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.AuthShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.AuthShort, actual.String())
	}
}

func Test_AuthStatusCommand(t *testing.T) {
	actual, root := setRootActual("auth", "status", "--help")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.AuthStatusShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.AuthStatusShort, actual.String())
	}

}

func Test_AuthLoginCommand(t *testing.T) {
	actual, root := setRootActual("auth", "login", "--help")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.AuthLoginShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.AuthLoginShort, actual.String())
	}
}

func Test_AuthLogoutCommand(t *testing.T) {
	actual, root := setRootActual("auth", "logout", "--help")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.AuthLogoutShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.AuthLogoutShort, actual.String())
	}

}

func Test_IndicesCommand(t *testing.T) {
	actual, root := setRootActual("indices")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.IndicesShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.IndicesShort, actual.String())
	}
}

func Test_IndexCommand(t *testing.T) {
	actual, root := setRootActual("index")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.IndexShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.IndexShort, actual.String())
	}
}

func Test_BackupCommand(t *testing.T) {
	actual, root := setRootActual("backup")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.BackupShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.BackupShort, actual.String())
	}
}

func Test_CpeCommand(t *testing.T) {
	actual, root := setRootActual("cpe", "--help")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.CpeShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.CpeShort, actual.String())
	}
}

func Test_PurlCommand(t *testing.T) {
	actual, root := setRootActual("purl", "--help")
	if err := root.Execute(); err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	if strings.HasPrefix(i18n.C.PurlShort, actual.String()) {
		t.Errorf("expected %s but got %s", i18n.C.PurlShort, actual.String())
	}
}

// Every spelling of `packages affected-by` reaches the same command. The
// group is hidden from help until the docs ship; the subcommand is not, so
// `packages --help` still lists it.
func Test_PackagesAffectedByCommand(t *testing.T) {
	t.Parallel()

	root := NewCmdRoot()
	spellings := map[string][]string{
		"canonical":    {"packages", "affected-by"},
		"group alias":  {"pkgs", "affected-by"},
		"both aliases": {"pkgs", "affected"},
	}
	for name, args := range spellings {
		cmd, rest, err := root.Find(args)
		require.NoError(t, err, name)
		assert.Empty(t, rest, name)
		assert.Equal(t, "affected-by", cmd.Name(), name)
		assert.Equal(t, i18n.C.PackagesAffectedByShort, cmd.Short, name)
		assert.False(t, cmd.Hidden, name)
		assert.True(t, cmd.Parent().Hidden, name)
	}
}

func setRootActual(args ...string) (*bytes.Buffer, *cobra.Command) {
	actual := new(bytes.Buffer)
	root := NewCmdRoot()
	root.SetOut(actual)
	root.SetErr(actual)
	var argsArray []string
	argsArray = append(argsArray, args...)
	root.SetArgs(argsArray)
	return actual, root
}

// Test_VersionFlag checks that `vulncheck --version` prints exactly what
// `vulncheck version` does, in both output modes, and needs no token.
func Test_VersionFlag(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv(config.EnvToken, "")
	t.Setenv(config.EnvTokenAPI, "")

	for _, mode := range [][]string{nil, {"--json"}} {
		want := runCapturingStdout(t, append([]string{"version"}, mode...)...)
		got := runCapturingStdout(t, append([]string{"--version"}, mode...)...)
		if want == "" || got != want {
			t.Errorf("--version %v: got %q, want %q", mode, got, want)
		}
	}
}

// runCapturingStdout runs the root command with args and returns what it
// wrote to stdout, which the renderer writes to directly.
func runCapturingStdout(t *testing.T, args ...string) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()

	_, root := setRootActual(args...)
	runErr := root.Execute()
	_ = w.Close()
	out, _ := io.ReadAll(r)
	if runErr != nil {
		t.Fatalf("%v: %v", args, runErr)
	}
	return string(out)
}
