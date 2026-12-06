# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 41 LAB L2 + L3: Full Integrated Phases 1–3 Regression Runner (PowerShell)
# FILE: scripts/regression/run_day41_full_regression.ps1
# ==============================================================================
#
# 📚 BEGINNER CS FULL-SYSTEM REGRESSION WORKFLOW:
#   1. Builds a clean compiled `novaris-gateway` test binary into OS TEMP (`-o`)
#      and launches an isolated ephemeral HTTP server (`127.0.0.1:18082`).
#   2. Runs Grafana `k6 run loadtests/k6_integrated_regression.js` combining:
#      - Live open-loop payment initiation -> Idempotency replay -> Velocity query
#      - Concurrent Phase 1 bad-HMAC (`401`) & Day 39 `/debug/pprof/` (`404`) guards
#      Saving verified JSON + Markdown evidence into `loadtests/baselines/`.
#   3. Re-runs ALL 3 Go workspace modules (`services/gateway`, `services/settlement`,
#      `services/enrichment`) natively + finishes with `cmd/verifyregression`!
# ==============================================================================
param(
    [int]$Port = 18082
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $RepoRoot

# Locate k6 binary cleanly on PATH or inside GOPATH\bin:
$K6Exe = $null
$PathCmd = Get-Command "k6" -ErrorAction SilentlyContinue
if ($PathCmd) {
    $K6Exe = $PathCmd.Source
} else {
    $GoPathK6 = Join-Path (go env GOPATH) "bin\k6.exe"
    if (Test-Path $GoPathK6) {
        $K6Exe = $GoPathK6
    }
}
if (-not $K6Exe) {
    throw "Grafana k6 binary not found. Install cleanly with: go install go.k6.io/k6@latest"
}

$StartedServer = $null
$GatewayBin = Join-Path $env:TEMP "novaris-gateway-day41.exe"
$BaseURL = "http://127.0.0.1:$Port"

try {
    Write-Host "[DAY 41 REGRESSION] 1/4 Building & booting isolated Gateway on $BaseURL..." -ForegroundColor Cyan
    go build -o $GatewayBin ./services/gateway
    if ($LASTEXITCODE -ne 0) { throw "Failed to build ./services/gateway" }

    # Configure isolated port and high-headroom token bucket so load tests measure real throughput:
    $env:PORT = "$Port"
    $env:NOVARIS_RATE_LIMIT_CAPACITY = "50000"
    $env:NOVARIS_RATE_LIMIT_REFILL = "25000"
    $StartedServer = Start-Process -FilePath $GatewayBin -PassThru -WindowStyle Hidden

    $ready = $false
    for ($i = 0; $i -lt 40; $i++) {
        try {
            $resp = Invoke-RestMethod -Uri "$BaseURL/healthz" -TimeoutSec 1 -ErrorAction Stop
            if ($resp.status -eq "ok" -or $resp.status -eq "healthy") {
                $ready = $true
                break
            }
        } catch {
            Start-Sleep -Milliseconds 250
        }
    }
    if (-not $ready) {
        throw "Gateway /healthz did not become ready within 10s on $BaseURL"
    }

    Write-Host "[DAY 41 REGRESSION] 2/4 Executing live Grafana k6 multi-scenario regression suite..." -ForegroundColor Cyan
    & $K6Exe run -e "GATEWAY_URL=$BaseURL" -e "PROCESSING_MODE=event-driven" loadtests/k6_integrated_regression.js
    if ($LASTEXITCODE -ne 0) { throw "k6 integrated regression failed" }
}
finally {
    if ($StartedServer -and -not $StartedServer.HasExited) {
        Stop-Process -Id $StartedServer.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -Force -ErrorAction SilentlyContinue $GatewayBin
}

Write-Host "`n[DAY 41 REGRESSION] 3/4 Running ALL Go tests across gateway + settlement + enrichment modules..." -ForegroundColor Cyan
# `-p 1` runs packages one-by-one so CPU-intensive compiler/profiler binaries (`verifypprof`) never
# distort strict sub-100ms P95 timing gates inside `verifybaseline`, while intra-package `t.Parallel()` stays 100% active!
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "`n[DAY 41 REGRESSION] 4/4 Running 6-Stage Master verifyregression Certification..." -ForegroundColor Green
go run ./services/gateway/cmd/verifyregression
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
