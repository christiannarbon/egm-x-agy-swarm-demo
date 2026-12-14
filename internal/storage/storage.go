package storage

import "errors"

var (
	// ErrInvalidFilename indicates a filename failed validation.
	ErrInvalidFilename = errors.New("invalid filename")
	// ErrFileExists indicates the target file already exists.
	ErrFileExists = errors.New("file already exists")
)

// Saver persists new note files into a directory.
type Saver interface {
	SaveNew(dir, filename, content string) error
}
