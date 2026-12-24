package web

import (
	"errors"
	"fmt"
	"github.com/charmbracelet/huh/spinner"
	"github.com/pkg/browser"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/pkg/environment"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/inquiry"
	"github.com/vulncheck-oss/cli/pkg/login"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

/**
step 1. generate an inquiry.
step 2. prompt the user to visit the inquiry URL.
step 3. loop and sleep waiting for an inquiry response.
*/

func Command() *cobra.Command {
	return &cobra.Command{
		Use:   "web",
		Short: i18n.C.AuthLoginWeb,
		RunE:  CmdWeb,
	}
}

func CmdWeb(cmd *cobra.Command, args []string) error {

	if err := login.GuardEnvToken(); err != nil {
		return err
	}

	if !inquiry.IsPortAvailable(inquiry.Port) {
		return errors.New(i18n.C.LoginWebUnavailable)
	}

	ui.Info(i18n.C.LoginWebLaunching)

	var errorResponse error
	var token string

	_ = spinner.New().
		Style(ui.Pantone).
		Title(i18n.C.LoginWebAwaiting).Action(func() {

		if err := browser.OpenURL(fmt.Sprintf("%s/inquiry", environment.Env.WEB)); err != nil {
			errorResponse = err
			return
		}

		_, err := inquiry.ListenForHash()
		if err != nil {
			errorResponse = err
			return
		}

		tkn, err := inquiry.ListenForToken()
		if err != nil {
			errorResponse = err
			return
		}
		if tkn == "denied" {
			errorResponse = errors.New(i18n.C.LoginWebDenied)
			return
		}
		token = tkn

	}).Run()

	if errorResponse != nil {
		return errorResponse
	}

	return login.SaveToken(token)
}
