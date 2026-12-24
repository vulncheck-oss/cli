package root

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vulncheck-oss/cli/pkg/i18n"
)

// TestUsageHeadingsInCobraTemplate fails when a cobra upgrade rewords its usage template, so
// localizeUsage would silently stop translating a heading.
func TestUsageHeadingsInCobraTemplate(t *testing.T) {
	tmpl := (&cobra.Command{}).UsageTemplate()
	for _, h := range usageHeadings {
		assert.Contains(t, tmpl, h)
	}
}

func newRootIn(t *testing.T, lang string) *cobra.Command {
	t.Setenv(i18n.EnvVar, lang)
	t.Cleanup(func() { i18n.Set(i18n.Default) })
	return NewCmdRoot()
}

func TestUsageTemplateLocalized(t *testing.T) {
	// English: exactly cobra's own template, so English help is unchanged.
	root := newRootIn(t, "en-us")
	assert.Equal(t, (&cobra.Command{}).UsageTemplate(), root.UsageTemplate())

	root = newRootIn(t, "ja-jp")
	usage := root.UsageString()
	for _, want := range []string{"使い方:", "フラグ:", `"vulncheck [command] --help"`} {
		assert.Contains(t, usage, want)
	}
	for _, english := range []string{"Usage:", "Flags:", "for more information about a command"} {
		assert.NotContains(t, usage, english)
	}

	// Subcommands inherit the template; their persistent flags are under Global Flags.
	auth, _, err := root.Find([]string{"auth"})
	require.NoError(t, err)
	usage = auth.UsageString()
	assert.Contains(t, usage, "グローバルフラグ:")
	assert.NotContains(t, usage, "Global Flags:")
}

func TestBuiltinsLocalized(t *testing.T) {
	root := newRootIn(t, "de-de")
	localizeBuiltins(root)

	help, _, err := root.Find([]string{"help"})
	require.NoError(t, err)
	assert.Equal(t, i18n.De.HelpCommandShort, help.Short)
	assert.Contains(t, help.Long, "vulncheck help")

	bash, _, err := root.Find([]string{"completion", "bash"})
	require.NoError(t, err)
	assert.Equal(t, "Skript zur automatischen Vervollständigung für bash erzeugen", bash.Short)
	// The commands inside the translated instructions are untouched.
	assert.Contains(t, bash.Long, "source <(vulncheck completion bash)")
	assert.Contains(t, bash.Long, "vulncheck completion bash > /etc/bash_completion.d/vulncheck")
	assert.Equal(t, i18n.De.CompletionFlagNoDescriptions, bash.Flags().Lookup("no-descriptions").Usage)

	for _, shell := range []string{"zsh", "fish", "powershell"} {
		cmd, _, err := root.Find([]string{"completion", shell})
		require.NoError(t, err)
		assert.False(t, strings.Contains(cmd.Long, "%!"), "%s: bad format verb in %q", shell, cmd.Long)
		assert.Contains(t, cmd.Long, "vulncheck completion "+shell)
	}
}
