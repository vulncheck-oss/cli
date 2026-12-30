package packageintel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

// ecosystems is the group for the catalog, GET /v4/package/ecosystem, and
// for one ecosystem's dataset.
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

// ecosystemsList is GET /v4/package/ecosystem.
func ecosystemsList(connect connector) *cobra.Command {
	var kind string
	cmd := &cobra.Command{
		Use:   "list",
		Short: i18n.C.PackageIntelEcosystemsListShort,
		Example: heredoc.Doc(`
			$ vulncheck ecosystems list
			$ vulncheck ecosystems list --kind os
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

// ecosystemsGet is GET /v4/package/ecosystem/{eco}.
func ecosystemsGet(connect connector) *cobra.Command {
	return &cobra.Command{
		Use:     "get <ecosystem>",
		Short:   i18n.C.PackageIntelEcosystemsGetShort,
		Example: "  $ vulncheck ecosystems get debian",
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

// ecosystemsPackages is GET /v4/package/list?ecosystem={eco}.
func ecosystemsPackages(connect connector) *cobra.Command {
	opts := &browseOptions{}
	cmd := &cobra.Command{
		Use:   "packages <ecosystem>",
		Short: i18n.C.PackageIntelEcosystemsPackagesShort,
		Example: heredoc.Doc(`
			$ vulncheck ecosystems packages npm --name lodash
			$ vulncheck ecosystems packages debian --release 12 --cve CVE-2023-0286 --all
		`),
		Args: oneArg("ecosystem id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requiredID("an ecosystem id such as debian", args[0]); err != nil {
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
// failure, so a cut-short download never reaches the sha256 check as a
// whole one.
func download(ctx context.Context, r *output.Renderer, url, file string) error {
	return ui.DownloadHeadless(ctx, url, file, r.Stderr())
}

type backupOptions struct {
	dir  string
	urls bool
}

// ecosystemsBackup is GET /v4/package/ecosystem/{eco}, to resolve an alias
// to the catalog id, then GET /v4/backup/{id}-packages and a download of
// its one file.
func ecosystemsBackup(connect connector, download downloader) *cobra.Command {
	opts := &backupOptions{}
	cmd := &cobra.Command{
		Use:   "backup <ecosystem>",
		Short: i18n.C.PackageIntelEcosystemsBackupShort,
		Long:  i18n.C.PackageIntelEcosystemsBackupLong,
		Example: heredoc.Doc(`
			$ vulncheck ecosystems backup npm
			$ vulncheck ecosystems backup gem --dir ./gem-backup
			$ vulncheck ecosystems backup rhel --urls
		`),
		Args: oneArg("ecosystem id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := pathID("an ecosystem id such as debian", args[0]); err != nil {
				return err
			}
			ctx := cmd.Context()
			client := connect(ctx)
			id, err := ecosystemID(ctx, client, args[0])
			if err != nil {
				return err
			}
			feed := pkgintel.BackupFeed(id)
			backup, err := fetchBackup(client, id, feed)
			if err != nil {
				return err
			}
			r := output.FromCmd(cmd)
			if opts.urls {
				return r.JSON(backup.Raw)
			}
			return downloadBackup(ctx, r, download, id, feed, backup, opts.dir)
		},
	}
	cmd.Flags().StringVar(&opts.dir, "dir", ".", i18n.C.PackageIntelFlagDir)
	cmd.Flags().BoolVar(&opts.urls, "urls", false, i18n.C.PackageIntelFlagURLs)
	return cmd
}

// ecosystemID is eco's catalog id. The backup service takes no alias, so
// rhel must become redhat before it names a backup; the catalog route
// resolves aliases.
func ecosystemID(ctx context.Context, client *sdk.Client, eco string) (string, error) {
	response, err := pkgintel.New(client).GetEcosystem(ctx, eco)
	if err != nil {
		return "", withHint(err)
	}
	// The id names the backup and, failing the URL's, its file: it must be
	// one path segment.
	id := response.Data.ID
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, `/\`) {
		return "", errs.New(errs.KindInternal, "the API sent ecosystem id %q for %q", id, eco)
	}
	return id, nil
}

// fetchBackup is GET /v4/backup/{feed}. The backup service is not a
// /v4/package route: its 402, for a token without a Package Intelligence
// subscription or trial, may carry no role_required code, and as the id is
// known good by now, its 404 means the ecosystem cannot be browsed and so
// has no backup. A backup that is not available is a not-found too, so the
// command fails rather than print no URL.
func fetchBackup(client *sdk.Client, id, feed string) (*sdk.AdvisoryBackup, error) {
	backup, err := client.GetAdvisoryBackup(feed)
	if err != nil {
		var reqErr sdk.ReqError
		if errors.As(err, &reqErr) && reqErr.StatusCode == http.StatusNotFound {
			e := errs.Wrap(errs.KindNotFound, err, i18n.C.PackageIntelBackupNotFound, id, feed)
			e.HTTPStatus = http.StatusNotFound
			return nil, e.WithHint("%s", i18n.C.PackageIntelBackupListHint)
		}
		return nil, withHint(err)
	}
	if backup == nil {
		return nil, errs.New(errs.KindInternal, "empty response from /v4/backup/%s", feed)
	}
	if !backup.Available {
		return nil, errs.NotFound(i18n.C.PackageIntelBackupUnavailable, id)
	}
	if backup.URL == "" {
		return nil, errs.New(errs.KindInternal, "no download url in the /v4/backup/%s response", feed)
	}
	return backup, nil
}

// backupResult is a downloaded backup, as the JSON output reports it.
type backupResult struct {
	Ecosystem string `json:"ecosystem"`
	Feed      string `json:"feed"`
	File      string `json:"file"`
	SHA256    string `json:"sha256"`
	// Checked is false when the API gave no sha256 to check against.
	Checked bool `json:"checked"`
}

// downloadBackup downloads backup, the feed of ecosystem id, into dir and
// checks it against its sha256.
func downloadBackup(ctx context.Context, r *output.Renderer, download downloader, id, feed string, backup *sdk.AdvisoryBackup, dir string) error {
	file := filepath.Join(dir, backupFileName(backup.URL, feed))
	note(r, i18n.C.PackageIntelBackupFile, feed, file)
	if err := fetchFile(ctx, r, download, backup.URL, backup.SHA256, file); err != nil {
		return err
	}

	result := backupResult{
		Ecosystem: id,
		Feed:      feed,
		File:      file,
		SHA256:    backup.SHA256,
		Checked:   backup.SHA256 != "",
	}
	if r.IsJSON() {
		return r.JSON(result)
	}
	if result.Checked {
		note(r, i18n.C.PackageIntelBackupComplete, file)
	} else {
		note(r, i18n.C.PackageIntelBackupDownloaded, file)
	}
	return nil
}

// backupFileName is the file name of the signed url's path, without its
// query string: gem-1796067326068993251.zip. A name that is empty or would
// leave dir falls back to {feed}.zip.
func backupFileName(signed, feed string) string {
	fallback := feed + ".zip"
	u, err := url.Parse(signed)
	if err != nil {
		return fallback
	}
	name := path.Base(u.Path)
	// path.Base splits on / alone; the decoded path may hold a backslash,
	// which Windows reads as a separator, or a name such as NUL. A leading
	// dot would hide the file.
	if strings.ContainsAny(name, `/\`) || !filepath.IsLocal(name) || strings.HasPrefix(name, ".") {
		return fallback
	}
	return name
}

// fetchFile downloads src to a new temporary file beside file, checks it
// against sha, and only then renames it to file. A bad download leaves file
// as it was, and a link at file is replaced, never written through.
func fetchFile(ctx context.Context, r *output.Renderer, download downloader, src, sha, file string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(file), err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), "."+filepath.Base(file)+".*")
	if err != nil {
		return fmt.Errorf("downloading %s: %w", file, err)
	}
	name := tmp.Name()
	_ = tmp.Close()
	defer func() { _ = os.Remove(name) }()

	if err := download(ctx, r, src, name); err != nil {
		return fmt.Errorf("downloading %s: %w", file, err)
	}
	if sha == "" {
		r.Warn(i18n.C.PackageIntelBackupNoSHA256, file)
	} else if err := checkSHA256(name, sha); err != nil {
		return errs.New(errs.KindInternal, "%v; %s is unchanged", err, file)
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
