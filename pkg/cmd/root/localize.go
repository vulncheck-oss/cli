package root

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/pkg/i18n"
)

// localizeUsage translates the headings of cobra's usage template (Usage:, Flags:, ...). It
// rewrites cobra's own default template rather than a copy, so it follows cobra upgrades;
// TestUsageTemplateLocalized fails if a heading is no longer found.
func localizeUsage(root *cobra.Command) {
	root.SetUsageTemplate(usageReplacer().Replace(root.UsageTemplate()))
}

// usageHeadings are the English texts of cobra's usage template that localizeUsage replaces.
var usageHeadings = []string{
	// Longer headings first: "Global Flags:" contains "Flags:".
	"Additional help topics:",
	"Available Commands:",
	"Additional Commands:",
	"Global Flags:",
	"Flags:",
	"Usage:",
	"Aliases:",
	"Examples:",
	`Use "{{.CommandPath}} [command] --help" for more information about a command.`,
}

func usageReplacer() *strings.Replacer {
	c := i18n.C
	translated := []string{
		c.HelpAdditionalTopics,
		c.HelpAvailableCommands,
		c.HelpAdditionalCommands,
		c.HelpGlobalFlags,
		c.HelpFlags,
		c.HelpUsage,
		c.HelpAliases,
		c.HelpExamples,
		fmt.Sprintf(c.HelpMoreInfo, "{{.CommandPath}} [command] --help"),
	}
	pairs := make([]string, 0, 2*len(usageHeadings))
	for i, h := range usageHeadings {
		pairs = append(pairs, h, translated[i])
	}
	return strings.NewReplacer(pairs...)
}

// localizeBuiltins creates cobra's help and completion commands (as Execute would) and
// translates their help. It runs from Execute only, so gen-docs keeps its command tree and the
// manpages stay as they were.
func localizeBuiltins(root *cobra.Command) {
	c := i18n.C
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()

	long := map[string]string{
		"bash":       c.CompletionBashLong,
		"zsh":        c.CompletionZshLong,
		"fish":       c.CompletionFishLong,
		"powershell": c.CompletionPowershellLong,
	}
	for _, cmd := range root.Commands() {
		switch cmd.Name() {
		case "help":
			cmd.Short = c.HelpCommandShort
			cmd.Long = fmt.Sprintf(c.HelpCommandLong, root.DisplayName())
		case "completion":
			cmd.Short = c.CompletionShort
			cmd.Long = fmt.Sprintf(c.CompletionLong, root.Name())
			for _, shell := range cmd.Commands() {
				if l, ok := long[shell.Name()]; ok {
					shell.Short = fmt.Sprintf(c.CompletionShellShort, shell.Name())
					shell.Long = fmt.Sprintf(l, root.Name())
				}
				if f := shell.Flags().Lookup("no-descriptions"); f != nil {
					f.Usage = c.CompletionFlagNoDescriptions
				}
			}
		}
	}
}
