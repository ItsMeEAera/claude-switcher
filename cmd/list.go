package cmd

import (
	"fmt"
	"os"

	"github.com/ItsMeEAera/claude-switcher/tui"
)

func runList() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}
	if len(cfg.Profiles) == 0 {
		fmt.Fprintln(os.Stderr, "no profiles configured. Run: cw add")
		return
	}

	fmt.Fprintln(os.Stderr)
	for _, p := range cfg.Profiles {
		indicator := "○"
		style := tui.InactiveStyle
		if p.Name == cfg.Active {
			indicator = tui.ActiveStyle.Render("●")
			style = tui.ActiveStyle
		} else {
			indicator = tui.InactiveStyle.Render("○")
		}

		fmt.Fprintf(os.Stderr, "  %s %s  %s  %s\n",
			indicator,
			style.Render(p.Name),
			tui.URLStyle.Render(p.BaseURL),
			tui.URLStyle.Render("keychain"),
		)
	}
	fmt.Fprintln(os.Stderr)
}
