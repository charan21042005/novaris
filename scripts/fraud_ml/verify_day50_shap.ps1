# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 50: Exact SHAP Explainability)
# FILE: scripts/fraud_ml/verify_day50_shap.ps1
# PURPOSE: End-to-End CI Gate for Day 50 TreeSHAP Parity, Live HTTP `/v1/score`
#          + `/v1/explain`, Notebook Health & `< 12 ms` Latency SLA Compliance
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 5 sequential verification stages cleanly from repository root:
#     [1/5] Run COMPLETE Phase 4 pytest suite (`tests/test_day43..test_day50_shap.py`)
#     [2/5] Run `python -m app.cli_shap --samples 500 --requests 200` (official parity)
#     [3/5] Boot live Uvicorn server (`onnx-runtime + TreeSHAP`), probe `/ready`,
#           `POST /v1/score`, & `POST /v1/explain` over real loopback TCP HTTP
#     [4/5] Audit all Phase 4 Jupyter notebooks (`0` cell execution errors)
#     [5/5] Confirm `< 12 ms` SLA + parity gates & emit `DAY_50_SHAP_EXPLAINABILITY_VERIFIED`
# ==============================================================================

$ErrorActionPreference = "Stop"

# Resolve paths cleanly from `scripts/fraud_ml/` -> repo root -> `services/fraud-ml/`
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day50_shap_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day50_shap_report.md"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 50 Exact SHAP Explainability Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
$uvicornProc = $null
try {
    # [1/5] Run full Days 43-50 automated pytest regression suite
    Write-Host "`n[1/5] Running COMPLETE Phase 4 pytest suite (Days 43-50)..." -ForegroundColor Yellow
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) {
        throw "Phase 4 pytest suite failed with exit code $LASTEXITCODE"
    }

    # [2/5] Execute offline/online SHAP certifier & generate reports
    Write-Host "`n[2/5] Running Day 50 SHAP Parity & Global Importance Certifier (cli_shap)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_shap --samples 500 --requests 200
    if ($LASTEXITCODE -ne 0) {
        throw "python -m app.cli_shap failed with exit code $LASTEXITCODE"
    }
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 50 reports missing under services/fraud-ml/reports/"
    }

    # [3/5] Boot real live Uvicorn worker & hit HTTP `/ready`, `/v1/score`, `/v1/explain` over TCP
    Write-Host "`n[3/5] Booting live Uvicorn server (ONNX + TreeSHAP) on $BaseUrl ..." -ForegroundColor Yellow
    $uvicornArgs = @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "$Port", "--log-level", "warning")
    $uvicornProc = Start-Process -FilePath $PyCmd -ArgumentList $uvicornArgs -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden

    $readyOk = $false
    for ($i = 0; $i -lt 45; $i++) {
        Start-Sleep -Milliseconds 300
        try {
            $readyResp = Invoke-RestMethod -Uri "$BaseUrl/ready" -Method Get -TimeoutSec 2
            if ($readyResp.ready -and $readyResp.onnx_loaded -and $readyResp.shap_loaded) {
                $readyOk = $true
                break
            }
        } catch {
            # Wait cleanly for C++ ORT + Numba TreeSHAP JIT warmup before HTTP 200
        }
    }
    if (-not $readyOk) {
        throw "Uvicorn ONNX+SHAP server failed readiness probe at $BaseUrl/ready"
    }
    Write-Host ("  GET /ready -> onnx_loaded={0}, shap_loaded={1}, sha256={2}..." -f `
        $readyResp.onnx_loaded, $readyResp.shap_loaded, $readyResp.onnx_sha256_prefix) -ForegroundColor Green

    $scoreBody = @{
        transaction_id = "day50-live-tcp-smoke"
        account_id = "acct-live-ci"
        amount_cents = 150000
        velocity_5m = 8
        velocity_1h = 15
        device_trust = "untrusted"
        ip_latitude = 35.6762
        ip_longitude = 139.6503
    } | ConvertTo-Json
    $liveScore = Invoke-RestMethod -Uri "$BaseUrl/v1/score" -Method Post -ContentType "application/json" -Body $scoreBody -TimeoutSec 5
    if (-not $liveScore.explanation_factors -or $liveScore.explanation_factors.Count -lt 1) {
        throw "Live HTTP POST /v1/score did not return populated explanation_factors!"
    }
    Write-Host ("  POST /v1/score   -> risk={0}% decision={1} | top1={2} ({3:N2} pp) | shap_ms={4}" -f `
        $liveScore.risk_score, $liveScore.decision, $liveScore.explanation_factors[0].feature, `
        $liveScore.explanation_factors[0].probability_delta_pct, $liveScore.explanation_ms) -ForegroundColor Green

    $explainBody = @{
        payload = @{
            transaction_id = "day50-live-explain-smoke"
            account_id = "acct-live-ci"
            amount_cents = 150000
            velocity_5m = 8
            device_trust = "untrusted"
        }
        top_k = 7
    } | ConvertTo-Json -Depth 4
    $liveExplain = Invoke-RestMethod -Uri "$BaseUrl/v1/explain" -Method Post -ContentType "application/json" -Body $explainBody -TimeoutSec 5
    $shapPropCount = @($liveExplain.all_shap_values.PSObject.Properties).Count
    $topFactorCount = @($liveExplain.top_factors).Count
    if ($shapPropCount -ne 37 -or $topFactorCount -ne 7) {
        throw "Live HTTP POST /v1/explain expected 37 SHAP values & 7 top factors, got $shapPropCount / $topFactorCount!"
    }
    Write-Host ("  POST /v1/explain -> 37/37 features explained | top_k=7 | additivity_err={0}" -f `
        $liveExplain.shap_additivity_error) -ForegroundColor Green

    # [4/5] Verify all Jupyter notebooks execute cleanly with 0 error outputs
    Write-Host "`n[4/5] Auditing all Phase 4 Jupyter notebooks (0 cell errors)..." -ForegroundColor Yellow
    & $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
    if ($LASTEXITCODE -ne 0) {
        throw "Notebook integrity audit failed!"
    }

    # [5/5] Final JSON metrics assertion & SLA banner
    Write-Host "`n[5/5] Final Day 50 Outcome & SLA Audit..." -ForegroundColor Yellow
    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.all_passed) {
        throw "day50_shap_metrics.json reported all_passed=false!"
    }
    Write-Host ("  Parity Gate  : max_diff_vs_shap={0} (<= 1e-5) | max_add_err={1}" -f `
        $metrics.max_diff_vs_shap_tree_explainer, $metrics.max_additivity_error) -ForegroundColor Green
    Write-Host ("  Latency SLA  : Server E2E Mean={0}ms | Server E2E P99={1}ms (< 12.0ms) | Compliance={2}%" -f `
        $metrics.http_serving_metrics.server_e2e_mean_ms, `
        $metrics.http_serving_metrics.server_e2e_p99_ms, `
        ($metrics.http_serving_metrics.sla_compliance_rate * 100)) -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_50_SHAP_EXPLAINABILITY_VERIFIED (Every score has explainable factors.)" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
