package cmd

import (
	"fmt"
	"os"

	"github.com/a123/claude-switcher/api"
	"github.com/a123/claude-switcher/config"
	"github.com/a123/claude-switcher/tui"
)

func runCheck(name string) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	var profiles []config.Profile
	if name != "" {
		p := cfg.FindProfile(name)
		if p == nil {
			fmt.Fprintf(os.Stderr, "profile %q not found\n", name)
			os.Exit(1)
		}
		profiles = []config.Profile{*p}
	} else {
		if len(cfg.Profiles) == 0 {
			fmt.Fprintln(os.Stderr, "no profiles configured. Run: cw add")
			os.Exit(1)
		}
		profiles = cfg.Profiles
	}

	hasError := false
	for _, p := range profiles {
		fmt.Fprintf(os.Stderr, "  %s checking %s...", tui.ActiveStyle.Render("⠋"), p.Name)
		err := api.CheckEndpoint(p.BaseURL, p.APIKey)
		fmt.Fprint(os.Stderr, "\r")
		if err != nil {
			fmt.Fprintf(os.Stderr, "  %s %s — %s\n", tui.ErrorStyle.Render("✗"), p.Name, tui.ErrorStyle.Render(err.Error()))
			hasError = true
		} else {
			fmt.Fprintf(os.Stderr, "  %s %s\n", tui.SuccessStyle.Render("✓"), p.Name)
		}
	}

	if hasError {
		os.Exit(1)
	}
}
