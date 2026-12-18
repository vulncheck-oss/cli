package packageintel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

// ecosystems is the group for the /ecosystems routes.
func ecosystems(connect connector, download downloader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ecosystems <command>",
		Short: i18n.C.PackageIntelEcosystemsShort,
	}
	cmd.AddCommand(
		ecosystemsList(connect),
		ecosystemsGet(connect),
		ecosystemsPackages(connect),
		ecosystemsBackup(connect, download),
	)
	return cmd
}

// ecosystemsList is GET /ecosystems.
func ecosystemsList(connect connector) *cobra.Command {
	var kind string
	cmd := &cobra.Command{
		Use:   "list",
		Short: i18n.C.PackageIntelEcosystemsListShort,
		Example: heredoc.Doc(`
			$ vulncheck package-intel ecosystems list
			$ vulncheck package-intel ecosystems list --kind os
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkOneOf("--kind", kind, string(pkgintel.EcosystemKindLanguage), string(pkgintel.EcosystemKindOS)); err != nil {
				return err
			}
			ctx := cmd.Context()
			response, err := pkgintel.New(connect(ctx)).ListEcosystems(ctx, pkgintel.EcosystemKind(kind))
			if err != nil {
				return withHint(err)
			}
			rows, err := rawRows(response.Raw)
			if err != nil {
				return err
			}
			r := output.FromCmd(cmd)
			note(r, i18n.C.PackageIntelEcosystemsFound, len(rows))
			return r.JSON(rows)
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "", i18n.C.PackageIntelFlagKind)
	return cmd
}

// ecosystemsGet is GET /ecosystems/{eco}.
func ecosystemsGet(connect connector) *cobra.Command {
	return &cobra.Command{
		Use:     "get <ecosystem>",
		Short:   i18n.C.PackageIntelEcosystemsGetShort,
		Example: "  $ vulncheck package-intel ecosystems get debian",
		Args:    oneArg("ecosystem id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := pathID("an ecosystem id such as debian", args[0]); err != nil {
				return err
			}
			ctx := cmd.Context()
			response, err := pkgintel.New(connect(ctx)).GetEcosystem(ctx, args[0])
			if err != nil {
				return withHint(err)
			}
			return emitData(cmd, response.Raw)
		},
	}
}

type browseOptions struct {
	params pkgintel.BrowsePackagesParams
	all    bool
	full   bool
}

func (o *browseOptions) validate() error {
	return firstErr(
		checkLimit(o.params.Limit),
		checkCVE("--cve", o.params.CVE),
		checkTime("--updated-since", o.params.UpdatedSince),
	)
}

// ecosystemsPackages is GET /ecosystems/{eco}/packages.
func ecosystemsPackages(connect connector) *cobra.Command {
	opts := &browseOptions{}
	cmd := &cobra.Command{
		Use:   "packages <ecosystem>",
		Short: i18n.C.PackageIntelEcosystemsPackagesShort,
		Example: heredoc.Doc(`
			$ vulncheck package-intel ecosystems packages npm --name lodash
			$ vulncheck package-intel ecosystems packages debian --release 12 --cve CVE-2023-0286 --all
		`),
		Args: oneArg("ecosystem id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := pathID("an ecosystem id such as debian", args[0]); err != nil {
				return err
			}
			if err := opts.validate(); err != nil {
				return err
			}
			return runBrowse(cmd, connect, args[0], opts)
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.params.Name, "name", "", i18n.C.PackageIntelFlagName)
	f.StringVar(&opts.params.Namespace, "namespace", "", i18n.C.PackageIntelFlagNamespace)
	f.StringVar(&opts.params.CVE, "cve", "", i18n.C.PackageIntelFlagBrowseCVE)
	f.StringVar(&opts.params.Release, "release", "", i18n.C.PackageIntelFlagRelease)
	f.StringVar(&opts.params.Arch, "arch", "", i18n.C.PackageIntelFlagArch)
	f.StringVar(&opts.params.UpdatedSince, "updated-since", "", i18n.C.PackageIntelFlagUpdatedSince)
	f.IntVar(&opts.params.Limit, "limit", 0, i18n.C.PackageIntelFlagLimit)
	f.StringVar(&opts.params.Cursor, "cursor", "", i18n.C.PackageIntelFlagCursor)
	f.BoolVar(&opts.all, "all", false, i18n.C.PackageIntelFlagAll)
	f.BoolVarP(&opts.full, "full", "f", false, i18n.C.PackageIntelFlagFullResponse)
	cmd.MarkFlagsMutuallyExclusive("all", "cursor")
	return cmd
}

func runBrowse(cmd *cobra.Command, connect connector, eco string, opts *browseOptions) error {
	r := output.FromCmd(cmd)
	ctx := cmd.Context()
	client := pkgintel.New(connect(ctx))
	first, err := client.BrowsePackages(ctx, eco, opts.params)
	if err != nil {
		return withHint(err)
	}

	pages := []*pkgintel.BrowsePageResponse{first}
	if opts.all {
		params := opts.params
		pages, err = walkPages(first,
			func(p *pkgintel.BrowsePageResponse) string { return p.Meta.NextCursor },
			// A truncated page may hold no rows and still have more after it.
			func(p *pkgintel.BrowsePageResponse) bool { return len(p.Data) == 0 && !p.Meta.Truncated },
			func(cursor string) (*pkgintel.BrowsePageResponse, error) {
				params.Cursor = cursor
				return client.BrowsePackages(ctx, eco, params)
			})
		if err != nil {
			return withHint(err)
		}
	}

	last := pages[len(pages)-1]
	bodies := make([]json.RawMessage, 0, len(pages))
	for _, p := range pages {
		bodies = append(bodies, p.Raw)
	}
	return emitRows(r, bodies, last.Raw, len(pages), last.Meta.NextCursor, opts.all, opts.full,
		i18n.C.PackageIntelFound, i18n.C.PackageIntelFoundAll)
}

// downloader fetches url into file. Commands take it as a parameter so tests
// download without the network.
type downloader func(ctx context.Context, r *output.Renderer, url, file string) error

// download reports progress on stderr. It honours ctx and returns every
// failure, so a cut-short part never reaches the sha256 check as a whole one.
func download(ctx context.Context, r *output.Renderer, url, file string) error {
	return ui.DownloadHeadless(ctx, url, file, r.Stderr())
}

type backupOptions struct {
	dir  string
	urls bool
}

// ecosystemsBackup is GET /ecosystems/{eco}/backup, then a download of every
// part.
func ecosystemsBackup(connect connector, download downloader) *cobra.Command {
	opts := &backupOptions{}
	cmd := &cobra.Command{
		Use:   "backup <ecosystem>",
		Short: i18n.C.PackageIntelEcosystemsBackupShort,
		Long:  i18n.C.PackageIntelEcosystemsBackupLong,
		Example: heredoc.Doc(`
			$ vulncheck package-intel ecosystems backup npm
			$ vulncheck package-intel ecosystems backup debian --dir ./data
			$ vulncheck package-intel ecosystems backup pypi --urls
		`),
		Args: oneArg("ecosystem id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := pathID("an ecosystem id such as debian", args[0]); err != nil {
				return err
			}
			ctx := cmd.Context()
			response, err := pkgintel.New(connect(ctx)).GetEcosystemBackup(ctx, args[0])
			if err != nil {
				return withHint(err)
			}
			if opts.urls {
				return emitData(cmd, response.Raw)
			}
			r := output.FromCmd(cmd)
			return downloadBackup(ctx, r, download, response.Data, opts.dir)
		},
	}
	cmd.Flags().StringVar(&opts.dir, "dir", ".", i18n.C.PackageIntelFlagDir)
	cmd.Flags().BoolVar(&opts.urls, "urls", false, i18n.C.PackageIntelFlagURLs)
	return cmd
}

// backupFile is one downloaded part, as the JSON output reports it.
type backupFile struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// downloadBackup downloads every part of backup into dir and checks each
// against its sha256.
func downloadBackup(ctx context.Context, r *output.Renderer, download downloader, backup pkgintel.Backup, dir string) error {
	note(r, i18n.C.PackageIntelBackupInfo, backup.Ecosystem, len(backup.Parts), backup.GeneratedAt)
	if len(backup.Parts) == 0 {
		return errs.New(errs.KindInternal, "the API sent a %s backup with no parts", backup.Ecosystem)
	}

	targets, err := partFiles(dir, backup.Parts)
	if err != nil {
		return err
	}
	files := make([]backupFile, 0, len(backup.Parts))
	checked := true
	for i, part := range backup.Parts {
		checked = checked && part.SHA256 != ""
		note(r, i18n.C.PackageIntelBackupFile, targets[i])
		if err := fetchPart(ctx, r, download, part, targets[i]); err != nil {
			return err
		}
		files = append(files, backupFile{Name: part.Name, File: targets[i], SHA256: part.SHA256})
	}

	if r.IsJSON() {
		return r.JSON(map[string]any{
			"ecosystem":    backup.Ecosystem,
			"generated_at": backup.GeneratedAt,
			"files":        files,
			"complete":     true,
			"checked":      checked,
		})
	}
	if checked {
		note(r, i18n.C.PackageIntelBackupComplete, len(files), dir)
	} else {
		note(r, i18n.C.PackageIntelBackupDownloaded, len(files), dir)
	}
	return nil
}

// partFile is where a part downloads to: its file name, without any
// directory the API sent, under dir.
func partFile(dir, filename string) (string, error) {
	base := filepath.Base(filename)
	switch base {
	case "", ".", "..", string(filepath.Separator):
		return "", errs.New(errs.KindInternal, "the API sent a backup part with no file name (%q)", filename)
	}
	return filepath.Join(dir, base), nil
}

// partFiles is where each part downloads to. Two parts with one file name
// would overwrite each other, so they fail before any download.
func partFiles(dir string, parts []pkgintel.BackupPart) ([]string, error) {
	files := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		file, err := partFile(dir, part.Filename)
		if err != nil {
			return nil, err
		}
		// Case-insensitive file systems hold A.gz and a.gz as one file.
		key := strings.ToLower(file)
		if _, dup := seen[key]; dup {
			return nil, errs.New(errs.KindInternal, "the API sent two backup parts named %s", filepath.Base(file))
		}
		seen[key] = struct{}{}
		files = append(files, file)
	}
	return files, nil
}

// fetchPart downloads part to a new temporary file beside file, checks its
// sha256, and only then renames it to file. A bad part leaves file as it
// was, and a link at file is replaced, never written through.
func fetchPart(ctx context.Context, r *output.Renderer, download downloader, part pkgintel.BackupPart, file string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(file), err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), "."+filepath.Base(file)+".*")
	if err != nil {
		return fmt.Errorf("downloading %s: %w", part.Name, err)
	}
	name := tmp.Name()
	_ = tmp.Close()
	defer func() { _ = os.Remove(name) }()

	if err := download(ctx, r, part.URL, name); err != nil {
		return fmt.Errorf("downloading %s: %w", part.Name, err)
	}
	if part.SHA256 == "" {
		r.Warn(i18n.C.PackageIntelBackupNoSHA256, file)
	} else if err := checkSHA256(name, part.SHA256); err != nil {
		return errs.New(errs.KindInternal, "%s: %v; %s is unchanged", part.Name, err, file)
	}
	if err := os.Rename(name, file); err != nil {
		return fmt.Errorf("saving %s: %w", file, err)
	}
	return nil
}

// checkSHA256 compares file's SHA-256 with want.
func checkSHA256(file, want string) error {
	f, err := os.Open(file)
	if err != nil {
		return fmt.Errorf("checking %s: %w", file, err)
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	_ = f.Close()
	if err != nil {
		return fmt.Errorf("checking %s: %w", file, err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("sha256 is %s, the API says %s", got, want)
	}
	return nil
}
