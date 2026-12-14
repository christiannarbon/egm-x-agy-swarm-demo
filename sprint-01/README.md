# Sprint 01: `takenote` Terminal Notepad PoC

* **Sprint Length:** 5 days
* **Team:** 2 Junior Engineers (Track A and Track B)
* **Language & Stack:** Go 1.22+, `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/bubbles` (`textarea`, `textinput`)
* **Target Artifact:** Local binary `./takenote` built via `go build -o takenote ./cmd/takenote`

## Project-Wide Non-Goals (Applies to All Tickets)

* Opening or editing existing files (`takenote` always creates a new file).
* Redo stack, diff-based undo, or mid-line cursor-position restoration on Undo.
* Global `$PATH` installation (`go install`) or OS packaging.
* Rich text formatting, syntax highlighting, custom themes, or parity with `nano`/`vi`.
* Saving into subdirectories or creating parent folders.

## Ticket Schedule & Dependency Map

| Ticket | Title | Track | Target Days | Depends On | Size |
| :--- | :--- | :--- | :--- | :--- | :--- |
| [TN-01](./TN-01-project-scaffold.md) | Project Scaffold, Package Contracts & Build Setup | Shared | Day 1 | None | S |
| [TN-02](./TN-02-tui-shell-and-modes.md) | Core Bubble Tea TUI Shell, Modes & Quit Flow | Track A | Days 1–2 | TN-01 | M |
| [TN-03](./TN-03-word-chunk-undo-engine.md) | Pure-Go Word-Chunk Undo Engine | Track B | Days 1–2 | TN-01 | M |
| [TN-04](./TN-04-safe-cwd-file-storage.md) | Safe CWD File Save Service | Track B | Days 3–4 | TN-01 | S |
| [TN-05](./TN-05-save-modal-and-undo-wiring.md) | Save Prompt Modal & Undo TUI Wiring | Track A | Days 3–4 | TN-02, TN-03, TN-04 | M |
| [TN-06](./TN-06-e2e-integration-and-demo.md) | End-to-End Integration, Docs & Demo Dry-Run | Shared | Day 5 | TN-05 | S |

## Peer-Review Checklist (All PRs)

1. Verify every `In Scope` item is implemented and no `Out of Scope` work crept in.
2. Run `go test ./...` and confirm all tests pass.
3. Run `go build -o takenote ./cmd/takenote` and confirm clean compilation.
4. Execute the ticket's manual smoke steps when applicable.
