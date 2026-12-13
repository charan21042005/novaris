# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: scripts/fraud_ml/verify_day49_week7.ps1
# PURPOSE: Master Week 7 Stability Gate (37/37 Pytest + 6-Stage CLI Audit + ADR-0017
#          + Jupyter Notebook Error Audit + Go Resilience Day 50 Readiness)
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Week 7 spanned six incremental engineering milestones (Days 43–48): FastAPI,
#   Kaggle EDA, Feast/Redis features, XGBoost baseline, `.onnx` export, and live
#   HTTP serving. This PowerShell CI gate proves ALL 6 layers + Go Day 50 readiness
#   remain healthy together BEFORE Week 8 distributed Circuit Breaker wiring begins:
#     [1/5] Run COMPLETE Phase 4 pytest suite (`37/37` tests across Days 43–49)
#     [2/5] Run 6-stage `cli_week7_audit` CLI exporting JSON + Markdown scorecards
#     [3/5] Verify `ADR-0017` exists + audit all 6 Jupyter notebooks (`0` errors)
#     [4/5] Run Go Phase 3 `internal/resilience` tests ahead of Day 50 bridge
#     [5/5] Print quantitative parity/SLA gates & `DAY_49_WEEK7_AUDIT_VERIFIED`
# ==============================================================================

# Halt immediately on any non-zero cmdlet error so partial regressions never pass silently.
$ErrorActionPreference = "Stop"

# Derive absolute repo root cleanly from this script's folder (`scripts/fraud_ml/` -> `../..`).
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$GatewayDir = Join-Path $RepoRoot "services\gateway"
# Prefer isolated `.venv` interpreter inside `services/fraud-ml/` when present.
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$AdrDoc = Join-Path $RepoRoot "docs\adr\0017-week7-fraud-ai-review-and-onnx-serving-readiness.md"
$MetricsJson = Join-Path $ServiceDir "reports\day49_week7_audit_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day49_week7_audit_report.md"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 49 Week 7 Buffer, Spaced Recall & Stability Gate" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
try {
    # [Gate 1/5] Execute every Phase 4 pytest file (Days 43-49 = 37 tests) cleanly.
    Write-Host "`n[1/5] Running COMPLETE Phase 4 Week 7 pytest suite (Days 43-49 = 37 tests)..." -ForegroundColor Yellow
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) {
        throw "Full Week 7 pytest suite failed with exit code $LASTEXITCODE"
    }

    # [Gate 2/5] Run unified 6-stage CLI auditor & confirm fresh report artifacts exist.
    Write-Host "`n[2/5] Running 6-Stage Week 7 Stability & ONNX Re-Run Audit (python -m app.cli_week7_audit)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_week7_audit --requests 150
    if ($LASTEXITCODE -ne 0) {
        throw "cli_week7_audit failed with exit code $LASTEXITCODE"
    }
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 49 audit reports missing under services/fraud-ml/reports/"
    }

    # [Gate 3/5] Verify ADR-0017 sign-off doc & ensure zero error cells across all 6 notebooks.
    Write-Host "`n[3/5] Verifying ADR-0017 (Week 7 Review) & Jupyter Notebooks (Days 44-49 = 0 errors)..." -ForegroundColor Yellow
    if (-not (Test-Path $AdrDoc)) {
        throw "Missing ADR-0017 document: $AdrDoc"
    }
    & $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks audited clean:', [(x[0], 'err=0') for x in errs])"
    if ($LASTEXITCODE -ne 0) {
        throw "Notebook integrity check failed with exit code $LASTEXITCODE"
    }

    # [Gate 4/5] Verify Go Phase 3 `ResilientFraudScorer` compiles & passes before Day 50 wiring.
    Write-Host "`n[4/5] Checking Go Phase 3 ResilientFraudScorer readiness ahead of Day 50 wiring..." -ForegroundColor Yellow
    if (Get-Command go -ErrorAction SilentlyContinue) {
        Push-Location $GatewayDir
        try {
            go test ./internal/resilience/...
            if ($LASTEXITCODE -ne 0) {
                throw "Go resilience package tests failed with exit code $LASTEXITCODE"
            }
        } finally {
            Pop-Location
        }
    } else {
        Write-Host "  (Skipping Go test check: go binary not found in PATH)" -ForegroundColor DarkGray
    }

    # [Gate 5/5] Parse persisted JSON audit scorecard & assert explicit all_passed Boolean.
    $audit = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $audit.all_passed) {
        throw "Day 49 Week 7 Audit reported incomplete stages ($($audit.passed_stages)/$($audit.total_stages))"
    }

    Write-Host "`n[5/5] Outcome Gate Verification..." -ForegroundColor Yellow
    Write-Host ("  Certified Schema : {0} ({1}...)" -f $audit.feature_store_version, $audit.schema_sha256.Substring(0, 16)) -ForegroundColor Green
    Write-Host ("  ONNX Parity Gate : max_diff={0} | flips@(0.5/0.7/0.9)=({1}/{2}/{3})" -f `
        $audit.xgb_vs_onnx_rerun.max_abs_diff_prob, `
        $audit.xgb_vs_onnx_rerun.flips_at_0_50, `
        $audit.xgb_vs_onnx_rerun.flips_at_0_70_review, `
        $audit.xgb_vs_onnx_rerun.flips_at_0_90_declined) -ForegroundColor Green
    Write-Host ("  Serving SLA Gate : ORT P99={0}ms | Server P99={1}ms (< {2}ms) | SLA={3}%" -f `
        $audit.serving_stability.inference_p99_ms, `
        $audit.serving_stability.e2e_p99_ms, `
        $audit.serving_stability.sla_budget_ms, `
        ($audit.serving_stability.sla_compliance_rate * 100)) -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_49_WEEK7_AUDIT_VERIFIED ($($audit.outcome_certified))" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    # Always restore original developer shell working directory even when errors occur.
    Pop-Location
}
