package token

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/errs"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/ui"
)

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "token <command>",
		Short: i18n.C.TokenShort,
	}

	cmd.AddCommand(List())
	cmd.AddCommand(Create())
	cmd.AddCommand(Remove())
	cmd.AddCommand(Browse())

	return cmd
}

// tokenCreateEnvelope is the JSON payload for `token create --json`.
// By default `Token` is empty and the secret is written to stderr —
// pipes and log capture use stdout, so this makes accidental leakage
// impossible without the caller explicitly opting in.
type tokenCreateEnvelope struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	Label         string `json:"label"`
	// Token is populated in stdout JSON only when the caller passes
	// --allow-token-on-stdout. Otherwise it is empty and the actual
	// secret is written to stderr on a line of its own.
	Token         string `json:"token,omitempty"`
	TokenOnStderr bool   `json:"token_on_stderr,omitempty"`
}

func Create() *cobra.Command {
	var allowTokenOnStdout bool

	cmd := &cobra.Command{
		Use:   "create <label>",
		Short: i18n.C.CreateTokenShort,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			if len(args) == 0 {
				return fmt.Errorf("%s", i18n.C.CreateTokenLabelRequired)
			}

			response, err := session.ConnectWithContext(cmd.Context(), config.Token()).CreateToken(args[0])
			if err != nil {
				return err
			}

			if r.IsJSON() {
				env := tokenCreateEnvelope{
					SchemaVersion: output.SchemaVersion,
					ID:            response.Data.ID,
					Label:         args[0],
				}
				if allowTokenOnStdout {
					env.Token = response.Data.Token
				} else {
					env.TokenOnStderr = true
					// Print the secret on stderr so callers who did NOT opt in
					// can still capture it — separately from the JSON payload.
					_, _ = fmt.Fprintln(r.Stderr(), response.Data.Token)
				}
				return r.JSON(env)
			}

			r.Success(i18n.C.CreateTokenSuccess, args[0], response.Data.Token)
			return nil
		},
	}
	cmd.Flags().BoolVar(&allowTokenOnStdout, "allow-token-on-stdout", false,
		i18n.C.TokenFlagAllowStdout)
	return cmd
}

func Remove() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <id>",
		Short: i18n.C.RemoveTokenShort,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			if len(args) == 0 {
				return fmt.Errorf("%s", i18n.C.RemoveTokenIDRequired)
			}

			_, err := session.ConnectWithContext(cmd.Context(), config.Token()).DeleteToken(args[0])
			if err != nil {
				return err
			}

			if r.IsJSON() {
				return r.JSON(map[string]any{"id": args[0], "removed": true})
			}
			r.Success(i18n.C.RemoveTokenSuccess, args[0])
			return nil
		},
	}
	return cmd
}

func List() *cobra.Command {
	var (
		limit int
		page  int
		fetch bool // --all
	)

	cmd := &cobra.Command{
		Use:   "list <search>",
		Short: i18n.C.ListTokensShort,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			client := session.ConnectWithContext(cmd.Context(), config.Token())

			tokens, err := fetchTokens(client, limit, page, fetch)
			if err != nil {
				return err
			}

			if r.IsJSON() {
				return r.JSON(tokens)
			}

			r.Info(i18n.C.ListTokensFull, len(tokens))
			return ui.TokensList(tokens)
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 0, i18n.C.TokenFlagLimit)
	cmd.Flags().IntVar(&page, "page", 0, i18n.C.TokenFlagPage)
	cmd.Flags().BoolVar(&fetch, "all", false, i18n.C.TokenFlagAll)

	return cmd
}

// fetchTokens consolidates the single-page / all-pages paths so the RunE
// stays small. When --all is set it loops until TotalPages, otherwise it
// fetches a single page.
// maxTokenPages bounds --all. Far above any real account's token count.
const maxTokenPages = 10000

func fetchTokens(client *sdk.Client, limit, page int, all bool) ([]sdk.TokenData, error) {
	if !all {
		resp, err := client.GetTokens(sdk.TokenListParams{Limit: limit, Page: page})
		if err != nil {
			return nil, err
		}
		return resp.GetData(), nil
	}

	var combined []sdk.TokenData
	cur := page
	if cur <= 0 {
		cur = 1
	}
	// The server says how many pages there are; maxTokenPages stops a wrong
	// or hostile count from keeping this loop going indefinitely.
	for fetched := 0; fetched < maxTokenPages; fetched++ {
		resp, err := client.GetTokens(sdk.TokenListParams{Limit: limit, Page: cur})
		if err != nil {
			return nil, err
		}
		combined = append(combined, resp.GetData()...)
		// Stop when we've fetched the last page or got nothing back (safety
		// against a server that returns TotalPages=0).
		if resp.Meta.TotalPages == 0 || cur >= resp.Meta.TotalPages || len(resp.GetData()) == 0 {
			break
		}
		cur++
	}
	return combined, nil
}

func tokenFromId(tokens []sdk.TokenData, tokenId string) *sdk.TokenData {
	for _, token := range tokens {
		if token.ID == tokenId {
			return &token
		}
	}
	return nil
}

