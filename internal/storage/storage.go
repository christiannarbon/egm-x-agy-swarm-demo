package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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

// FileSaver implements Saver by atomically creating new files in the target directory.
type FileSaver struct{}

var _ Saver = FileSaver{}

// SaveNew validates filename and atomically creates a new UTF-8 file in dir.
func (FileSaver) SaveNew(dir, filename, content string) error {
	return SaveNew(dir, filename, content)
}

// ValidateFilename ensures name is a safe, single-segment filename without path traversal.
func ValidateFilename(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: filename cannot be empty or whitespace", ErrInvalidFilename)
	}
	if name == "." || name == ".." {
		return fmt.Errorf("%w: %q is not a valid filename", ErrInvalidFilename, name)
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%w: path separators are not allowed in %q", ErrInvalidFilename, name)
	}
	if filepath.Base(name) != name {
		return fmt.Errorf("%w: %q must be a base filename", ErrInvalidFilename, name)
	}
	return nil
}

// SaveNew validates filename, normalizes line endings to LF, and atomically
// creates a new file in dir without overwriting any existing file.
func SaveNew(dir, filename, content string) error {
	if err := ValidateFilename(filename); err != nil {
		return err
	}

	fullPath := filepath.Join(dir, filename)
	f, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrFileExists, filename)
		}
		return err
	}

	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	_, writeErr := f.WriteString(normalized)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return nil
}
