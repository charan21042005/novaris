# ==============================================================================
# NOVARIS: Repeatable Day 34 Live Adversarial Double-Spend Attack Runner
# FILE: loadtests/run_adversarial.ps1
# ==============================================================================
param(
    [string]$GatewayUrl = "",
    [int]$Port = 18081
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $RepoRoot

$BaselineDir = Join-Path $PSScriptRoot "baselines"
if (-not (Test-Path $BaselineDir)) {
    New-Item -ItemType Directory -Path $BaselineDir -Force | Out-Null
}

$K6Exe = $null
$PathCmd = Get-Command "k6" -ErrorAction SilentlyContinue
if ($PathCmd) {
    $K6Exe = $PathCmd.Source
} else {
    $GoPathK6 = Join-Path (go env GOPATH) "bin\k6.exe"
    if (Test-Path $GoPathK6) { $K6Exe = $GoPathK6 }
}
if (-not $K6Exe) {
    throw "Grafana k6 binary not found. Run: go install go.k6.io/k6@latest"
}

$StartedServer = $null
try {
    if ([string]::IsNullOrWhiteSpace($GatewayUrl)) {
        $GatewayUrl = "http://127.0.0.1:$Port"
        Write-Host "[DAY 34] Booting isolated NOVARIS Gateway on $GatewayUrl for live red-team attacks..." -ForegroundColor Cyan

        $GatewayBin = Join-Path $env:TEMP "novaris-gateway-day34.exe"
        go build -o $GatewayBin ./services/gateway
        if ($LASTEXITCODE -ne 0) { throw "Failed to build ./services/gateway" }

        $env:PORT = "$Port"
        $env:NOVARIS_RATE_LIMIT_CAPACITY = "10000"
        $env:NOVARIS_RATE_LIMIT_REFILL = "5000"
        $StartedServer = Start-Process -FilePath $GatewayBin -PassThru -WindowStyle Hidden

        $ready = $false
        for ($i = 0; $i -lt 40; $i++) {
            try {
                $resp = Invoke-RestMethod -Uri "$GatewayUrl/healthz" -TimeoutSec 1 -ErrorAction Stop
                if ($resp.status -eq "ok" -or $resp.status -eq "healthy") { $ready = $true; break }
            } catch {
                Start-Sleep -Milliseconds 250
            }
        }
        if (-not $ready) { throw "Gateway failed readiness probe within 10s" }
    }

    & $K6Exe run `
        -e "GATEWAY_URL=$GatewayUrl" `
        -e "SUMMARY_JSON=loadtests/baselines/k6_adversarial_latest.json" `
        -e "SUMMARY_MD=loadtests/baselines/k6_adversarial_summary.md" `
        loadtests/k6_adversarial_doublespend.js

    if ($LASTEXITCODE -ne 0) { throw "k6 adversarial run exited with code $LASTEXITCODE" }
    Write-Host "[DAY 34] Red-team proof saved cleanly: loadtests/baselines/k6_adversarial_latest.json & _summary.md" -ForegroundColor Green
} finally {
    if ($StartedServer -and -not $StartedServer.HasExited) {
        Stop-Process -Id $StartedServer.Id -Force -ErrorAction SilentlyContinue
        Write-Host "[DAY 34] Ephemeral Gateway server stopped cleanly." -ForegroundColor Yellow
    }
    Remove-Item Env:\PORT -ErrorAction SilentlyContinue
    Remove-Item Env:\NOVARIS_RATE_LIMIT_CAPACITY -ErrorAction SilentlyContinue
    Remove-Item Env:\NOVARIS_RATE_LIMIT_REFILL -ErrorAction SilentlyContinue
}
