package upgrade

import (
	"fmt"
	"strings"

	"github.com/hashicorp/go-version"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/utils"
)

func LatestCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "latest",
		Short: i18n.C.UpgradeLatestShort,
		Long:  i18n.C.UpgradeLatestLong,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpgradeLatest(force)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.C.UpgradeFlagForce)

	session.DisableAuthCheck(cmd)
	return cmd
}

func runUpgradeLatest(force bool) error {
	currentVersion := utils.TrimVersionString()

	release, err := getLatestRelease()
	if err != nil {
		return fmt.Errorf(i18n.C.UpgradeFetchLatestFailed, err)
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")

	// Check if we need to upgrade (unless forced)
	if !force {
		// Handle development version
		if currentVersion == "DEV" || currentVersion == "" {
			fmt.Printf(i18n.C.UpgradeFromDev, latestVersion)
		} else {
			currentV, err := version.NewVersion(currentVersion)
			if err != nil {
				return fmt.Errorf(i18n.C.UpgradeInvalidCurrent, err)
			}

			latestV, err := version.NewVersion(latestVersion)
			if err != nil {
				return fmt.Errorf(i18n.C.UpgradeInvalidLatest, err)
			}

			if !latestV.GreaterThan(currentV) {
				fmt.Printf(i18n.C.UpgradeAlreadyLatest, currentVersion)
				return nil
			}

			fmt.Printf(i18n.C.UpgradeFromTo, currentVersion, latestVersion)
		}
	} else {
		if currentVersion == "DEV" || currentVersion == "" {
			fmt.Printf(i18n.C.UpgradeForceFromDev, latestVersion)
		} else {
			fmt.Printf(i18n.C.UpgradeForceFromTo, currentVersion, latestVersion)
		}
	}

	assetName, err := utils.GetPlatformAssetName(latestVersion)
	if err != nil {
		return fmt.Errorf(i18n.C.UpgradePlatformAssetFailed, err)
	}

	var downloadURL string
	for _, asset := range release.Assets {
		if asset.Name == assetName {
			downloadURL = asset.BrowserDownloadURL
			break
		}
	}

	if downloadURL == "" {
		return fmt.Errorf(i18n.C.UpgradeAssetNotFound, assetName, release.TagName)
	}

	if err := downloadAndInstall(downloadURL, assetName, currentVersion); err != nil {
		return fmt.Errorf(i18n.C.UpgradeInstallFailed, err)
	}

	fmt.Printf(i18n.C.UpgradeSuccess, latestVersion)
	fmt.Printf(i18n.C.UpgradeChangelog, latestVersion)

	return nil
}
