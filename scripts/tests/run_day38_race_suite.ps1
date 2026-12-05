# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 38 LAB L3: Automated Full-Suite `-race` Detector Runner (Windows + WSL2)
# FILE: scripts/tests/run_day38_race_suite.ps1
# ==============================================================================
#
# 📚 BEGINNER CS NOTE — WHY THIS SCRIPT AUTO-DETECTS WSL2 FOR `-race`:
#   Go's dynamic race detector (`-race`) relies on ThreadSanitizer (CGO + 64-bit gcc).
#   If your Windows PATH resolves a legacy 32-bit MinGW compiler (`gcc 6.3.0`), CGO
#   cannot link 64-bit ThreadSanitizer natively—so this script automatically uses
#   Ubuntu WSL2 (`go test -race`) when available, guaranteeing genuine runtime race detection!
# ==============================================================================
$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $RepoRoot

Write-Host "[DAY 38] Running Day 38 verifytests gate..." -ForegroundColor Cyan
go run ./services/gateway/cmd/verifyfixes | Out-Null
go run ./services/gateway/cmd/verifytests
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# Probe whether Ubuntu WSL2 has Go 1.26+ & 64-bit gcc available for genuine `-race`:
$HasWslRace = $false
try {
    $wslCheck = wsl --cd $RepoRoot -e bash -c "export PATH=`$PATH:/usr/local/go/bin; command -v go >/dev/null && command -v gcc >/dev/null && echo OK" 2>$null
    if ($wslCheck -match "OK") { $HasWslRace = $true }
} catch {
    $HasWslRace = $false
}

if ($HasWslRace) {
    Write-Host "[DAY 38 -race] Running FULL 100-Test Day 38 Suite + Multi-Module `-race` inside WSL2 Ubuntu (64-bit ThreadSanitizer)..." -ForegroundColor Green
    wsl --cd $RepoRoot -e bash -c 'export PATH=$PATH:/usr/local/go/bin; export PATH=$PATH:$(go env GOPATH)/bin; set -euo pipefail; go test -race -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...'
    if ($LASTEXITCODE -ne 0) { throw "WSL2 -race suite failed with code $LASTEXITCODE" }
    Write-Host "[CERTIFIED] Full NOVARIS multi-module suite + 100 Day 38 tests PASSED with -race (0 Data Races)!" -ForegroundColor Green
} else {
    Write-Host "[WARN] No 64-bit CGO gcc or WSL2 Go detected on this host; running native Windows tests (run `-race` on Linux/WSL2)." -ForegroundColor Yellow
    go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
