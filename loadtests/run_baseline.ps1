# ==============================================================================
# NOVARIS: Repeatable Day 33 k6 Baseline Runner (Windows PowerShell)
# FILE: loadtests/run_baseline.ps1
# PURPOSE: Boots an isolated ephemeral NOVARIS Gateway (unless -GatewayUrl is
#          already running), executes k6_full_transaction_flow.js, and saves
#          reproducible JSON + Markdown latency/throughput baselines to disk!
# ==============================================================================
param(
    [ValidateSet("smoke", "baseline", "stress", "soak")]
    [string]$Profile = "baseline",
    [string]$GatewayUrl = "",
    [string]$ProcessingMode = "event-driven",
    [int]$Port = 18080,
    [switch]$HotWallet
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $RepoRoot

# Ensure baseline output folder exists before k6 handleSummary() writes files:
$BaselineDir = Join-Path $PSScriptRoot "baselines"
if (-not (Test-Path $BaselineDir)) {
    New-Item -ItemType Directory -Path $BaselineDir -Force | Out-Null
}

# Locate k6 CLI (PATH or GOPATH/bin):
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
    throw "Grafana k6 binary not found on PATH or inside GOPATH\bin. Run: go install go.k6.io/k6@latest"
}

$StartedServer = $null
try {
    if ([string]::IsNullOrWhiteSpace($GatewayUrl)) {
        $GatewayUrl = "http://127.0.0.1:$Port"
        Write-Host "[DAY 33] Starting isolated NOVARIS Gateway on $GatewayUrl for repeatable k6 capture..." -ForegroundColor Cyan

        # Build once so cold compilation time never distorts startup probes:
        $GatewayBin = Join-Path $env:TEMP "novaris-gateway-day33.exe"
        go build -o $GatewayBin ./services/gateway
        if ($LASTEXITCODE -ne 0) { throw "Failed to build ./services/gateway" }

        $env:PORT = "$Port"
        $env:NOVARIS_RATE_LIMIT_CAPACITY = "10000"
        $env:NOVARIS_RATE_LIMIT_REFILL = "5000"
        $StartedServer = Start-Process -FilePath $GatewayBin -PassThru -WindowStyle Hidden

        # Wait cleanly for /healthz readiness (max 10s):
        $ready = $false
        for ($i = 0; $i -lt 40; $i++) {
            try {
                $resp = Invoke-RestMethod -Uri "$GatewayUrl/healthz" -TimeoutSec 1 -ErrorAction Stop
                if ($resp.status -eq "ok" -or $resp.status -eq "healthy") {
                    $ready = $true
                    break
                }
            } catch {
                Start-Sleep -Milliseconds 250
            }
        }
        if (-not $ready) {
            throw "Ephemeral Gateway failed to respond on $GatewayUrl/healthz within 10s."
        }
        Write-Host "[DAY 33] Gateway /healthz ready! Launching Grafana k6 ($Profile profile)..." -ForegroundColor Green
    }

    $HotWalletStr = if ($HotWallet.IsPresent) { "true" } else { "false" }
    $JsonPath = "loadtests/baselines/k6_${Profile}_latest.json"
    $MdPath   = "loadtests/baselines/k6_${Profile}_summary.md"

    & $K6Exe run `
        -e "PROFILE=$Profile" `
        -e "GATEWAY_URL=$GatewayUrl" `
        -e "PROCESSING_MODE=$ProcessingMode" `
        -e "HOT_WALLET=$HotWalletStr" `
        -e "SUMMARY_JSON=$JsonPath" `
        -e "SUMMARY_MD=$MdPath" `
        loadtests/k6_full_transaction_flow.js

    if ($LASTEXITCODE -ne 0) {
        throw "k6 baseline run exited with code $LASTEXITCODE"
    }

    Write-Host "[DAY 33] Baseline artifacts saved cleanly: $JsonPath & $MdPath" -ForegroundColor Green
} finally {
    if ($StartedServer -and -not $StartedServer.HasExited) {
        Stop-Process -Id $StartedServer.Id -Force -ErrorAction SilentlyContinue
        Write-Host "[DAY 33] Ephemeral Gateway server stopped cleanly." -ForegroundColor Yellow
    }
    Remove-Item Env:\PORT -ErrorAction SilentlyContinue
    Remove-Item Env:\NOVARIS_RATE_LIMIT_CAPACITY -ErrorAction SilentlyContinue
    Remove-Item Env:\NOVARIS_RATE_LIMIT_REFILL -ErrorAction SilentlyContinue
}
