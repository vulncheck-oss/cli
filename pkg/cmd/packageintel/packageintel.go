// Package packageintel holds the package-intel commands, on the Package
// Intelligence API (/package-intel/v1).
//
// The commands mirror the API's routes: `package-intel vulnerabilities
// packages <id>` is GET /package-intel/v1/vulnerabilities/{id}/packages.
package packageintel

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/vulncheck-oss/cli/pkg/session"
)

// Command returns the package-intel command group.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "package-intel <command>",
		Short: i18n.C.PackageIntelShort,
		// Hidden from help until the Package Intelligence docs ship. It still
		// runs, and `vulncheck commands` lists it with hidden: true.
		Hidden: true,
	}
	cmd.AddCommand(vulnerabilities())
	return cmd
}

// vulnerabilities is the group for the /vulnerabilities routes.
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
	status     string
	release    string
	binary     bool
	limit      int
	cursor     string
	all        bool
	full       bool

	entitlements []string
}

func (o *vulnerabilityPackagesOptions) params() sdk.ReverseParams {
	return sdk.ReverseParams{
		Ecosystems: trimmed(o.ecosystems),
		Status:     o.status,
		Release:    o.release,
		PerBinary:  o.binary,
		Limit:      o.limit,
		Cursor:     o.cursor,

		Entitlements: trimmed(o.entitlements),
	}
}

// trimmed drops the spaces around each value, so "maven, pypi" reads as two ids.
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
	if o.limit < 0 || o.limit > maxLimit {
		return errs.Validation("--limit must be 1 to %d, got %d", maxLimit, o.limit)
	}
	return nil
}

// vulnerabilityPackages lists the packages a CVE affects.
func vulnerabilityPackages(connect connector) *cobra.Command {
	opts := &vulnerabilityPackagesOptions{}

	cmd := &cobra.Command{
		Use:   "packages <CVE>",
		Short: i18n.C.PackageIntelVulnerabilityPackagesShort,
		Long:  i18n.C.PackageIntelVulnerabilityPackagesLong,
		Example: heredoc.Doc(`
			$ vulncheck package-intel vulnerabilities packages CVE-2021-44228
			$ vulncheck package-intel vulnerabilities packages CVE-2021-44228 --ecosystem maven --all
			$ vulncheck package-intel vulnerabilities packages CVE-2023-0286 --ecosystem debian --release 12 --binary
			$ vulncheck package-intel vulnerabilities packages CVE-2021-44228 --status all --full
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

			client := connect(cmd.Context())
			response, err := client.GetVulnerabilityPackages(args[0], opts.params())
			if err != nil {
				return withHint(err)
			}

			reportCoverage(r, response.Meta.Coverage)

			if !opts.all {
				r.Info(i18n.C.PackageIntelFound, len(response.GetData()))
				if next := response.Next(); next != "" {
					r.Info(i18n.C.PackageIntelNextCursor, next)
				}
				if opts.full {
					return emitEnvelope(r, response, response.GetData())
				}
				return r.JSON(response.GetData())
			}

			combined, last, pages, err := walk(client, args[0], opts.params(), response)
			if err != nil {
				return withHint(err)
			}
			r.Info(i18n.C.PackageIntelFoundAll, len(combined), pages)
			if next := last.Next(); next != "" {
				r.Warn(i18n.C.PackageIntelWalkStopped, next)
			}

			if opts.full {
				// The last page's _meta, so next_cursor reads null once the
				// walk is done; total_documents counts every row.
				return emitEnvelope(r, last, combined)
			}
			return r.JSON(combined)
		},
	}

	cmd.Flags().StringSliceVar(&opts.ecosystems, "ecosystem", nil, i18n.C.PackageIntelFlagEcosystem)
	cmd.Flags().StringVar(&opts.status, "status", "", i18n.C.PackageIntelFlagStatus)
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

// walk follows next_cursor from first until the last page, and returns every
// row, the last page and the number of pages read. Each page's rows are kept.
// It stops before asking for a cursor it has already asked for, so a cursor
// that repeats or cycles cannot loop it, and after an empty page. When it
// stops early the last page's next_cursor is still set.
func walk(client *sdk.Client, id string, params sdk.ReverseParams, first *sdk.VulnerabilityPackagesResponse) ([]json.RawMessage, *sdk.VulnerabilityPackagesResponse, int, error) {
	combined := append([]json.RawMessage{}, first.GetData()...)
	last, pages := first, 1
	asked := map[string]struct{}{}

	for cursor := first.Next(); cursor != ""; cursor = last.Next() {
		if _, again := asked[cursor]; again {
			break
		}
		asked[cursor] = struct{}{}

		params.Cursor = cursor
		next, err := client.GetVulnerabilityPackages(id, params)
		if err != nil {
			return nil, nil, 0, err
		}
		pages++
		last = next
		combined = append(combined, next.GetData()...)
		if len(next.GetData()) == 0 {
			break
		}
	}
	return combined, last, pages, nil
}

// emitEnvelope writes page's envelope with rows as its data, for --full.
func emitEnvelope(r *output.Renderer, page *sdk.VulnerabilityPackagesResponse, rows []json.RawMessage) error {
	envelope, err := page.Envelope(rows)
	if err != nil {
		return err
	}
	return r.JSON(envelope)
}

// reportCoverage writes how many of the asked-for ecosystems have a reverse
// index, and names the rest, so an empty result for an uncovered ecosystem
// does not read as "not affected".
func reportCoverage(r *output.Renderer, coverage []sdk.ReverseCoverage) {
	if len(coverage) == 0 {
		return
	}
	var notCovered []string
	for _, c := range coverage {
		if !c.Covered {
			notCovered = append(notCovered, c.Ecosystem)
		}
	}
	r.Info(i18n.C.PackageIntelCoverage, len(coverage)-len(notCovered), len(coverage))
	if len(notCovered) > 0 {
		r.Info(i18n.C.PackageIntelNotCovered, strings.Join(notCovered, ", "))
	}
}

// withHint classifies err and, when the API refused the token for lacking
// the Package Intelligence role, says so. Without it the 402 reads as a bad
// token, and the generic auth hint sends the user to their token source. This
// route answers 402 only for the role, so a 402 without the code counts too.
func withHint(err error) error {
	var reqErr sdk.ReqError
	if errors.As(err, &reqErr) &&
		(reqErr.Reason.Code == sdk.ErrorCodeRoleRequired || reqErr.StatusCode == http.StatusPaymentRequired) {
		return errs.Classify(err).WithHint("%s", i18n.C.PackageIntelHintRoleRequired)
	}
	return err
}
