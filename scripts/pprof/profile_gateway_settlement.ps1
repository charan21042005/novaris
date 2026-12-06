# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 39 LAB L2 + L3: Automated Gateway & Settlement Worker `go tool pprof` Runner
# FILE: scripts/pprof/profile_gateway_settlement.ps1
# ==============================================================================
#
# 📚 BEGINNER CS PROFILING USAGE:
#   .\scripts\pprof\profile_gateway_settlement.ps1               # Captures + prints top-12 CPU & Heap
#   .\scripts\pprof\profile_gateway_settlement.ps1 -WebUI        # Opens interactive flame graph on :8089
#
# WHY `-o $TestBin` MATTERS (ZERO REPO-ROOT CLUTTER):
#   Whenever `go test -cpuprofile=...` compiles a benchmark, Go emits `gateway.test.exe`
#   so `go tool pprof` can resolve function names from symbol tables. Without `-o`,
#   Go drops `gateway.test.exe` directly into the repository root! Directing BOTH
#   `-o $TestBin` AND `.pprof` files into `$env:TEMP\novaris_pprof_day39` keeps the
#   repository root clean forever while giving `go tool pprof` full symbol tables.
# ==============================================================================
param(
    [switch]$WebUI
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $RepoRoot

$OutDir = Join-Path $env:TEMP "novaris_pprof_day39"
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

# Store compiled test binary AND all 4 `.pprof` artifacts outside Git in TEMP:
$TestBin = Join-Path $OutDir "gateway.test.exe"
$GwCPU   = Join-Path $OutDir "gateway_cpu.pprof"
$GwMEM   = Join-Path $OutDir "gateway_mem.pprof"
$StlCPU  = Join-Path $OutDir "settlement_cpu.pprof"
$StlMEM  = Join-Path $OutDir "settlement_mem.pprof"

Write-Host "[DAY 39 PPROF] 1/3 Capturing Gateway Full-Pipeline CPU & Heap profiles..." -ForegroundColor Cyan
# `-run=^$` skips regular unit tests so ONLY `BenchmarkDay39_*` executes cleanly!
go test "-o=$TestBin" -run="^$" -bench="BenchmarkDay39_GatewayFullPipelineProfile" -benchtime=2s -benchmem "-cpuprofile=$GwCPU" "-memprofile=$GwMEM" ./services/gateway
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "`n[DAY 39 PPROF] Gateway CPU Top-12 (-cum):" -ForegroundColor Yellow
go tool pprof -top -cum -nodecount=12 $TestBin $GwCPU
Write-Host "`n[DAY 39 PPROF] Gateway Memory Alloc Objects Top-12:" -ForegroundColor Yellow
go tool pprof -top -alloc_objects -nodecount=12 $TestBin $GwMEM

Write-Host "`n[DAY 39 PPROF] 2/3 Capturing Settlement Worker CPU & Heap profiles..." -ForegroundColor Cyan
go test "-o=$TestBin" -run="^$" -bench="BenchmarkDay39_SettlementWorkerProfile" -benchtime=2s -benchmem "-cpuprofile=$StlCPU" "-memprofile=$StlMEM" ./services/gateway
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "`n[DAY 39 PPROF] Settlement CPU Top-12 (-cum):" -ForegroundColor Yellow
go tool pprof -top -cum -nodecount=12 $TestBin $StlCPU
Write-Host "`n[DAY 39 PPROF] Settlement Memory Alloc Objects Top-12:" -ForegroundColor Yellow
go tool pprof -top -alloc_objects -nodecount=12 $TestBin $StlMEM

Write-Host "`n[DAY 39 PPROF] 3/3 Running verifypprof CLI certification..." -ForegroundColor Green
go run ./services/gateway/cmd/verifypprof
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

if ($WebUI) {
    Write-Host "[DAY 39 PPROF] Launching interactive Flame Graph UI at http://localhost:8089/ui/flamegraph ..." -ForegroundColor Cyan
    go tool pprof -http=127.0.0.1:8089 $TestBin $StlCPU
}
