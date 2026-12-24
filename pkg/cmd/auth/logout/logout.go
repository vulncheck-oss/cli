package logout

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: i18n.C.AuthLogoutShort,
		RunE: func(cmd *cobra.Command, args []string) error {
			res := config.Resolve()

			// Logout can only clear the config file. When a token environment
			// variable supplies the active token, proceeding would revoke the
			// *environment* token server-side (config.Token() returns it)
			// while deleting a different token from disk, then report success
			// even though CheckAuth still passes off the env var. Refuse
			// instead.
			if res.FromEnv() {
				e := errs.Validation(
					i18n.C.LogoutEnvSet,
					res.EnvVar)
				if res.Shadowed {
					return e.WithHint(
						i18n.C.LogoutEnvSetShadowedHint,
						res.UnsetHint())
				}
				return e.WithHint(
					i18n.C.LogoutEnvSetHint,
					res.UnsetHint())
			}

			if res.ConfigToken == "" {
				return errs.AuthRequired(i18n.C.ErrorNoToken)
			}

			// Revoke the config-file token specifically, not whatever
			// Resolve() happened to prefer.
			_, err := session.InvalidateToken(res.ConfigToken)
			if err == nil {
				if err := config.RemoveToken(); err != nil {
					return ui.Danger(i18n.C.AuthLogoutErrorFailed)
				}
				ui.Success(i18n.C.AuthLogoutTokenRemoved)
				return nil
			}
			if errors.Is(err, sdk.ErrorUnauthorized) {
				if err := config.RemoveToken(); err != nil {
					return ui.Danger(i18n.C.AuthLogoutErrorInvalidToken)
				}
				ui.Info(i18n.C.AuthLogoutErrorInvalidToken)
				return nil
			}

			return err
		},
	}

	return cmd
}
