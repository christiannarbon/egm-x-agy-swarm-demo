package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveNewSuccessAndLineEndingNormalization(t *testing.T) {
	dir := t.TempDir()
	var saver Saver = FileSaver{}

	content := "hello café\r\nline 2\rline 3\n"
	want := "hello café\nline 2\nline 3\n"

	if err := saver.SaveNew(dir, "note.txt", content); err != nil {
		t.Fatalf("SaveNew failed: %v", err)
	}

	gotBytes, err := os.ReadFile(filepath.Join(dir, "note.txt"))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(gotBytes) != want {
		t.Fatalf("file content = %q, want %q", string(gotBytes), want)
	}
}

func TestSaveNewExistingFileReturnsErrFileExists(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "existing.txt")
	original := "original content\n"
	if err := os.WriteFile(target, []byte(original), 0644); err != nil {
		t.Fatalf("setup WriteFile failed: %v", err)
	}

	err := SaveNew(dir, "existing.txt", "overwrite attempt")
	if !errors.Is(err, ErrFileExists) {
		t.Fatalf("expected ErrFileExists, got %v", err)
	}

	gotBytes, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(gotBytes) != original {
		t.Fatalf("existing file was modified: got %q, want %q", string(gotBytes), original)
	}
}

func TestValidateFilenameAndSaveNewRejectInvalidNames(t *testing.T) {
	dir := t.TempDir()
	invalidNames := []string{
		"",
		"   ",
		"\t\n",
		".",
		"..",
		"../escape.txt",
		"sub/note.txt",
		`sub\note.txt`,
	}

	for _, name := range invalidNames {
		if err := ValidateFilename(name); !errors.Is(err, ErrInvalidFilename) {
			t.Errorf("ValidateFilename(%q): expected ErrInvalidFilename, got %v", name, err)
		}
		if err := SaveNew(dir, name, "content"); !errors.Is(err, ErrInvalidFilename) {
			t.Errorf("SaveNew(%q): expected ErrInvalidFilename, got %v", name, err)
		}
	}
}

func TestSaveNewUnwritableOrInvalidDirectory(t *testing.T) {
	dir := t.TempDir()

	// Non-existent directory returns a filesystem error without creating parents.
	missingDir := filepath.Join(dir, "does-not-exist")
	if err := SaveNew(missingDir, "note.txt", "content"); err == nil {
		t.Fatalf("expected error for missing directory, got nil")
	} else if errors.Is(err, ErrInvalidFilename) || errors.Is(err, ErrFileExists) {
		t.Fatalf("expected filesystem error, got %v", err)
	}

	// Read-only directory returns a filesystem error (skip if running as root).
	roDir := filepath.Join(dir, "readonly")
	if err := os.Mkdir(roDir, 0555); err != nil {
		t.Fatalf("Mkdir failed: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(roDir, 0755)
	})
	if os.Geteuid() != 0 {
		if err := SaveNew(roDir, "note.txt", "content"); err == nil {
			t.Fatalf("expected error for read-only directory, got nil")
		}
	}
}
