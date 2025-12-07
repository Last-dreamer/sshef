package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/Last-dreamer/sshef/internal/config"
	"github.com/Last-dreamer/sshef/internal/ui"
	"golang.org/x/term"
)

var (
	addHost     string
	addPort     int
	addUser     string
	addPassword string
	addKeyPath  string
	addTags     []string
)

var (
	promptStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ECDC4")).
			Bold(true)

	inputLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFE66D"))
)

var addCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "🍳 Add a new SSH connection",
	Long:  `Add a new SSH connection to your recipe book.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			ui.Error("Failed to load config: " + err.Error())
			return
		}

		conn := config.Connection{
			Port: 22,
		}

		reader := bufio.NewReader(os.Stdin)

		// Header
		fmt.Println()
		header := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#4ECDC4")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#4ECDC4")).
			Padding(0, 2).
			Render("🍳 Add New Connection")
		fmt.Println(header)
		fmt.Println()

		// Get name
		if len(args) > 0 {
			conn.Name = args[0]
		} else {
			fmt.Print(inputLabelStyle.Render("📛 Connection name: "))
			conn.Name, _ = reader.ReadString('\n')
			conn.Name = strings.TrimSpace(conn.Name)
		}

		// Get host
		if addHost != "" {
			conn.Host = addHost
		} else {
			fmt.Print(inputLabelStyle.Render("🌐 Host (IP or domain): "))
			conn.Host, _ = reader.ReadString('\n')
			conn.Host = strings.TrimSpace(conn.Host)
		}

		// Get port
		if addPort != 0 {
			conn.Port = addPort
		} else {
			fmt.Print(inputLabelStyle.Render("🚪 Port (default 22): "))
			portStr, _ := reader.ReadString('\n')
			portStr = strings.TrimSpace(portStr)
			if portStr != "" {
				if p, err := strconv.Atoi(portStr); err == nil {
					conn.Port = p
				}
			}
		}

		// Get user
		if addUser != "" {
			conn.User = addUser
		} else {
			fmt.Print(inputLabelStyle.Render("👤 Username: "))
			conn.User, _ = reader.ReadString('\n')
			conn.User = strings.TrimSpace(conn.User)
		}

		// Get auth method
		if addKeyPath != "" {
			conn.KeyPath = addKeyPath
		} else if addPassword != "" {
			conn.Password = addPassword
		} else {
			fmt.Println()
			fmt.Println(promptStyle.Render("🔐 Authentication Method:"))
			fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#95E1A3")).Render("   [1] 🔑 SSH Key"))
			fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#FFE66D")).Render("   [2] 🔒 Password"))
			fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#A29BFE")).Render("   [3] 🔐 SSH Agent"))
			fmt.Print(inputLabelStyle.Render("\n   Choice: "))
			authChoice, _ := reader.ReadString('\n')
			authChoice = strings.TrimSpace(authChoice)

			switch authChoice {
			case "1":
				fmt.Print(inputLabelStyle.Render("🔑 Path to SSH key: "))
				conn.KeyPath, _ = reader.ReadString('\n')
				conn.KeyPath = strings.TrimSpace(conn.KeyPath)
			case "2":
				fmt.Print(inputLabelStyle.Render("🔒 Password: "))
				bytePassword, err := term.ReadPassword(int(syscall.Stdin))
				if err != nil {
					ui.Error("Failed to read password")
					return
				}
				conn.Password = string(bytePassword)
				fmt.Println()
			case "3":
				// Use SSH agent (no additional config needed)
				fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#636E72")).Italic(true).Render("   Using SSH Agent"))
			default:
				fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#636E72")).Italic(true).Render("   Defaulting to SSH Agent"))
			}
		}

		// Get tags
		if len(addTags) > 0 {
			conn.Tags = addTags
		} else {
			fmt.Println()
			fmt.Print(inputLabelStyle.Render("🏷️  Tags (comma-separated, optional): "))
			tagsStr, _ := reader.ReadString('\n')
			tagsStr = strings.TrimSpace(tagsStr)
			if tagsStr != "" {
				for _, tag := range strings.Split(tagsStr, ",") {
					conn.Tags = append(conn.Tags, strings.TrimSpace(tag))
				}
			}
		}

		// Save
		if err := cfg.Add(conn); err != nil {
			ui.Error("Failed to add connection: " + err.Error())
			return
		}

		fmt.Println()
		ui.Success(fmt.Sprintf("Connection '%s' added successfully!", conn.Name))

		tipBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#95E1A3")).
			Padding(0, 2).
			Foreground(lipgloss.Color("#636E72")).
			Render(fmt.Sprintf("💡 Connect with: %s",
				lipgloss.NewStyle().Foreground(lipgloss.Color("#4ECDC4")).Bold(true).Render("sshef connect "+conn.Name)))

		fmt.Println(tipBox)
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&addHost, "host", "H", "", "Host address")
	addCmd.Flags().IntVarP(&addPort, "port", "p", 0, "SSH port")
	addCmd.Flags().StringVarP(&addUser, "user", "u", "", "Username")
	addCmd.Flags().StringVarP(&addPassword, "password", "P", "", "Password (not recommended)")
	addCmd.Flags().StringVarP(&addKeyPath, "key", "k", "", "Path to SSH key")
	addCmd.Flags().StringSliceVarP(&addTags, "tags", "t", []string{}, "Tags for the connection")
}
