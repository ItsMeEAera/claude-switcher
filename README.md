# claude-switcher

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-macOS-lightgrey?style=for-the-badge&logo=apple)
![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)
![Claude Code](https://img.shields.io/badge/Claude%20Code-profile%20switcher-7C3AED?style=for-the-badge)

A tiny, fast TUI for switching Claude Code API profiles.

`claude-switcher` lets you keep multiple API endpoints and keys, then switch between them with a single `cw` command. API keys stay in macOS Keychain; the profile file only stores endpoint metadata and Keychain references.

![TUI preview](assets/tui-preview.svg)

## Why

Switching Claude Code endpoints by hand gets old quickly:

```sh
export ANTHROPIC_BASE_URL=https://api.example.com
export ANTHROPIC_API_KEY=sk-your-key
```

`claude-switcher` turns that into a profile picker with add/edit/delete, masked keys, and live endpoint checks.

## Security Model

`claude-switcher` stores API keys in **macOS Keychain**. The JSON config contains profile names, normalized endpoints, and `key_ref` values only. Older configs that still contain `api_key` are migrated automatically on first load.

## Features

- Interactive terminal UI for profiles
- Add, edit, delete, and switch profiles
- Animated endpoint checks
- API keys are masked in the interface
- API keys are stored in macOS Keychain, not plaintext JSON
- Shell-safe `export` generation
- Automatic endpoint normalization
- macOS-friendly single Go binary

## Demo

![Endpoint check demo](assets/check-demo.svg)

## Install

```sh
git clone https://github.com/izernov19/claude-switcher.git
cd claude-switcher
make install
```

Then add the shell integration to your `~/.zshrc` or `~/.bashrc`:

```sh
eval "$(claude-switcher init)"
```

Restart your terminal, then run:

```sh
cw
```

## Commands

| Command | Description |
| --- | --- |
| `cw` | Open the interactive TUI |
| `cw add` | Open the add-profile form |
| `cw list` | List configured profiles |
| `cw use <name>` | Switch directly to a profile |
| `cw check [name]` | Check one profile or all profiles |
| `cw init` | Print shell integration |

## Endpoint Rule

Use the base host, not the full messages path:

```sh
https://api.example.com
```

Do not use:

```sh
https://api.example.com/v1
```

Claude Code appends `/v1/messages` internally. The tool also normalizes `/v1` when profiles are saved or exported, so accidental `/v1` suffixes do not create `/v1/v1/messages`.

## How It Works

The TUI renders to `stderr`, while shell exports are printed to `stdout`.

That allows the `cw` shell function to evaluate only the environment changes:

```sh
cw() {
    local output
    output="$(command claude-switcher "$@")"
    if [ $? -eq 0 ] && [ -n "$output" ]; then
        eval "$output"
    fi
}
```

The selected profile sets:

```sh
ANTHROPIC_BASE_URL
ANTHROPIC_API_KEY
```

## Important

Claude Code reads environment variables when it starts. If Claude Code is already running, switch the profile first and then restart Claude Code from the same terminal session.

## Security

API keys are stored in macOS Keychain, not in the profile JSON file.

The config file only keeps profile metadata:

```json
{
  "profiles": [
    {
      "name": "primary",
      "base_url": "https://api.example.com",
      "key_ref": "profile:primary"
    }
  ],
  "active": "primary"
}
```

If an older config contains `api_key`, `claude-switcher` migrates it to Keychain automatically and rewrites the config without the key.

The selected key still has to be exported into the current shell as `ANTHROPIC_API_KEY`, because that is how Claude Code receives credentials.

## Config

Profiles are stored at:

```sh
~/.config/claude-switcher/profiles.json
```

The file is written with user-only permissions and does not contain API keys after migration.

## Development

```sh
go test ./...
make build
make install
```

## License

MIT
