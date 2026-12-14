# TN-02: Core Bubble Tea TUI Shell, Modes & Quit Flow

* **Ticket ID:** TN-02
* **Track:** Track A (Days 1–2)
* **Depends On:** TN-01
* **Blocks:** TN-05
* **Size:** M (1.5 days)

## Background

`takenote` needs a terminal editing interface that supports multi-line typing, scrolling, and clear keyboard controls without hand-rolling a terminal text buffer. Mixing editing, save prompts, and quit confirmations with ad-hoc boolean flags leads to leaked keypresses between modes.

## Goal

Build the core Bubble Tea TUI shell in `internal/ui` wrapping `bubbles/textarea`, backed by an explicit finite mode state machine, a persistent shortcut footer bar, dirty-buffer tracking, and safe Quit handling.

## In Scope

* Define an explicit `Mode` enum in `internal/ui`:
  * `ModeEditing` (default active mode)
  * `ModeSavePrompt` (stub state ready for TN-05)
  * `ModeQuitConfirm` (active when quitting with unsaved changes)
* Embed `github.com/charmbracelet/bubbles/textarea` inside the Bubble Tea `Model` for multi-line text entry, cursor navigation, scrolling, and backspace/delete.
* Handle `tea.WindowSizeMsg` so the `textarea` resizes cleanly to fit the terminal height minus header/footer lines.
* Intercept app shortcuts in `Model.Update(msg)` **before** delegating to `textarea.Update(msg)`:
  * `Ctrl+Q`: if buffer is empty or clean (unchanged since launch or last save), return `tea.Quit`; if dirty, transition to `ModeQuitConfirm`.
  * In `ModeQuitConfirm`: `y` / `Y` returns `tea.Quit`; `n` / `N` / `Esc` returns to `ModeEditing`. All other keys are ignored so typing does not leak into the editor.
* Track dirty state (`dirty bool`) whenever the `textarea` value changes, showing an unsaved indicator (e.g., `[unsaved]`) in a minimal 1-line header.
* Render a persistent 1-line footer displaying active shortcuts (`Ctrl+S: Save | Ctrl+Z: Undo | Ctrl+Q: Quit`) and current mode/status message.
* Add headless Bubble Tea `Update()` unit tests in `internal/ui/model_test.go` covering:
  * Quit on empty buffer exits immediately.
  * Quit on dirty buffer enters `ModeQuitConfirm`.
  * `n` and `Esc` cancel `ModeQuitConfirm` back to `ModeEditing` without losing buffer text.
  * `y` in `ModeQuitConfirm` triggers `tea.Quit`.

## Out of Scope

* Implementing the word-chunk undo stack (covered in **TN-03**).
* Implementing file saving or filename validation (covered in **TN-04**).
* Wiring `Ctrl+S` Save modal and `Ctrl+Z` Undo behavior (covered in **TN-05**).
* Custom color themes, Lip Gloss styling polish, or help overlays.

## Definition of Done

* `go test ./internal/ui/...` passes with all state-transition unit tests green.
* `go build -o takenote ./cmd/takenote` compiles cleanly.
* Manual smoke checks pass:
  1. Launch `./takenote`, type multiple lines, verify cursor movement and backspace work.
  2. Resize the terminal window and verify the editor adapts without garbled layout.
  3. Press `Ctrl+Q` on a dirty buffer, verify `"Unsaved changes. Quit anyway? (y/n)"` appears, press `n` to stay, then `Ctrl+Q` and `y` to exit.
* Peer-reviewed against `In Scope` and `Out of Scope`.
