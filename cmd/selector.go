package cmd

import (
	"fmt"
	"os"

	"github.com/a123/claude-switcher/shell"
	"github.com/a123/claude-switcher/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func runSelector() {
	runApp(tui.StateMain)
}

func runAdd() {
	runApp(tui.StateAdd)
}

func runDelete() {
	runApp(tui.StateMain)
}

func runApp(initialState tui.AppState) {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}
	if err := hydrateConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error loading keychain: %v\n", err)
		os.Exit(1)
	}

	m := tui.NewApp(cfg, initialState)
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	final := result.(tui.AppModel)
	selected := final.Selected()
	if selected == nil {
		os.Exit(1)
	}

	fmt.Print(shell.ExportCommands(selected))
}
