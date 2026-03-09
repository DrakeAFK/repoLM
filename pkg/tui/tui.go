package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/drakeafk/repolm/pkg/scanner"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#7D56F4"))

	statsStyle = lipgloss.NewStyle().
			MarginTop(1).
			Border(lipgloss.NormalBorder()).
			Padding(0, 1)
)

type Model struct {
	Files       []scanner.FileInfo
	Cursor      int
	Selected    map[string]bool
	ProjectName string
}

func NewModel(projectName string, files []scanner.FileInfo) Model {
	selected := make(map[string]bool)
	for _, f := range files {
		selected[f.Path] = true // Default all to selected
	}
	return Model{
		Files:       files,
		Selected:    selected,
		ProjectName: projectName,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.Cursor > 0 {
				m.Cursor--
			}

		case "down", "j":
			if m.Cursor < len(m.Files)-1 {
				m.Cursor++
			}

		case " ":
			path := m.Files[m.Cursor].Path
			m.Selected[path] = !m.Selected[path]

		case "enter":
			// TODO: Trigger export
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render(fmt.Sprintf(" RepoLM: %s ", m.ProjectName)) + "\n\n")

	for i, file := range m.Files {
		cursor := " "
		if m.Cursor == i {
			cursor = ">"
		}

		checked := "[ ]"
		if m.Selected[file.Path] {
			checked = "[x]"
		}

		line := fmt.Sprintf("%s %s %s", cursor, checked, file.Path)
		if m.Cursor == i {
			s.WriteString(selectedItemStyle.Render(line) + "\n")
		} else {
			s.WriteString(itemStyle.Render(line) + "\n")
		}
	}

	// Stats
	totalSelected := 0
	totalTokens := int64(0)
	for _, f := range m.Files {
		if m.Selected[f.Path] {
			totalSelected++
			totalTokens += f.Tokens
		}
	}

	stats := fmt.Sprintf("Files: %d/%d | Tokens: %d | Press 'q' to quit, 'space' to toggle, 'enter' to export",
		totalSelected, len(m.Files), totalTokens)
	s.WriteString(statsStyle.Render(stats))

	return s.String()
}
