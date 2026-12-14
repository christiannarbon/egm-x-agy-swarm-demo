package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

// Mode represents the active interaction mode of the TUI.
type Mode int

const (
	ModeEditing Mode = iota
	ModeSavePrompt
	ModeQuitConfirm
)

// String returns a human-readable label for the mode.
func (m Mode) String() string {
	switch m {
	case ModeEditing:
		return "EDIT"
	case ModeSavePrompt:
		return "SAVE"
	case ModeQuitConfirm:
		return "QUIT_CONFIRM"
	default:
		return "UNKNOWN"
	}
}

// Model is the Bubble Tea model for takenote.
type Model struct {
	mode         Mode
	editor       textarea.Model
	dirty        bool
	savedContent string
	width        int
	height       int
	status       string
}

// New returns an initialized Model in ModeEditing.
func New() Model {
	ta := textarea.New()
	ta.Placeholder = "Start typing your note..."
	ta.CharLimit = 0
	ta.Focus()

	return Model{
		mode:   ModeEditing,
		editor: ta,
	}
}

// Mode returns the current interaction mode.
func (m Model) Mode() Mode {
	return m.mode
}

// Dirty reports whether the editor buffer has unsaved changes.
func (m Model) Dirty() bool {
	return m.dirty
}

// Value returns the current text in the editor buffer.
func (m Model) Value() string {
	return m.editor.Value()
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		editorWidth := msg.Width
		if editorWidth < 1 {
			editorWidth = 1
		}
		editorHeight := msg.Height - 2 // 1-line header + 1-line footer
		if editorHeight < 1 {
			editorHeight = 1
		}
		m.editor.SetWidth(editorWidth)
		m.editor.SetHeight(editorHeight)
		return m, nil

	case tea.KeyMsg:
		switch m.mode {
		case ModeQuitConfirm:
			switch msg.Type {
			case tea.KeyEsc:
				m.mode = ModeEditing
				return m, nil
			case tea.KeyRunes:
				if len(msg.Runes) == 1 {
					switch msg.Runes[0] {
					case 'y', 'Y':
						return m, tea.Quit
					case 'n', 'N':
						m.mode = ModeEditing
						return m, nil
					}
				}
			}
			// Ignore all other keys in ModeQuitConfirm so typing does not leak.
			return m, nil

		case ModeSavePrompt:
			// Stub mode for TN-05; ignore keys for now.
			return m, nil

		case ModeEditing:
			if msg.Type == tea.KeyCtrlQ {
				if !m.dirty || m.editor.Value() == "" {
					return m, tea.Quit
				}
				m.mode = ModeQuitConfirm
				return m, nil
			}
		}
	}

	if m.mode == ModeEditing {
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		m.dirty = m.editor.Value() != m.savedContent
		return m, cmd
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	header := "takenote"
	if m.dirty {
		header += " [unsaved]"
	}

	var footer string
	if m.mode == ModeQuitConfirm {
		footer = "Unsaved changes. Quit anyway? (y/n)"
	} else {
		footer = fmt.Sprintf("Ctrl+S: Save | Ctrl+Z: Undo | Ctrl+Q: Quit | %s", m.mode.String())
		if m.status != "" {
			footer += " | " + m.status
		}
	}

	return header + "\n" + m.editor.View() + "\n" + footer
}
