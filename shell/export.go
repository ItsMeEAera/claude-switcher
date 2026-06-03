package shell

import (
	"fmt"
	"strings"

	"github.com/ItsMeEAera/claude-switcher/config"
)

func ExportCommands(p *config.Profile) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("export ANTHROPIC_BASE_URL=%s\n", quote(config.NormalizeBaseURL(p.BaseURL))))
	b.WriteString(fmt.Sprintf("export ANTHROPIC_API_KEY=%s\n", quote(p.APIKey)))
	return b.String()
}

func ExportPowerShellCommands(p *config.Profile) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("$env:ANTHROPIC_BASE_URL = %s\n", quotePowerShell(config.NormalizeBaseURL(p.BaseURL))))
	b.WriteString(fmt.Sprintf("$env:ANTHROPIC_API_KEY = %s\n", quotePowerShell(p.APIKey)))
	return b.String()
}

func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func quotePowerShell(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
