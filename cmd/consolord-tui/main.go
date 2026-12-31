package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/i18n"
	"github.com/silverogic/consolord/internal/ui"
)

func main() {
	langFlag := flag.String("lang", "", "Override UI language (ko or en). Defaults to OS locale (ko if Korean, else en).")
	flag.Parse()

	lang := i18n.DetectLang(*langFlag)
	bundle, err := i18n.NewBundle(lang)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load i18n bundle: %v\n", err)
		os.Exit(1)
	}

	cat, err := data.LoadCatalog()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load game catalog: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(ui.NewModel(cat, bundle), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running consolord-tui: %v\n", err)
		os.Exit(1)
	}
}
