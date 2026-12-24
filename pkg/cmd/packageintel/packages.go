package packageintel

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/batch"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
)

// The API's batch caps: each purl is its own search, hashes are one search
// per ecosystem.
const (
	maxBatchPURLs  = 100
	maxBatchHashes = 1000
)

var hashAlgorithms = []string{
	string(pkgintel.HashAlgorithmMD5),
	string(pkgintel.HashAlgorithmSHA1),
	string(pkgintel.HashAlgorithmSHA256),
	string(pkgintel.HashAlgorithmSHA512),
	string(pkgintel.HashAlgorithmBLAKE2b256),
}

// packages is the group for the /packages routes.
func packages(connect connector) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "packages <command>",
		Short: i18n.C.PackageIntelPackagesShort,
	}
	cmd.AddCommand(packagesGet(connect), packagesBatch(connect))
	return cmd
}

type packagesGetOptions struct {
	algorithm    string
	release      string
	arch         string
	packageType  string
	status       []string
	entitlements []string
	full         bool
}

func (o *packagesGetOptions) validate() error {
	return firstErr(
		checkOneOf("--algorithm", o.algorithm, hashAlgorithms...),
		checkOneOf("--package-type", o.packageType, "source", "binary"),
	)
}

func (o *packagesGetOptions) params(input string) pkgintel.GetPackageParams {
	p := pkgintel.GetPackageParams{
		Algorithm:    pkgintel.HashAlgorithm(o.algorithm),
		Release:      o.release,
		Arch:         o.arch,
		PackageType:  o.packageType,
		Status:       trimmed(o.status),
		Entitlements: trimmed(o.entitlements),
	}
	if isPURL(input) {
		p.PURL = input
	} else {
		p.Hash = input
	}
	return p
}

