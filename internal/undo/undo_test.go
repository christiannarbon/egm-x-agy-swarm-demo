package undo

import (
	"fmt"
	"testing"
)

func typeString(s *Stack, initial, text string) string {
	cur := initial
	for _, r := range text {
		next := cur + string(r)
		s.Record(cur, next)
		cur = next
	}
	return cur
}

func TestNewDefaultMaxDepth(t *testing.T) {
	for _, depth := range []int{0, -1, -50} {
		s := New(depth)
		cur := ""
		for i := 1; i <= 105; i++ {
			next := fmt.Sprintf("%sword%d ", cur, i)
			s.Record(cur, next)
			cur = next
		}
		if s.Len() != 100 {
			t.Fatalf("New(%d): expected Len() == 100 after 105 pushes, got %d", depth, s.Len())
		}
	}
}

func TestWordChunkTypingAndUndo(t *testing.T) {
	s := New(100)
	cur := typeString(s, "", "hello world")

	if s.Len() != 2 {
		t.Fatalf("expected 2 snapshots ([%q, %q]), got %d", "", "hello", s.Len())
	}

	got, ok := s.Undo(cur)
	if !ok || got != "hello" {
		t.Fatalf("first Undo: got (%q, %v), want (%q, true)", got, ok, "hello")
	}

	got, ok = s.Undo(got)
	if !ok || got != "" {
		t.Fatalf("second Undo: got (%q, %v), want (%q, true)", got, ok, "")
	}

	got, ok = s.Undo(got)
	if ok || got != "" {
		t.Fatalf("third Undo on empty stack: got (%q, %v), want (%q, false)", got, ok, "")
	}
}

func TestMultiLineTypingUndo(t *testing.T) {
	s := New(100)
	cur := typeString(s, "", "line1\nline2")

	got, ok := s.Undo(cur)
	if !ok || got != "line1" {
		t.Fatalf("first Undo: got (%q, %v), want (%q, true)", got, ok, "line1")
	}

	got, ok = s.Undo(got)
	if !ok || got != "" {
		t.Fatalf("second Undo: got (%q, %v), want (%q, true)", got, ok, "")
	}
}

func TestConsecutiveSpacesNoDuplicates(t *testing.T) {
	s := New(100)
	cur := typeString(s, "", "hello   world")

	if s.Len() != 2 {
		t.Fatalf("expected 2 snapshots without duplicate space chunks, got %d", s.Len())
	}

	got, ok := s.Undo(cur)
	if !ok || got != "hello" {
		t.Fatalf("first Undo: got (%q, %v), want (%q, true)", got, ok, "hello")
	}

	got, ok = s.Undo(got)
	if !ok || got != "" {
		t.Fatalf("second Undo: got (%q, %v), want (%q, true)", got, ok, "")
	}
}

func TestBackspaceAndModeTransitions(t *testing.T) {
	s := New(100)
	cur := typeString(s, "", "hello")

	// Backspace two characters: insert -> delete transition should snapshot "hello".
	s.Record(cur, "hell")
	cur = "hell"
	s.Record(cur, "hel")
	cur = "hel"

	// Resume typing: delete -> insert transition should snapshot "hel".
	s.Record(cur, "help")
	cur = "help"

	got, ok := s.Undo(cur)
	if !ok || got != "hel" {
		t.Fatalf("Undo after resuming insert: got (%q, %v), want (%q, true)", got, ok, "hel")
	}

	got, ok = s.Undo(got)
	if !ok || got != "hello" {
		t.Fatalf("Undo after backspace: got (%q, %v), want (%q, true)", got, ok, "hello")
	}

	got, ok = s.Undo(got)
	if !ok || got != "" {
		t.Fatalf("Undo to empty: got (%q, %v), want (%q, true)", got, ok, "")
	}
}

func TestMultiCharPasteUndo(t *testing.T) {
	s := New(100)
	cur := typeString(s, "", "hello ")

	// Paste "world" in a single transition.
	s.Record(cur, "hello world")
	cur = "hello world"

	got, ok := s.Undo(cur)
	if !ok || got != "hello " {
		t.Fatalf("Undo pasted text: got (%q, %v), want (%q, true)", got, ok, "hello ")
	}
}

func TestUndoEmptyStackAndSkipCurrent(t *testing.T) {
	s := New(100)
	if got, ok := s.Undo("anything"); ok || got != "" {
		t.Fatalf("empty stack Undo: got (%q, %v), want (%q, false)", got, ok, "")
	}

	// Push "a" -> "a b" and test skipping when top equals current.
	s.Record("", "a")
	s.Record("a", "a ")
	// Top of stack is "a"; calling Undo("a") should skip "a" and return "".
	got, ok := s.Undo("a")
	if !ok || got != "" {
		t.Fatalf("Undo skipping current: got (%q, %v), want (%q, true)", got, ok, "")
	}
}

func TestMaxDepthEviction(t *testing.T) {
	s := New(2)
	s.Record("", "one")             // pushes ""
	s.Record("one", "one ")         // pushes "one"
	_ = typeString(s, "one ", "two ") // pushes "one two", evicts ""

	if s.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", s.Len())
	}

	got, ok := s.Undo("one two three")
	if !ok || got != "one two" {
		t.Fatalf("first Undo: got (%q, %v), want (%q, true)", got, ok, "one two")
	}

	got, ok = s.Undo(got)
	if !ok || got != "one" {
		t.Fatalf("second Undo: got (%q, %v), want (%q, true)", got, ok, "one")
	}

	got, ok = s.Undo(got)
	if ok || got != "" {
		t.Fatalf("third Undo (evicted oldest): got (%q, %v), want (%q, false)", got, ok, "")
	}
}

func TestNoOpAndUTF8Typing(t *testing.T) {
	s := New(100)
	cur := typeString(s, "", "café")
	s.Record(cur, cur) // no-op should not push or reset mode

	if s.Len() != 1 {
		t.Fatalf("expected 1 snapshot after typing UTF-8 word, got %d", s.Len())
	}

	s.Record(cur, "café ")
	cur = "café "
	cur = typeString(s, cur, "latte")

	got, ok := s.Undo(cur)
	if !ok || got != "café" {
		t.Fatalf("Undo UTF-8 word: got (%q, %v), want (%q, true)", got, ok, "café")
	}
}
