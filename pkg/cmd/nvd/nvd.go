package nvd

import (
	"strconv"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/session"
)

// The nvd commands mirror VulnCheck's NVD API 2.0 compatible endpoints and nothing more:
// one subcommand per endpoint, one flag per query parameter, values sent unchanged, and
// validation left to the API, which answers a bad value with a 400 naming the parameter.
// Each command makes exactly one request; callers page with --cursor (or --start-index
// on `nvd source`), the way the API itself does.
//
// The parameters are written out per endpoint rather than derived, for the same reason
// pkg/cmd/advisory gives: the set that reaches the wire wants to be read and reviewed.

type kind int

const (
	text kind = iota
	number
	flag
)

// param is one API query parameter and the flag that sends it.
type param struct {
	name  string // the API's parameter name, sent on the wire
	flag  string // the CLI flag, the parameter name in kebab-case
	kind  kind
	usage string
}

type endpoint struct {
	use     string
	short   func() string
	path    string
	dataKey string // the response key holding the record array
	params  []param
}

// The paging parameters every endpoint takes. /source/2.0 takes no cursor.
func resultsPerPage() param {
	return param{"resultsPerPage", "results-per-page", number, i18n.C.NvdFlagResultsPerPage}
}

func startIndex() param {
	return param{"startIndex", "start-index", number, i18n.C.NvdFlagStartIndex}
}

func cursor() param {
	return param{"cursor", "cursor", text, i18n.C.NvdFlagCursor}
}

func lastModParams() []param {
	return []param{
		{"lastModStartDate", "last-mod-start-date", text, i18n.C.NvdFlagLastModStart},
		{"lastModEndDate", "last-mod-end-date", text, i18n.C.NvdFlagLastModEnd},
	}
}

func endpoints() []endpoint {
	return []endpoint{
		{
			use:     "cves",
			short:   func() string { return i18n.C.NvdCvesShort },
			path:    sdk.NvdCvesPath,
			dataKey: "vulnerabilities",
			params: append(append([]param{
				{"cveId", "cve-id", text, i18n.C.NvdFlagCveID},
				{"cveIds", "cve-ids", text, i18n.C.NvdFlagCveIDs},
				{"cpeName", "cpe-name", text, i18n.C.NvdFlagCpeName},
				{"isVulnerable", "is-vulnerable", flag, i18n.C.NvdFlagIsVulnerable},
				{"virtualMatchString", "virtual-match-string", text, i18n.C.NvdFlagVirtualMatch},
				{"versionStart", "version-start", text, i18n.C.NvdFlagVersionStart},
				{"versionStartType", "version-start-type", text, i18n.C.NvdFlagBoundType},
				{"versionEnd", "version-end", text, i18n.C.NvdFlagVersionEnd},
				{"versionEndType", "version-end-type", text, i18n.C.NvdFlagBoundType},
				{"vulnStatuses", "vuln-statuses", text, i18n.C.NvdFlagVulnStatuses},
				{"cveTag", "cve-tag", text, i18n.C.NvdFlagCveTag},
				{"noRejected", "no-rejected", flag, i18n.C.NvdFlagNoRejected},
				{"hasKev", "has-kev", flag, i18n.C.NvdFlagHasKev},
				{"vcVulnerableCPEs", "vc-vulnerable-cpes", flag, i18n.C.NvdFlagVcVulnerableCPEs},
				{"pubStartDate", "pub-start-date", text, i18n.C.NvdFlagPubStart},
				{"pubEndDate", "pub-end-date", text, i18n.C.NvdFlagPubEnd},
			}, lastModParams()...),
				param{"sourceIdentifier", "source-identifier", text, i18n.C.NvdFlagSourceIdentifier},
				resultsPerPage(), startIndex(), cursor(),
			),
		},
		{
			use:     "cvehistory",
			short:   func() string { return i18n.C.NvdCveHistoryShort },
			path:    sdk.NvdCveHistoryPath,
			dataKey: "cveChanges",
			params: []param{
				{"cveId", "cve-id", text, i18n.C.NvdFlagHistoryCveID},
				{"eventName", "event-name", text, i18n.C.NvdFlagEventName},
				{"changeStartDate", "change-start-date", text, i18n.C.NvdFlagChangeStart},
				{"changeEndDate", "change-end-date", text, i18n.C.NvdFlagChangeEnd},
				resultsPerPage(), startIndex(), cursor(),
			},
		},
		{
			use:     "cpes",
			short:   func() string { return i18n.C.NvdCpesShort },
			path:    sdk.NvdCpesPath,
			dataKey: "products",
			params: append(append([]param{
				{"cpeNameId", "cpe-name-id", text, i18n.C.NvdFlagCpeNameID},
				{"cpeMatchString", "cpe-match-string", text, i18n.C.NvdFlagCpeMatchString},
				{"matchCriteriaId", "match-criteria-id", text, i18n.C.NvdFlagMatchCriteriaCpes},
			}, lastModParams()...),
				resultsPerPage(), startIndex(), cursor(),
			),
		},
		{
			use:     "cpematch",
			short:   func() string { return i18n.C.NvdCpeMatchShort },
			path:    sdk.NvdCpeMatchPath,
			dataKey: "matchStrings",
			params: append(append([]param{
				{"cveId", "cve-id", text, i18n.C.NvdFlagCpeMatchCveID},
				{"matchCriteriaId", "match-criteria-id", text, i18n.C.NvdFlagMatchCriteriaID},
			}, lastModParams()...),
				resultsPerPage(), startIndex(), cursor(),
			),
		},
		{
			use:     "source",
			short:   func() string { return i18n.C.NvdSourceShort },
			path:    sdk.NvdSourcePath,
			dataKey: "sources",
			params: append(append([]param{
				{"sourceIdentifier", "source-identifier", text, i18n.C.NvdFlagSourceOnly},
			}, lastModParams()...),
				resultsPerPage(), startIndex(),
			),
		},
	}
}

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nvd <command>",
		Short: i18n.C.NvdShort,
	}
	for _, ep := range endpoints() {
		cmd.AddCommand(subcommand(ep))
	}
	return cmd
}

