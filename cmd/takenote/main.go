package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"takenote/internal/ui"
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
	}

	p := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running takenote: %v\n", err)
		return 1
	}

	return 0
}
