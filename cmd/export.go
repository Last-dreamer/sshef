package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ui"
)

var exportFile string

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "📤 Export connections to a file",
	Long:  `Export all your saved connections to a JSON file for backup or sharing.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			ui.Error("Failed to export: " + err.Error())
			return
		}

		if exportFile == "" {
			exportFile = "sshef-export.json"
		}

		if err := os.WriteFile(exportFile, data, 0600); err != nil {
			ui.Error("Failed to write file: " + err.Error())
			return
		}

		ui.Success(fmt.Sprintf("Exported %d connection(s) to %s", len(cfg.Connections), exportFile))

		warningBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FFE66D")).
			Padding(0, 2).
			Foreground(lipgloss.Color("#FFE66D")).
			Render("⚠️  This file may contain passwords. Keep it secure!")

		fmt.Println(warningBox)
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringVarP(&exportFile, "output", "o", "", "Output file path")
}
