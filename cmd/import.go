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

var importCmd = &cobra.Command{
	Use:   "import [file]",
	Short: "📥 Import connections from a file",
	Long:  `Import connections from a previously exported JSON file.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filePath := args[0]

		data, err := os.ReadFile(filePath)
		if err != nil {
			ui.Error("Failed to read file: " + err.Error())
			return
		}

		var importedCfg config.Config
		if err := json.Unmarshal(data, &importedCfg); err != nil {
			ui.Error("Failed to parse file: " + err.Error())
			return
		}

		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		imported := 0
		skipped := 0

		fmt.Println()
		for _, conn := range importedCfg.Connections {
			if err := cfg.Add(conn); err != nil {
				skipped++
				skipStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFE66D"))
				fmt.Printf("  %s %s: %s\n",
					skipStyle.Render("⏭"),
					skipStyle.Render(conn.Name),
					lipgloss.NewStyle().Foreground(lipgloss.Color("#636E72")).Render(err.Error()),
				)
			} else {
				imported++
				importStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#95E1A3"))
				fmt.Printf("  %s %s\n",
					importStyle.Render("✓"),
					importStyle.Render(conn.Name),
				)
			}
		}

		fmt.Println()

		resultBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#4ECDC4")).
			Padding(0, 2).
			Render(fmt.Sprintf("📥 Imported: %s  |  Skipped: %s",
				lipgloss.NewStyle().Foreground(lipgloss.Color("#95E1A3")).Bold(true).Render(fmt.Sprintf("%d", imported)),
				lipgloss.NewStyle().Foreground(lipgloss.Color("#FFE66D")).Bold(true).Render(fmt.Sprintf("%d", skipped)),
			))

		fmt.Println(resultBox)
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(importCmd)
}
