# takenote: Go Terminal Notepad PoC & Sprint Ticket Plan

* **Author:** Christian Edensor Arbon
* **Date:** 2026-12-14

## Overview

`takenote` is a proof-of-concept terminal notepad written in Go and run as a local binary (`./takenote`). Its purpose is to demonstrate end-to-end delivery using the Elephant & Goldfish Model (EGM) and Antigravity swarm workflow, rather than to compete with existing terminal editors like `nano` or `vi`.

The deliverable for this ideation and upcoming sprint is a set of clear, peer-reviewable JIRA-style tickets (structured with **Background**, **Goal**, **In Scope**, **Out of Scope**, and **Definition of Done**) scoped for two junior engineers to complete in a single 5-day sprint. The resulting binary lets a user type a new plain-text note in a terminal UI, revert typed word chunks with Undo, and save the note as a new file in the directory where `./takenote` was invoked.

## Analysis

Seven independent Goldfish review lenses (`egm-design`, `egm-codebase-details`, `egm-zoom-out`, `egm-comprehension`, `egm-implementation-readiness`, `egm-structural`, and `egm-inventive-catalyst`) evaluated the concept and converged on four core risks and their resolutions.

### 1. Parallel Junior Work vs. Centralized TUI Coupling (Blocker)
* **Contradiction:** Two junior engineers need to work and review PRs in parallel during a 5-day sprint, but Bubble Tea funnels all state, key handling, and rendering through a single `Model`/`Update`/`View` loop. Slicing tickets by user-facing feature (Save vs. Undo) without package boundaries will cause merge conflicts and blocked reviews.
* **Catalog Transform (Segmentation + Extraction):** Isolate pure, TUI-agnostic Go packages (`internal/undo` for the word-chunk stack and `internal/storage` for CWD file creation) from a thin Bubble Tea shell (`internal/ui`) and entrypoint (`cmd/takenote`). Lock the repo layout and package interfaces on Day 1 so both engineers can build and unit-test logic with `go test ./...` before wiring the UI.
* **Secondary Trade-off:** Adds small adapter glue and a Day 4 integration step.
* **Ideal Final Result:** Both junior engineers build, unit-test, and peer-review core features in parallel with minimal merge conflicts while the TUI layer stays thin and declarative.

### 2. Word-Chunk Undo Fidelity vs. 5-Day Implementation Reliability (Blocker)
* **Contradiction:** `bubbles/textarea` provides multi-line editing, cursor navigation, and scrolling out of the box, but has **no built-in undo**. Trying to build word-chunk undo by tracking raw keystroke deltas or writing a custom text buffer creates brittle edge cases (backspacing across spaces, pastes, mid-line cursor edits) that can derail a 5-day sprint.
* **Catalog Transform (Intermediary + Preliminary Action):** Place a pure-Go snapshot manager (`internal/undo`) between the TUI update loop and `textarea`. Push immutable full-string snapshots onto a bounded stack (capped at 100 entries to prevent unbounded memory growth) whenever a word boundary (space or newline) or edit-mode transition (typing to deleting, or multi-character paste) occurs. Restore via `textarea.SetValue(prev)`.
* **Secondary Trade-off:** Uses more memory per step than character deltas (mitigated by the 100-entry cap) and restores the cursor to the end of the buffer rather than tracking mid-line cursor offsets.
* **Ideal Final Result:** Multi-step word-chunk undo works deterministically across typing, newlines, deletions, and pastes in ~50 lines of unit-testable Go code without fighting `textarea` internals.

