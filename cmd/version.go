package cmd

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "🏷️  Show version information",
	Run: func(cmd *cobra.Command, args []string) {
		ui.Banner()

		infoStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#4ECDC4")).
			Padding(1, 2).
			MarginTop(1)

		labelStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#636E72")).
			Width(10)

		valueStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Bold(true)

		content := fmt.Sprintf(
			"%s %s\n%s %s\n%s %s",
			labelStyle.Render("Version:"),
			valueStyle.Render(version),
			labelStyle.Render("Author:"),
			valueStyle.Render("Muhammad Asim"),
			labelStyle.Render("GitHub:"),
			lipgloss.NewStyle().Foreground(lipgloss.Color("#74B9FF")).Render("github.com/Last-dreamer/sshef"),
		)

		fmt.Println(infoStyle.Render(content))
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
