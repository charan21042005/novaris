# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 44: Dataset & Production EDA)
# FILE: scripts/fraud_ml/verify_day44_eda.ps1
# PURPOSE: End-to-End Day 44 Pytest + Live EDA Report Generation Verifier
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$ReportJson = Join-Path $ServiceDir "reports\day44_eda_summary.json"
$ReportMd = Join-Path $ServiceDir "reports\day44_eda_report.md"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 44 Dataset & Class Imbalance EDA Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
try {
    Write-Host "`n[1/4] Running full fraud-ml pytest suite (Days 43 + 44)..." -ForegroundColor Yellow
    & $PyCmd -m pytest
    if ($LASTEXITCODE -ne 0) {
        throw "pytest failed with exit code $LASTEXITCODE"
    }

    Write-Host "`n[2/4] Executing Day 44 production EDA CLI (`python -m app.cli_eda`)..." -ForegroundColor Yellow
    $LocalCsv = Join-Path $ServiceDir "data\creditcard.csv"
    if ($env:NOVARIS_FRAUD_DATASET_PATH -and (Test-Path $env:NOVARIS_FRAUD_DATASET_PATH)) {
        Write-Host "  Detected live Kaggle CSV via NOVARIS_FRAUD_DATASET_PATH: $($env:NOVARIS_FRAUD_DATASET_PATH)" -ForegroundColor Green
    } elseif (Test-Path $LocalCsv) {
        Write-Host "  Detected genuine Kaggle CSV dataset: $LocalCsv" -ForegroundColor Green
    }
    & $PyCmd -m app.cli_eda
    if ($LASTEXITCODE -ne 0) {
        throw "cli_eda exited with code $LASTEXITCODE"
    }

    Write-Host "`n[3/4] Auditing generated JSON & Markdown EDA documentation artifacts..." -ForegroundColor Yellow
    if (-not (Test-Path $ReportJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 44 artifacts missing under services/fraud-ml/reports/"
    }

    $summary = Get-Content $ReportJson -Raw | ConvertFrom-Json
    if (-not $summary.imbalance.is_severely_imbalanced_under_1pct) {
        throw "Fraud prevalence check failed: expected < 1% imbalance!"
    }
    if (-not $summary.accuracy_paradox.accuracy_paradox_confirmed) {
        throw "Accuracy Paradox proof gate failed!"
    }

    Write-Host ("  Verified JSON : source={0}, rows={1}, fraud_pct={2}%, pr_auc_lr={3}" -f `
        $summary.imbalance.dataset_source, `
        $summary.imbalance.total_rows, `
        $summary.imbalance.fraud_pct, `
        $summary.accuracy_paradox.balanced_logistic_baseline.pr_auc) -ForegroundColor Green

    Write-Host "`n[4/4] Outcome Gate Verification..." -ForegroundColor Yellow
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_44_EDA_AND_IMBALANCE_VERIFIED ($($summary.outcome_certified))" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    Pop-Location
}