### 3. Safe No-Overwrite File Creation vs. Data-Loss Risk (Major)
* **Contradiction:** Checking `os.Stat` before `os.WriteFile` introduces a check-then-write race condition and encourages ad-hoc filesystem checks in UI code. Meanwhile, failing abruptly on an existing filename or invalid path risks losing the user's unsaved note.
* **Catalog Transform (Blessing in Disguise + Beforehand Cushioning):** Use `os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)` so the operating system atomically rejects existing files with `os.ErrExist`. Restrict filenames strictly to base names in the current working directory (rejecting empty strings, `.`, `..`, and path separators `/` or `\`). Surface save errors in an inline prompt banner while keeping the note buffer intact so the user can enter another filename.
* **Secondary Trade-off:** Requires explicit file handle `Write`/`Close` handling instead of a one-line `os.WriteFile` call.
* **Ideal Final Result:** The OS kernel guarantees no silent overwrites in a single standard-library call, and filename collisions or I/O errors never discard the user's unsaved note.

### 4. TUI State Machine, Keybinding Collisions, and Debuggability (Major)
* **Finite UI Modes:** Ad-hoc boolean flags (`isSaving`, `hasError`) allow bugs such as Undo firing inside the Save filename prompt. Use an explicit mode enum (`ModeEditing`, `ModeSavePrompt`, and `ModeQuitConfirm` if dirty-quit confirmation is adopted) with key routing partitioned by mode.
* **Keybinding & Terminal Hazards:** Standard shortcuts like `Ctrl+S` (XOFF terminal flow control) and `Ctrl+Z` (`SIGTSTP` process suspend) can misbehave depending on terminal setup, and `bubbles/textarea` consumes several `Ctrl+*` keys internally. App shortcuts must be intercepted in the parent `Update(msg)` before delegating to `textarea.Update(msg)`, locked upfront, and displayed in a persistent 1-line footer bar.
* **Debuggability:** Because Bubble Tea takes over stdout, `fmt.Println` corrupts the screen. Wire an opt-in debug log (`TAKENOTE_DEBUG=1` using `tea.LogToFile("takenote-debug.log", "debug")`), keep Bubble Tea's default panic recovery enabled, and print non-TTY startup failures cleanly to `os.Stderr` with a non-zero exit code.

### 5. Recommended Ticket Slicing (5-Day Sprint, 2 Junior Engineers)
Each ticket should include a compact metadata header (`Ticket ID`, `Track`, `Depends On`, `Size`) followed by the five required JIRA sections (**Background**, **Goal**, **In Scope**, **Out of Scope**, **Definition of Done**) with verifiable `go test ./...`, `go build -o takenote ./cmd/takenote`, and scripted manual smoke checks:

1. **TN-01 (Day 1, Shared):** Project scaffold (`go.mod`, directory layout, package interfaces, `cmd/takenote` entrypoint, `--debug` log hook, and build command).
2. **TN-02 (Days 1–2, Track A):** Core Bubble Tea TUI shell (`internal/ui`) wrapping `bubbles/textarea`, explicit mode enum, persistent shortcut footer bar, and Quit flow.
3. **TN-03 (Days 1–2, Track B):** Pure-Go word-chunk Undo engine (`internal/undo`) with bounded snapshot stack, space/newline boundary rules, and unit tests covering empty stack, multi-step revert, and deletions.
4. **TN-04 (Days 3–4, Track B):** Safe CWD file save service (`internal/storage`) using `os.O_CREATE|os.O_EXCL`, base-name validation, and `t.TempDir()` unit tests.
5. **TN-05 (Days 3–4, Track A):** Save prompt modal (`bubbles/textinput`) and Undo wiring in `internal/ui`, including inline collision/error banners and `Update()` state-transition tests.
6. **TN-06 (Day 5, Shared):** End-to-end integration, cross-review verification, README build/run steps, and demo dry-run checklist.

## Goals vs. Non-Goals

* **In-Scope Goals:**
  * Local Go binary (`./takenote`) built with Go 1.22+, `charmbracelet/bubbletea`, `charmbracelet/bubbles/textarea`, and `charmbracelet/bubbles/textinput`.
  * Terminal UI with persistent shortcut footer bar and explicit mode state machine (`ModeEditing`, `ModeSavePrompt`).
  * Multi-step word-chunk Undo stack delimited by spaces and newlines (bounded full-string snapshots).
  * Create-only Save to the current working directory with filename prompt, base-name validation (no path separators), atomic no-overwrite enforcement (`O_CREATE|O_EXCL`), and non-destructive inline error messages.
  * Opt-in file debug logging (`TAKENOTE_DEBUG=1`) and clean `stderr` error reporting on non-TTY startup.
  * JIRA-style sprint tickets scoped for two junior engineers over 5 days with deterministic `go test` and smoke-test Definitions of Done.
* **Out-of-Scope Non-Goals:**
  * Opening or editing existing files (always creates a new file).
  * Redo stack, diff-based undo, and mid-line cursor-position restoration on Undo.
  * Global `$PATH` installation (`go install`) or OS package distribution.
  * Rich text formatting, syntax highlighting, custom themes/styling, or feature parity with `nano`/`vi`.
  * Saving into nested subdirectories or creating parent directories (`os.MkdirAll`).
  * Automated pseudo-TTY (PTY) UI test harnesses.

## Alternatives Weighed

* **Hand-rolled terminal text buffer vs. `bubbles/textarea`:** Rejected hand-rolling a custom text buffer. Implementing cursor movement, wrapping, and scrolling from scratch would consume most of the 5-day sprint and add avoidable bugs for junior engineers.
* **Diff/delta-based undo vs. bounded full-string snapshots:** Rejected delta/patch-based undo. Computing character diffs and cursor-relative patches introduces index-out-of-bounds bugs and complicates peer review; a bounded `[]string` snapshot stack achieves deterministic word-chunk undo in ~50 lines of pure Go.
* **`os.Stat` + `os.WriteFile` vs. `os.OpenFile(..., O_CREATE|O_EXCL)`:** Rejected `os.Stat` check-then-write because it has a race condition and duplicates existence checks outside the kernel.
* **Feature-sliced TUI tickets vs. pure-Go + thin-TUI split:** Rejected slicing directly into "Save TUI" and "Undo TUI" tickets because Bubble Tea's single `Update()` loop would force both engineers into the same files and cause merge conflicts.
* **Immediate Quit vs. dirty-buffer Quit confirmation:** Rejected immediate silent discard on Quit. Adding a single `ModeQuitConfirm` state prevents accidental loss of unsaved notes during interactive use and demo runs with minimal code.
* **Exit-after-save vs. stay-open with status banner:** Rejected auto-exit after Save so users can verify the `"Saved to <filename>"` confirmation and continue taking a follow-up note if needed.
* **Global `$PATH` install vs. local binary:** Rejected by author: running as a local binary (`./takenote`) is sufficient for the PoC demo.
* **Opening existing files vs. always-new-file:** Rejected by author: `takenote` always creates a new file.

## Key Decisions & Staging for Next Steps

### Finalized Decisions
1. **Tech Stack:** Go 1.22+, `charmbracelet/bubbletea`, `charmbracelet/bubbles/textarea`, `charmbracelet/bubbles/textinput`.
2. **Package Layout:** `cmd/takenote`, `internal/undo`, `internal/storage`, `internal/ui`.
3. **Keybindings & Modes:** Explicit mode enum (`ModeEditing`, `ModeSavePrompt`, `ModeQuitConfirm`). Shortcuts intercepted in parent `Update()` and shown in a persistent 1-line footer: `Ctrl+S` Save, `Ctrl+Z` Undo, `Ctrl+Q` Quit, `Esc` Cancel modal.
4. **Undo Semantics:** Bounded full-string snapshot stack (max 100 entries) pushed on space/newline boundaries and insert/delete/paste transitions; Undo restores text via `SetValue` and moves cursor to end of buffer.
5. **Save & Quit Semantics:** Inline filename prompt in CWD only; reject empty names and path separators; atomic no-overwrite via `os.O_CREATE|os.O_EXCL`; UTF-8 text with `\n` line endings; inline error banner on collision without losing buffer contents. On success, stay open and show `"Saved to <filename>"` (marking buffer clean; subsequent saves prompt for a new filename). On Quit with unsaved changes, show `"Unsaved changes. Quit anyway? (y/n)"`.
6. **Observability:** Opt-in debug log via `TAKENOTE_DEBUG=1` -> `tea.LogToFile("takenote-debug.log", "debug")`; clean `stderr` message and non-zero exit code on non-TTY startup failures.
7. **Sprint Ticket Plan:** 6 symmetrical JIRA-style tickets (`TN-01` through `TN-06`) saved in `sprint-01/`.
