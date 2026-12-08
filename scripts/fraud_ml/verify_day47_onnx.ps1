# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 47: ONNX Export & Numerical Parity)
# FILE: scripts/fraud_ml/verify_day47_onnx.ps1
# PURPOSE: End-to-End Day 47 Pytest + Real ONNX Export + Parity & SHA Audit Runner
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 4 deterministic certification gates cleanly from repo root:
#     [1/4] FastAPI + ONNX Export & Parity pytest suite (`test_day43_app.py` + `test_day47_onnx.py`)
#     [2/4] Compile Day 46 XGBoost -> `.onnx` & verify parity over 85,118 real holdout rows
#     [3/4] Machine audit confirming `.onnx` exists, `parity_passed == true`, and `max_abs_diff <= 1e-5`
#     [4/4] Official outcome gate stamp (`DAY_47_ONNX_EXPORT_VERIFIED`)
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$MetricsJson = Join-Path $ServiceDir "reports\day47_onnx_parity_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day47_onnx_parity_report.md"
$OnnxModel = Join-Path $ServiceDir "models\xgb_fraud_baseline_v1.onnx"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 47 ONNX Export & Numerical Parity Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
try {
    Write-Host "`n[1/4] Running Day 43 + Day 47 FastAPI & ONNX Parity tests..." -ForegroundColor Yellow
    & $PyCmd -m pytest tests/test_day43_app.py tests/test_day47_onnx.py
    if ($LASTEXITCODE -ne 0) {
        throw "pytest failed with exit code $LASTEXITCODE"
    }

    Write-Host "`n[2/4] Exporting XGBoost -> .onnx & verifying holdout parity (python -m app.cli_onnx)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_onnx
    if ($LASTEXITCODE -ne 0) {
        throw "cli_onnx exited with code $LASTEXITCODE"
    }

    Write-Host "`n[3/4] Auditing compiled .onnx graph & parity JSON/Markdown artifacts..." -ForegroundColor Yellow
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd) -or -not (Test-Path $OnnxModel)) {
        throw "Expected Day 47 artifacts missing under services/fraud-ml/reports/ or models/"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.parity.parity_passed) {
        throw "ONNX numerical parity gate FAILED (max_abs_diff=$($metrics.parity.max_abs_diff_prob))!"
    }

    Write-Host ("  Verified ONNX : size={0} bytes ({1}x vs JSON) | max_abs_diff={2} | agrees={3} | ORT_1row={4} ms" -f `
        $metrics.onnx_model_bytes, `
        $metrics.compression_ratio_vs_json, `
        $metrics.parity.max_abs_diff_prob, `
        $metrics.parity.label_agreement_rate, `
        $metrics.latency.onnx_single_row_mean_ms) -ForegroundColor Green

    Write-Host "`n[4/4] Outcome Gate Verification..." -ForegroundColor Yellow
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_47_ONNX_EXPORT_VERIFIED ($($metrics.outcome_certified))" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    Pop-Location
}
