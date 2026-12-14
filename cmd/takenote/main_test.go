package main

import (
	"testing"
)

func TestRunHelp(t *testing.T) {
	if code := run([]string{"--help"}); code != 0 {
		t.Fatalf("expected exit code 0 for --help, got %d", code)
	}
}

func TestRunRejectsPositionalArgs(t *testing.T) {
	if code := run([]string{"foo.txt"}); code != 1 {
		t.Fatalf("expected exit code 1 for positional arg, got %d", code)
	}
}
