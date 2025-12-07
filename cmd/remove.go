package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var forceRemove bool

var removeCmd = &cobra.Command{
	Use:     "remove [name]",
	Aliases: []string{"rm", "delete", "del"},
	Short:   "🗑️  Remove a saved connection",
	Long:    `Remove a saved SSH connection from your recipe book.`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		conn, err := cfg.Get(name)
		if err != nil {
			ui.Error(fmt.Sprintf("Connection '%s' not found", name))
			return
		}

		if !forceRemove {
			ui.PrintConnection(conn)

			warningStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF6B6B")).
				Bold(true)

			fmt.Println(warningStyle.Render("⚠️  This action cannot be undone!"))
			fmt.Print(lipgloss.NewStyle().Foreground(lipgloss.Color("#FFE66D")).Render("Are you sure you want to remove this connection? [y/N]: "))

			reader := bufio.NewReader(os.Stdin)
			response, _ := reader.ReadString('\n')
			response = strings.TrimSpace(strings.ToLower(response))

			if response != "y" && response != "yes" {
				ui.Info("Cancelled")
				return
			}
		}

		if err := cfg.Remove(name); err != nil {
			ui.Error("Failed to remove connection: " + err.Error())
			return
		}

		ui.Success(fmt.Sprintf("Connection '%s' removed successfully!", name))
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.Flags().BoolVarP(&forceRemove, "force", "f", false, "Skip confirmation")
}
