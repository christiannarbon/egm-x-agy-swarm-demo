package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"takenote/internal/storage"
	"takenote/internal/undo"
)

func typeText(m Model, s string) Model {
	for _, r := range s {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	return m
}

func TestQuitOnEmptyBufferExitsImmediately(t *testing.T) {
	m := New()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
	if cmd == nil {
		t.Fatal("expected quit cmd on Ctrl+Q with empty buffer, got nil")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected tea.QuitMsg on Ctrl+Q with empty buffer")
	}
}

func TestQuitOnDirtyBufferEntersQuitConfirm(t *testing.T) {
	m := New()
	m = typeText(m, "hello")
	if !m.Dirty() {
		t.Fatal("expected model to be dirty after typing")
	}
	if !strings.Contains(m.View(), "[unsaved]") {
		t.Fatalf("expected [unsaved] indicator in header, got:\n%s", m.View())
	}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
	m = updated.(Model)
	if cmd != nil {
		t.Fatal("expected nil cmd when entering ModeQuitConfirm")
	}
	if m.Mode() != ModeQuitConfirm {
		t.Fatalf("expected ModeQuitConfirm, got %v", m.Mode())
	}
	if !strings.Contains(m.View(), "Unsaved changes. Quit anyway? (y/n)") {
		t.Fatalf("expected quit prompt in footer, got:\n%s", m.View())
	}
}

func TestCancelQuitConfirmPreservesBufferAndIgnoresOtherKeys(t *testing.T) {
	cancelMsgs := []tea.Msg{
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}},
		tea.KeyMsg{Type: tea.KeyEsc},
	}

	for _, cancelMsg := range cancelMsgs {
		m := New()
		m = typeText(m, "keep this")

		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
		m = updated.(Model)
		if m.Mode() != ModeQuitConfirm {
			t.Fatalf("expected ModeQuitConfirm, got %v", m.Mode())
		}

		// Typing unrelated keys in ModeQuitConfirm must not leak into editor.
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
		m = updated.(Model)
		if m.Mode() != ModeQuitConfirm {
			t.Fatalf("expected to stay in ModeQuitConfirm on unrelated key, got %v", m.Mode())
		}

		updated, cmd := m.Update(cancelMsg)
		m = updated.(Model)
		if cmd != nil {
			t.Fatal("expected nil cmd when cancelling ModeQuitConfirm")
		}
		if m.Mode() != ModeEditing {
			t.Fatalf("expected ModeEditing after cancel, got %v", m.Mode())
		}
		if m.Value() != "keep this" {
			t.Fatalf("expected buffer text %q to be preserved, got %q", "keep this", m.Value())
		}
	}
}

func TestConfirmQuitTriggersTeaQuit(t *testing.T) {
	for _, r := range []rune{'y', 'Y'} {
		m := New()
		m = typeText(m, "unsaved")

		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
		m = updated.(Model)

		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		if cmd == nil {
			t.Fatalf("expected quit cmd for %q in ModeQuitConfirm, got nil", r)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("expected tea.QuitMsg for %q in ModeQuitConfirm", r)
		}
	}
}

func TestWindowSizeMsgResizesEditor(t *testing.T) {
	m := New()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = updated.(Model)

	if m.width != 100 || m.height != 30 {
		t.Fatalf("expected dimensions 100x30, got %dx%d", m.width, m.height)
	}
	if m.editor.Height() != 28 {
		t.Fatalf("expected editor height 28 (30 - 2), got %d", m.editor.Height())
	}
	w1 := m.editor.Width()

	updated, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = updated.(Model)
	if m.editor.Width() <= w1 {
		t.Fatalf("expected editor width to grow on resize, got %d <= %d", m.editor.Width(), w1)
	}
	if m.editor.Height() != 38 {
		t.Fatalf("expected editor height 38 (40 - 2), got %d", m.editor.Height())
	}
}

func TestUndoWordChunksAndEmptyStatus(t *testing.T) {
	m := New()
	m = typeText(m, "one two three")

	// Undo " three" -> "one two"
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = updated.(Model)
	if m.Value() != "one two" {
		t.Fatalf("expected %q after first undo, got %q", "one two", m.Value())
	}
	if !strings.Contains(m.View(), "Undone") {
		t.Fatalf("expected Undone status in view, got:\n%s", m.View())
	}

	// Undo " two" -> "one"
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = updated.(Model)
	if m.Value() != "one" {
		t.Fatalf("expected %q after second undo, got %q", "one", m.Value())
	}

	// Undo "one" -> ""
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = updated.(Model)
	if m.Value() != "" {
		t.Fatalf("expected empty buffer after third undo, got %q", m.Value())
	}

	// Undo when empty -> Nothing to undo
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = updated.(Model)
	if !strings.Contains(m.View(), "Nothing to undo") {
		t.Fatalf("expected Nothing to undo status, got:\n%s", m.View())
	}
}

