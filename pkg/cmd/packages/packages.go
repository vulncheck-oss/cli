// Package packages holds the commands that look packages up by
// vulnerability, on the Package Intelligence API (/package-intel/v1).
//
// The command names read as a sentence: `packages affected-by <CVE>` lists
// the packages a CVE affects. The API calls this lookup "reverse"; that word
// stays in the SDK and the API, where it names a direction of an index, and
// out of the CLI, where it tells a reader nothing.
package packages

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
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

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "packages <command>",
		Aliases: []string{"pkgs"},
		Short:   i18n.C.PackagesShort,
		// Hidden from help until the Package Intelligence docs ship. It still
		// runs, and `vulncheck commands` lists it with hidden: true.
		Hidden: true,
	}
	cmd.AddCommand(AffectedBy())
	return cmd
}

// connector builds the API client a command uses. Commands take it as a
// parameter so tests can point one at a fake API without touching the
// process-wide environment, and run in parallel.
type connector func(ctx context.Context) *sdk.Client

func connect(ctx context.Context) *sdk.Client {
	return session.ConnectWithContext(ctx, config.Token())
}

type affectedByOptions struct {
	ecosystems []string
	status     string
	release    string
	perBinary  bool
	limit      int
	cursor     string
	all        bool
	full       bool

	entitlements []string
}

func (o *affectedByOptions) params() sdk.ReverseParams {
	return sdk.ReverseParams{
		Ecosystems: trimmed(o.ecosystems),
		Status:     o.status,
		Release:    o.release,
		PerBinary:  o.perBinary,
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

// maxLimit is the API's largest page.
const maxLimit = 1000

// validate refuses what the API would refuse, before a request.
func (o *affectedByOptions) validate() error {
	if o.limit < 0 || o.limit > maxLimit {
		return errs.Validation("--limit must be 1 to %d, got %d", maxLimit, o.limit)
	}
	return nil
}

// AffectedBy lists the packages a CVE affects.
func AffectedBy() *cobra.Command { return affectedBy(connect) }

func affectedBy(connect connector) *cobra.Command {
	opts := &affectedByOptions{}

	cmd := &cobra.Command{
		Use:     "affected-by <CVE>",
		Aliases: []string{"affected"},
		Short:   i18n.C.PackagesAffectedByShort,
		Long:    i18n.C.PackagesAffectedByLong,
		Example: heredoc.Doc(`
			$ vulncheck packages affected-by CVE-2021-44228
			$ vulncheck pkgs affected-by CVE-2021-44228 --ecosystem maven --all
			$ vulncheck pkgs affected-by CVE-2023-0286 --ecosystem debian --release 12 --per-binary
			$ vulncheck pkgs affected-by CVE-2021-44228 --status all --full
		`),
		// One CVE per call. cobra's default would accept a second one and drop it.
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.Validation("expected one CVE id, got %d\n\nUsage:\n  %s", len(args), cmd.UseLine())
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
				r.Info(i18n.C.PackagesFound, len(response.GetData()))
				if next := response.Next(); next != "" {
					r.Info(i18n.C.PackagesNextCursor, next)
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
			r.Info(i18n.C.PackagesFoundAll, len(combined), pages)
			if next := last.Next(); next != "" {
				r.Warn(i18n.C.PackagesWalkStopped, next)
			}

			if opts.full {
				// The last page's _meta, so next_cursor reads null once the
				// walk is done; total_documents counts every row.
				return emitEnvelope(r, last, combined)
			}
			return r.JSON(combined)
		},
	}

	cmd.Flags().StringSliceVar(&opts.ecosystems, "ecosystem", nil, i18n.C.PackagesFlagEcosystem)
	cmd.Flags().StringVar(&opts.status, "status", "", i18n.C.PackagesFlagStatus)
	cmd.Flags().StringVar(&opts.release, "release", "", i18n.C.PackagesFlagRelease)
	cmd.Flags().BoolVar(&opts.perBinary, "per-binary", false, i18n.C.PackagesFlagPerBinary)
	cmd.Flags().StringSliceVar(&opts.entitlements, "entitlements", nil, i18n.C.PackagesFlagEntitlements)
	cmd.Flags().IntVar(&opts.limit, "limit", 0, i18n.C.PackagesFlagLimit)
	cmd.Flags().StringVar(&opts.cursor, "cursor", "", i18n.C.PackagesFlagCursor)
	cmd.Flags().BoolVar(&opts.all, "all", false, i18n.C.PackagesFlagAll)
	cmd.Flags().BoolVarP(&opts.full, "full", "f", false, i18n.C.PackagesFlagFullResponse)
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
	r.Info(i18n.C.PackagesCoverage, len(coverage)-len(notCovered), len(coverage))
	if len(notCovered) > 0 {
		r.Info(i18n.C.PackagesNotCovered, strings.Join(notCovered, ", "))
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
		return errs.Classify(err).WithHint("%s", i18n.C.PackagesHintRoleRequired)
	}
	return err
}
