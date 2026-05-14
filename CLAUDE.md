# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
go build -o claude-switcher .    # build binary
make install                      # build + copy to /usr/local/bin
```

No tests or linter configured yet.

## Architecture

CLI tool for switching Claude Code API profiles (endpoint + key). The user-facing command is `cw` — a shell function that evals stdout from the binary.

**Key constraint**: TUI renders to stderr (`tea.WithOutput(os.Stderr)`), export commands go to stdout. The shell function wrapper evals stdout to set env vars in the current session.

### Packages

- `cmd/` — subcommand handlers. `root.go` routes args, each file is one command. `selector.go` runs the default interactive mode.
- `tui/` — Bubbletea models. `app.go` is the unified TUI hub (state machine with main/add/edit/delete screens and async connectivity checks), `form.go` (add/edit profile form), `styles.go` (lipgloss definitions).
- `config/` — profile storage. Loads/saves `~/.config/claude-switcher/profiles.json` with atomic writes (temp + rename).
- `shell/` — generates `export ANTHROPIC_BASE_URL=... / export ANTHROPIC_API_KEY=...` with proper shell escaping.
- `api/` — HTTP connectivity check against the configured endpoint.

### Shell Integration

The binary is installed at `~/.local/bin/claude-switcher`. The user's `~/.zshrc` contains:
```bash
eval "$(claude-switcher init)"
```
This defines the `cw()` function that evals the binary's stdout.
