# takenote

A lightweight terminal notepad PoC built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea). `takenote` launches into an interactive editor for writing new plain-text notes and saving them safely to the current working directory.

## Prerequisites

- **Go 1.22+** (Go 1.24.2+ toolchain recommended per `go.mod`)
- An interactive terminal (TTY)

## Build

```sh
go build -o takenote ./cmd/takenote
```

## Run

```sh
./takenote
```

Files are always saved as **new UTF-8 files in the current working directory** where `./takenote` is invoked (for example, invoking `/path/to/repo/takenote` from `/tmp/notes` saves into `/tmp/notes`).

Run `./takenote --help` to display usage information. Passing positional file arguments is rejected, as `takenote` creates new notes only.

## Keyboard Shortcuts

| Shortcut | Mode | Action |
| :--- | :--- | :--- |
| `Ctrl+S` | Editing | Open the save prompt modal (`Enter` to save, `Esc` to cancel) |
| `Ctrl+Z` | Editing | Undo the last word chunk (delimited by spaces, newlines, pastes, or edit-mode changes) |
| `Ctrl+Q` | Editing | Quit immediately if clean/empty, or prompt for confirmation (`y`/`n`) if unsaved |
| `Esc` | Save Prompt / Quit Confirm | Cancel and return to editing without altering the buffer |

## Debug Logging & Tests

Enable debug logging to write Bubble Tea and mode/undo/save diagnostics to `takenote-debug.log` in the current working directory:

```sh
TAKENOTE_DEBUG=1 ./takenote
```

Run the full test suite:

```sh
go test ./...
```

Or with the race detector enabled:

```sh
go test -race ./...
```

## Known PoC Limitations

- **New files only:** `takenote` cannot open, edit, or overwrite existing files (colliding filenames are rejected).
- **No Redo:** Undo is single-direction (`Ctrl+Z` only; there is no `Ctrl+Y` / Redo stack).
- **Cursor on Undo:** Reverting with `Ctrl+Z` places the cursor at the end of the buffer rather than restoring mid-line cursor positions.
- **Flat CWD saves:** Filenames with path separators (`/` or `\`) or traversal (`..`) are rejected; subdirectories are not created.
