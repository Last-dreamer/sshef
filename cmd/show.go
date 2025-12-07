package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var showCmd = &cobra.Command{
	Use:     "show [name]",
	Aliases: []string{"info", "view"},
	Short:   "🔍 Show connection details",
	Long:    `Display detailed information about a saved connection.`,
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
			ui.Info("Use 'sshef list' to see available connections")
			return
		}

		ui.PrintConnection(conn)
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