func TestSavePromptCancelWithEscPreservesBuffer(t *testing.T) {
	m := New()
	m = typeText(m, "draft note")

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = updated.(Model)
	if m.Mode() != ModeSavePrompt {
		t.Fatalf("expected ModeSavePrompt, got %v", m.Mode())
	}

	// Type into filename prompt; must not leak to note buffer.
	m = typeText(m, "ignored.txt")
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.Mode() != ModeEditing {
		t.Fatalf("expected ModeEditing after Esc, got %v", m.Mode())
	}
	if m.Value() != "draft note" {
		t.Fatalf("expected note buffer %q intact, got %q", "draft note", m.Value())
	}
}

func TestSaveExistingAndInvalidFilenameErrorsKeepBuffer(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.txt")
	if err := os.WriteFile(existing, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewWithDeps(undo.New(100), storage.FileSaver{}, dir)
	m = typeText(m, "my new note")

	// Open save prompt and try invalid filename.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = updated.(Model)
	m = typeText(m, "../bad.txt")
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.Mode() != ModeSavePrompt {
		t.Fatalf("expected to stay in ModeSavePrompt on invalid filename, got %v", m.Mode())
	}
	if !strings.Contains(m.View(), "Invalid filename — use a plain name without path separators") {
		t.Fatalf("expected invalid filename banner, got:\n%s", m.View())
	}
	if m.Value() != "my new note" {
		t.Fatalf("expected buffer intact, got %q", m.Value())
	}

	// Cancel and reopen to try existing filename.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = updated.(Model)
	m = typeText(m, "existing.txt")
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.Mode() != ModeSavePrompt {
		t.Fatalf("expected to stay in ModeSavePrompt on existing file, got %v", m.Mode())
	}
	if !strings.Contains(m.View(), "File 'existing.txt' already exists — choose another name") {
		t.Fatalf("expected file-exists banner, got:\n%s", m.View())
	}
	if m.Value() != "my new note" {
		t.Fatalf("expected buffer intact, got %q", m.Value())
	}
}

func TestSaveValidNewFilenameWritesFileClearsDirtyAndPreservesUndo(t *testing.T) {
	dir := t.TempDir()
	m := NewWithDeps(undo.New(100), storage.FileSaver{}, dir)
	m = typeText(m, "hello world")
	if !m.Dirty() {
		t.Fatal("expected dirty=true before save")
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = updated.(Model)
	m = typeText(m, "demo.txt")
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.Mode() != ModeEditing {
		t.Fatalf("expected ModeEditing after save, got %v", m.Mode())
	}
	if m.Dirty() {
		t.Fatal("expected dirty=false after successful save")
	}
	if !strings.Contains(m.View(), "Saved to demo.txt") {
		t.Fatalf("expected Saved to demo.txt in view, got:\n%s", m.View())
	}

	data, err := os.ReadFile(filepath.Join(dir, "demo.txt"))
	if err != nil {
		t.Fatalf("expected demo.txt to exist: %v", err)
	}
	if string(data) != "hello world" {
		t.Fatalf("expected file content %q, got %q", "hello world", string(data))
	}

	// Undo stack must be preserved after save.
	if m.undo.Len() == 0 {
		t.Fatal("expected undo stack to be preserved after save")
	}

	// Subsequent Ctrl+S must prompt for a new (empty) filename.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = updated.(Model)
	if m.filenameInput.Value() != "" {
		t.Fatalf("expected empty filename input on subsequent Ctrl+S, got %q", m.filenameInput.Value())
	}
}

func TestSavePromptErrorFitsWithin80x24Terminal(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "demo.txt")
	if err := os.WriteFile(existing, []byte("existing"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewWithDeps(undo.New(100), storage.FileSaver{}, dir)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(Model)
	m = typeText(m, "hello")

	cases := []struct {
		name     string
		filename string
		wantErr  string
	}{
		{
			name:     "invalid filename",
			filename: "../bad.txt",
			wantErr:  "Invalid filename — use a plain name without path separators",
		},
		{
			name:     "existing file",
			filename: "demo.txt",
			wantErr:  "File 'demo.txt' already exists — choose another name",
		},
	}

	for _, tc := range cases {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
		m = updated.(Model)
		m = typeText(m, tc.filename)
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = updated.(Model)

		view := m.View()
		lines := strings.Split(view, "\n")
		if len(lines) > 24 {
			t.Fatalf("%s: expected <= 24 rendered lines, got %d", tc.name, len(lines))
		}

		foundErr := false
		for _, line := range lines {
			if strings.Contains(line, tc.wantErr) {
				foundErr = true
				if len([]rune(line)) > 80 {
					t.Fatalf("%s: error line exceeds 80 columns (%d): %q", tc.name, len([]rune(line)), line)
				}
			}
		}
		if !foundErr {
			t.Fatalf("%s: expected error %q in rendered view:\n%s", tc.name, tc.wantErr, view)
		}

		// Cancel back to editing and confirm editor height returns to 22 (24 - 2).
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = updated.(Model)
		if m.editor.Height() != 22 {
			t.Fatalf("%s: expected editor height 22 after Esc, got %d", tc.name, m.editor.Height())
		}
	}
}
