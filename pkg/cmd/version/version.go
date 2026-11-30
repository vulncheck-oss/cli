package version

import (
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/build"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/session"
)

// versionInfo is the JSON payload for `vulncheck version --json`.
// Agents probe the CLI's version up-front to decide which flags they can
// safely use; keeping this shape stable across releases is the contract.
type versionInfo struct {
	SchemaVersion int    `json:"schema_version"`
	Version       string `json:"version"`
	BuildDate     string `json:"build_date,omitempty"`
	ChangelogURL  string `json:"changelog_url"`
}

// Short describes the version output; the root command's --version flag
// reuses it.
const Short = "Show the current version, build date, and changelog URL"

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: Short,
		RunE: func(cmd *cobra.Command, args []string) error {
			return Run(cmd)
		},
	}
	session.DisableAuthCheck(cmd)
	return cmd
}

// Run prints the version, as `vulncheck version` and `vulncheck --version`
// both do.
func Run(cmd *cobra.Command) error {
	r := output.FromCmd(cmd)
	if r.IsJSON() {
		return r.JSON(versionInfo{
			SchemaVersion: output.SchemaVersion,
			Version:       build.Version,
			BuildDate:     build.Date,
			ChangelogURL:  session.ChangelogURL(build.Version),
		})
	}
	r.Println(session.VersionFormat(build.Version, build.Date))
	return nil
}
