# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 42 CAPSTONE RUNNER: Live 10x k6 Load + Full Regression Re-Run + All-3-Module Audit
# FILE: scripts/capstone/run_day42_phase3_capstone.ps1
# ==============================================================================
#
# 📚 HOW THIS MASTER CAPSTONE PIPELINE PROVES PHASE 3 SIGN-OFF (`DAY 42`):
#   1. Builds a disposable compiled `novaris-gateway-day42.exe` inside `$env:TEMP`
#      (zero leftover binaries in the repository root!).
#   2. Boots isolated HTTP server on `127.0.0.1:18083` with full token-bucket burst headroom.
#   3. Executes live `loadtests/k6_phase3_capstone_10x.js` (450 full flows/sec `10x` load
#      + 16 concurrent hot-wallet/adversarial VUs) persisting telemetry JSON/MD artifacts.
#   4. Re-runs `loadtests/k6_integrated_regression.js` cleanly once more against live HTTP
#      before Phase 4 (`Do: Re-run the full regression suite once more before moving to Phase 4`).
#   5. Runs ALL test packages across all 3 `go.work` modules (`-p 1` avoids build starvation).
#   6. Executes `cmd/verifyregression` and `cmd/phase3audit` certifying 6/6 Capstone Pillars!
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
Push-Location $RepoRoot

$Port = 18083
$BaseURL = "http://127.0.0.1:$Port"
$GatewayBin = Join-Path $env:TEMP "novaris-gateway-day42.exe"
$StartedServer = $null

$K6Cmd = Get-Command k6 -ErrorAction SilentlyContinue
if ($K6Cmd) {
    $K6Exe = $K6Cmd.Source
} else {
    $FallbackK6 = Join-Path $env:USERPROFILE "go\bin\k6.exe"
    if (Test-Path $FallbackK6) {
        $K6Exe = $FallbackK6
    } else {
        throw "k6 binary not found in PATH or $FallbackK6"
    }
}

try {
    Write-Host "[DAY 42 CAPSTONE] 1/5 Building & booting isolated Gateway on $BaseURL..." -ForegroundColor Cyan
    go build -o $GatewayBin ./services/gateway
    if ($LASTEXITCODE -ne 0) { throw "Failed to build ./services/gateway" }

    $env:PORT = "$Port"
    # High token-bucket ceiling ensures k6 measures genuine concurrent gateway performance under 10x flow:
    $env:NOVARIS_RATE_LIMIT_CAPACITY = "150000"
    $env:NOVARIS_RATE_LIMIT_REFILL = "75000"
    $StartedServer = Start-Process -FilePath $GatewayBin -PassThru -WindowStyle Hidden

    $healthy = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 200
        try {
            $resp = Invoke-WebRequest -UseBasicParsing -Uri "$BaseURL/healthz" -TimeoutSec 2
            if ($resp.StatusCode -eq 200) {
                $healthy = $true
                break
            }
        } catch {}
    }
    if (-not $healthy) { throw "Gateway failed health check on $BaseURL/healthz" }

    Write-Host "[DAY 42 CAPSTONE] 2/5 Running Live k6 10x Concurrent Load & Hot-Wallet Probe..." -ForegroundColor Cyan
    & $K6Exe run -e "GATEWAY_URL=$BaseURL" -e "PROCESSING_MODE=event-driven" loadtests/k6_phase3_capstone_10x.js
    if ($LASTEXITCODE -ne 0) { throw "k6 10x capstone suite failed" }

    Write-Host "[DAY 42 CAPSTONE] 3/5 Re-running Full Integrated k6 Regression Suite Before Phase 4..." -ForegroundColor Cyan
    & $K6Exe run -e "GATEWAY_URL=$BaseURL" -e "PROCESSING_MODE=event-driven" loadtests/k6_integrated_regression.js
    if ($LASTEXITCODE -ne 0) { throw "k6 integrated regression re-run failed" }
}
finally {
    if ($StartedServer -and -not $StartedServer.HasExited) {
        Stop-Process -Id $StartedServer.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -Force -ErrorAction SilentlyContinue $GatewayBin
}

Write-Host "[DAY 42 CAPSTONE] 4/5 Running All 3 Go Workspace Modules (-p 1 uncontended)..." -ForegroundColor Cyan
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Full 3-module Go suite failed" }

Write-Host "[DAY 42 CAPSTONE] 5/5 Running Final verifyregression & phase3audit Certification..." -ForegroundColor Cyan
go run ./services/gateway/cmd/verifyregression
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "verifyregression failed" }

go run ./services/gateway/cmd/phase3audit
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "phase3audit failed" }

Write-Host "`n[DAY 42 CAPSTONE] PHASE_3_CAPSTONE_COMPLETED -- CONCURRENCY SAFETY COMPLETE!" -ForegroundColor Green
Pop-Location
