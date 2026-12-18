package packageintel

import (
	"context"
	"encoding/json"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/batch"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
)

// files is the group for the /files routes.
func files(connect connector) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "files <command>",
		Short: i18n.C.PackageIntelFilesShort,
	}
	cmd.AddCommand(filesGet(connect), filesBatch(connect))
	return cmd
}

type filesGetOptions struct {
	hash      string
	algorithm string
	purl      string
	cve       string
	ecosystem string
	tier      []string
	cursor    string
	limit     int
	all       bool
	full      bool
}

// cveMode is a lookup by CVE alone, the one mode that pages.
func (o *filesGetOptions) cveMode() bool {
	return o.cve != "" && o.hash == "" && o.purl == ""
}

// validate checks what cobra's flag groups cannot say: the paging flags
// need --cve alone.
func (o *filesGetOptions) validate() error {
	switch {
	case !o.cveMode() && (o.cursor != "" || o.limit != 0 || o.all):
		return errs.Validation("--cursor, --limit and --all apply to --cve alone")
	}
	return firstErr(
		checkCVE("--cve", o.cve),
		checkLimit(o.limit),
		checkOneOf("--algorithm", o.algorithm, hashAlgorithms...),
	)
}

func (o *filesGetOptions) params() pkgintel.GetFilesParams {
	return pkgintel.GetFilesParams{
		Hash:      o.hash,
		Algorithm: pkgintel.HashAlgorithm(o.algorithm),
		PURL:      o.purl,
		CVE:       o.cve,
		Ecosystem: o.ecosystem,
		Tier:      trimmed(o.tier),
		Cursor:    o.cursor,
		Limit:     o.limit,
	}
}

