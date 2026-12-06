# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 40 LAB L2 + L3: Concurrency ADR-002 Publication & Code-Parity Verifier
# FILE: scripts/docs/verify_day40_adr.ps1
# ==============================================================================
#
# 📚 BEGINNER CS ARCHITECTURE VERIFICATION USAGE:
#   .\scripts\docs\verify_day40_adr.ps1
#
# Validates:
#   1. Canonical `docs/ADR-002-concurrency-design-decisions.md` + `docs/adr/0015` exist cleanly.
#   2. `internal/concurrency` runtime CAP + Circuit Breaker parity tests pass cleanly.
#   3. 5-Stage `verifyadr` certification gate outputs `DAY_40_ADR_CERTIFIED`.
# ==============================================================================
$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $RepoRoot

Write-Host "[DAY 40 ADR] 1/3 Checking ADR-002 publication inside docs/..." -ForegroundColor Cyan
$CanonicalADR = Join-Path $RepoRoot "docs\ADR-002-concurrency-design-decisions.md"
$SequentialADR = Join-Path $RepoRoot "docs\adr\0015-concurrency-design-decisions-adr002.md"
if (-not (Test-Path $CanonicalADR) -or -not (Test-Path $SequentialADR)) {
    throw "Missing ADR-002 publication file in docs/"
}
Get-Item $CanonicalADR, $SequentialADR | Select-Object Name, Length

Write-Host "`n[DAY 40 ADR] 2/3 Running Go ADR-002 Parity & Spaced-Recall Unit Tests..." -ForegroundColor Cyan
go test -v -count=1 -run "TestDay40_ADR002PublicationAndArchitectureParity" ./services/gateway/internal/concurrency/...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "`n[DAY 40 ADR] 3/3 Executing 5-Stage verifyadr CLI Certification..." -ForegroundColor Green
go run ./services/gateway/cmd/verifyadr
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
