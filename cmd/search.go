package cmd

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var searchCmd = &cobra.Command{
	Use:     "search [query]",
	Aliases: []string{"find", "s"},
	Short:   "🔎 Search connections",
	Long:    `Search through your saved connections by name, host, user, or tags.`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := args[0]

		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		results := cfg.Search(query)
		if len(results) == 0 {
			ui.Warning(fmt.Sprintf("No connections found matching '%s'", query))
			return
		}

		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ECDC4")).
			Bold(true)

		queryStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFE66D")).
			Bold(true)

		fmt.Println()
		fmt.Printf("%s %s %s\n",
			headerStyle.Render(fmt.Sprintf("🔎 Found %d connection(s) matching", len(results))),
			queryStyle.Render("'"+query+"'"),
			headerStyle.Render(":"),
		)

		ui.PrintConnections(results)
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
