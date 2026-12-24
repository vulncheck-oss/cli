package root

import (
	"os"

	"github.com/vulncheck-oss/cli/pkg/i18n"
)

func authHelp() string {
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		return i18n.C.AuthHelpGitHubActions
	}

	if os.Getenv("CI") != "" {
		return i18n.C.AuthHelpCI
	}

	return i18n.C.AuthHelpDefault
}
