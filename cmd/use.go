package cmd

import (
	"fmt"
	"os"

	"github.com/ItsMeEAera/claude-switcher/config"
	"github.com/ItsMeEAera/claude-switcher/shell"
)

func runUse(name string) {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	if err := cfg.SetActive(name); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error saving config: %v\n", err)
		os.Exit(1)
	}

	profile := cfg.FindProfile(name)
	if err := hydrateProfile(profile); err != nil {
		fmt.Fprintf(os.Stderr, "error loading keychain: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "  switched to %q\n", name)
	fmt.Print(exportCommands(profile))
}

func exportCommands(profile *config.Profile) string {
	if os.Getenv("CW_SHELL") == "powershell" {
		return shell.ExportPowerShellCommands(profile)
	}
	return shell.ExportCommands(profile)
}
