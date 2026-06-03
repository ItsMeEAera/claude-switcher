package cmd

import (
	"fmt"
	"os"

	"github.com/ItsMeEAera/claude-switcher/config"
	"github.com/ItsMeEAera/claude-switcher/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func runCheck(name string) {
	cfg, err := loadConfig()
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
	if err := hydrateProfiles(profiles); err != nil {
		fmt.Fprintf(os.Stderr, "error loading keychain: %v\n", err)
		os.Exit(1)
	}

	m := tui.NewCheck(profiles)
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	final := result.(tui.CheckModel)
	if final.HasErrors() {
		os.Exit(1)
	}
}
