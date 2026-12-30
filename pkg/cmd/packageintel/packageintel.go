// Package packageintel holds the Package Intelligence commands, on the
// /v4/package routes. They sit at the root, in their own help group.
//
// Each command is one route: `vulnerabilities packages <id>` is
// GET /v4/package/vulnerability/{id}, and `ecosystems packages <eco>` is
// GET /v4/package/list?ecosystem={eco}.
package packageintel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
	"github.com/vulncheck-oss/cli/pkg/session"
)

// GroupID is the root's help group for these commands. The root must
// declare it, as cobra refuses a command in a group its parent lacks.
const GroupID = "packageintel"

// Commands returns the Package Intelligence commands for the root:
// ecosystems, packages, files and vulnerabilities, each in GroupID.
func Commands() []*cobra.Command {
	cmds := []*cobra.Command{
		ecosystems(connect, download),
		packages(connect),
		files(connect),
		vulnerabilities(),
	}
	for _, cmd := range cmds {
		cmd.GroupID = GroupID
	}
	return cmds
}

// vulnerabilities is the group for GET /v4/package/vulnerability/{id}.
func vulnerabilities() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vulnerabilities <command>",
		Short: i18n.C.PackageIntelVulnerabilitiesShort,
	}
	cmd.AddCommand(vulnerabilityPackages(connect))
	return cmd
}

// connector builds the API client a command uses. Commands take it as a
// parameter so tests can point one at a fake API without touching the
// process-wide environment, and run in parallel.
type connector func(ctx context.Context) *sdk.Client

func connect(ctx context.Context) *sdk.Client {
	return session.ConnectWithContext(ctx, config.Token())
}

type vulnerabilityPackagesOptions struct {
	ecosystems []string
	status     []string
	release    string
	binary     bool
	limit      int
	cursor     string
	all        bool
	full       bool

	entitlements []string
}

func (o *vulnerabilityPackagesOptions) params() pkgintel.ListVulnerabilityPackagesParams {
	return pkgintel.ListVulnerabilityPackagesParams{
		Ecosystem:    trimmed(o.ecosystems),
		Release:      o.release,
		Status:       trimmed(o.status),
		Entitlements: trimmed(o.entitlements),
		Binary:       o.binary,
		Cursor:       o.cursor,
		Limit:        o.limit,
	}
}

