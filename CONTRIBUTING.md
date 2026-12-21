# Contributing to agy-discord

Thanks for your interest in contributing to **agy-discord**! Contributions of all kinds—bug fixes, features, documentation, and art assets—are welcome.

## Prerequisites

- **Go** (matching the version in [`go.mod`](go.mod))
- **Git**
- **Discord Desktop** (optional, for live Rich Presence testing)

## Local Development

```bash
git clone https://github.com/Abdo30004/agy-discord.git
cd agy-discord

# Format, vet, and test
gofmt -w .
go vet ./...
go test -count=1 ./...

# Build binary
go build -o bin/agy-discord ./cmd/agy-discord        # Linux / macOS
go build -o bin/agy-discord.exe ./cmd/agy-discord    # Windows
```

On Windows PowerShell you can also run `.\build.ps1` to test, build, and reinstall the local plugin in one command.

## Making Changes

1. **Create a branch** from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
2. **Keep changes focused** and follow standard Go conventions (`gofmt`, idiomatic error handling, clear names).
3. **Add or update tests** for behavioral changes (`internal/*/*_test.go`).
4. **Never commit secrets or personal data** (local tokens, personal Discord IDs other than the documented example, or local machine paths).
5. **Respect hook safety**: Hooks must stay passive (`SessionStart`, `PreInvocation`, `PostInvocation`, `PostToolUse`, `Stop`), fail open, emit valid JSON on `stdout`, and never forward raw user prompts or tool arguments.
6. **Use conventional commit messages** (e.g. `feat:`, `fix:`, `docs:`, `chore:`, `assets:`).

## Pull Request Checklist

- [ ] `gofmt -l .` produces no output
- [ ] `go vet ./...` passes
- [ ] `go test -count=1 ./...` passes (CI also runs `-race` on Linux and cross-compiles all 6 targets)
- [ ] `README.md` is updated if CLI flags, config keys, templates, or placeholders changed

## Reporting Issues

Use the [issue templates](.github/ISSUE_TEMPLATE) for bugs and feature requests. For security vulnerabilities, please follow [`SECURITY.md`](SECURITY.md).
