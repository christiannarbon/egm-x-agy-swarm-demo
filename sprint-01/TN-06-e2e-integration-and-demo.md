# TN-06: End-to-End Integration, Docs & Demo Dry-Run

* **Ticket ID:** TN-06
* **Track:** Shared (Day 5 — both engineers cross-verify)
* **Depends On:** TN-05
* **Blocks:** None
* **Size:** S (0.5–1 day)

## Background

Day 5 is reserved to verify that the compiled `./takenote` binary works reliably from any working directory, that all edge cases discovered during integration are resolved, and that the repository has clear build, test, and demo instructions for stakeholders.

## Goal

Complete end-to-end verification of the `./takenote` binary, document build/run/debug usage in `README.md`, and run a scripted demo dry-run confirming all sprint acceptance criteria.

## In Scope

* Write a concise root `README.md` covering:
  * Prerequisites (Go 1.22+).
  * Build command (`go build -o takenote ./cmd/takenote`).
  * Run command (`./takenote`) and explanation that files save to the current working directory where `./takenote` is invoked.
  * Keyboard shortcuts table (`Ctrl+S`, `Ctrl+Z`, `Ctrl+Q`, `Esc`).
  * Debug logging (`TAKENOTE_DEBUG=1 ./takenote`) and test command (`go test ./...`).
  * Known PoC limitations (always creates a new file, no Redo, Undo resets cursor to end of buffer).
* Execute and verify the full manual demo script from a temporary directory (e.g., `/tmp/takenote-demo`):
  1. Invoke `<repo>/takenote` from `/tmp/takenote-demo`.
  2. Type multi-line text, trigger `Ctrl+Z` multiple times to verify space/newline word-chunk undo, and verify empty-stack behavior.
  3. Trigger `Ctrl+S`, test invalid filename (`../test.txt`), test saving `note1.txt`, then test collision by saving `note1.txt` again, and verify `note1.txt` was created inside `/tmp/takenote-demo` (not the repo root).
  4. Edit the buffer, press `Ctrl+Q`, verify `"Unsaved changes. Quit anyway? (y/n)"`, press `n`, then `Ctrl+Q` and `y` to exit.
  5. Test non-TTY invocation (`echo "" | ./takenote`) and verify a clean error on `stderr` with non-zero exit code.
* Fix any integration defects uncovered during the dry-run (keep fixes small and covered by regression tests).

## Out of Scope

* Adding new features (Redo, opening existing files, themes, CLI flags beyond `--help`).
* Global `$PATH` installation or release binaries for multiple platforms.
* Setting up CI/CD pipelines.

## Definition of Done

* `go test -race ./...` passes with zero failures.
* `go build -o takenote ./cmd/takenote` produces a working local binary with zero warnings.
* All 5 steps of the manual demo script pass cleanly on both engineers' machines, confirmed by cross-review.
* `README.md` is accurate and verified by following its instructions from a clean shell.
* No stray test files or `takenote-debug.log` artifacts remain untracked in the repository (add binary and debug log to `.gitignore`).
