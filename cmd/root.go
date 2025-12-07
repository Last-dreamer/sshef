package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var version = "1.0.0"

var (
	logoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ECDC4")).
			Bold(true)

	taglineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFE66D")).
			Italic(true)

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA"))
)

var rootCmd = &cobra.Command{
	Use:   "sshef",
	Short: "🍳 SSHef - Your SSH Connection Chef",
	Long: logoStyle.Render(`
  ███████╗███████╗██╗  ██╗███████╗███████╗
  ██╔════╝██╔════╝██║  ██║██╔════╝██╔════╝
  ███████╗███████╗███████║█████╗  █████╗  
  ╚════██║╚════██║██╔══██║██╔══╝  ██╔══╝  
  ███████║███████║██║  ██║███████╗██║     
  ╚══════╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝     
`) + "\n" +
		taglineStyle.Render("  🍳 SSHef - Your SSH Connection Chef") + "\n\n" +
		descStyle.Render("  Manage your SSH connections like a master chef!") + "\n" +
		descStyle.Render("  Store, organize, and connect to your servers with ease.") + "\n\n" +
		lipgloss.NewStyle().Foreground(lipgloss.Color("#636E72")).Render("  Version: "+version),
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