// filesGet is GET /files.
func filesGet(connect connector) *cobra.Command {
	opts := &filesGetOptions{}
	cmd := &cobra.Command{
		Use:   "get",
		Short: i18n.C.PackageIntelFilesGetShort,
		Long:  i18n.C.PackageIntelFilesGetLong,
		Example: heredoc.Doc(`
			$ vulncheck package-intel files get --hash 2a1e5b0c...
			$ vulncheck package-intel files get --purl pkg:maven/org.apache.logging.log4j/log4j-core@2.14.1
			$ vulncheck package-intel files get --cve CVE-2021-44228 --all
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := opts.validate(); err != nil {
				return err
			}
			return runFilesGet(cmd, connect, opts)
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.hash, "hash", "", i18n.C.PackageIntelFlagHash)
	f.StringVar(&opts.algorithm, "algorithm", "", i18n.C.PackageIntelFlagAlgorithm)
	f.StringVar(&opts.purl, "purl", "", i18n.C.PackageIntelFlagPurl)
	f.StringVar(&opts.cve, "cve", "", i18n.C.PackageIntelFlagFilesCVE)
	f.StringVar(&opts.ecosystem, "ecosystem", "", i18n.C.PackageIntelFlagFileEcosystem)
	f.StringSliceVar(&opts.tier, "tier", nil, i18n.C.PackageIntelFlagTier)
	f.IntVar(&opts.limit, "limit", 0, i18n.C.PackageIntelFlagLimit)
	f.StringVar(&opts.cursor, "cursor", "", i18n.C.PackageIntelFlagCursor)
	f.BoolVar(&opts.all, "all", false, i18n.C.PackageIntelFlagAll)
	f.BoolVarP(&opts.full, "full", "f", false, i18n.C.PackageIntelFlagFullResponse)
	cmd.MarkFlagsMutuallyExclusive("all", "cursor")
	cmd.MarkFlagsMutuallyExclusive("hash", "purl")
	cmd.MarkFlagsOneRequired("hash", "purl", "cve")
	return cmd
}

func runFilesGet(cmd *cobra.Command, connect connector, opts *filesGetOptions) error {
	r := output.FromCmd(cmd)
	ctx := cmd.Context()
	client := pkgintel.New(connect(ctx))
	params := opts.params()
	first, err := client.GetFiles(ctx, params)
	if err != nil {
		return withHint(err)
	}

	pages := []*pkgintel.FileLookupResponse{first}
	if opts.all {
		pages, err = walkPages(first,
			func(p *pkgintel.FileLookupResponse) string { return p.Meta.NextCursor },
			func(p *pkgintel.FileLookupResponse) bool { return len(p.Data) == 0 },
			func(cursor string) (*pkgintel.FileLookupResponse, error) {
				params.Cursor = cursor
				return client.GetFiles(ctx, params)
			})
		if err != nil {
			return withHint(err)
		}
	}

	last := pages[len(pages)-1]
	if !opts.full && !r.IsJSON() {
		var records []pkgintel.FileRecord
		for _, p := range pages {
			records = append(records, p.Data...)
		}
		reportPages(r, len(records), len(pages), last.Meta.NextCursor, opts.all, i18n.C.PackageIntelFilesFound, i18n.C.PackageIntelFilesFoundAll)
		return filesTable(r.Stdout(), records)
	}
	bodies := make([]json.RawMessage, 0, len(pages))
	for _, p := range pages {
		bodies = append(bodies, p.Raw)
	}
	return emitRows(r, bodies, last.Raw, len(pages), last.Meta.NextCursor, opts.all, opts.full,
		i18n.C.PackageIntelFilesFound, i18n.C.PackageIntelFilesFoundAll)
}

type filesBatchOptions struct {
	fromFile string
	tier     []string
	full     bool
}

// filesBatch is POST /files/batch, as many times as the hashes need.
func filesBatch(connect connector) *cobra.Command {
	opts := &filesBatchOptions{}
	cmd := &cobra.Command{
		Use:   "batch [hash...]",
		Short: i18n.C.PackageIntelFilesBatchShort,
		Example: heredoc.Doc(`
			$ vulncheck package-intel files batch 2a1e5b0c... 9f86d081...
			$ find . -type f -exec sha256sum {} + | cut -d' ' -f1 | vulncheck package-intel files batch --full
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			hashes, err := batch.CollectInputs(args, opts.fromFile, stdinIfPiped())
			if err != nil {
				return err
			}
			hashes = distinct(trimmed(hashes))
			if len(hashes) == 0 {
				return errs.Validation("no hashes: pass them as arguments, --from-file or stdin")
			}

			ctx := cmd.Context()
			combined, bodies, err := sendFileBatches(ctx, pkgintel.New(connect(ctx)), chunks(hashes, maxBatchHashes), trimmed(opts.tier))
			if err != nil {
				return withHint(err)
			}

			r := output.FromCmd(cmd)
			m := combined.Meta
			note(r, i18n.C.PackageIntelBatchMatched, m.Matched, m.TotalSubmitted)
			if n := len(m.Unmatched); n > 0 {
				note(r, i18n.C.PackageIntelBatchUnmatched, n)
			}
			return emitBatch(r, bodies, opts.full, combined.Benchmark, map[string]any{
				"total_submitted": m.TotalSubmitted,
				"matched":         m.Matched,
				"unmatched":       m.Unmatched,
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.fromFile, "from-file", "", i18n.C.PackageIntelFlagFromFile)
	f.StringSliceVar(&opts.tier, "tier", nil, i18n.C.PackageIntelFlagTier)
	f.BoolVarP(&opts.full, "full", "f", false, i18n.C.PackageIntelFlagFullResponse)
	return cmd
}

// sendFileBatches sends each run of hashes and merges the answers into one,
// as sendPackageBatches does; tiers and dataset are the last answer's.
func sendFileBatches(ctx context.Context, client *pkgintel.Client, runs [][]string, tier []string) (*pkgintel.FileBatchResponse, []json.RawMessage, error) {
	combined := &pkgintel.FileBatchResponse{
		Data: []pkgintel.FileRecord{},
		Meta: pkgintel.FileBatchMeta{Unmatched: []string{}},
	}
	var bodies []json.RawMessage
	for _, hashes := range runs {
		page, err := client.BatchFiles(ctx, pkgintel.FileBatchRequest{Hashes: hashes, Tier: tier})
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
		m.Tiers = page.Meta.Tiers
		m.Dataset = page.Meta.Dataset
	}
	combined.Meta.TotalDocuments = len(combined.Data)
	return combined, bodies, nil
}