// packagesGet is GET /packages.
func packagesGet(connect connector) *cobra.Command {
	opts := &packagesGetOptions{}
	cmd := &cobra.Command{
		Use:   "get <purl|hash>",
		Short: i18n.C.PackageIntelPackagesGetShort,
		Long:  i18n.C.PackageIntelPackagesGetLong,
		Example: heredoc.Doc(`
			$ vulncheck package-intel packages get pkg:npm/lodash@4.17.20
			$ vulncheck package-intel packages get "pkg:deb/debian/openssl@3.0.11-1~deb12u2?distro=debian-12" --status all
			$ vulncheck package-intel packages get 5d3e2b7b3a4f1c... --algorithm sha256
		`),
		Args: oneArg("purl or hash"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := opts.validate(); err != nil {
				return err
			}
			ctx := cmd.Context()
			response, err := pkgintel.New(connect(ctx)).GetPackage(ctx, opts.params(args[0]))
			if err != nil {
				return withHint(err)
			}

			r := output.FromCmd(cmd)
			reportLookup(r, response.Meta)
			reportReputation(r, response.Data)
			switch {
			case opts.full:
				return r.JSON(response.Raw)
			case r.IsJSON():
				rows, err := rawRows(response.Raw)
				if err != nil {
					return err
				}
				return r.JSON(rows)
			default:
				return versionsTable(r.Stdout(), response.Data)
			}
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.algorithm, "algorithm", "", i18n.C.PackageIntelFlagAlgorithm)
	f.StringVar(&opts.release, "release", "", i18n.C.PackageIntelFlagRelease)
	f.StringVar(&opts.arch, "arch", "", i18n.C.PackageIntelFlagArch)
	f.StringVar(&opts.packageType, "package-type", "", i18n.C.PackageIntelFlagPackageType)
	f.StringSliceVar(&opts.status, "status", nil, i18n.C.PackageIntelFlagStatus)
	f.StringSliceVar(&opts.entitlements, "entitlements", nil, i18n.C.PackageIntelFlagEntitlements)
	f.BoolVarP(&opts.full, "full", "f", false, i18n.C.PackageIntelFlagFullResponse)
	return cmd
}

// reportLookup writes the count and how the API knew the answer, and warns
// when it could not decide it or the ecosystem is not covered: an empty
// result is then not a clean one.
func reportLookup(r *output.Renderer, meta pkgintel.LookupMeta) {
	note(r, i18n.C.PackageIntelVersionsFound, meta.TotalDocuments)
	note(r, i18n.C.PackageIntelMatch, meta.Match)
	if !meta.Decided {
		r.Warn(i18n.C.PackageIntelUndecided, meta.Match)
	}
	if len(meta.Undetermined) > 0 {
		r.Warn(i18n.C.PackageIntelUndetermined, strings.Join(meta.Undetermined, ", "))
	}
	if c := meta.Coverage; c != nil && !c.Covered {
		name := c.Ecosystem
		if c.Release != "" {
			name += " " + c.Release
		}
		r.Warn(i18n.C.PackageIntelNotCovered, name)
	}
}

type packagesBatchOptions struct {
	fromFile     string
	algorithm    string
	status       []string
	entitlements []string
	full         bool
}

// packagesBatch is POST /packages/batch, as many times as the inputs need.
func packagesBatch(connect connector) *cobra.Command {
	opts := &packagesBatchOptions{}
	cmd := &cobra.Command{
		Use:   "batch [purl|hash...]",
		Short: i18n.C.PackageIntelPackagesBatchShort,
		Long:  i18n.C.PackageIntelPackagesBatchLong,
		Example: heredoc.Doc(`
			$ vulncheck package-intel packages batch pkg:npm/lodash@4.17.20 pkg:pypi/django@4.2.0
			$ vulncheck package-intel packages batch --from-file purls.txt --full
			$ syft dir:. -o purls | vulncheck package-intel packages batch
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkOneOf("--algorithm", opts.algorithm, hashAlgorithms...); err != nil {
				return err
			}
			inputs, err := batch.CollectInputs(args, opts.fromFile, stdinIfPiped())
			if err != nil {
				return err
			}
			inputs = trimmed(inputs)
			if len(inputs) == 0 {
				return errs.Validation("no purls or hashes: pass them as arguments, --from-file or stdin")
			}
			inputs = distinct(inputs)
			return runPackagesBatch(cmd, connect, inputs, opts)
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.fromFile, "from-file", "", i18n.C.PackageIntelFlagFromFile)
	f.StringVar(&opts.algorithm, "algorithm", "", i18n.C.PackageIntelFlagAlgorithm)
	f.StringSliceVar(&opts.status, "status", nil, i18n.C.PackageIntelFlagStatus)
	f.StringSliceVar(&opts.entitlements, "entitlements", nil, i18n.C.PackageIntelFlagEntitlements)
	f.BoolVarP(&opts.full, "full", "f", false, i18n.C.PackageIntelFlagFullResponse)
	return cmd
}

func runPackagesBatch(cmd *cobra.Command, connect connector, inputs []string, opts *packagesBatchOptions) error {
	var purls, hashes []string
	for _, in := range inputs {
		if isPURL(in) {
			purls = append(purls, in)
		} else {
			hashes = append(hashes, in)
		}
	}

	ctx := cmd.Context()
	r := output.FromCmd(cmd)
	client := pkgintel.New(connect(ctx))
	covered, skipped, err := coveredPURLs(ctx, client, purls)
	if err != nil {
		return withHint(err)
	}
	if len(skipped) > 0 {
		r.Warn(i18n.C.PackageIntelBatchSkipped, len(skipped), strings.Join(skipped, ", "))
	}

	var requests []pkgintel.PackageBatchRequest
	for _, c := range chunks(covered, maxBatchPURLs) {
		requests = append(requests, pkgintel.PackageBatchRequest{PURLs: c})
	}
	for _, c := range chunks(hashes, maxBatchHashes) {
		requests = append(requests, pkgintel.PackageBatchRequest{Hashes: c, Algorithm: pkgintel.HashAlgorithm(opts.algorithm)})
	}

	combined, bodies, err := sendPackageBatches(ctx, client, requests, trimmed(opts.status), trimmed(opts.entitlements))
	if err != nil {
		return withHint(err)
	}

	m := combined.Meta
	m.TotalSubmitted += len(skipped)
	m.Unmatched = unmatchedInOrder(purls, m.Unmatched, skipped)
	for _, purl := range slices.Sorted(maps.Keys(m.Undetermined)) {
		r.Warn(i18n.C.PackageIntelBatchUndetermined, purl, strings.Join(m.Undetermined[purl], ", "))
	}
	note(r, i18n.C.PackageIntelBatchMatched, m.Matched, m.TotalSubmitted)
	if n := len(m.Unmatched); n > 0 {
		note(r, i18n.C.PackageIntelBatchUnmatched, n)
	}
	reportReputation(r, combined.Data)
	meta := map[string]any{
		"total_submitted": m.TotalSubmitted,
		"matched":         m.Matched,
		"unmatched":       m.Unmatched,
	}
	if m.Undetermined != nil {
		meta["undetermined"] = m.Undetermined
	}
	return emitBatch(r, bodies, opts.full, combined.Benchmark, meta)
}

// unmatchedInOrder is the API's unmatched inputs and the skipped purls in
// the API's order: the purls as submitted, then the hashes.
func unmatchedInOrder(purls, unmatched, skipped []string) []string {
	missed := make(map[string]struct{}, len(unmatched)+len(skipped))
	for _, u := range slices.Concat(unmatched, skipped) {
		missed[u] = struct{}{}
	}
	out := make([]string, 0, len(missed))
	submitted := make(map[string]struct{}, len(purls))
	for _, p := range purls {
		submitted[p] = struct{}{}
		if _, ok := missed[p]; ok {
			out = append(out, p)
		}
	}
	// A purl the API names in a form other than the one sent still counts.
	for _, u := range unmatched {
		if _, ok := submitted[u]; isPURL(u) && !ok {
			out = append(out, u)
		}
	}
	for _, u := range unmatched {
		if !isPURL(u) {
			out = append(out, u)
		}
	}
	return out
}

// coveredPURLs splits purls into those whose type an ecosystem lists, and
// the rest. The API refuses a whole request for one purl it does not cover,
// so the rest are not sent: they count as unmatched.
func coveredPURLs(ctx context.Context, client *pkgintel.Client, purls []string) (covered, skipped []string, err error) {
	if len(purls) == 0 {
		return nil, nil, nil
	}
	catalog, err := client.ListEcosystems(ctx, "")
	if err != nil {
		return nil, nil, err
	}
	types := map[string]struct{}{}
	for _, eco := range catalog.Data {
		for _, t := range eco.PURLTypes {
			types[strings.ToLower(t)] = struct{}{}
		}
	}
	for _, purl := range purls {
		if _, ok := types[purlType(purl)]; ok {
			covered = append(covered, purl)
		} else {
			skipped = append(skipped, purl)
		}
	}
	return covered, skipped, nil
}

// sendPackageBatches sends each request and merges the answers into one:
// data and unmatched in request order, the counts summed, the last _meta's
// timestamp.
func sendPackageBatches(ctx context.Context, client *pkgintel.Client, requests []pkgintel.PackageBatchRequest, status, entitlements []string) (*pkgintel.PackageBatchResponse, []json.RawMessage, error) {
	combined := &pkgintel.PackageBatchResponse{
		Data: []pkgintel.PackageVersion{},
		Meta: pkgintel.BatchMeta{Unmatched: []string{}},
	}
	var bodies []json.RawMessage
	for _, req := range requests {
		req.Status, req.Entitlements = status, entitlements
		page, err := client.BatchPackages(ctx, req)
		if err != nil {
			return nil, nil, err
		}
		bodies = append(bodies, page.Raw)
		combined.Benchmark += page.Benchmark
		combined.Data = append(combined.Data, page.Data...)
		m := &combined.Meta
		m.Timestamp = page.Meta.Timestamp
		m.TotalSubmitted += page.Meta.TotalSubmitted
		m.Matched += page.Meta.Matched
		m.Unmatched = append(m.Unmatched, page.Meta.Unmatched...)
		for purl, ids := range page.Meta.Undetermined {
			if m.Undetermined == nil {
				m.Undetermined = map[string][]string{}
			}
			m.Undetermined[purl] = ids
		}
	}
	combined.Meta.TotalDocuments = len(combined.Data)
	return combined, bodies, nil
}
