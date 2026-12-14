# TN-03: Pure-Go Word-Chunk Undo Engine

* **Ticket ID:** TN-03
* **Track:** Track B (Days 1–2)
* **Depends On:** TN-01
* **Blocks:** TN-05
* **Size:** M (1.5 days)

## Background

`bubbles/textarea` has no built-in undo stack, and `takenote` requires multi-step Undo reverting to the last word chunk delimited by spaces and newlines. Building undo directly inside the TUI keystroke loop creates brittle edge cases (backspacing across spaces, pasted text, newlines) and makes automated testing difficult. Isolating a snapshot-based undo stack in a pure-Go package lets Track B build and unit-test Undo independently while Track A builds the TUI shell.

## Goal

Implement a bounded, pure-Go word-chunk undo stack in `internal/undo` (zero Bubble Tea imports) that deterministically records full-string buffer snapshots at space/newline boundaries and edit-mode transitions, and reverts step-by-step via `Undo`.

## In Scope

* Implement `internal/undo/undo.go` fulfilling the contract from TN-01:
  * `New(maxDepth int) *Stack` (default to `100` if `maxDepth <= 0`).
  * `Record(prev, next string)` — evaluates the transition from `prev` to `next` and pushes `prev` onto the snapshot stack when any of these boundary rules trigger:
    1. **First edit from empty:** `prev == ""` and `next != ""` (ensures the very first word can be undone back to `""`).
    2. **Word/line boundary insertion:** `len(next) > len(prev)` and `next` introduces a space (`' '`) or newline (`'\n'`) after non-whitespace text (e.g., transitioning from `"hello"` to `"hello "` pushes `"hello"` only if not already top-of-stack, or pushes before the new word starts so Undo removes the last typed word chunk cleanly).
    3. **Paste / multi-character jump:** `abs(len(next) - len(prev)) > 1` (e.g., pasted text).
    4. **Mode transition:** Switching from inserting characters to deleting characters (or deleting back to inserting).
  * Deduplicate consecutive identical snapshots so repeated spaces/no-op updates never bloat the stack.
  * Enforce `maxDepth` by dropping the oldest snapshot when the stack exceeds capacity.
  * `Undo(current string) (string, bool)` — pops and returns the previous snapshot (skipping any entry equal to `current`); returns `("", false)` when the stack is empty.
  * `Len() int` — returns the number of stored snapshots.
* Provide concrete state-transition unit tests in `internal/undo/undo_test.go` covering:
  * Typing `"hello world"` then calling `Undo` reverts to `"hello "` (or `"hello"`), and a second `Undo` reverts to `""`.
  * Multi-line typing (`"line1\nline2"`) reverts across newline boundaries.
  * Consecutive spaces (`"hello   world"`) do not push duplicate empty chunks.
  * Backspace deletions and multi-character pastes are undoable.
  * Calling `Undo` on an empty stack returns `("", false)` without panicking.
  * Stack depth never exceeds `maxDepth` (oldest entries are evicted first).

## Out of Scope

* Wiring `internal/undo` into Bubble Tea or handling `Ctrl+Z` (covered in **TN-05**).
* Redo stack (`Ctrl+Y` / `Ctrl+Shift+Z`).
* Character-level diff/patch storage or restoring mid-line cursor offsets.
* Any imports from `charmbracelet/bubbletea` or `charmbracelet/bubbles`.

## Definition of Done

* `go test -v ./internal/undo/...` passes with 100% of listed boundary and edge-case tests green.
* `internal/undo` has zero external TUI imports (standard library only).
* `go build -o takenote ./cmd/takenote` compiles cleanly.
* Peer-reviewed against `In Scope` and `Out of Scope`, verifying the state-transition test cases match the documented chunk rules.
