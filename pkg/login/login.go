package login

import (
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/i18n"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/huh/spinner"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

// GuardEnvToken refuses a login when a token environment variable is set.
// Every login path writes to the config file, but Resolve() prefers the
// environment — so the write would be dead on arrival. Previously these paths
// verified the pasted token, skipped the save, and still printed
// "Authenticated as ...", which is why a user with a stale VC_TOKEN could log
// in repeatedly and never change anything.
//
// Callers must invoke this *before* prompting, so the user isn't asked to paste
// a token or complete a browser flow that is going to be discarded.
func GuardEnvToken() error {
	res := config.Resolve()
	if !res.FromEnv() {
		return nil
	}

	e := errs.Validation(
		i18n.C.LoginEnvSet,
		res.EnvVar)
	if res.Shadowed {
		return e.WithHint(
			i18n.C.LoginEnvSetShadowedHint,
			res.UnsetHint())
	}
	// Exported on purpose by anyone running an SDK or the MCP server too, so
	// lead with the fact that nothing is wrong.
	return e.WithHint(
		i18n.C.LoginEnvSetHint,
		res.UnsetHint())
}

func ChooseAuthMethod() (string, error) {

	var choice string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(i18n.C.LoginSelectMethod).
				Options(
					huh.NewOption(i18n.C.LoginMethodWeb, "web"),
					huh.NewOption(i18n.C.LoginMethodToken, "token"),
				).Value(&choice),
		),
	)

	err := form.Run()
	if err != nil {
		return "", ui.Error(i18n.C.LoginSelectFailed, err)
	}

	return choice, nil
}

func ExistingToken() error {
	logoutChoice := true
	confirm := huh.NewForm(huh.NewGroup(huh.NewConfirm().
		Title(i18n.C.LoginExistingToken).
		Affirmative(i18n.C.Yes).
		Negative(i18n.C.No).
		Value(&logoutChoice))).WithTheme(huh.ThemeCatppuccin())
	if err := confirm.Run(); err != nil {
		return err
	}

	if logoutChoice {
		// Revoke the token saved on disk specifically. Callers reach this only
		// after GuardEnvToken, so Resolve() would return the same value today —
		// but naming ConfigToken keeps it correct if that ordering ever changes,
		// rather than silently revoking the caller's environment credential.
		if _, err := session.InvalidateToken(config.Resolve().ConfigToken); err != nil {
			if err := config.RemoveToken(); err != nil {
				return ui.Error(i18n.C.LoginRemoveFailed)
			}
			ui.Info(i18n.C.LoginTokenRemovedInvalid)
		} else {
			if err := config.RemoveToken(); err != nil {
				return ui.Error(i18n.C.LoginRemoveFailed)
			}
			ui.Success(i18n.C.LoginTokenInvalidated)
		}
	} else {
		return nil
	}

	return nil
}

func SaveToken(token string) error {

	var res *sdk.UserResponse
	var err error

	if config.IsCI() {
		res, err = session.CheckToken(token)
	} else {
		_ = spinner.New().
			Style(ui.Pantone).
			Title(i18n.C.LoginVerifying).Action(func() {
			res, err = session.CheckToken(token)
		}).Run()
	}

	if err != nil {
		return ui.Error(i18n.C.LoginTokenVerifyFailed, err)
	}

	// An env token still wins after this write, so don't imply the save
	// changed which credential is in use. Login paths are already blocked by
	// GuardEnvToken; this branch is reached by `auth status`, which re-verifies
	// the active token without wanting to persist an environment value to disk.
	if active := config.Resolve(); active.FromEnv() {
		ui.Info(fmt.Sprintf(i18n.C.LoginVerifiedEnv,
			res.Data.Name, res.Data.Email, active.EnvVar))
		return nil
	}

	if err := config.SaveToken(token); err != nil {
		return ui.Error(i18n.C.LoginSaveFailed, err)
	}
	ui.Success(fmt.Sprintf(i18n.C.LoginAuthenticated, res.Data.Name, res.Data.Email))
	return nil
}
