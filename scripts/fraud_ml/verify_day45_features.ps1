# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 45: Feature Engineering & Redis Parity)
# FILE: scripts/fraud_ml/verify_day45_features.ps1
# PURPOSE: End-to-End Day 45 Pytest + Live Redis/Kaggle Feature Manifest Verifier
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 4 deterministic certification gates cleanly from repo root:
#     [1/4] FastAPI + Day 45 Feature Parity pytest suite (`12/12 PASSED`)
#     [2/4] Modular Day 45 CLI pipeline (`python -m app.cli_features`) on Kaggle CSV
#     [3/4] Machine audit confirming `parity_verified = True` (`max_abs_diff = 0.0`)
#           and `ADR-0008` Redis outage graceful fallback (`fallback_used = True`)
#     [4/4] Official outcome gate certification stamp (`DAY_45_FEATURES_VERIFIED`)
# ==============================================================================

$ErrorActionPreference = "Stop"

# Resolve monorepo root & Python .venv cleanly so this runs from ANY directory
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$ManifestJson = Join-Path $ServiceDir "reports\day45_feature_manifest.json"
$ReportMd = Join-Path $ServiceDir "reports\day45_feature_report.md"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 45 Feature Engineering & Redis Store Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
try {
    # Gate 1: Run fast HTTP + Feature Engineering automated unit/integration tests
    Write-Host "`n[1/4] Running Day 43 + Day 45 FastAPI & Feature Parity tests..." -ForegroundColor Yellow
    & $PyCmd -m pytest tests/test_day43_app.py tests/test_day45_features.py
    if ($LASTEXITCODE -ne 0) {
        throw "pytest failed with exit code $LASTEXITCODE"
    }

    # Gate 2: Run full dataset parity + Redis velocity/geo-hop CLI report generator
    Write-Host "`n[2/4] Executing Day 45 Feature CLI (`python -m app.cli_features`)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_features
    if ($LASTEXITCODE -ne 0) {
        throw "cli_features exited with code $LASTEXITCODE"
    }

    # Gate 3: Parse exported JSON manifest programmatically to enforce mathematical gates
    Write-Host "`n[3/4] Auditing generated JSON & Markdown Day 45 feature artifacts..." -ForegroundColor Yellow
    if (-not (Test-Path $ManifestJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 45 artifacts missing under services/fraud-ml/reports/"
    }

    $manifest = Get-Content $ManifestJson -Raw | ConvertFrom-Json
    if (-not $manifest.offline_online_parity.parity_verified) {
        throw "Training-Serving Skew Parity Gate FAILED!"
    }
    if ($manifest.redis_feature_store_simulations.outage_fallback_scenario.fallback_used -ne $true) {
        throw "Graceful Degradation Fallback check failed!"
    }

    Write-Host ("  Verified Manifest : version={0}, sha256={1}..., features={2}, max_diff={3}, geo_hop={4}km" -f `
        $manifest.feature_store_version, `
        $manifest.schema_sha256.Substring(0, 12), `
        $manifest.kaggle_model_feature_order.Count, `
        $manifest.offline_online_parity.max_abs_diff, `
        $manifest.redis_feature_store_simulations.attack_burst_and_geohop.geo_hop_distance_km) -ForegroundColor Green

    # Gate 4: Print official Phase 4 milestone sign-off stamp
    Write-Host "`n[4/4] Outcome Gate Verification..." -ForegroundColor Yellow
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_45_FEATURES_VERIFIED ($($manifest.outcome_certified))" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    Pop-Location
}
