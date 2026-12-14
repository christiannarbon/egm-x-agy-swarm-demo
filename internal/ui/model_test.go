package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
