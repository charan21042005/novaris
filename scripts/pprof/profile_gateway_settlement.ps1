# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 39 LAB L2 + L3: Automated Gateway & Settlement Worker `go tool pprof` Runner
# FILE: scripts/pprof/profile_gateway_settlement.ps1
# ==============================================================================
#
# 📚 BEGINNER CS PROFILING USAGE:
#   .\scripts\pprof\profile_gateway_settlement.ps1               # Captures + prints top-15 CPU & Heap
#   .\scripts\pprof\profile_gateway_settlement.ps1 -WebUI        # Opens interactive flame graph on :8089
# ==============================================================================
param(
    [switch]$WebUI
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $RepoRoot

$OutDir = Join-Path $env:TEMP "novaris_pprof_day39"
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

$GwCPU = Join-Path $OutDir "gateway_cpu.pprof"
$GwMEM = Join-Path $OutDir "gateway_mem.pprof"
$StlCPU = Join-Path $OutDir "settlement_cpu.pprof"
$StlMEM = Join-Path $OutDir "settlement_mem.pprof"

Write-Host "[DAY 39 PPROF] 1/3 Capturing Gateway Full-Pipeline CPU & Heap profiles..." -ForegroundColor Cyan
go test -run="^$" -bench="BenchmarkDay39_GatewayFullPipelineProfile" -benchtime=2s -benchmem "-cpuprofile=$GwCPU" "-memprofile=$GwMEM" ./services/gateway
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "`n[DAY 39 PPROF] Gateway CPU Top-12 (-cum):" -ForegroundColor Yellow
go tool pprof -top -cum -nodecount=12 $GwCPU
Write-Host "`n[DAY 39 PPROF] Gateway Memory Alloc Objects Top-12:" -ForegroundColor Yellow
go tool pprof -top -alloc_objects -nodecount=12 $GwMEM

Write-Host "`n[DAY 39 PPROF] 2/3 Capturing Settlement Worker CPU & Heap profiles..." -ForegroundColor Cyan
go test -run="^$" -bench="BenchmarkDay39_SettlementWorkerProfile" -benchtime=2s -benchmem "-cpuprofile=$StlCPU" "-memprofile=$StlMEM" ./services/gateway
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "`n[DAY 39 PPROF] Settlement CPU Top-12 (-cum):" -ForegroundColor Yellow
go tool pprof -top -cum -nodecount=12 $StlCPU
Write-Host "`n[DAY 39 PPROF] Settlement Memory Alloc Objects Top-12:" -ForegroundColor Yellow
go tool pprof -top -alloc_objects -nodecount=12 $StlMEM

Write-Host "`n[DAY 39 PPROF] 3/3 Running verifypprof CLI certification..." -ForegroundColor Green
go run ./services/gateway/cmd/verifypprof
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

if ($WebUI) {
    Write-Host "[DAY 39 PPROF] Launching interactive Flame Graph UI at http://localhost:8089/ui/flamegraph ..." -ForegroundColor Cyan
    go tool pprof -http=127.0.0.1:8089 $StlCPU
}
