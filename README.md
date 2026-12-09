# agy-discord

Discord Rich Presence integration for **all** Google Antigravity surfaces (`agy` CLI, Antigravity IDE, VS Code extension, and Antigravity 2.0 App) built in pure Go.

## Architecture

```text
Antigravity Hook (CLI / IDE / VS Code / App)
   │  stdin JSON (camelCase)
   ▼
agy-discord.exe hook        (starts in ~5ms, strips prompts/args, prints `{}`)
   │  localhost POST /event (auto-spawns detached daemon if needed)
   ▼
agy-discord.exe daemon      (single shared background daemon across all instances)
   ├─ Session Registry      (tracks multiple concurrent conversations by conversationId)
   ├─ Stale Reaper          (auto-idles crashed terminals & exits when idle)
   └─ Discord IPC Client    (connects to \\.\pipe\discord-ipc-0..9 / unix socket)
```

## Setup

1. **Create a Discord Application** (takes ~30s):
   - Go to https://discord.com/developers/applications and click **New Application** (e.g., name it `Antigravity`).
   - Copy the **Application ID** (Client ID).
   - *(Optional)* Under **Rich Presence → Art Assets**, upload icons named `antigravity`, `cli`, `ide`, `app`.

2. **Build & Install Global Plugin**:
   ```powershell
   go build -o bin/agy-discord.exe ./cmd/agy-discord
   .\bin\agy-discord.exe install --client-id <YOUR_DISCORD_APP_ID>
   ```
   This installs the plugin into `~/.gemini/config/plugins/agy-discord/` (`plugin.json`, `hooks.json`, `config.json`, and `bin/agy-discord.exe`), which is automatically discovered by CLI, Antigravity IDE, VS Code, and Antigravity 2.0.

3. **Launch the TUI Control Center**:
   ```powershell
   .\bin\agy-discord.exe
   # or: .\bin\agy-discord.exe tui
   ```
   From the TUI you can:
   - Toggle the system **ON / OFF** (`o`) and start/stop the background daemon
   - Customize every Rich Presence field (`detailsTemplate`, `stateTemplate`, `largeTextTemplate`, `smallTextTemplate`, `largeImageKey`, `smallImageTemplate`) with placeholders like `{workspace}`, `{model}`, `{action}`, `{tool}`, `{state}`, `{surface}`, `{surface_key}`, `{active_count}`, `{active_suffix}`
   - Toggle individual visibility flags (workspace, model, tool, surface, timer, active count, idle presence, icons) and per-surface filters (`CLI`, `IDE`, `App`)
   - Live-preview the rendered Discord card and save & reload the daemon in one keypress (`s`)

4. **CLI Testing & Status**:
   ```powershell
   # Simulate a full hook lifecycle against the daemon + Discord IPC
   .\bin\agy-discord.exe test --surface cli --hold 10

   # Or inspect live daemon & session state
   .\bin\agy-discord.exe status
   ```

## Configuration

Stored in `~/.gemini/config/plugins/agy-discord/config.json` (can also override via env vars `AGY_DISCORD_CLIENT_ID`, `AGY_DISCORD_LISTEN_ADDR`, `AGY_DISCORD_SHOW_MODEL`, `AGY_DISCORD_SHOW_TOOL`, `AGY_DISCORD_SHOW_WORKSPACE`):

```json
{
  "clientId": "YOUR_DISCORD_APPLICATION_ID",
  "listenAddr": "127.0.0.1:47823",
  "showModel": true,
  "showTool": true,
  "showWorkspace": true,
  "largeImageKey": "antigravity",
  "sessionStaleSeconds": 120,
  "sessionDropSeconds": 600,
  "daemonIdleSeconds": 1200,
  "debounceMs": 3000
}
```
