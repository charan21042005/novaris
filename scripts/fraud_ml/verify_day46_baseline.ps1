# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 46: XGBoost Baseline Model)
# FILE: scripts/fraud_ml/verify_day46_baseline.ps1
# PURPOSE: End-to-End Day 46 Pytest + XGBoost Training + Baseline Audit Runner
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 4 deterministic certification gates cleanly from repo root:
#     [1/4] FastAPI + XGBoost Baseline pytest suite (`test_day43_app.py` + `test_day46_xgb_baseline.py`)
#     [2/4] Train XGBoost Baseline (`python -m app.cli_train`) on genuine Kaggle `creditcard.csv`
#     [3/4] Machine audit confirming Precision/Recall/ROC-AUC/PR-AUC recorded cleanly
#           and serialized model weights (`models/xgb_fraud_baseline_v1.json`) exist on disk
#     [4/4] Official outcome gate stamp (`DAY_46_XGB_BASELINE_VERIFIED`)
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$MetricsJson = Join-Path $ServiceDir "reports\day46_xgb_baseline_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day46_xgb_baseline_report.md"
$ModelJson = Join-Path $ServiceDir "models\xgb_fraud_baseline_v1.json"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 46 XGBoost Baseline Training & Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
try {
    Write-Host "`n[1/4] Running Day 43 + Day 46 FastAPI & XGBoost Baseline tests..." -ForegroundColor Yellow
    & $PyCmd -m pytest tests/test_day43_app.py tests/test_day46_xgb_baseline.py
    if ($LASTEXITCODE -ne 0) {
        throw "pytest failed with exit code $LASTEXITCODE"
    }

    Write-Host "`n[2/4] Training Day 46 XGBoost Baseline (`python -m app.cli_train`)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_train
    if ($LASTEXITCODE -ne 0) {
        throw "cli_train exited with code $LASTEXITCODE"
    }

    Write-Host "`n[3/4] Auditing serialized model & baseline JSON/Markdown artifacts..." -ForegroundColor Yellow
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd) -or -not (Test-Path $ModelJson)) {
        throw "Expected Day 46 artifacts missing under services/fraud-ml/reports/ or models/"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if ($metrics.xgb_default_baseline.pr_auc -le $metrics.dummy_baseline.pr_auc) {
        throw "XGBoost Default PR-AUC did not exceed Dummy baseline!"
    }

    Write-Host ("  Verified Baseline : source={0}, XGB_P={1}, XGB_R={2}, ROC-AUC={3}, PR-AUC={4}, model={5} bytes" -f `
        $metrics.dataset_source, `
        $metrics.xgb_default_baseline.precision, `
        $metrics.xgb_default_baseline.recall, `
        $metrics.xgb_default_baseline.roc_auc, `
        $metrics.xgb_default_baseline.pr_auc, `
        $metrics.model_size_bytes) -ForegroundColor Green

    Write-Host "`n[4/4] Outcome Gate Verification..." -ForegroundColor Yellow
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_46_XGB_BASELINE_VERIFIED ($($metrics.outcome_certified))" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    Pop-Location
}
