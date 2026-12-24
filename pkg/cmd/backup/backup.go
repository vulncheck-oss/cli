package backup

import (
	"context"
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/ui"
	"github.com/vulncheck-oss/cli/pkg/utils"
)

// validateIndex checks whether index exists. If it does not but close matches
// are found, an interactive select is presented so the user can pick one.
// Returns the confirmed index name, or an error if the name is unrecognised.
func validateIndex(ctx context.Context, index string, interactive bool) (string, error) {
	indicesResponse, err := session.ConnectWithContext(ctx, config.Token()).GetIndices()
	if err != nil {
		return "", err
	}

	var indexNames []string
	available := make(map[string]bool)
	for _, idx := range indicesResponse.GetData() {
		available[idx.Name] = true
		indexNames = append(indexNames, idx.Name)
	}

	if available[index] {
		return index, nil
	}

	suggestions := utils.SuggestFor(index, indexNames)
	if len(suggestions) == 0 {
		return "", fmt.Errorf(i18n.C.IndexNotFound, index)
	}

	if !interactive {
		joined := suggestions[0]
		for _, s := range suggestions[1:] {
			joined += ", " + s
		}
		return "", fmt.Errorf(i18n.C.IndexNotFoundSuggest, index, joined)
	}

	options := make([]huh.Option[string], len(suggestions))
	for i, s := range suggestions {
		options[i] = huh.NewOption(s, s)
	}

	var selected string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(fmt.Sprintf(i18n.C.IndexNotFoundPrompt, index)).
				Options(options...).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return "", fmt.Errorf(i18n.C.IndexNotFound, index)
	}

	return selected, nil
}

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup <command>",
		Short: i18n.C.BackupShort,
		Long:  i18n.C.BackupLong,
	}

	var listView string

	cmdList := &cobra.Command{
		Use:   "list",
		Short: i18n.C.BackupListShort,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)

			response, err := session.ConnectWithContext(cmd.Context(), config.Token()).GetBackupsView(listView)
			if err != nil {
				return err
			}
			if response == nil {
				return errs.New(errs.KindInternal, "empty response from /v3/backup")
			}

			if r.IsJSON() {
				return r.JSON(response.GetData())
			}

			r.Info(i18n.C.BackupListFull, len(response.GetData()))
			return ui.BackupsList(response.GetData(), listView == "full")
		},
	}

	cmdUrl := &cobra.Command{
		Use:   "url <index>",
		Short: i18n.C.BackupUrlShort,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			if len(args) != 1 {
				return ui.Error(i18n.C.IndexNameRequired)
			}

			index := args[0]
			client := session.ConnectWithContext(cmd.Context(), config.Token())
			response, err := client.GetIndexBackup(index)

			if err != nil {
				if _, ok := err.(sdk.ReqError); ok {
					corrected, validationErr := validateIndex(cmd.Context(), index, r.Interactive())
					if validationErr != nil {
						return validationErr
					}
					response, err = client.GetIndexBackup(corrected)
					if err != nil {
						return err
					}
				} else {
					return err
				}
			}

			if len(response.GetData()) == 0 {
				return fmt.Errorf("no backup is available for index %s", index)
			}
			data := response.GetData()[0]
			if r.IsJSON() {
				return r.JSON(data)
			}

			r.Stat(i18n.C.StatFilename, data.Filename)
			r.Stat("SHA256", data.Sha256)
			r.Stat(i18n.C.StatDateAdded, data.DateAdded)
			r.Stat("URL", data.URL)
			return nil
		},
	}

	cmdDownload := &cobra.Command{
		Use:   "download <index>",
		Short: i18n.C.BackupDownloadShort,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			if len(args) != 1 {
				return ui.Error(i18n.C.IndexErrorRequired)
			}

			index := args[0]
			client := session.ConnectWithContext(cmd.Context(), config.Token())
			response, err := client.GetIndexBackup(index)

			if err != nil {
				if _, ok := err.(sdk.ReqError); ok {
					corrected, validationErr := validateIndex(cmd.Context(), index, r.Interactive())
					if validationErr != nil {
						return validationErr
					}
					index = corrected
					response, err = client.GetIndexBackup(index)
					if err != nil {
						return err
					}
				} else {
					return err
				}
			}

			if len(response.GetData()) == 0 {
				return fmt.Errorf("no backup is available for index %s", index)
			}
			file, err := utils.BackupFilename(response.GetData()[0].URL)
			if err != nil {
				return err
			}

			date := utils.ParseDate(response.GetData()[0].DateAdded)

			r.Info(i18n.C.BackupDownloadInfo, index, date)
			r.Info(i18n.C.BackupDownloadProgress, file)

			// Use the bubbletea-driven progress bar only when we have a real
			// TTY and the user hasn't asked for non-interactive output. The
			// headless path streams progress to stderr and supports SIGINT.
			downloadErr := func() error {
				if r.Interactive() {
					return ui.Download(response.GetData()[0].URL, file)
				}
				return ui.DownloadHeadless(cmd.Context(), response.GetData()[0].URL, file, r.Stderr())
			}()
			if downloadErr != nil {
				return downloadErr
			}
			// The API publishes a checksum for every backup; hold the download
			// to it before reporting success.
			if err := ui.VerifySHA256(file, response.GetData()[0].Sha256); err != nil {
				return err
			}
			if r.IsJSON() {
				return r.JSON(map[string]any{
					"index":    index,
					"file":     file,
					"sha256":   response.GetData()[0].Sha256,
					"complete": true,
				})
			}
			r.Success("%s", i18n.C.BackupDownloadComplete)
			return nil
		},
	}

	cmdList.Flags().StringVar(&listView, "view", "", i18n.C.FlagListView)

	cmd.AddCommand(cmdList)
	cmd.AddCommand(cmdUrl)
	cmd.AddCommand(cmdDownload)
	cmd.AddCommand(advisoryCommand())

	return cmd
}
