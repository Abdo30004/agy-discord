# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in **agy-discord**, please **do not** open a public issue.

Instead, report it privately via **GitHub Security Advisories** on the repository's **Security** tab (`https://github.com/Abdo30004/agy-discord/security/advisories/new`).

Please include:
- A clear description of the issue and potential impact
- Steps to reproduce or a proof of concept
- Affected OS, Go version, and `agy-discord version`

## Security & Privacy Design

**agy-discord** is built with minimal privilege and strict privacy defaults:

- **Local-only communication**: The daemon binds exclusively to `127.0.0.1` (default port `47823`) and talks directly to the local Discord IPC pipe/socket—no external network requests or bot tokens are used.
- **Data minimization**: `lastUserInput`, `toolCall.args`, and full file paths outside the workspace basename are stripped inside the hook emitter before anything reaches the daemon or Discord.
- **Fail-open passive hooks**: Registered hooks (`SessionStart`, `PreInvocation`, `PostInvocation`, `PostToolUse`, `Stop`) never modify, deny, or bypass Antigravity tool permissions.

## Supported Versions

Security fixes are applied to the latest release on `main`.
