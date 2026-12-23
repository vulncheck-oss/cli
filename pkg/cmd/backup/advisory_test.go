package backup

import (
	"context"
	"errors"
	"io"
	"sort"
	"strings"
	"testing"

	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

func init() { i18n.Init() }

// v4 backups sit under `backup` so that everything bulk-download-shaped is
// discoverable in one place, and are named for the corpus rather than the API
// version: the v4 zip for a given name holds different data from the v3 one.
func TestBackupCommandStructure(t *testing.T) {
	var names []string
	for _, sub := range Command().Commands() {
		names = append(names, sub.Name())
	}
	sort.Strings(names)

	want := []string{"advisory", "download", "list", "url"}
	if len(names) != len(want) {
		t.Fatalf("subcommands = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Errorf("subcommands = %v, want %v", names, want)
			break
		}
	}
}

func TestBackupAdvisoryCommandStructure(t *testing.T) {
	cmd := advisoryCommand()

	if cmd.Use != "advisory <command>" {
		t.Errorf("Use = %q, want %q", cmd.Use, "advisory <command>")
	}

	var names []string
	for _, sub := range cmd.Commands() {
		names = append(names, sub.Name())
	}
	sort.Strings(names)

	want := []string{"download", "list", "url"}
	if len(names) != len(want) {
		t.Fatalf("subcommands = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Errorf("subcommands = %v, want %v", names, want)
			break
		}
	}
}

// The v3 subcommands take an <index>; the v4 ones take a <feed>. The wording is
// the only thing telling a user which corpus they are addressing, since most v4
// feed names are also v3 index names.
func TestBackupSubcommandsNameTheirArgument(t *testing.T) {
	uses := map[string]string{}
	for _, sub := range Command().Commands() {
		uses[sub.Name()] = sub.Use
	}
	for _, sub := range advisoryCommand().Commands() {
		uses["advisory "+sub.Name()] = sub.Use
	}

	cases := map[string]string{
		"url":               "url <index>",
		"download":          "download <index>",
		"advisory url":      "url <feed>",
		"advisory download": "download <feed>",
	}
	for name, want := range cases {
		if uses[name] != want {
			t.Errorf("%s: Use = %q, want %q", name, uses[name], want)
		}
	}
}

func TestBackupHelpDoesNotError(t *testing.T) {
	cmd := Command()
	if err := cmd.Help(); err != nil {
		t.Errorf("backup --help: %v", err)
	}
	for _, sub := range cmd.Commands() {
		if err := sub.Help(); err != nil {
			t.Errorf("backup %s --help: %v", sub.Name(), err)
		}
	}
}

// GET /v4/backup lists Package Intelligence backups, {eco}-packages, beside
// the advisory feeds. backup advisory keeps to the feeds.
func TestPackageBackup(t *testing.T) {
	cases := map[string]struct {
		eco string
		ok  bool
	}{
		"npm-packages":     {"npm", true},
		"redhat-packages":  {"redhat", true},
		"ghsa":             {"", false},
		"exploits-v3":      {"", false},
		"-packages":        {"", false},
		"packages":         {"", false},
		"npm-packages-old": {"", false},
	}
	for name, want := range cases {
		eco, ok := packageBackup(name)
		if ok != want.ok || (ok && eco != want.eco) {
			t.Errorf("packageBackup(%q) = %q, %v; want %q, %v", name, eco, ok, want.eco, want.ok)
		}
	}
}

func TestAdvisoryFeedsDropsPackageBackups(t *testing.T) {
	got := advisoryFeeds([]sdk.AdvisoryBackupMeta{
		{Name: "ghsa"},
		{Name: "npm-packages", Title: "npm packages (Package Intelligence)"},
		{Name: "epss"},
		{Name: "debian-packages"},
	})
	var names []string
	for _, b := range got {
		names = append(names, b.Name)
	}
	if strings.Join(names, ",") != "ghsa,epss" {
		t.Errorf("advisoryFeeds = %v, want [ghsa epss]", names)
	}

	if feeds := advisoryFeeds(nil); feeds == nil || len(feeds) != 0 {
		t.Errorf("advisoryFeeds(nil) = %#v, want an empty list, so --json prints []", feeds)
	}
}

func TestRefusePackageBackup(t *testing.T) {
	if err := refusePackageBackup("ghsa"); err != nil {
		t.Errorf("refusePackageBackup(ghsa) = %v, want nil", err)
	}

	err := refusePackageBackup("npm-packages")
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("refusePackageBackup(npm-packages) = %v, want an *errs.Error", err)
	}
	if e.Kind != errs.KindValidation {
		t.Errorf("Kind = %v, want validation", e.Kind)
	}
	if !strings.Contains(e.Hint, "vulncheck ecosystems backup npm") {
		t.Errorf("Hint = %q, want it to name vulncheck ecosystems backup npm", e.Hint)
	}
}

// url and download refuse a package backup before any request, and so before
// labelling it corpus v4-advisory.
func TestAdvisoryURLAndDownloadRefusePackageBackups(t *testing.T) {
	for _, sub := range []string{"url", "download"} {
		cmd := advisoryCommand()
		cmd.SetArgs([]string{sub, "npm-packages"})
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		ctx := output.WithContext(context.Background(), output.New(output.Options{Mode: output.ModeJSON, Stdout: io.Discard, Stderr: io.Discard}))
		err := cmd.ExecuteContext(ctx)
		var e *errs.Error
		if !errors.As(err, &e) || e.Kind != errs.KindValidation {
			t.Errorf("advisory %s npm-packages: err = %v, want a validation error", sub, err)
		}
	}
}
