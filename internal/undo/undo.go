package undo

// Stack stores undo snapshots for text editing.
type Stack struct{}

// New creates a new undo Stack with the given maximum depth.
func New(maxDepth int) *Stack {
	return &Stack{}
}

// Record records a text transition from prev to next.
func (s *Stack) Record(prev, next string) {}

// Undo reverts from current to the previous snapshot if available.
func (s *Stack) Undo(current string) (string, bool) {
	return "", false
}

// Len returns the number of entries currently in the undo stack.
func (s *Stack) Len() int {
	return 0
}
