# TN-04: Safe CWD File Save Service

* **Ticket ID:** TN-04
* **Track:** Track B (Days 3–4)
* **Depends On:** TN-01
* **Blocks:** TN-05
* **Size:** S (1 day)

## Background

`takenote` always creates a new plain-text file in the current working directory where the binary is invoked and must prevent silent overwrites. Checking `os.Stat` before `os.WriteFile` creates a race condition, and accepting raw user input as a filepath allows path traversal (e.g., `../secret.txt`) or missing-directory errors.

## Goal

Implement a pure-Go file-saving service in `internal/storage` that validates base filenames strictly within the target directory and atomically creates new UTF-8 files without overwriting existing files.

## In Scope

* Implement `internal/storage/storage.go` fulfilling the `Saver` contract from TN-01:
  * `ValidateFilename(name string) error`:
    * Trim leading/trailing whitespace? No—reject empty or whitespace-only names.
    * Reject `.` and `..`.
    * Reject any name containing path separators (`/` or `\`) or where `filepath.Base(name) != name`.
    * Return wrapped `ErrInvalidFilename` with a clear reason on failure.
  * `SaveNew(dir, filename, content string) error`:
    * Validate `filename` using `ValidateFilename`.
    * Join `filepath.Join(dir, filename)`.
    * Open atomically with `os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)`.
    * If `errors.Is(err, os.ErrExist)`, return `ErrFileExists` (wrapped with filename context).
    * Normalize line endings to `\n` (LF) and write UTF-8 content, checking both `WriteString` and `Close` errors.
* Add comprehensive unit tests in `internal/storage/storage_test.go` using `t.TempDir()` covering:
  * Saving a new file creates the file with exact UTF-8 content and `\n` line endings.
  * Saving with an existing filename returns `ErrFileExists` and leaves the existing file untouched.
  * Empty string, whitespace-only string, `.`, `..`, `../escape.txt`, and `sub/note.txt` all return `ErrInvalidFilename`.
  * Unwritable directory returns a non-nil filesystem error without panicking.

## Out of Scope

* Save prompt UI modal and status banners (covered in **TN-05**).
* Opening, reading, or overwriting existing files.
* Creating parent subdirectories (`os.MkdirAll`).
* Auto-renaming files on collision (e.g., `note-1.txt`).

## Definition of Done

* `go test -v ./internal/storage/...` passes all tests using `t.TempDir()` (no files left behind in the repository).
* `internal/storage` uses Go standard library only (no TUI imports).
* `go build -o takenote ./cmd/takenote` compiles cleanly.
* Peer-reviewed against `In Scope` and `Out of Scope`, confirming `os.O_CREATE|os.O_EXCL` is used instead of `os.Stat` + `os.WriteFile`.
