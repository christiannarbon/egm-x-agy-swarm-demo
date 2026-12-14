package main

import (
	"fmt"
	"io"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"takenote/internal/storage"
	"takenote/internal/ui"
	"takenote/internal/undo"
)

const usageText = `takenote — terminal notepad for creating new notes

Usage:
  takenote          Launch the notepad TUI
  takenote --help   Show this help message

Environment:
  TAKENOTE_DEBUG=1  Write Bubble Tea debug logs to takenote-debug.log
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			fmt.Print(usageText)
			return 0
		}
		fmt.Fprintln(os.Stderr, "takenote creates new notes only; run ./takenote without arguments")
		return 1
	}

	if os.Getenv("TAKENOTE_DEBUG") == "1" {
		f, err := tea.LogToFile("takenote-debug.log", "debug")
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to open debug log: %v\n", err)
			return 1
		}
		defer f.Close()
	} else {
		log.SetOutput(io.Discard)
	}

	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to determine working directory: %v\n", err)
		return 1
	}

	model := ui.NewWithDeps(undo.New(100), storage.FileSaver{}, workDir)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running takenote: %v\n", err)
		return 1
	}

	return 0
}
