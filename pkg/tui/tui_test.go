package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/drakeafk/repolm/pkg/scanner"
)

func TestModelEnterExportsAndQCancel(t *testing.T) {
	model := NewModel("proj", []scanner.FileInfo{{Path: "a.go"}}, 0, 0)

	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	exported := next.(Model)
	if !exported.Exported || exported.Canceled {
		t.Fatalf("enter model = %#v", exported)
	}

	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	canceled := next.(Model)
	if !canceled.Canceled || canceled.Exported {
		t.Fatalf("q model = %#v", canceled)
	}
}

func TestModelFilterAndBulkSelect(t *testing.T) {
	model := NewModel("proj", []scanner.FileInfo{
		{Path: "cmd/main.go", Tokens: 1},
		{Path: "README.md", Tokens: 1},
	}, 0, 0)

	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	model = next.(Model)
	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	model = next.(Model)
	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = next.(Model)
	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	model = next.(Model)

	if model.Selected["README.md"] {
		t.Fatal("README.md should be deselected by filtered none")
	}
	if !model.Selected["cmd/main.go"] {
		t.Fatal("cmd/main.go should stay selected")
	}
}
