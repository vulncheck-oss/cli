package upgrade

import (
	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/fumeapp/taskin"
	"github.com/hashicorp/go-version"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/build"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/utils"
)

func StatusCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "status",
		Short: i18n.C.UpgradeStatusShort,
		Long:  i18n.C.UpgradeStatusLong,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runStatus()
		},
	}

	session.DisableAuthCheck(cmd)
	return cmd
}

func runStatus() error {
	currentVersion := utils.TrimVersionString()

	var release *Release
	var latestVersion string
	var assetName string
	var assetExists bool
	var isDevelopmentBuild bool

	// Check if this is a development build
	if currentVersion == "DEV" || currentVersion == "" {
		isDevelopmentBuild = true
	}

	tasks := taskin.Tasks{}

	// Task 1: Display current version
	tasks = append(tasks, taskin.Task{
		Title: i18n.C.UpgradeCheckingCurrent,

		Task: func(t *taskin.Task) error {
			if isDevelopmentBuild {
				t.Title = fmt.Sprintf(i18n.C.UpgradeCurrentDev, build.Version)
			} else {
				t.Title = fmt.Sprintf(i18n.C.UpgradeCurrent, currentVersion)
			}
			return nil
		},
	})

	// Task 2: Fetch latest release from GitHub
	tasks = append(tasks, taskin.Task{
		Title: i18n.C.UpgradeFetchingLatest,
		Task: func(t *taskin.Task) error {
			var err error
			release, err = getLatestRelease()
			if err != nil {
				return fmt.Errorf(i18n.C.UpgradeFetchLatestFailed, err)
			}
			latestVersion = utils.TrimVersionString(release.TagName)
			t.Title = fmt.Sprintf(i18n.C.UpgradeLatestAvailable, latestVersion)
			return nil
		},
	})

	// Task 3: Check platform compatibility
	tasks = append(tasks, taskin.Task{
		Title: i18n.C.UpgradeCheckingPlatform,
		Task: func(t *taskin.Task) error {
			var err error
			assetName, err = utils.GetPlatformAssetName(latestVersion)
			if err != nil {
				return fmt.Errorf(i18n.C.UpgradePlatformAssetFailed, err)
			}

			assetExists = false
			for _, asset := range release.Assets {
				if asset.Name == assetName {
					assetExists = true
					break
				}
			}

			if !assetExists {
				t.Title = fmt.Sprintf(i18n.C.UpgradePlatformUnavailable, assetName)
				return nil
			}

			t.Title = fmt.Sprintf(i18n.C.UpgradePlatformFound, assetName)
			return nil
		},
	})

	// Run all tasks
	runners := taskin.New(tasks, taskin.Config{
		DisableUI: false,
		ProgressOptions: []progress.Option{
			progress.WithScaledGradient("#6667AB", "#34D399"),
			progress.WithWidth(20),
			progress.WithoutPercentage(),
		},
	})

	if err := runners.Run(); err != nil {
		return err
	}

	// Display final results after tasks complete
	fmt.Println() // Add some spacing

	if !assetExists {
		fmt.Printf(i18n.C.UpgradePlatformUnavailableFor, assetName, latestVersion)
		return nil
	}

	if isDevelopmentBuild {
		fmt.Printf(i18n.C.UpgradeLatestStable, latestVersion)
		fmt.Printf(i18n.C.UpgradeReleaseNotes, latestVersion)
		fmt.Println(i18n.C.UpgradeRunLatestInstall)
		return nil
	}

	// Compare versions for release builds
	currentV, err := version.NewVersion(currentVersion)
	if err != nil {
		return fmt.Errorf(i18n.C.UpgradeInvalidCurrent, err)
	}

	latestV, err := version.NewVersion(latestVersion)
	if err != nil {
		return fmt.Errorf(i18n.C.UpgradeInvalidLatest, err)
	}

	if latestV.GreaterThan(currentV) {
		fmt.Printf(i18n.C.UpgradeAvailable, currentVersion, latestVersion)
		fmt.Printf(i18n.C.UpgradeReleaseNotes, latestVersion)
		fmt.Println(i18n.C.UpgradeRunLatestUpdate)
	} else if latestV.Equal(currentV) {
		fmt.Printf(i18n.C.UpgradeRunningLatest, currentVersion)
	} else {
		fmt.Printf(i18n.C.UpgradeRunningNewer, currentVersion, latestVersion)
	}

	return nil
}
