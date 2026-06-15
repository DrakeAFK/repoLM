package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/drakeafk/repolm/pkg/scanner"
)

const windowSize = 18

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#355C7D")).
			Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#F67280"))

	statsStyle = lipgloss.NewStyle().
			MarginTop(1).
			Border(lipgloss.NormalBorder()).
			Padding(0, 1)
)

type Model struct {
	Files        []scanner.FileInfo
	Cursor       int
	Selected     map[string]bool
	ProjectName  string
	Filter       string
	SearchMode   bool
	Exported     bool
	Canceled     bool
	OmittedCount int
	SafetyCount  int
}

func NewModel(projectName string, files []scanner.FileInfo, omittedCount, safetyCount int) Model {
	selected := make(map[string]bool)
	for _, f := range files {
		selected[f.Path] = true
	}
	return Model{
		Files:        files,
		Selected:     selected,
		ProjectName:  projectName,
		OmittedCount: omittedCount,
		SafetyCount:  safetyCount,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.SearchMode {
			return m.updateSearch(msg)
		}

		switch msg.String() {
		case "ctrl+c", "q":
			m.Canceled = true
			return m, tea.Quit
		case "up", "k":
			if m.Cursor > 0 {
				m.Cursor--
			}
		case "down", "j":
			if m.Cursor < len(m.visibleFiles())-1 {
				m.Cursor++
			}
		case " ":
			if path, ok := m.currentPath(); ok {
				m.Selected[path] = !m.Selected[path]
			}
		case "a":
			for _, f := range m.visibleFiles() {
				m.Selected[f.Path] = true
			}
		case "n":
			for _, f := range m.visibleFiles() {
				m.Selected[f.Path] = false
			}
		case "i":
			for _, f := range m.visibleFiles() {
				m.Selected[f.Path] = !m.Selected[f.Path]
			}
		case "/":
			m.SearchMode = true
		case "esc":
			m.Filter = ""
			m.Cursor = 0
		case "enter":
			m.Exported = true
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.Canceled = true
		return m, tea.Quit
	case "enter", "esc":
		m.SearchMode = false
	case "backspace":
		if len(m.Filter) > 0 {
			m.Filter = m.Filter[:len(m.Filter)-1]
			m.Cursor = 0
		}
	default:
		if len(msg.Runes) > 0 {
			m.Filter += string(msg.Runes)
			m.Cursor = 0
		}
	}
	return m, nil
}

func (m Model) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render(fmt.Sprintf(" repoLM: %s ", m.ProjectName)) + "\n\n")

	visible := m.visibleFiles()
	if len(visible) == 0 {
		s.WriteString(itemStyle.Render("No files match the current filter.") + "\n")
	} else {
		start, end := visibleWindow(m.Cursor, len(visible))
		for i := start; i < end; i++ {
			file := visible[i]
			cursor := " "
			if m.Cursor == i {
				cursor = ">"
			}

			checked := "[ ]"
			if m.Selected[file.Path] {
				checked = "[x]"
			}

			marker := " "
			switch file.SelectionReason {
			case "pinned":
				marker = "*"
			case "allowed_secret":
				marker = "!"
			}

			line := fmt.Sprintf("%s %s %s %s", cursor, checked, marker, file.Path)
			if m.Cursor == i {
				s.WriteString(selectedItemStyle.Render(line) + "\n")
			} else {
				s.WriteString(itemStyle.Render(line) + "\n")
			}
		}
	}

	selectedCount, totalTokens := m.selectionStats()
	mode := "normal"
	if m.SearchMode {
		mode = "search"
	}

	stats := fmt.Sprintf(
		"Mode: %s | Filter: %q | Files: %d/%d | Tokens: %d | Omitted: %d | Safety: %d | enter export | q cancel",
		mode,
		m.Filter,
		selectedCount,
		len(m.Files),
		totalTokens,
		m.OmittedCount,
		m.SafetyCount,
	)
	s.WriteString(statsStyle.Render(stats))

	return s.String()
}

func (m Model) visibleFiles() []scanner.FileInfo {
	if m.Filter == "" {
		return m.Files
	}
	filter := strings.ToLower(m.Filter)
	var visible []scanner.FileInfo
	for _, f := range m.Files {
		if strings.Contains(strings.ToLower(f.Path), filter) {
			visible = append(visible, f)
		}
	}
	return visible
}

func (m Model) currentPath() (string, bool) {
	visible := m.visibleFiles()
	if m.Cursor < 0 || m.Cursor >= len(visible) {
		return "", false
	}
	return visible[m.Cursor].Path, true
}

func (m Model) selectionStats() (int, int64) {
	totalSelected := 0
	totalTokens := int64(0)
	for _, f := range m.Files {
		if m.Selected[f.Path] {
			totalSelected++
			totalTokens += f.Tokens
		}
	}
	return totalSelected, totalTokens
}

func visibleWindow(cursor, total int) (int, int) {
	if total <= windowSize {
		return 0, total
	}
	half := windowSize / 2
	start := cursor - half
	if start < 0 {
		start = 0
	}
	end := start + windowSize
	if end > total {
		end = total
		start = end - windowSize
	}
	return start, end
}
