package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Model is the placeholder Bubble Tea model for takenote.
type Model struct{}

// New returns a new placeholder Model.
func New() Model {
	return Model{}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlQ, tea.KeyCtrlC:
			return m, tea.Quit
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	return "takenote (placeholder) — press Ctrl+Q or Ctrl+C to quit\n"
}
