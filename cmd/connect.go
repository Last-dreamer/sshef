package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ssh"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var connectCmd = &cobra.Command{
	Use:     "connect [name]",
	Aliases: []string{"c", "ssh"},
	Short:   "🔌 Connect to a saved server",
	Long:    `Connect to a saved SSH server by name. If no name provided, opens interactive browser.`,
	Args:    cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		var conn *config.Connection

		if len(args) == 0 {
			// No name provided - show interactive browser
			connections := cfg.List()
			if len(connections) == 0 {
				ui.Warning("No connections found. Add one with: sshef add")
				return
			}

			selected, err := ui.SelectConnection(connections)
			if err != nil {
				ui.Error("Failed to select connection: " + err.Error())
				return
			}
			if selected == nil {
				// User cancelled
				return
			}
			conn = selected
		} else {
			// Name provided - find connection
			name := args[0]
			conn, err = cfg.Get(name)
			if err != nil {
				ui.Error(fmt.Sprintf("Connection '%s' not found", name))
				ui.Info("Use 'sshef list' to see available connections")
				ui.Info("Or run 'sshef connect' without arguments for interactive mode")
				return
			}
		}

		port := conn.Port
		if port == 0 {
			port = 22
		}

		ui.ConnectingAnimation(conn.Name, conn.User, conn.Host, port)

		if err := ssh.Connect(conn); err != nil {
			ui.Error("Connection failed: " + err.Error())
		}
	},
}

func init() {
	rootCmd.AddCommand(connectCmd)
}