// trimmed drops the spaces around each value, so "maven, pypi" reads as two values.
func trimmed(values []string) []string {
	var out []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// cveID is a CVE id as the API's cve parameters take it.
var cveID = regexp.MustCompile(`(?i)^CVE-\d{4}-\d{4,}$`)

// maxLimit is the API's largest page.
const maxLimit = 1000

// validate refuses what the API would refuse, before a request.
func (o *vulnerabilityPackagesOptions) validate() error {
	return checkLimit(o.limit)
}

// vulnerabilityPackages lists the packages a CVE affects.
func vulnerabilityPackages(connect connector) *cobra.Command {
	opts := &vulnerabilityPackagesOptions{}

	cmd := &cobra.Command{
		Use:   "packages <CVE>",
		Short: i18n.C.PackageIntelVulnerabilityPackagesShort,
		Long:  i18n.C.PackageIntelVulnerabilityPackagesLong,
		Example: heredoc.Doc(`
			$ vulncheck vulnerabilities packages CVE-2021-44228
			$ vulncheck vulnerabilities packages CVE-2021-44228 --ecosystem maven --all
			$ vulncheck vulnerabilities packages CVE-2023-0286 --ecosystem debian --release 12 --binary
			$ vulncheck vulnerabilities packages CVE-2021-44228 --status all --full
		`),
		// One CVE per call. cobra's default would accept a second one and drop it.
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.Validation("expected one CVE id, got %d\n\nUsage:\n  %s", len(args), cmd.UseLine())
			}
			if !cveID.MatchString(args[0]) {
				return errs.Validation("expected a CVE id such as CVE-2021-44228, got %q", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			if err := opts.validate(); err != nil {
				return err
			}

			ctx := cmd.Context()
			client := pkgintel.New(connect(ctx))
			response, err := client.ListVulnerabilityPackages(ctx, args[0], opts.params())
			if err != nil {
				return withHint(err)
			}

			reportCoverage(r, response.Meta.Coverage)

			pages, last := []*pkgintel.ReverseLookupResponse{response}, response
			if opts.all {
				if pages, last, err = walk(ctx, client, args[0], opts.params(), response); err != nil {
					return withHint(err)
				}
			}
			return emitPages(r, pages, last, opts)
		},
	}

	cmd.Flags().StringSliceVar(&opts.ecosystems, "ecosystem", nil, i18n.C.PackageIntelFlagEcosystem)
	cmd.Flags().StringSliceVar(&opts.status, "status", nil, i18n.C.PackageIntelFlagStatus)
	cmd.Flags().StringVar(&opts.release, "release", "", i18n.C.PackageIntelFlagRelease)
	cmd.Flags().BoolVar(&opts.binary, "binary", false, i18n.C.PackageIntelFlagBinary)
	cmd.Flags().StringSliceVar(&opts.entitlements, "entitlements", nil, i18n.C.PackageIntelFlagEntitlements)
	cmd.Flags().IntVar(&opts.limit, "limit", 0, i18n.C.PackageIntelFlagLimit)
	cmd.Flags().StringVar(&opts.cursor, "cursor", "", i18n.C.PackageIntelFlagCursor)
	cmd.Flags().BoolVar(&opts.all, "all", false, i18n.C.PackageIntelFlagAll)
	cmd.Flags().BoolVarP(&opts.full, "full", "f", false, i18n.C.PackageIntelFlagFullResponse)
	// --all drives cursor pagination itself.
	cmd.MarkFlagsMutuallyExclusive("all", "cursor")

	return cmd
}

// walk follows next_cursor from first and returns the pages whose rows count,
// first included, and the last page read. It stops before asking for a
// cursor it has already asked for, so a cursor that repeats or cycles cannot
// loop it, and after an empty page. Every page's rows are kept. When it
// stops early the last page's next_cursor is still set.
func walk(ctx context.Context, client *pkgintel.Client, id string, params pkgintel.ListVulnerabilityPackagesParams, first *pkgintel.ReverseLookupResponse) ([]*pkgintel.ReverseLookupResponse, *pkgintel.ReverseLookupResponse, error) {
	pages := []*pkgintel.ReverseLookupResponse{first}
	last := first
	asked := map[string]struct{}{}

	for cursor := next(first); cursor != ""; cursor = next(last) {
		if _, again := asked[cursor]; again {
			break
		}
		asked[cursor] = struct{}{}

		params.Cursor = cursor
		page, err := client.ListVulnerabilityPackages(ctx, id, params)
		if err != nil {
			return nil, nil, err
		}
		last = page
		pages = append(pages, page)
		if len(page.Data) == 0 {
			break
		}
	}
	return pages, last, nil
}

// next is page's next cursor, or "" on the last page.
func next(page *pkgintel.ReverseLookupResponse) string {
	if page.Meta.NextCursor == nil {
		return ""
	}
	return *page.Meta.NextCursor
}

// emitPages writes the pages' rows, as the server sent them, to stdout and
// the count and next cursor to stderr. With --full the rows go under the
// last page's envelope, so next_cursor reads null once a walk is done, with
// total_documents counting every row.
func emitPages(r *output.Renderer, pages []*pkgintel.ReverseLookupResponse, last *pkgintel.ReverseLookupResponse, opts *vulnerabilityPackagesOptions) error {
	bodies := make([]json.RawMessage, 0, len(pages))
	for _, p := range pages {
		bodies = append(bodies, p.Raw)
	}
	rows, err := rawRows(bodies...)
	if err != nil {
		return err
	}

	if opts.all {
		note(r, i18n.C.PackageIntelFoundAll, len(rows), len(pages))
		if cursor := next(last); cursor != "" {
			r.Warn(i18n.C.PackageIntelWalkStopped, cursor)
		}
	} else {
		note(r, i18n.C.PackageIntelFound, len(rows))
		if cursor := next(last); cursor != "" {
			note(r, i18n.C.PackageIntelNextCursor, cursor)
		}
	}

	if opts.full {
		envelope, err := rawEnvelope(last.Raw, rows, nil)
		if err != nil {
			return err
		}
		return r.JSON(envelope)
	}
	return r.JSON(rows)
}

// reportCoverage writes how many of the asked-for ecosystems have a reverse
// index, and names the rest, so an empty result for an uncovered ecosystem
// does not read as "not affected".
func reportCoverage(r *output.Renderer, coverage []pkgintel.ReverseCoverage) {
	if len(coverage) == 0 {
		return
	}
	var notCovered []string
	for _, c := range coverage {
		if !c.Covered {
			notCovered = append(notCovered, c.Ecosystem)
		}
	}
	note(r, i18n.C.PackageIntelCoverage, len(coverage)-len(notCovered), len(coverage))
	if len(notCovered) > 0 {
		r.Warn(i18n.C.PackageIntelNotCovered, strings.Join(notCovered, ", "))
	}
}

// note writes a status line to stderr, so stdout holds only the output, in
// text mode as in JSON mode. Quiet silences it.
func note(r *output.Renderer, format string, args ...any) {
	if r.Quiet() {
		return
	}
	_, _ = fmt.Fprintln(r.Stderr(), fmt.Sprintf(format, args...))
}

// withHint classifies err and, when the API refused the token for lacking
// the Package Intelligence role, says so. Without it the 402 reads as a bad
// token, and the generic auth hint sends the user to their token source. This
// route answers 402 only for the role, so a 402 without the code counts too.
func withHint(err error) error {
	var reqErr sdk.ReqError
	if errors.As(err, &reqErr) &&
		(reqErr.Reason.Code == pkgintel.ErrorCodeRoleRequired || reqErr.StatusCode == http.StatusPaymentRequired) {
		return errs.Classify(err).WithHint("%s", i18n.C.PackageIntelHintRoleRequired)
	}
	return err
}