func Browse() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "browse",
		Short: i18n.C.BrowseTokensShort,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := output.FromCmd(cmd)
			if !r.Interactive() {
				return errs.Validation("%s", i18n.C.TokenBrowseNeedsTTY)
			}

			for {
				response, err := session.ConnectWithContext(cmd.Context(), config.Token()).GetTokens()
				if err != nil {
					return err
				}
				ui.ClearScreen()
				r.Info(i18n.C.BrowseTokens, len(response.GetData()))
				tokens := response.GetData()
				selectedID, err := ui.TokensBrowse(tokens)
				if err != nil {
					return err
				}

				if selectedID == "" {
					return nil
				}

				if selectedID == "createEntry" {
					if err := BrowseCreate(cmd.Context()); err != nil {
						return err
					}
					continue
				}

				token := tokenFromId(tokens, selectedID)
				if token != nil {
					if err := BrowseActions(cmd.Context(), *token, tokens); err != nil {
						return err
					}
				} else {
					return errors.New(i18n.C.TokenNotFound)
				}
			}
		},
	}

	return cmd
}

func BrowseCreate(ctx context.Context) error {
	var label string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(i18n.C.TokenLabelPrompt).
				Value(&label),
		),
	)

	err := form.Run()
	if err != nil {
		return err
	}

	if label == "" {
		return fmt.Errorf("%s", i18n.C.CreateTokenLabelRequired)
	}

	response, err := session.ConnectWithContext(ctx, config.Token()).CreateToken(label)
	if err != nil {
		return err
	}

	ui.ClearScreen()
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#6667ab")).
		Padding(1, 1)

	tokenStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#34d399")).
		Bold(true)

	content := fmt.Sprintf(
		"%s\n\n%s\n\n%s",
		i18n.C.TokenCreated,
		i18n.C.TokenCopyNow,
		tokenStyle.Render(response.Data.Token),
	)

	fmt.Println(boxStyle.Render(content))
	fmt.Println("\n" + i18n.C.PressEnter)
	_, _ = fmt.Scanln()

	return nil
}

func BrowseActions(ctx context.Context, token sdk.TokenData, tokens []sdk.TokenData) error {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#6667ab")).
		Padding(0, 1)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6667ab")).
		Bold(true)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#fff"))

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#34d39")).
		Bold(true).
		Padding(0, 1)

	content := fmt.Sprintf(
		"%s\n\n%s\t%s\n%s\t%s\n%s\t%s\n%s\t%s",
		titleStyle.Render(i18n.C.TokenDetails),
		labelStyle.Render("ID:"),
		valueStyle.Render(token.ID),
		labelStyle.Render(i18n.C.LabelSource),
		valueStyle.Render(token.GetSourceLabel()),
		labelStyle.Render(i18n.C.LabelLocation),
		valueStyle.Render(token.GetLocationString()),
		labelStyle.Render(i18n.C.LabelLastActivity),
		valueStyle.Render(token.GetHumanUpdatedAt()),
	)

	labels := []string{"ID:", i18n.C.LabelSource, i18n.C.LabelLocation, i18n.C.LabelLastActivity}
	maxLabelWidth := 0
	for _, label := range labels {
		if len(label) > maxLabelWidth {
			maxLabelWidth = len(label)
		}
	}

	var buf bytes.Buffer
	tabWriter := tabwriter.NewWriter(&buf, maxLabelWidth, 0, 1, ' ', 0)

	if _, err := fmt.Fprint(tabWriter, content); err != nil {
		return fmt.Errorf("failed to write to tabWriter: %w", err)
	}
	if err := tabWriter.Flush(); err != nil {
		return fmt.Errorf("failed to flush tabWriter: %w", err)
	}

	ui.ClearScreen()
	fmt.Println(boxStyle.Render(buf.String()))
	fmt.Println()

	var action string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(i18n.C.TokenChooseAction).
				Options(
					huh.NewOption(i18n.C.TokenActionBack, "back"),
					huh.NewOption(i18n.C.TokenActionDelete, "delete"),
					huh.NewOption(i18n.C.TokenActionQuit, "quit"),
				).
				Value(&action),
		),
	)

	err := form.Run()
	if err != nil {
		return err
	}

	switch action {
	case "delete":
		confirmed, err := BrowseActionConfirm(token.ID)
		if err != nil {
			return err
		}
		if confirmed {
			_, err := session.ConnectWithContext(ctx, config.Token()).DeleteToken(token.ID)
			if err != nil {
				return err
			}
			ui.Success(fmt.Sprintf(i18n.C.RemoveTokenSuccess, token.ID))
		}
		return nil
	case "back":
		return nil
	case "quit":
		os.Exit(0)
		return nil
	default:
		return errors.New(i18n.C.TokenInvalidAction)
	}
}

func BrowseActionConfirm(tokenID string) (bool, error) {
	var confirmed bool

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf(i18n.C.TokenDeleteConfirm, tokenID)).
				Description(i18n.C.TokenDeleteIrreversible).
				Value(&confirmed),
		),
	)

	err := form.Run()
	if err != nil {
		return false, err
	}

	return confirmed, nil
}
