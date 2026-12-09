param(
    [string]$ClientId = ""
)

$ErrorActionPreference = "Stop"

go test ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

New-Item -ItemType Directory -Force -Path "bin" | Out-Null
go build -o "bin\agy-discord.exe" ./cmd/agy-discord
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

if ($ClientId -ne "") {
    .\bin\agy-discord.exe install --client-id $ClientId
} else {
    .\bin\agy-discord.exe install
}
