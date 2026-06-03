# claude-switcher

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey?style=for-the-badge)
![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)
![Claude Code](https://img.shields.io/badge/Claude%20Code-profile%20switcher-7C3AED?style=for-the-badge)

A tiny, fast TUI for switching Claude Code API profiles.

`claude-switcher` lets you keep multiple API endpoints and keys, then switch between them with a single `cw` command. API keys stay in your operating system credential store; the profile file only stores endpoint metadata and credential references.

![TUI preview](assets/tui-preview.svg)

## Why

Switching Claude Code endpoints by hand gets old quickly:

```sh
export ANTHROPIC_BASE_URL=https://api.example.com
export ANTHROPIC_API_KEY=sk-your-key
```

`claude-switcher` turns that into a profile picker with add/edit/delete, masked keys, and live endpoint checks.

## Security Model

`claude-switcher` stores API keys in the OS credential store:

| OS | Secret storage |
| --- | --- |
| macOS | Keychain |
| Windows | Credential Manager |
| Linux | Secret Service |

The JSON config contains profile names, normalized endpoints, and `key_ref` values only. Older configs that still contain `api_key` are migrated automatically on first load.

## Features

- Interactive terminal UI for profiles
- Add, edit, delete, and switch profiles
- Animated endpoint checks
- API keys are masked in the interface
- API keys are stored in the OS credential store, not plaintext JSON
- Shell-safe `export` generation
- PowerShell support on Windows
- Automatic endpoint normalization
- Single Go binary

## Demo

![Endpoint check demo](assets/check-demo.svg)

## Install From Source

```sh
git clone https://github.com/ItsMeEAera/claude-switcher.git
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

## Install From Releases

Prebuilt binaries are published on the [GitHub Releases](https://github.com/ItsMeEAera/claude-switcher/releases) page.

Available release assets:

- `claude-switcher-darwin-arm64.tar.gz`
- `claude-switcher-darwin-amd64.tar.gz`
- `claude-switcher-linux-amd64.tar.gz`
- `claude-switcher-windows-amd64.zip`

## Windows Setup

Download the Windows zip from GitHub Releases, extract `claude-switcher.exe`, and put it somewhere in your `PATH`.

Then add the PowerShell integration to your PowerShell profile:

```powershell
claude-switcher init powershell | Out-String | Invoke-Expression
```

After that:

```powershell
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
| `cw init` | Print zsh/bash integration |
| `cw init powershell` | Print PowerShell integration |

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
    output="$(CW_SHELL=posix command claude-switcher "$@")"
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

API keys are stored in the OS credential store, not in the profile JSON file.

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

If an older config contains `api_key`, `claude-switcher` migrates it to the OS credential store automatically and rewrites the config without the key.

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
