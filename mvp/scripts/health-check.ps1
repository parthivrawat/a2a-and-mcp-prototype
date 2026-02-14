# Health check script: hits /health and /ready endpoints
param([string]$BaseUrl = "http://localhost:8080")

$ErrorActionPreference = "Stop"

Write-Host "Checking $BaseUrl/health ..."
try {
    $r = Invoke-WebRequest -Uri "$BaseUrl/health" -UseBasicParsing -TimeoutSec 5
    if ($r.StatusCode -eq 200) { Write-Host "  /health OK" } else { throw "Status $($r.StatusCode)" }
} catch {
    Write-Host "  /health FAIL: $_"
    exit 1
}

Write-Host "Checking $BaseUrl/ready ..."
try {
    $r = Invoke-WebRequest -Uri "$BaseUrl/ready" -UseBasicParsing -TimeoutSec 5
    if ($r.StatusCode -eq 200) { Write-Host "  /ready OK" } else { throw "Status $($r.StatusCode)" }
} catch {
    Write-Host "  /ready FAIL: $_"
    exit 1
}

Write-Host "All health checks passed."
