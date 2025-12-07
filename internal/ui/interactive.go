package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/Last-dreamer/sshef/internal/config"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

// Connection item for the list
type connectionItem struct {
	conn config.Connection
}

func (i connectionItem) Title() string {
	return nameStyle.Render(i.conn.Name)
}

func (i connectionItem) Description() string {
	auth := "🔑"
	if i.conn.Password != "" {
		auth = "🔒"
	}
	if i.conn.KeyPath == "" && i.conn.Password == "" {
		auth = "🔐"
	}
	port := i.conn.Port
	if port == 0 {
		port = 22
	}
	return fmt.Sprintf("%s %s@%s:%d", auth, i.conn.User, i.conn.Host, port)
}

func (i connectionItem) FilterValue() string {
	return i.conn.Name + " " + i.conn.Host + " " + i.conn.User + " " + strings.Join(i.conn.Tags, " ")
}

// Browser model
type BrowserModel struct {
	list     list.Model
	selected *config.Connection
	quitting bool
}

func NewBrowser(connections []config.Connection) BrowserModel {
	items := make([]list.Item, len(connections))
	for i, conn := range connections {
		items[i] = connectionItem{conn: conn}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#4ECDC4")).
		Padding(0, 1)
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#4ECDC4"))

	l := list.New(items, delegate, 60, 20)
	l.Title = "🍳 SSHef - Select a Connection"
	l.Styles.Title = titleStyle
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(true)

	return BrowserModel{list: l}
}

func (m BrowserModel) Init() tea.Cmd {
	return nil
}

func (m BrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if item, ok := m.list.SelectedItem().(connectionItem); ok {
				m.selected = &item.conn
				m.quitting = true
				return m, tea.Quit
			}
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 4)
		return m, nil
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m BrowserModel) View() string {
	if m.quitting {
		return ""
	}
	return docStyle.Render(m.list.View())
}

func (m BrowserModel) Selected() *config.Connection {
	return m.selected
}

// Interactive connection selector
func SelectConnection(connections []config.Connection) (*config.Connection, error) {
	if len(connections) == 0 {
		return nil, fmt.Errorf("no connections available")
	}

	m := NewBrowser(connections)
	p := tea.NewProgram(m, tea.WithAltScreen())

	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	if fm, ok := finalModel.(BrowserModel); ok {
		return fm.Selected(), nil
	}

	return nil, nil
}

// Input prompt model
type InputModel struct {
	textInput textinput.Model
	prompt    string
	done      bool
}

func NewInput(prompt, placeholder string, echoMode textinput.EchoMode) InputModel {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 40
	ti.EchoMode = echoMode

	return InputModel{
		textInput: ti,
		prompt:    prompt,
	}
}

func (m InputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m InputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			m.done = true
			return m, tea.Quit
		case tea.KeyCtrlC, tea.KeyEsc:
			m.done = true
			return m, tea.Quit
		}
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m InputModel) View() string {
	promptStyle := lipgloss.NewStyle().Foreground(secondaryColor).Bold(true)
	return fmt.Sprintf("\n%s\n\n%s\n", promptStyle.Render(m.prompt), m.textInput.View())
}

func (m InputModel) Value() string {
	return m.textInput.Value()
}

// PromptInput shows an interactive input prompt
func PromptInput(prompt, placeholder string, password bool) (string, error) {
	echoMode := textinput.EchoNormal
	if password {
		echoMode = textinput.EchoPassword
	}

	m := NewInput(prompt, placeholder, echoMode)
	p := tea.NewProgram(m)

	finalModel, err := p.Run()
	if err != nil {
		return "", err
	}

	if fm, ok := finalModel.(InputModel); ok {
		return fm.Value(), nil
	}

	return "", nil
}
