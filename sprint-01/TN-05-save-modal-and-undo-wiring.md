# TN-05: Save Prompt Modal & Undo TUI Wiring

* **Ticket ID:** TN-05
* **Track:** Track A (Days 3–4)
* **Depends On:** TN-02, TN-03, TN-04
* **Blocks:** TN-06
* **Size:** M (1.5 days)

## Background

With the TUI shell (`internal/ui`), word-chunk undo engine (`internal/undo`), and safe file saver (`internal/storage`) built and unit-tested independently, they must be wired together inside the Bubble Tea `Model` without leaking keystrokes between modes or losing the user's unsaved note on save errors.

## Goal

Connect `internal/undo` and `internal/storage` into `internal/ui`, adding the inline Save filename prompt (`bubbles/textinput`), `Ctrl+Z` word-chunk Undo, and clear inline status/error banners.

## In Scope

* **Undo wiring (`ModeEditing`):**
  * Inject `*undo.Stack` (initialized with `maxDepth = 100`) into `ui.Model`.
  * On every text-changing update in `ModeEditing`, capture `prev := m.textarea.Value()`, delegate to `m.textarea.Update(msg)`, capture `next := m.textarea.Value()`, and call `m.undo.Record(prev, next)`.
  * Intercept `Ctrl+Z` in `ModeEditing`: call `prev, ok := m.undo.Undo(m.textarea.Value())`; if `ok`, call `m.textarea.SetValue(prev)` and `m.textarea.CursorEnd()`, and show a brief status message (e.g., `"Undone"`). If `!ok`, show `"Nothing to undo"`.
* **Save modal wiring (`ModeSavePrompt`):**
  * Embed `github.com/charmbracelet/bubbles/textinput` for the inline filename prompt.
  * Inject `storage.Saver` and `workDir string` (resolved via `os.Getwd()` in `cmd/takenote/main.go`) into `ui.Model`.
  * Intercept `Ctrl+S` in `ModeEditing`: switch to `ModeSavePrompt`, reset/focus the filename `textinput`, and clear stale error messages.
  * In `ModeSavePrompt`:
    * `Esc` cancels and returns to `ModeEditing` without modifying the note buffer.
    * `Enter` invokes `m.saver.SaveNew(m.workDir, filename, m.textarea.Value())`:
      * On `ErrFileExists`: stay in `ModeSavePrompt`, keep the note buffer intact, and display `"File '<name>' already exists — choose another name"`.
      * On `ErrInvalidFilename`: stay in `ModeSavePrompt` and display `"Invalid filename — use a plain name without path separators"`.
      * On other I/O errors: stay in `ModeSavePrompt` and display the error message cleanly.
      * On success: return to `ModeEditing`, mark `dirty = false`, preserve the undo stack, and display `"Saved to <name>"` in the status bar. Subsequent `Ctrl+S` presses prompt for a new filename.
* **Headless `Update()` tests (`internal/ui/model_test.go`):**
  * Typing words + pressing `Ctrl+Z` reverts word chunks via `internal/undo`.
  * `Ctrl+S` opens `ModeSavePrompt`; `Esc` returns to `ModeEditing` with buffer intact.
  * Saving with an existing filename stays in `ModeSavePrompt` with an error banner and preserves buffer text.
  * Saving with a valid new filename writes to `t.TempDir()`, returns to `ModeEditing`, clears `dirty`, and shows `"Saved to <name>"`.
* Log key mode transitions, undo stack depth, and save errors via `log.Printf` (which writes only when `TAKENOTE_DEBUG=1` is enabled).

## Out of Scope

* End-to-end demo script, README documentation, and final cross-testing (covered in **TN-06**).
* Overwrite confirmation prompts (`Overwrite? y/n`).
* Pre-filling an existing filename on subsequent saves.
* Automated PTY/terminal emulator integration tests.

## Definition of Done

* `go test ./...` passes across `internal/undo`, `internal/storage`, and `internal/ui`.
* `go build -o takenote ./cmd/takenote` compiles cleanly.
* Manual smoke checks pass:
  1. Type `"one two three"`, press `Ctrl+Z` repeatedly to revert word by word to empty.
  2. Type a note, press `Ctrl+S`, enter `../bad.txt` -> inline error shown, note intact.
  3. Enter `demo.txt` -> `"Saved to demo.txt"` shown; verify `demo.txt` exists in the current working directory with exact text.
  4. Press `Ctrl+S` again and enter `demo.txt` -> `"File 'demo.txt' already exists — choose another name"` shown; enter `demo2.txt` -> saves cleanly.
* Peer-reviewed against `In Scope` and `Out of Scope`.
