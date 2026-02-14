# Start MVP server (local binary or via Docker)
param([string]$Mode = "local")

$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

switch ($Mode) {
  "local" {
    if (-not (Test-Path bin\server.exe)) {
      Write-Host "Building server..."
      go build -o bin/server.exe ./cmd/server
    }
    & .\bin\server.exe --config config.yaml
  }
  "docker" {
    & "$PSScriptRoot\setup-env.ps1"
    docker compose up -d
    Write-Host "Server starting. Check: make health-check or scripts\health-check.ps1"
  }
  default {
    Write-Host "Usage: .\start.ps1 [local|docker]"
    exit 1
  }
}
