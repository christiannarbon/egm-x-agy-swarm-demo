package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelQuitKeys(t *testing.T) {
	keys := []tea.KeyType{tea.KeyCtrlQ, tea.KeyCtrlC}
	for _, kt := range keys {
		m := New()
		_, cmd := m.Update(tea.KeyMsg{Type: kt})
		if cmd == nil {
			t.Fatalf("expected quit cmd for key %v, got nil", kt)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("expected tea.QuitMsg for key %v", kt)
		}
	}
}
