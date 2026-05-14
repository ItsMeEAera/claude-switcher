package cmd

import (
	"fmt"
	"os"

	"github.com/a123/claude-switcher/config"
	"github.com/a123/claude-switcher/tui"
)

func runList() {
	cfg, err := config.Load()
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

		masked := maskKeyShort(p.APIKey)
		fmt.Fprintf(os.Stderr, "  %s %s  %s  %s\n",
			indicator,
			style.Render(p.Name),
			tui.URLStyle.Render(p.BaseURL),
			tui.URLStyle.Render(masked),
		)
	}
	fmt.Fprintln(os.Stderr)
}

func maskKeyShort(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:3] + "..." + key[len(key)-4:]
}
