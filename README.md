# agy-discord

[![CI](https://github.com/Abdo30004/agy-discord/actions/workflows/ci.yml/badge.svg)](https://github.com/Abdo30004/agy-discord/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Abdo30004/agy-discord)](https://github.com/Abdo30004/agy-discord/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Abdo30004/agy-discord)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Live **Discord Rich Presence** for every Google Antigravity surface — **Antigravity CLI (`agy`)**, **Antigravity IDE**, **VS Code Extension**, and **Antigravity 2.0 App** — powered by a fast Go lifecycle hook, a shared local background daemon, and an interactive Bubble Tea TUI.

---

## What It Does

- **Works across all Antigravity instances simultaneously**: Installed once as a global Antigravity plugin in `~/.gemini/config/plugins/agy-discord/`, automatically discovered by CLI, IDE, VS Code, and Antigravity 2.0.
- **Zero agent slowdown**: The hook binary runs in a few milliseconds, strips sensitive prompts/tool arguments, forwards a lightweight event over localhost, prints `{}` to `stdout`, and exits immediately.
- **Multi-session awareness**: Tracks concurrent conversations by `conversationId`, prioritizes whichever session is actively working, and shows an active session counter (`(2 active)`).
- **Direct Discord IPC (no bot tokens needed)**: Connects locally to Discord's RPC named pipe (`\\.\pipe\discord-ipc-0..9` on Windows, Unix domain sockets on macOS/Linux).
- **Interactive TUI Control Center**: Toggle Rich Presence on/off, customize each Rich Presence text/asset template with variable placeholders, filter surfaces, toggle individual fields, and preview your Discord card live.

---

## Architecture

```text
  [agy CLI] ──────────┐
  [Antigravity IDE] ──┼──► ~/.gemini/config/plugins/agy-discord/hooks.json
  [VS Code Ext] ──────┤          │
  [Antigravity 2.0] ──┘          ▼
                         agy-discord hook   (<10ms, strips prompts/args, outputs {})
                                 │  localhost POST /event (auto-spawns daemon)
                                 ▼
                         agy-discord daemon (single shared background process)
                           ├─ Multi-session registry & priority selector
                           ├─ Debouncer & stale-session reaper
                           └─ Pure-Go Discord IPC client (SET_ACTIVITY / CLEAR_ACTIVITY)
```

---

## Quick Start

### 1. Install

**Option A — Prebuilt binary:** Download the archive for your OS/arch from [GitHub Releases](https://github.com/Abdo30004/agy-discord/releases).

**Option B — Go install:**
```bash
go install github.com/Abdo30004/agy-discord/cmd/agy-discord@latest
```

**Option C — Build from source:**
```powershell
# Windows (PowerShell)
git clone https://github.com/Abdo30004/agy-discord.git
cd agy-discord
go build -o bin/agy-discord.exe ./cmd/agy-discord
```
```bash
# macOS / Linux
git clone https://github.com/Abdo30004/agy-discord.git
cd agy-discord
go build -o bin/agy-discord ./cmd/agy-discord
```

### 2. Install the Global Plugin

You can use the pre-configured example Discord Application ID **`1580307360751165583`** (which already comes with Rich Presence art assets `antigravity`, `cli`, `ide`, and `app` uploaded):

```powershell
# Windows
.\bin\agy-discord.exe install --client-id 1580307360751165583
```
```bash
# macOS / Linux
./bin/agy-discord install --client-id 1580307360751165583
```

> **Want to use your own Discord Application instead?**
> 1. Create an application at [Discord Developer Portal](https://discord.com/developers/applications) (e.g., named `Antigravity`).
> 2. Upload the Rich Presence art assets under **Rich Presence → Art Assets**:
>    - `antigravity` — [`images/antigravity.png`](images/antigravity.png) (`large_image`)
>    - `cli` — [`images/cli.png`](images/cli.png)
>    - `ide` — [`images/ide.png`](images/ide.png)
>    - `app` — [`images/app.png`](images/app.png)
> 3. Pass your own Application ID to `--client-id` (or configure it in the TUI).

### Art Assets (`./images/`)

| Asset Key | File | Surface | Preview |
| :--- | :--- | :--- | :---: |
| `antigravity` | [`images/antigravity.png`](images/antigravity.png) | Main large image | <img src="images/antigravity.png" width="48" alt="Antigravity logo" /> |
| `cli` | [`images/cli.png`](images/cli.png) | Antigravity CLI (`agy`) | <img src="images/cli.png" width="48" alt="CLI icon" /> |
| `ide` | [`images/ide.png`](images/ide.png) | Antigravity IDE / VS Code | <img src="images/ide.png" width="48" alt="IDE icon" /> |
| `app` | [`images/app.png`](images/app.png) | Antigravity 2.0 Desktop App | <img src="images/app.png" width="48" alt="App icon" /> |

### 3. Verify Live Rich Presence

```powershell
.\bin\agy-discord.exe test --surface cli --hold 10
.\bin\agy-discord.exe status
```

> **Note:** Make sure Discord Desktop has **Settings → Activity Privacy → Share my detected activity with others** enabled and your Discord status is not set to **Invisible**.

---

## Interactive TUI Control Center

Launch the TUI by running the binary without arguments (or with `tui`):

```powershell
.\bin\agy-discord.exe
# or
.\bin\agy-discord.exe tui
```

### TUI Tabs & Keybindings

| Tab | What You Can Manage |
| :--- | :--- |
| **`[1] Overview`** | Master System **ON / OFF** switch, Start/Stop background daemon, send a test pulse, save & reload, reinstall hooks, and inspect live tracked sessions across CLI / IDE / App. |
| **`[2] Templates`** | Customize `detailsTemplate`, `stateTemplate`, `largeTextTemplate`, `smallTextTemplate`, `largeImageKey`, and `smallImageTemplate` with a live Discord card preview and placeholder reference. |
| **`[3] Visibility & Surfaces`** | Toggle workspace, model, tool/action, surface label, elapsed timer, active count, idle presence behavior, large/small icons, and independently enable/disable **CLI**, **IDE / VS Code**, or **App**. |
| **`[4] Connection & Timing`** | Edit `clientId`, `listenAddr`, `debounceMs`, `sessionStaleSeconds`, `sessionDropSeconds`, and `daemonIdleSeconds`. |

**Shortcuts:** `Tab` / `1`-`4` switch tabs • `↑`/`↓` (`j`/`k`) navigate • `Space`/`Enter` toggle or edit • `r` reset template to default • `o` quick system ON/OFF • `s` save & reload daemon • `t` send test pulse • `q` quit.

---

## Template Placeholders

All Rich Presence text fields support dynamic variable placeholders. When a visibility toggle hides a variable, dangling separators (like `•` or trailing `Working on`) are cleaned up automatically.

| Placeholder | Description | Example |
| :--- | :--- | :--- |
| `{workspace}` | Workspace folder name | `agy-discord` |
| `{model}` | Active Gemini model identifier | `gemini-4-hydrogen-high` |
| `{action}` | Friendly current activity label | `Editing files` |
| `{tool}` | Raw Antigravity tool name | `edit_file` |
| `{state}` | Lifecycle state (`starting`, `thinking`, `tool`, `idle`, `error`) | `tool` |
| `{surface}` | Antigravity surface label (`CLI`, `IDE`, `App`) | `CLI` |
| `{surface_key}` | Surface asset key (`cli`, `ide`, `app`) | `cli` |
| `{active_count}` | Number of currently active sessions | `2` |
| `{active_suffix}` | Multi-session suffix when `active_count > 1` | ` (2 active)` |

---

## CLI Reference

| Command | Description |
| :--- | :--- |
| `agy-discord` / `agy-discord tui` | Launch the interactive TUI control center |
| `agy-discord install [--client-id ID]` | Install/update the global plugin in `~/.gemini/config/plugins/agy-discord/` |
| `agy-discord config [--client-id ID]` | Update configuration and live-reload the running daemon |
| `agy-discord status` | Print daemon status, Discord IPC state, active activity, and sessions JSON |
| `agy-discord test [--surface cli\|ide\|app] [--hold N]` | Simulate hook lifecycle events against the daemon (or `--direct-ipc` for raw IPC test) |
| `agy-discord stop` | Gracefully clear Rich Presence and stop the background daemon |
| `agy-discord daemon [--foreground]` | Run the background daemon |
| `agy-discord hook` | Hook entrypoint invoked by Antigravity `hooks.json` |
| `agy-discord version` | Print build version |

---

## Configuration & Privacy

Configuration is stored at `~/.gemini/config/plugins/agy-discord/config.json` and supports environment variable overrides (`AGY_DISCORD_ENABLED`, `AGY_DISCORD_CLIENT_ID`, `AGY_DISCORD_LISTEN_ADDR`, `AGY_DISCORD_SHOW_MODEL`, `AGY_DISCORD_SHOW_TOOL`, `AGY_DISCORD_SHOW_WORKSPACE`).

```json
{
  "enabled": true,
  "clientId": "1580307360751165583",
  "showWorkspace": true,
  "showModel": true,
  "showTool": true,
  "showSurface": true,
  "showTimer": true,
  "showActiveCount": true,
  "showIdleSessions": true,
  "showLargeImage": true,
  "showSmallImage": true,
  "enableCli": true,
  "enableIde": true,
  "enableApp": true,
  "detailsTemplate": "Working on {workspace}",
  "stateTemplate": "{action} • {surface}{active_suffix}",
  "largeTextTemplate": "Antigravity • {model}",
  "smallTextTemplate": "{surface} ({state})",
  "largeImageKey": "antigravity",
  "smallImageTemplate": "{surface_key}",
  "listenAddr": "127.0.0.1:47823",
  "sessionStaleSeconds": 120,
  "sessionDropSeconds": 600,
  "daemonIdleSeconds": 1200,
  "debounceMs": 3000
}
```

**Privacy & Safety:**
- User prompts (`lastUserInput`), file paths outside the workspace basename, and shell/tool arguments (`toolCall.args`) are **never** forwarded to the daemon or Discord.
- Hooks are strictly passive (`SessionStart`, `PreInvocation`, `PostInvocation`, `PostToolUse`, `Stop`) and fail open so they never block or alter Antigravity tool permissions.

---

## Troubleshooting

- **Presence not showing in Discord:** Run `agy-discord status` and confirm `"enabled": true`, `"clientConfigured": true`, and `"discordConnected": true`. Verify Discord Desktop has **Activity Privacy → Share my detected activity with others** enabled and your status is not **Invisible**.
- **Linux / Flatpak Discord:** The IPC dialer checks `$XDG_RUNTIME_DIR`, `$TMPDIR`, `$TMP`, `$TEMP`, and `/tmp`, including Flatpak's `app/com.discordapp.Discord/` subdirectory.
- **Inspect daemon logs:** Check `~/.gemini/config/plugins/agy-discord/data/daemon.log`, or run `agy-discord daemon --foreground` after `agy-discord stop`.

---

## Contributing & Security

- Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) and our [Code of Conduct](CODE_OF_CONDUCT.md).
- To report a security vulnerability privately, see [SECURITY.md](SECURITY.md).

---

## License

MIT License — © 2026 **Yahiaoui Abderrahmane** ([LICENSE](LICENSE))
