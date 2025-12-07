package cmd

import (
	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ssh"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var interactiveList bool

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "l"},
	Short:   "📋 List all saved connections",
	Long:    `Display all your saved SSH connections. Use -i for interactive mode.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		connections := cfg.List()

		if interactiveList && len(connections) > 0 {
			// Interactive mode - select and connect
			selected, err := ui.SelectConnection(connections)
			if err != nil {
				ui.Error("Failed to select connection: " + err.Error())
				return
			}
			if selected == nil {
				return
			}

			port := selected.Port
			if port == 0 {
				port = 22
			}

			ui.ConnectingAnimation(selected.Name, selected.User, selected.Host, port)

			if err := ssh.Connect(selected); err != nil {
				ui.Error("Connection failed: " + err.Error())
			}
			return
		}

		// Normal list mode
		ui.PrintConnections(connections)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVarP(&interactiveList, "interactive", "i", false, "Interactive mode - select and connect")
}
