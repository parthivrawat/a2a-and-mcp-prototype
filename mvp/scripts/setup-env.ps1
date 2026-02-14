# Create .env from env.docker.example if missing (for Docker deployment)
$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

if (-not (Test-Path .env)) {
    Copy-Item env.docker.example .env
    Write-Host "Created .env from env.docker.example"
} else {
    Write-Host ".env already exists"
}