func subcommand(ep endpoint) *cobra.Command {
	texts := map[string]*string{}
	numbers := map[string]*int{}
	flags := map[string]*bool{}
	var full bool

	cmd := &cobra.Command{
		Use:   ep.use + " [flags]",
		Short: ep.short(),
		// Every filter is a flag. Accepting a positional would drop it and answer a
		// broader question than the one asked.
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)

			var params []sdk.NvdParam
			for _, p := range ep.params {
				// Changed rather than non-zero: an empty --cursor is a real request,
				// and an unset number must leave the API's default in place.
				if !cmd.Flags().Changed(p.flag) {
					continue
				}
				var value string
				switch p.kind {
				case number:
					value = strconv.Itoa(*numbers[p.flag])
				case flag:
					value = strconv.FormatBool(*flags[p.flag])
				default:
					value = *texts[p.flag]
				}
				params = append(params, sdk.NvdParam{Name: p.name, Value: value})
			}

			response, err := session.ConnectWithContext(cmd.Context(), config.Token()).GetNvd(ep.path, params)
			if err != nil {
				return err
			}

			r.Info(i18n.C.NvdFound, response.ResultsPerPage, response.TotalResults)
			if response.NextCursor != "" {
				r.Info(i18n.C.NvdNextCursor, response.NextCursor)
			}

			if full {
				return r.JSON(response.Raw())
			}
			return r.JSON(response.Records(ep.dataKey))
		},
	}

	for _, p := range ep.params {
		switch p.kind {
		case number:
			numbers[p.flag] = cmd.Flags().Int(p.flag, 0, p.usage)
		case flag:
			flags[p.flag] = cmd.Flags().Bool(p.flag, false, p.usage)
		default:
			texts[p.flag] = cmd.Flags().String(p.flag, "", p.usage)
		}
	}
	cmd.Flags().BoolVarP(&full, "full", "f", false, i18n.C.NvdFlagFullResponse)

	return cmd
}
