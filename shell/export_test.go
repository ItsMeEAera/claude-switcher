package shell

import (
	"testing"

	"github.com/a123/claude-switcher/config"
)

func TestExportCommandsNormalizesBaseURL(t *testing.T) {
	profile := &config.Profile{
		BaseURL: "https://api.oneprovider.dev/v1/",
		APIKey:  "sk-test",
	}

	got := ExportCommands(profile)
	want := "export ANTHROPIC_BASE_URL='https://api.oneprovider.dev'\nexport ANTHROPIC_API_KEY='sk-test'\n"
	if got != want {
		t.Fatalf("ExportCommands() = %q, want %q", got, want)
	}
}
