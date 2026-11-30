package scan

import (
	"fmt"
	"time"

	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/internal/tasks"
	"github.com/vulncheck-oss/cli/pkg/bill"
	"github.com/vulncheck-oss/cli/pkg/cache"

	"github.com/anchore/syft/syft/sbom"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/fumeapp/taskin"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/models"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

// scanEnvelope is the JSON payload emitted by `vulncheck scan --json`.
// SchemaVersion identifies the CLI's wire shape (see internal/output).
// SbomOnly / SbomOutputFile are populated when the caller passed
// --sbom-only, so agents can tell a "successful no-vuln-lookup" run
// apart from a normal empty-result run.
type scanEnvelope struct {
	SchemaVersion   int                                `json:"schema_version"`
	Vulnerabilities []models.ScanResultVulnerabilities `json:"vulnerabilities,omitempty"`
	SbomOnly        bool                               `json:"sbom_only,omitempty"`
	SbomOutputFile  string                             `json:"sbom_output_file,omitempty"`
	Unprocessed     []models.UnprocessedComponent      `json:"unprocessed,omitempty"`
	Malicious       []models.MaliciousComponent        `json:"malicious,omitempty"`
}

type Options struct {
	File        bool
	FileName    string
	SbomFile    string
	SbomInput   string
	SbomOnly    bool
	Cpes        bool
	Offline     bool
	OfflineMeta bool
	DisableUI   bool
	WarnOnIndex bool
	Enrich      []string
}

func Command() *cobra.Command {
	opts := &Options{
		FileName: "output.json",
	}

	cmd := &cobra.Command{
		Use:     "scan <path>",
		Short:   i18n.C.ScanShort,
		Example: i18n.C.ScanExample,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			ctx := cmd.Context()

			if opts.SbomInput == "" && len(args) < 1 {
				return ui.Error(i18n.C.ScanErrorDirectoryRequired)
			}

			// Enrichment only kicks in during SBOM generation. Reading a
			// pre-built SBOM via --sbom-input-file skips generation, so
			// --enrich would silently do nothing — hard-fail instead of
			// pretending the flag took effect.
			if opts.SbomInput != "" && len(opts.Enrich) > 0 {
				return ui.Error("--enrich has no effect when reading a pre-built SBOM via --sbom-input-file")
			}

			// Enrichment fetches metadata from proxy.golang.org, Maven Central,
			// NPM and PyPI — none of which are reachable in offline mode. Fail
			// loudly rather than silently produce an SBOM missing the metadata
			// the user opted in for.
			if opts.Offline && len(opts.Enrich) > 0 {
				return ui.Error("--enrich requires network access and cannot be combined with --offline")
			}

			// Reject unrecognised scopes before cataloguing starts. An unknown
			// scope is otherwise a silent no-op, which reads as success while
			// producing an SBOM without the metadata the user opted in for.
			if err := bill.ValidateEnrich(opts.Enrich); err != nil {
				return ui.Error(err)
			}

			var sbm *sbom.SBOM
			var inputRefs []bill.InputSbomRef
			var purls []models.PurlDetail
			var cpes []string
			var cpeVulns []models.ScanResultVulnerabilities
			var purlVulns []models.ScanResultVulnerabilities
			var vulns []models.ScanResultVulnerabilities
			// unprocessed holds components the API could not assess. They are
			// absent from vulns entirely, so without reporting them a partial
			// scan is indistinguishable from a clean one.
			var unprocessed []models.UnprocessedComponent
			// malicious holds components VulnCheck research flags as malicious.
			// They rarely carry a CVE, so they are reported on their own.
			var malicious []models.MaliciousComponent
			// metaAvailable tracks whether the vulncheck-nvd2 index was
			// usable. When --offline-meta is requested but the index is
			// missing (with --warn-on-index), we still surface the CVEs
			// we found - just without empty score columns - and tell the
			// user how to populate them.
			metaAvailable := true

			var result models.ScanResult

			startTime := time.Now()

			scanTasks := taskin.Tasks{}

			if opts.SbomInput != "" {
				scanTasks = append(scanTasks, taskin.Task{
					Title: fmt.Sprintf("Loading SBOM from %s", opts.SbomInput),
					Task: func(t *taskin.Task) error {
						var err error
						sbm, inputRefs, err = bill.LoadSBOM(opts.SbomInput)
						if err != nil {
							return err
						}
						t.Title = fmt.Sprintf("Loaded SBOM from %s", opts.SbomInput)
						return nil
					},
				})
			} else {
				scanTasks = append(scanTasks, taskin.Task{
					Title: i18n.C.ScanSbomStart,
					Task: func(t *taskin.Task) error {
						var err error
						sbm, err = bill.GetSBOM(args[0], bill.SBOMOptions{Enrich: opts.Enrich})
						if err != nil {
							return err
						}
						t.Title = i18n.C.ScanSbomEnd
						return nil
					},
				})
			}

			if !opts.SbomOnly {
				scanTasks = append(scanTasks, taskin.Tasks{
					{
						Title: i18n.C.ScanExtractPurlStart,
						Task: func(t *taskin.Task) error {
							purls = bill.GetPURLDetail(sbm, inputRefs)
							t.Title = fmt.Sprintf(i18n.C.ScanExtractPurlEnd, len(purls))
							return nil
						},
					},
				}...)

				if !opts.Offline && opts.Cpes {
					return ui.Error("CPE extraction/scanning for online mode is coming soon")
				}

				if opts.Cpes {
					scanTasks = append(scanTasks, taskin.Tasks{
						{
							Title: i18n.C.ScanExtractCpeStart,
							Task: func(t *taskin.Task) error {
								cpes = bill.GetCPEDetail(sbm, inputRefs)
								t.Title = fmt.Sprintf(i18n.C.ScanExtractCpeEnd, len(cpes))
								return nil
							},
						},
					}...)
				}

				if opts.Offline {
					if opts.Cpes {
						scanTasks = append(scanTasks, taskin.Tasks{
							{
								Title: i18n.C.ScanScanCpeStartOffline,
								Task: func(t *taskin.Task) error {
									indices, err := cache.Indices()
									if err != nil {
										return err
									}

									results, err := bill.GetOfflineCpeVulns(indices, cpes, func(cur int, total int) {
										t.Title = fmt.Sprintf(i18n.C.ScanScanCpeProgressOffline, cur, total)
										t.Progress(cur, total)
									}, opts.WarnOnIndex)
									if err != nil {
										return err
									}
									cpeVulns = results
									t.Title = fmt.Sprintf(i18n.C.ScanScanCpeEndOffline, len(cpeVulns), len(cpes))
									return nil
								},
							},
						}...)
					}
					scanTasks = append(scanTasks, taskin.Tasks{
						{
							Title: i18n.C.ScanScanPurlStartOffline,
							Task: func(t *taskin.Task) error {
								indices, err := cache.Indices()
								if err != nil {
									return err
								}

								results, err := bill.GetOfflineVulns(indices, purls, func(cur int, total int) {
									t.Title = fmt.Sprintf(i18n.C.ScanScanPurlProgressOffline, cur, total)
									t.Progress(cur, total)
								}, opts.WarnOnIndex)
								if err != nil {
									return err
								}
								purlVulns = results.Vulnerabilities
								malicious = results.Malicious
								t.Title = fmt.Sprintf(i18n.C.ScanScanPurlEndOffline, len(purlVulns), len(purls))
								vulns = append(cpeVulns, purlVulns...)
								bill.SortResults(vulns)
								result = models.ScanResult{
									Vulnerabilities: vulns,
									Unprocessed:     unprocessed,
									Malicious:       malicious,
								}
								return nil
							},
						},
					}...)
					if opts.OfflineMeta {
						scanTasks = append(scanTasks, taskin.Tasks{
							{
								Title: i18n.C.ScanVulnOfflineMetaStart,
								Task: func(t *taskin.Task) error {
									indices, _ := cache.Indices()
									results, ok, err := bill.GetOfflineMeta(indices, vulns, opts.WarnOnIndex)
									if err != nil {
										return err
									}
									vulns = results
									metaAvailable = ok
									if ok {
										t.Title = i18n.C.ScanVulnOfflineMetaEnd
									} else {
										t.Title = i18n.C.ScanVulnOfflineMetaUnavailable
									}
									result = models.ScanResult{
										Vulnerabilities: vulns,
										Unprocessed:     unprocessed,
										Malicious:       malicious,
									}
									return nil
								},
							},
						}...)
					}
				} else {
					scanTasks = append(scanTasks, taskin.Tasks{
						{
							Title: i18n.C.ScanScanPurlStart,
							Task: func(t *taskin.Task) error {
								results, err := bill.GetBatchVulns(ctx, purls, func(cur int, total int) {
									t.Title = fmt.Sprintf(i18n.C.ScanScanPurlProgress, cur, total)
									t.Progress(cur, total)
								})
								if err != nil {
									return err
								}
								purlVulns = results.Vulnerabilities
								unprocessed = results.Unprocessed
								malicious = results.Malicious
								t.Title = fmt.Sprintf(i18n.C.ScanScanPurlEnd, len(purlVulns), len(purls))
								if len(unprocessed) > 0 {
									t.Title = fmt.Sprintf(i18n.C.ScanScanPurlEndPartial,
										len(purlVulns), len(purls)-len(unprocessed), len(purls))
								}
								vulns = purlVulns
								return nil
							},
						},
						{
							Title: i18n.C.ScanVulnMetaStart,
							Task: func(t *taskin.Task) error {
								results, err := bill.GetMeta(ctx, vulns)
								if err != nil {
									return err
								}
								vulns = results
								t.Title = i18n.C.ScanVulnMetaEnd
								result = models.ScanResult{
									Vulnerabilities: vulns,
									Unprocessed:     unprocessed,
									Malicious:       malicious,
								}
								return nil
							},
						},
					}...)
				}
			}

			if opts.SbomFile != "" {
				scanTasks = append(scanTasks, taskin.Task{
					Title: fmt.Sprintf("Saving SBOM to %s", opts.SbomFile),
					Task: func(t *taskin.Task) error {
						if err := bill.SaveSBOM(sbm, opts.SbomFile); err != nil {
							return err
						}
						t.Title = fmt.Sprintf("SBOM saved to %s", opts.SbomFile)
						return nil
					},
				})
			}

			if !opts.SbomOnly && opts.File {
				scanTasks = append(scanTasks, taskin.Task{
					Title: fmt.Sprintf("Saving results to %s", opts.FileName),
					Task: func(t *taskin.Task) error {
						if err := ui.JsonFile(result, opts.FileName); err != nil {
							return err
						}
						t.Title = fmt.Sprintf("Results saved to %s", opts.FileName)
						return nil
					},
				})
			}

			// Progress UI is suppressed in JSON mode (would corrupt stdout)
			// and whenever the caller explicitly asks for --disable-ui.
			// taskin's own DisableUI still writes status to stdout, so we
			// bypass its runner entirely in headless mode (see internal/tasks).
			disableUI := opts.DisableUI || r.IsJSON() || !r.Interactive()

			if disableUI {
				if err := tasks.RunHeadless(scanTasks, nil); err != nil {
					return err
				}
			} else {
				runners := taskin.New(scanTasks, taskin.Config{
					ProgressOptions: []progress.Option{
						progress.WithScaledGradient("#6667AB", "#34D399"),
						progress.WithWidth(20),
						progress.WithoutPercentage(),
					},
				})
				if err := runners.Run(); err != nil {
					return err
				}
			}

			if opts.SbomOnly {
				if r.IsJSON() {
					// Give agents a positive completion signal even when no
					// vulnerability lookup ran; keeps `scan --sbom-only --json`
					// from emitting nothing on stdout.
					return r.JSON(scanEnvelope{
						SchemaVersion:  output.SchemaVersion,
						SbomOnly:       true,
						SbomOutputFile: opts.SbomFile,
					})
				}
				if opts.SbomFile != "" {
					r.Info("SBOM generation completed successfully")
				}
				return nil
			}

			if r.IsJSON() {
				return r.JSON(scanEnvelope{
					SchemaVersion:   output.SchemaVersion,
					Vulnerabilities: result.Vulnerabilities,
					Unprocessed:     result.Unprocessed,
					Malicious:       result.Malicious,
				})
			}

			if len(vulns) == 0 {
				r.Info(i18n.C.ScanNoCvesFound, len(purls))
			} else {
				// Hide score columns whenever we don't have nvd2 metadata
				// (either explicitly skipped, or the index wasn't cached).
				hideScores := opts.Offline && (!opts.OfflineMeta || !metaAvailable)
				if err := ui.ScanResults(result.Vulnerabilities, hideScores); err != nil {
					return err
				}
				if opts.OfflineMeta && !metaAvailable {
					r.Info("%s", i18n.C.ScanVulnOfflineMetaUnavailable)
				}
			}

			// A malicious package is a finding in its own right, usually without a
			// CVE, so it is listed in full whatever else the scan found.
			if len(result.Malicious) > 0 {
				r.Warn(i18n.C.ScanMalicious, len(result.Malicious))
				for _, item := range result.Malicious {
					if item.Source != "" {
						r.Warn("  %s (%s)", item.Purl, item.Source)
					} else {
						r.Warn("  %s", item.Purl)
					}
				}
			}

			// Outside the if/else above: an incomplete scan needs stating
			// whether or not anything was found. All of it goes through Warn so
			// the header and the list stay on one stream and survive --quiet.
			if len(result.Unprocessed) > 0 {
				r.Warn(i18n.C.ScanUnprocessed, len(result.Unprocessed), len(purls))

				// A large SBOM can skip hundreds; the full list is in the JSON
				// output rather than flooding the terminal with it.
				const shown = 10
				for i, item := range result.Unprocessed {
					if i == shown {
						r.Warn(i18n.C.ScanUnprocessedMore, len(result.Unprocessed)-shown)
						break
					}
					r.Warn("  %s (%s)", item.Purl, item.Reason)
				}
			}

			r.Info(i18n.C.ScanBenchmark, time.Since(startTime))
			return nil
		},
	}

	cmd.Flags().BoolVarP(&opts.File, "file", "f", false, i18n.C.FlagSaveResults)
	cmd.Flags().StringVarP(&opts.FileName, "file-name", "n", "output.json", i18n.C.FlagSpecifyFile)
	cmd.Flags().StringVarP(&opts.SbomFile, "sbom-output-file", "o", "", i18n.C.FlagSpecifySbomFile)
	cmd.Flags().StringVarP(&opts.SbomInput, "sbom-input-file", "i", "", i18n.C.FlagSpecifySbomInput)
	cmd.Flags().BoolVarP(&opts.SbomOnly, "sbom-only", "s", false, i18n.C.FlagSpecifySbomOnly)
	cmd.Flags().BoolVarP(&opts.Cpes, "include-cpes", "c", false, i18n.C.FlagIncludeCpes)
	cmd.Flags().BoolVar(&opts.Offline, "offline", false, "Use offline mode to find CVEs - requires indices to be cached")
	cmd.Flags().BoolVar(&opts.OfflineMeta, "offline-meta", false, "Use with offline mode to populate CVE metadata - requires the vulncheck-nvd2 index to be cached")
	cmd.Flags().BoolVar(&opts.WarnOnIndex, "warn-on-index", false, "When an index is not present locally, show a warning instead of shutting down")
	cmd.Flags().BoolVar(&opts.DisableUI, "disable-ui", false, "Disable interactive UI elements (progress bars, spinners)")
	cmd.Flags().StringSliceVar(&opts.Enrich, "enrich", nil, i18n.C.FlagEnrich)

	return cmd
}
