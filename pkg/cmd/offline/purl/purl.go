package purl

import (
	"errors"
	"fmt"

	"github.com/package-url/packageurl-go"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/cache"
	"github.com/vulncheck-oss/cli/pkg/cmd/offline/packages"
	"github.com/vulncheck-oss/cli/pkg/cmd/offline/sync"
	"github.com/vulncheck-oss/cli/pkg/db"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/ui"
	"github.com/vulncheck-oss/cli/pkg/utils"
)

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "purl <scheme>",
		Short:   i18n.C.OfflinePurlShort,
		Long:    i18n.C.OfflinePurlLong,
		Example: "vulncheck offline purl \"pkg:hackage/aeson@0.3.2.8\"",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)

			instance, err := packageurl.FromString(args[0])
			if err != nil {
				return err
			}

			if packages.IsOS(instance) {
				return errors.New(i18n.C.OfflinePurlUnsupportedOS)
			}

			indices, err := cache.Indices()
			if err != nil {
				return err
			}

			indexName := packages.IndexFromInstance(instance)

			indexAvailable, err := sync.EnsureIndexSync(indices, indexName, false)
			if err != nil {
				return err
			}

			if !indexAvailable {
				return fmt.Errorf(i18n.C.OfflineIndexRequired, instance.Type)
			}

			indices, err = cache.Indices()
			if err != nil {
				return err
			}

			index := indices.GetIndex(indexName)

			if !r.IsJSON() {
				if err := ui.PurlInstance(instance); err != nil {
					return err
				}
				r.Info(i18n.C.OfflineSearching, index.Name, utils.ParseDate(index.LastUpdated))
			}

			results, stats, err := db.PURLSearch(index.Name, instance)
			if err != nil {
				return err
			}

			// Mirrors research_attributes on the online `purl` lookup.
			var research *sdk.PurlResearchAttributes
			for _, result := range results {
				if result.ResearchAttributes != nil {
					research = result.ResearchAttributes
					break
				}
			}

			if r.IsJSON() {
				combinedOutput := struct {
					Instance           packageurl.PackageURL       `json:"instance"`
					Vulnerabilities    []sdk.PurlVulnerability     `json:"vulnerabilities"`
					ResearchAttributes *sdk.PurlResearchAttributes `json:"research_attributes,omitempty"`
				}{
					Instance:           instance,
					ResearchAttributes: research,
				}
				for _, result := range results {
					combinedOutput.Vulnerabilities = append(combinedOutput.Vulnerabilities, result.Vulnerabilities...)
				}
				return r.JSON(combinedOutput)
			}

			if research != nil && research.IsMalicious {
				r.Warn(i18n.C.PurlMalicious, args[0], research.MaliciousSource)
			}

			vulnsFound := 0
			for _, result := range results {
				vulnsFound += len(result.Vulnerabilities)
			}

			r.Stat(i18n.C.StatResultsFound, fmt.Sprintf("%d", len(results)))
			r.Stat(i18n.C.StatVulnsFound, fmt.Sprintf("%d", vulnsFound))
			r.Stat(i18n.C.StatSearchDuration, stats.Duration.String())

			for _, result := range results {
				if err := ui.PurlVulns(result.Vulnerabilities); err != nil {
					return err
				}
			}

			return nil
		},
	}

	return cmd
}
