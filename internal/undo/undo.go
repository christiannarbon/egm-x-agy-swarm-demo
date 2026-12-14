package undo

import (
	"unicode"
	"unicode/utf8"
)

const defaultMaxDepth = 100

type editMode int

const (
	editModeNone editMode = iota
	editModeInsert
	editModeDelete
)

// Stack stores bounded word-chunk undo snapshots for text editing.
type Stack struct {
	maxDepth int
	entries  []string
	lastMode editMode
}

// New creates a new undo Stack with the given maximum depth.
// If maxDepth <= 0, it defaults to 100.
func New(maxDepth int) *Stack {
	if maxDepth <= 0 {
		maxDepth = defaultMaxDepth
	}
	return &Stack{
		maxDepth: maxDepth,
		entries:  make([]string, 0, maxDepth),
	}
}

// Record evaluates the transition from prev to next and pushes prev onto the
// snapshot stack when a word/line boundary, paste, initial edit, or edit-mode
// transition occurs.
func (s *Stack) Record(prev, next string) {
	if prev == next {
		return
	}

	prevRunes := utf8.RuneCountInString(prev)
	nextRunes := utf8.RuneCountInString(next)
	delta := nextRunes - prevRunes

	curMode := editModeNone
	if delta > 0 {
		curMode = editModeInsert
	} else if delta < 0 {
		curMode = editModeDelete
	}

	shouldPush := false
	switch {
	case prev == "" && next != "":
		// Rule 1: First edit from empty ensures the first word can be undone to "".
		shouldPush = true
	case delta > 1 || delta < -1:
		// Rule 3: Paste or multi-character jump.
		shouldPush = true
	case s.lastMode != editModeNone && curMode != editModeNone && curMode != s.lastMode:
		// Rule 4: Mode transition between inserting and deleting.
		shouldPush = true
	case delta == 1 && introducesBoundaryAfterText(prev, next):
		// Rule 2: Word/line boundary insertion after non-whitespace text.
		shouldPush = true
	}

	if shouldPush {
		s.push(prev)
	}

	if curMode != editModeNone {
		s.lastMode = curMode
	}
}

// Undo pops and returns the previous snapshot, skipping any entry equal to
// current. Returns ("", false) when the stack is empty.
func (s *Stack) Undo(current string) (string, bool) {
	for len(s.entries) > 0 {
		top := s.entries[len(s.entries)-1]
		s.entries = s.entries[:len(s.entries)-1]
		if top != current {
			return top, true
		}
	}
	return "", false
}

// Len returns the number of entries currently in the undo stack.
func (s *Stack) Len() int {
	return len(s.entries)
}

func (s *Stack) push(snapshot string) {
	if len(s.entries) > 0 && s.entries[len(s.entries)-1] == snapshot {
		return
	}
	if len(s.entries) >= s.maxDepth {
		copy(s.entries, s.entries[1:])
		s.entries[len(s.entries)-1] = snapshot
		return
	}
	s.entries = append(s.entries, snapshot)
}

// introducesBoundaryAfterText reports whether next is formed by inserting a
// single space or newline into prev immediately after a non-whitespace rune.
func introducesBoundaryAfterText(prev, next string) bool {
	i := 0
	for i < len(prev) && i < len(next) && prev[i] == next[i] {
		i++
	}
	// Align i to a valid UTF-8 rune boundary in case a multi-byte rune shared a prefix byte.
	for i > 0 && !utf8.RuneStart(next[i]) {
		i--
	}

	r, size := utf8.DecodeRuneInString(next[i:])
	if r != ' ' && r != '\n' {
		return false
	}
	if prev[i:] != next[i+size:] {
		return false
	}
	if i == 0 {
		return false
	}

	prevRune, _ := utf8.DecodeLastRuneInString(prev[:i])
	return prevRune != utf8.RuneError && !unicode.IsSpace(prevRune)
}
