package ui

import (
	"errors"
	"fmt"
	"log"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"takenote/internal/storage"
	"takenote/internal/undo"
)

const defaultUndoMaxDepth = 100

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
	mode          Mode
	editor        textarea.Model
	filenameInput textinput.Model
	undo          *undo.Stack
	saver         storage.Saver
	workDir       string
	dirty         bool
	savedContent  string
	width         int
	height        int
	status        string
	promptErr     string
}

// New returns an initialized Model with default dependencies.
func New() Model {
	return NewWithDeps(undo.New(defaultUndoMaxDepth), storage.FileSaver{}, ".")
}

// NewWithDeps returns an initialized Model with explicit undo, storage, and workDir dependencies.
func NewWithDeps(undoStack *undo.Stack, saver storage.Saver, workDir string) Model {
	if undoStack == nil {
		undoStack = undo.New(defaultUndoMaxDepth)
	}
	if saver == nil {
		saver = storage.FileSaver{}
	}
	if workDir == "" {
		workDir = "."
	}

	ta := textarea.New()
	ta.Placeholder = "Start typing your note..."
	ta.CharLimit = 0
	ta.Focus()

	ti := textinput.New()
	ti.Placeholder = "note.txt"
	ti.CharLimit = 255

	return Model{
		mode:          ModeEditing,
		editor:        ta,
		filenameInput: ti,
		undo:          undoStack,
		saver:         saver,
		workDir:       workDir,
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
		m.syncLayout()
		return m, nil

	case tea.KeyMsg:
		switch m.mode {
		case ModeQuitConfirm:
			switch msg.Type {
			case tea.KeyEsc:
				m.mode = ModeEditing
				log.Printf("mode transition: QUIT_CONFIRM -> EDIT")
				return m, nil
			case tea.KeyRunes:
				if len(msg.Runes) == 1 {
					switch msg.Runes[0] {
					case 'y', 'Y':
						log.Printf("quit confirmed")
						return m, tea.Quit
					case 'n', 'N':
						m.mode = ModeEditing
						log.Printf("mode transition: QUIT_CONFIRM -> EDIT")
						return m, nil
					}
				}
			}
			// Ignore all other keys in ModeQuitConfirm so typing does not leak.
			return m, nil

		case ModeSavePrompt:
			switch msg.Type {
			case tea.KeyEsc:
				m.mode = ModeEditing
				m.promptErr = ""
				m.filenameInput.Blur()
				m.editor.Focus()
				m.syncLayout()
				log.Printf("mode transition: SAVE -> EDIT (cancelled)")
				return m, textarea.Blink
			case tea.KeyEnter:
				return m.handleSaveSubmit()
			default:
				var cmd tea.Cmd
				m.filenameInput, cmd = m.filenameInput.Update(msg)
				return m, cmd
			}

		case ModeEditing:
			switch msg.Type {
			case tea.KeyCtrlQ:
				if !m.dirty || m.editor.Value() == "" {
					log.Printf("quit on clean/empty buffer")
					return m, tea.Quit
				}
				m.mode = ModeQuitConfirm
				log.Printf("mode transition: EDIT -> QUIT_CONFIRM")
				return m, nil

			case tea.KeyCtrlZ:
				prev, ok := m.undo.Undo(m.editor.Value())
				if ok {
					m.editor.SetValue(prev)
					m.editor.CursorEnd()
					m.dirty = m.editor.Value() != m.savedContent
					m.status = "Undone"
					log.Printf("undo applied: depth=%d dirty=%v", m.undo.Len(), m.dirty)
				} else {
					m.status = "Nothing to undo"
					log.Printf("undo empty: depth=%d", m.undo.Len())
				}
				return m, nil

			case tea.KeyCtrlS:
				m.mode = ModeSavePrompt
				m.promptErr = ""
				m.status = ""
				m.editor.Blur()
				m.filenameInput.SetValue("")
				m.filenameInput.Focus()
				log.Printf("mode transition: EDIT -> SAVE")
				return m, textinput.Blink
			}
		}
	}

	switch m.mode {
	case ModeEditing:
		prev := m.editor.Value()
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		next := m.editor.Value()
		if next != prev {
			m.undo.Record(prev, next)
			m.dirty = next != m.savedContent
			m.status = ""
			log.Printf("edit recorded: undo_depth=%d dirty=%v", m.undo.Len(), m.dirty)
		}
		return m, cmd

	case ModeSavePrompt:
		var cmd tea.Cmd
		m.filenameInput, cmd = m.filenameInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) handleSaveSubmit() (tea.Model, tea.Cmd) {
	filename := m.filenameInput.Value()
	err := m.saver.SaveNew(m.workDir, filename, m.editor.Value())
	if err != nil {
		log.Printf("save error (%q): %v", filename, err)
		switch {
		case errors.Is(err, storage.ErrFileExists):
			m.promptErr = fmt.Sprintf("File '%s' already exists — choose another name", filename)
		case errors.Is(err, storage.ErrInvalidFilename):
			m.promptErr = "Invalid filename — use a plain name without path separators"
		default:
			m.promptErr = fmt.Sprintf("Save failed: %v", err)
		}
		m.syncLayout()
		return m, nil
	}

	m.mode = ModeEditing
	m.promptErr = ""
	m.savedContent = m.editor.Value()
	m.dirty = false
	m.status = fmt.Sprintf("Saved to %s", filename)
	m.filenameInput.Blur()
	m.editor.Focus()
	m.syncLayout()
	log.Printf("saved to %q (undo_depth=%d)", filename, m.undo.Len())
	return m, textarea.Blink
}

func (m *Model) syncLayout() {
	if m.width <= 0 && m.height <= 0 {
		return
	}
	editorWidth := m.width
	if editorWidth < 1 {
		editorWidth = 1
	}
	footerLines := 1
	if m.mode == ModeSavePrompt && m.promptErr != "" {
		footerLines = 2
	}
	editorHeight := m.height - 1 - footerLines
	if editorHeight < 1 {
		editorHeight = 1
	}
	m.editor.SetWidth(editorWidth)
	m.editor.SetHeight(editorHeight)

	inputWidth := editorWidth - len("Save as: ") - 4
	if inputWidth < 10 {
		inputWidth = 10
	}
	m.filenameInput.Width = inputWidth
}

// View implements tea.Model.
func (m Model) View() string {
	header := "takenote"
	if m.dirty {
		header += " [unsaved]"
	}

	var footer string
	switch m.mode {
	case ModeQuitConfirm:
		footer = "Unsaved changes. Quit anyway? (y/n)"
	case ModeSavePrompt:
		footer = "Save as: " + m.filenameInput.View()
		if m.promptErr != "" {
			footer += "\n" + m.promptErr
		}
	default:
		footer = fmt.Sprintf("Ctrl+S: Save | Ctrl+Z: Undo | Ctrl+Q: Quit | %s", m.mode.String())
		if m.status != "" {
			footer += " | " + m.status
		}
	}

	return header + "\n" + m.editor.View() + "\n" + footer
}
