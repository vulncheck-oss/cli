package ipintel

import (
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"slices"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/cache"
	"github.com/vulncheck-oss/cli/pkg/cmd/offline/sync"
	"github.com/vulncheck-oss/cli/pkg/db"
	"github.com/vulncheck-oss/cli/pkg/utils"
)

func Command() *cobra.Command {
	var country, asn, cidr, countryCode, hostname, id string

	validTimeframes := []string{"3d", "10d", "30d"}

	cmd := &cobra.Command{
		Use:     "ipintel <3d|10d|30d> [flags]",
		Short:   i18n.C.OfflineIpintelShort,
		Long:    i18n.C.OfflineIpintelLong,
		Example: "vulncheck offline ipintel 3d --country=Sweden",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("%s%s", i18n.C.IpintelTimeframeRequired, i18n.UsageSuffix(cmd))
			}
			if !slices.Contains(validTimeframes, args[0]) {
				return fmt.Errorf("%s%s", fmt.Sprintf(i18n.C.IpintelTimeframeInvalid, args[0], validTimeframes), i18n.UsageSuffix(cmd))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)

			if country == "" && asn == "" && cidr == "" && countryCode == "" && hostname == "" && id == "" {
				return fmt.Errorf("%s%s", i18n.C.IpintelFilterRequired, i18n.UsageSuffix(cmd))
			}

			indices, err := cache.Indices()
			if err != nil {
				return err
			}

			indexAvailable, err := sync.EnsureIndexSync(indices, fmt.Sprintf("ipintel-%s", args[0]), false)
			if err != nil {
				return err
			}

			if !indexAvailable {
				return fmt.Errorf(i18n.C.OfflineIndexRequired, fmt.Sprintf("ipintel-%s", args[0]))
			}

			indices, err = cache.Indices()
			if err != nil {
				return err
			}

			index := indices.GetIndex(fmt.Sprintf("ipintel-%s", args[0]))
			if index == nil {
				return fmt.Errorf(i18n.C.IpintelNotCached, args[0])
			}

			if !r.IsJSON() {
				r.Info(i18n.C.OfflineSearching, index.Name, utils.ParseDate(index.LastUpdated))
			}

			results, stats, err := db.IPIntelSearch(index.Name, country, asn, cidr, countryCode, hostname, id)
			if err != nil {
				return err
			}

			if r.IsJSON() {
				return r.JSON(results)
			}

			r.Stat(i18n.C.StatResultsFound, fmt.Sprintf("%d", len(results)))
			r.Stat(i18n.C.StatSearchDuration, stats.Duration.String())

			for i, result := range results {
				if i >= 10 {
					break
				}
				r.Info(i18n.C.IpintelResultLine,
					i+1, result.IP, result.Country, result.ASN, result.Type.ID)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&country, "country", "", i18n.C.IpintelFlagCountry)
	cmd.Flags().StringVar(&asn, "asn", "", i18n.C.IpintelFlagASN)
	cmd.Flags().StringVar(&cidr, "cidr", "", i18n.C.IpintelFlagCIDR)
	cmd.Flags().StringVar(&countryCode, "country-code", "", i18n.C.IpintelFlagCountryCode)
	cmd.Flags().StringVar(&hostname, "hostname", "", i18n.C.IpintelFlagHostname)
	cmd.Flags().StringVar(&id, "id", "", i18n.C.IpintelFlagID)

	return cmd
}

func AliasCommands() []*cobra.Command {
	timeframes := []struct {
		short string
		days  int
	}{
		{"3d", 3},
		{"10d", 10},
		{"30d", 30},
	}
	var commands []*cobra.Command

	for _, tf := range timeframes {
		shortTf := tf.short
		days := tf.days
		aliasCmd := &cobra.Command{
			Use:     fmt.Sprintf("ipintel-%s [flags]", shortTf),
			Short:   fmt.Sprintf(i18n.C.OfflineIpintelAliasShort, days),
			Long:    fmt.Sprintf(i18n.C.OfflineIpintelAliasLong, days),
			Example: fmt.Sprintf("vulncheck offline ipintel-%s --country=Sweden", shortTf),
			RunE: func(cmd *cobra.Command, args []string) error {
				mainCmd := Command()

				cmd.Flags().VisitAll(func(f *pflag.Flag) {
					if f.Changed {
						_ = mainCmd.Flags().Set(f.Name, f.Value.String())
					}
				})

				mainCmd.SetArgs(append([]string{shortTf}, args...))
				return mainCmd.Execute()
			},
		}

		mainCmd := Command()
		aliasCmd.Flags().AddFlagSet(mainCmd.Flags())

		commands = append(commands, aliasCmd)
	}

	return commands
}
