package shell

import (
	"testing"

	"github.com/ItsMeEAera/claude-switcher/config"
)

func TestExportCommandsNormalizesBaseURL(t *testing.T) {
	profile := &config.Profile{
		BaseURL: "https://api.example.com/v1/",
		APIKey:  "sk-test",
	}

	got := ExportCommands(profile)
	want := "export ANTHROPIC_BASE_URL='https://api.example.com'\nexport ANTHROPIC_API_KEY='sk-test'\n"
	if got != want {
		t.Fatalf("ExportCommands() = %q, want %q", got, want)
	}
}

func TestExportPowerShellCommands(t *testing.T) {
	profile := &config.Profile{
		BaseURL: "https://api.example.com/v1/",
		APIKey:  "sk-test'value",
	}

	got := ExportPowerShellCommands(profile)
	want := "$env:ANTHROPIC_BASE_URL = 'https://api.example.com'\n$env:ANTHROPIC_API_KEY = 'sk-test''value'\n"
	if got != want {
		t.Fatalf("ExportPowerShellCommands() = %q, want %q", got, want)
	}
}
