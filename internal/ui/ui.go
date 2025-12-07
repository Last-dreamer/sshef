package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/Last-dreamer/sshef/internal/config"
)

var (
	// Colors
	primaryColor   = lipgloss.Color("#FF6B6B")
	secondaryColor = lipgloss.Color("#4ECDC4")
	accentColor    = lipgloss.Color("#FFE66D")
	successColor   = lipgloss.Color("#95E1A3")
	errorColor     = lipgloss.Color("#FF6B6B")
	warningColor   = lipgloss.Color("#FFE66D")
	infoColor      = lipgloss.Color("#74B9FF")
	mutedColor     = lipgloss.Color("#636E72")
	whiteColor     = lipgloss.Color("#FAFAFA")

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(secondaryColor).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Italic(true)

	successStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	warningStyle = lipgloss.NewStyle().
			Foreground(warningColor)

	infoStyle = lipgloss.NewStyle().
			Foreground(infoColor)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(secondaryColor).
			Padding(1, 2)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(whiteColor).
			Background(secondaryColor).
			Padding(0, 1)

	nameStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	hostStyle = lipgloss.NewStyle().
			Foreground(whiteColor)

	userStyle = lipgloss.NewStyle().
			Foreground(accentColor)

	tagStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Italic(true)

	keyStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Width(12)

	valueStyle = lipgloss.NewStyle().
			Foreground(whiteColor)
)

// Legacy color constants for backward compatibility
const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Gray    = "\033[90m"
)

func Success(msg string) {
	icon := lipgloss.NewStyle().Foreground(successColor).Render("✓")
	fmt.Printf("%s %s\n", icon, successStyle.Render(msg))
}

func Error(msg string) {
	icon := lipgloss.NewStyle().Foreground(errorColor).Render("✗")
	fmt.Printf("%s %s\n", icon, errorStyle.Render(msg))
}

func Warning(msg string) {
	icon := lipgloss.NewStyle().Foreground(warningColor).Render("⚠")
	fmt.Printf("%s %s\n", icon, warningStyle.Render(msg))
}

func Info(msg string) {
	icon := lipgloss.NewStyle().Foreground(infoColor).Render("ℹ")
	fmt.Printf("%s %s\n", icon, infoStyle.Render(msg))
}

func PrintConnections(connections []config.Connection) {
	if len(connections) == 0 {
		emptyBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(warningColor).
			Padding(1, 3).
			Render("📭 No connections found\n\n" +
				subtitleStyle.Render("Add one with: ") +
				nameStyle.Render("sshef add <name>"))
		fmt.Println(emptyBox)
		return
	}

	// Header
	fmt.Println()
	header := fmt.Sprintf("  %-18s %-28s %-14s %-8s %-12s",
		"NAME", "HOST", "USER", "PORT", "AUTH")
	fmt.Println(headerStyle.Render(header))

	// Divider
	divider := lipgloss.NewStyle().Foreground(secondaryColor).Render(strings.Repeat("─", 85))
	fmt.Println(divider)

	// Rows
	for i, conn := range connections {
		auth := "🔑 key"
		authColor := lipgloss.Color("#74B9FF")
		if conn.Password != "" {
			auth = "🔒 pass"
			authColor = lipgloss.Color("#FFE66D")
		}
		if conn.KeyPath == "" && conn.Password == "" {
			auth = "🔐 agent"
			authColor = lipgloss.Color("#A29BFE")
		}

		port := conn.Port
		if port == 0 {
			port = 22
		}

		tags := ""
		if len(conn.Tags) > 0 {
			tags = tagStyle.Render(" [" + strings.Join(conn.Tags, ", ") + "]")
		}

		// Alternate row colors
		rowBg := lipgloss.Color("")
		if i%2 == 1 {
			rowBg = lipgloss.Color("#1a1a2e")
		}

		row := lipgloss.NewStyle().Background(rowBg).Render(
			fmt.Sprintf("  %-18s %-28s %-14s %-8d %-12s%s",
				nameStyle.Render(truncate(conn.Name, 16)),
				hostStyle.Render(truncate(conn.Host, 26)),
				userStyle.Render(truncate(conn.User, 12)),
				port,
				lipgloss.NewStyle().Foreground(authColor).Render(auth),
				tags,
			),
		)
		fmt.Println(row)
	}

	fmt.Println()
	fmt.Println(subtitleStyle.Render(fmt.Sprintf("  Total: %d connection(s)", len(connections))))
	fmt.Println()
}

func PrintConnection(conn *config.Connection) {
	port := conn.Port
	if port == 0 {
		port = 22
	}

	// Build content
	var content strings.Builder

	content.WriteString(titleStyle.Render("🖥️  "+conn.Name) + "\n\n")

	content.WriteString(keyStyle.Render("Host:") + valueStyle.Render(conn.Host) + "\n")
	content.WriteString(keyStyle.Render("User:") + valueStyle.Render(conn.User) + "\n")
	content.WriteString(keyStyle.Render("Port:") + valueStyle.Render(fmt.Sprintf("%d", port)) + "\n")

	if conn.KeyPath != "" {
		content.WriteString(keyStyle.Render("Key:") + valueStyle.Render(conn.KeyPath) + "\n")
	}
	if conn.Password != "" {
		content.WriteString(keyStyle.Render("Password:") + valueStyle.Render("••••••••") + "\n")
	}
	if len(conn.Tags) > 0 {
		content.WriteString(keyStyle.Render("Tags:") + tagStyle.Render(strings.Join(conn.Tags, ", ")) + "\n")
	}

	// SSH command
	content.WriteString("\n" + subtitleStyle.Render("Quick connect: ") +
		nameStyle.Render(fmt.Sprintf("sshef connect %s", conn.Name)))

	fmt.Println(boxStyle.Render(content.String()))
}

func Banner() {
	banner := `
   ███████╗███████╗██╗  ██╗███████╗███████╗
   ██╔════╝██╔════╝██║  ██║██╔════╝██╔════╝
   ███████╗███████╗███████║█████╗  █████╗  
   ╚════██║╚════██║██╔══██║██╔══╝  ██╔══╝  
   ███████║███████║██║  ██║███████╗██║     
   ╚══════╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝     `

	gradient := lipgloss.NewStyle().Foreground(secondaryColor).Bold(true)
	fmt.Println(gradient.Render(banner))
}

func ConnectingAnimation(name, user, host string, port int) {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(successColor).
		Padding(0, 2).
		Render(
			fmt.Sprintf("🍳 Cooking up connection to %s\n\n   %s",
				nameStyle.Render(name),
				subtitleStyle.Render(fmt.Sprintf("%s@%s:%d", user, host, port)),
			),
		)
	fmt.Println(box)
	fmt.Println()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
