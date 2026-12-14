# TN-01: Project Scaffold, Package Contracts & Build Setup

* **Ticket ID:** TN-01
* **Track:** Shared (Day 1 pair or single owner, fast peer review)
* **Depends On:** None
* **Blocks:** TN-02, TN-03, TN-04
* **Size:** S (0.5 day)

## Background

Two junior engineers are building `takenote`, a local Go terminal notepad PoC, in a 5-day sprint. Bubble Tea centralizes UI state in a single `Model`/`Update`/`View` loop. Without a shared directory layout and explicit package interfaces on Day 1, both engineers will edit the same files and run into merge conflicts and incompatible signatures.

## Goal

Initialize the Go module, directory layout, dependency versions, `cmd/takenote` entrypoint, opt-in debug logging hook, and empty package contracts so Track A and Track B can work in parallel immediately after this ticket merges.

## In Scope

* Initialize `go.mod` pinned to Go 1.22+ with `github.com/charmbracelet/bubbletea` and `github.com/charmbracelet/bubbles`.
* Create the package layout:
  * `cmd/takenote/main.go` — CLI entrypoint handling `--help` (prints short usage and exits 0), rejecting unexpected positional arguments with a clear error message on `stderr`, wiring optional `TAKENOTE_DEBUG=1` to `tea.LogToFile("takenote-debug.log", "debug")`, and launching Bubble Tea with default panic recovery enabled.
  * `internal/undo/undo.go` — Package stub defining the `Stack` type and method signatures (`New(maxDepth int) *Stack`, `Record(prev, next string)`, `Undo(current string) (string, bool)`, `Len() int`).
  * `internal/storage/storage.go` — Package stub defining the `Saver` interface (`SaveNew(dir, filename, content string) error`) and sentinel error variables (`ErrInvalidFilename`, `ErrFileExists`).
  * `internal/ui/model.go` — Minimal placeholder Bubble Tea `Model` (`Init`, `Update`, `View`) that exits cleanly on `Ctrl+Q` / `Ctrl+C`.
* Ensure non-TTY startup errors from `p.Run()` print a readable error message to `os.Stderr` and exit with code `1`.
* Verify local binary build command: `go build -o takenote ./cmd/takenote`.

## Out of Scope

* Full TUI layout, `textarea` integration, and Quit confirmation modal (covered in **TN-02**).
* Word-chunk undo logic and boundary rules (covered in **TN-03**).
* Filename validation and atomic file-writing implementation (covered in **TN-04**).
* Save prompt modal and Undo wiring (covered in **TN-05**).

## Definition of Done

* `go build -o takenote ./cmd/takenote` succeeds with zero warnings or errors.
* `go test ./...` runs and passes cleanly.
* Manual smoke checks pass:
  1. `./takenote --help` prints usage instructions and exits with status `0`.
  2. `./takenote foo.txt` prints `"takenote creates new notes only; run ./takenote without arguments"` to `stderr` and exits with status `1`.
  3. `./takenote` launches the placeholder TUI and exits cleanly on `Ctrl+Q`.
  4. `TAKENOTE_DEBUG=1 ./takenote` creates `takenote-debug.log` without corrupting terminal output.
* Peer-reviewed against `In Scope` and `Out of Scope` by the second engineer.
