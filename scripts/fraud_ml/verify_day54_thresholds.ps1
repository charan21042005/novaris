# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 54: Threshold Calibration Verification)
# FILE: scripts/fraud_ml/verify_day54_thresholds.ps1
# PURPOSE: End-to-End CI Gate Certifying NOVARIS Blueprint `0-30 / 30-70 / 70-100`
#          Score Bands Across `scikit-learn` Precision-Recall Calibration, FastAPI
#          `/v1/thresholds/*` & `/v1/score` (`X-Score-Bands`), Go Gateway +
#          `cmd/verifyday54`, Executed Notebooks (`11/11`, `err=0`), & SQL Parity
# ==============================================================================
#
# 📚 FIVE AUTOMATED VERIFICATION STAGES:
#   [1/5] Compile & test all Go packages (`gateway`, `resilience`, `enrichment`,
#         `settlement`) and build `cmd/verifyday54`.
#   [2/5] Run COMPLETE Phase 4 Python `pytest` suite (`62/62` tests, Days 43–54).
#   [3/5] Execute Python `cli_thresholds` (`D54-CAL-01..04`) -> JSON + MD.
#   [4/5] Spawn live TCP Uvicorn server on `:18090`, run Go `verifyday54` against
#         `/v1/thresholds/spec`, `/v1/thresholds/evaluate`, `/v1/score`, `/v1/explain`,
#         & `migrations/002_fraud_and_features.sql`, then clean up child process.
#   [5/5] Audit all `11/11` Jupyter notebooks (`err=0`) and blueprint calibration KPIs.
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day54_threshold_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day54_threshold_report.md"
$TempGoExe = Join-Path $env:TEMP "novaris_verifyday54_ci.exe"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 54 Blueprint Threshold Calibration Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python : $PyCmd"

$uvicornProc = $null
Push-Location $RepoRoot
try {
    # [1/5] Run Go Gateway, Resilience, Streaming, Enrichment & Settlement suites + compile verifyday54
    Write-Host "`n[1/5] Running Go test suites & compiling verifyday54..." -ForegroundColor Yellow
    & go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...
    if ($LASTEXITCODE -ne 0) {
        throw "Go internal package verification tests failed with exit code $LASTEXITCODE"
    }
    & go test -run "TestDay54|TestDay53|TestDay32|TestDay41|TestDay11|TestSettle" ./services/gateway
    if ($LASTEXITCODE -ne 0) {
        throw "Go Gateway Day 54 integration tests failed with exit code $LASTEXITCODE"
    }
    & go build -o $TempGoExe ./services/gateway/cmd/verifyday54
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build Go verifyday54 binary"
    }

    # [2/5] Run COMPLETE Python pytest suite (Days 43-54)
    Write-Host "`n[2/5] Running COMPLETE Phase 4 Python pytest suite (Days 43-54)..." -ForegroundColor Yellow
    Push-Location $ServiceDir
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) {
        throw "Python Phase 4 pytest suite failed with exit code $LASTEXITCODE"
    }

    # [3/5] Execute Python Day 54 Threshold Calibration Certifier & refresh reports/
    Write-Host "`n[3/5] Running Day 54 Threshold Calibration CLI (python -m app.cli_thresholds)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_thresholds
    if ($LASTEXITCODE -ne 0) {
        throw "python -m app.cli_thresholds failed with exit code $LASTEXITCODE"
    }
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 54 reports missing under services/fraud-ml/reports/"
    }

    # [4/5] Boot REAL Python Uvicorn server & execute compiled Go verifyday54 live against TCP HTTP!
    Write-Host "`n[4/5] Booting live Uvicorn server on $BaseUrl & proving live Go <-> Python 0-30/30-70/70-100 bands..." -ForegroundColor Yellow
    $uvicornArgs = @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "$Port", "--log-level", "warning")
    $uvicornProc = Start-Process -FilePath $PyCmd -ArgumentList $uvicornArgs -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden

    $readyOk = $false
    for ($i = 0; $i -lt 50; $i++) {
        Start-Sleep -Milliseconds 300
        try {
            $readyResp = Invoke-RestMethod -Uri "$BaseUrl/ready" -Method Get -TimeoutSec 2
            if ($readyResp.ready -and $readyResp.onnx_loaded -and $readyResp.shap_loaded -and $readyResp.feast_loaded) {
                $readyOk = $true
                break
            }
        } catch {
            # Wait cleanly for ONNX + TreeSHAP + Feast startup warmup
        }
    }
    if (-not $readyOk) {
        throw "Uvicorn failed readiness probe at $BaseUrl/ready"
    }
    Write-Host ("  GET /ready -> onnx={0} shap={1} feast={2}" -f `
        $readyResp.onnx_loaded, $readyResp.shap_loaded, $readyResp.feast_loaded) -ForegroundColor Green

    & $TempGoExe -ml-url $BaseUrl
    if ($LASTEXITCODE -ne 0) {
        throw "Go verifyday54 live certification failed with exit code $LASTEXITCODE"
    }

    $specResp = Invoke-RestMethod -Uri "$BaseUrl/v1/thresholds/spec" -Method Get -TimeoutSec 2
    if (-not $specResp.matches_blueprint_0_30_70_100) {
        throw "GET /v1/thresholds/spec returned matches_blueprint_0_30_70_100=false!"
    }
    Write-Host ("  GET /v1/thresholds/spec -> spec={0} approve_upper={1} decline_lower={2}" -f `
        $specResp.spec_id, $specResp.approve_upper_threshold, $specResp.decline_lower_threshold) -ForegroundColor Green

    # [5/5] Audit all Phase 4 Jupyter notebooks (`0` cell errors) & validate JSON metrics
    Write-Host "`n[5/5] Auditing all Phase 4 Jupyter notebooks (0 errors) & JSON metrics..." -ForegroundColor Yellow
    & $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
    if ($LASTEXITCODE -ne 0) {
        throw "Notebook integrity check failed!"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    $cal = $metrics.calibration
    $tp = $cal.three_band_partition
    if (-not $metrics.all_passed -or -not $cal.matches_blueprint_0_30_70_100) {
        throw "day54_threshold_metrics.json failed certification!"
    }
    Write-Host ("  Holdout PR-AUC={0} | Max-F1 Cut={1} (F1={2}) | 0-30 CLEARED={3} | 30-70 REVIEW={4} | 70-100 DECLINED={5} | Flips@30={6} @70={7}" -f `
        [math]::Round($cal.onnx_pr_auc, 6), `
        [math]::Round($cal.max_f1_threshold_prob * 100.0, 2), `
        [math]::Round($cal.max_f1_score, 4), `
        $tp.approve_count, `
        $tp.review_count, `
        $tp.decline_count, `
        $cal.xgb_vs_onnx_flips_at_30, `
        $cal.xgb_vs_onnx_flips_at_70) -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_54_THRESHOLDS_VERIFIED (Score bands tuned to blueprint spec.)" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -ErrorAction SilentlyContinue $TempGoExe
    while ((Get-Location).Path -ne $RepoRoot) {
        Pop-Location
    }
}
