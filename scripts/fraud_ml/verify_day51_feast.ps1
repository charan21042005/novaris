# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Store Verification)
# FILE: scripts/fraud_ml/verify_day51_feast.ps1
# PURPOSE: End-to-End CI Gate for Day 51 Feast Feature Store Setup, Zero
#          Train/Serve Skew Proof, Live HTTP `/v1/feast/*` + `/v1/score`,
#          Notebook Health & Strict `< 12 ms` Latency SLA Compliance
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 5 sequential verification stages cleanly from repository root:
#     [1/5] Run COMPLETE Phase 4 pytest suite (`tests/test_day43..test_day51_feast.py`)
#     [2/5] Run `python -m app.cli_feast` (`D51-REPO-01 .. D51-HTTP-04` parity audit)
#     [3/5] Boot live Uvicorn server (`onnx-runtime + TreeSHAP + Feast`), probe
#           `/ready`, `/v1/feast/status`, `/v1/feast/online-features`, & `/v1/score`
#           over real loopback TCP HTTP (`tx-kaggle-row0` & `tx-kaggle-fraud541`)
#     [4/5] Audit all Phase 4 Jupyter notebooks (`0` cell execution errors)
#     [5/5] Confirm `< 12 ms` SLA + `0.0` skew gates & print verified status banner
# ==============================================================================

$ErrorActionPreference = "Stop"

# Resolve paths cleanly from `scripts/fraud_ml/` -> repo root -> `services/fraud-ml/`
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day51_feast_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day51_feast_report.md"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 51 Feast Feature Store Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
$uvicornProc = $null
try {
    # [1/5] Run full Days 43-51 automated pytest regression suite
    Write-Host "`n[1/5] Running COMPLETE Phase 4 pytest suite (Days 43-51)..." -ForegroundColor Yellow
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) {
        throw "Phase 4 pytest suite failed with exit code $LASTEXITCODE"
    }

    # [2/5] Execute offline/online Feast parity certifier & refresh reports/
    Write-Host "`n[2/5] Running Day 51 Feast Train/Serve Zero-Skew Certifier (cli_feast)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_feast --samples 300 --requests 100
    if ($LASTEXITCODE -ne 0) {
        throw "python -m app.cli_feast failed with exit code $LASTEXITCODE"
    }
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 51 reports missing under services/fraud-ml/reports/"
    }

    # [3/5] Boot real live Uvicorn server & hit HTTP `/ready`, `/v1/feast/*`, & `/v1/score` over TCP
    Write-Host "`n[3/5] Booting live Uvicorn server (ONNX + TreeSHAP + Feast) on $BaseUrl ..." -ForegroundColor Yellow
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
            # Wait cleanly for C++ ORT + Numba TreeSHAP + Feast SQLite warmup before HTTP 200
        }
    }
    if (-not $readyOk) {
        throw "Uvicorn ONNX+SHAP+Feast server failed readiness probe at $BaseUrl/ready"
    }
    Write-Host ("  GET /ready              -> onnx={0}, shap={1}, feast={2}" -f `
        $readyResp.onnx_loaded, $readyResp.shap_loaded, $readyResp.feast_loaded) -ForegroundColor Green

    $feastStatus = Invoke-RestMethod -Uri "$BaseUrl/v1/feast/status" -Method Get -TimeoutSec 3
    if ($feastStatus.feast_project -ne "novaris_fraud") {
        throw "Unexpected Feast project name: $($feastStatus.feast_project)"
    }
    Write-Host ("  GET /v1/feast/status    -> project={0} | offline={1} | online={2}" -f `
        $feastStatus.feast_project, $feastStatus.offline_store_type, $feastStatus.online_store_type) -ForegroundColor Green

    $lookupBody = @{
        transaction_id = "tx-kaggle-fraud541"
        payer_id = "acct-impossible-travel"
        time_seconds = 406.0
        amount_dollars = 0.0
    } | ConvertTo-Json
    $liveLookup = Invoke-RestMethod -Uri "$BaseUrl/v1/feast/online-features" -Method Post -ContentType "application/json" -Body $lookupBody -TimeoutSec 5
    if (-not $liveLookup.found_in_kaggle_online_store -or -not $liveLookup.found_in_payer_online_store) {
        throw "Live POST /v1/feast/online-features missed seeded entities!"
    }
    Write-Host ("  POST /v1/feast/online-features -> 37D + 12D Payer + 7D UDF found | feast_lookup_ms={0}" -f `
        $liveLookup.feast_lookup_ms) -ForegroundColor Green

    $fraudBody = @{
        transaction_id = "tx-kaggle-fraud541"
        account_id = "acct-impossible-travel"
        amount_cents = 1
        use_feast_online = $true
    } | ConvertTo-Json
    $liveScore = Invoke-RestMethod -Uri "$BaseUrl/v1/score" -Method Post -ContentType "application/json" -Body $fraudBody -TimeoutSec 5
    if ($liveScore.decision -ne "DECLINED" -or $liveScore.risk_score -lt 95.0) {
        throw "Live Feast-hydrated score unexpected: decision=$($liveScore.decision) risk=$($liveScore.risk_score)"
    }
    Write-Host ("  POST /v1/score (Feast)  -> decision={0} risk={1}% | top1={2} | ort_ms={3}" -f `
        $liveScore.decision, $liveScore.risk_score, $liveScore.explanation_factors[0].feature, $liveScore.inference_ms) -ForegroundColor Green

    # [4/5] Audit all Phase 4 Jupyter notebooks cleanly (`0` cell errors)
    Write-Host "`n[4/5] Auditing all Phase 4 Jupyter notebooks (0 cell errors)..." -ForegroundColor Yellow
    & $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
    if ($LASTEXITCODE -ne 0) {
        throw "Notebook integrity audit failed!"
    }

    # [5/5] Final JSON metrics assertion & SLA banner
    Write-Host "`n[5/5] Final Day 51 Zero-Skew & SLA Audit..." -ForegroundColor Yellow
    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.all_passed) {
        throw "day51_feast_metrics.json reported all_passed=false!"
    }
    Write-Host ("  Zero-Skew Gate : 37D={0} | 12D={1} | OnDemandUDF={2} | Flips={3}" -f `
        $metrics.consistency_audit.max_skew_37d_train_vs_serve, `
        $metrics.consistency_audit.max_skew_12d_payer_vs_serve, `
        $metrics.consistency_audit.max_skew_ondemand_udf, `
        $metrics.consistency_audit.decision_flips_train_vs_serve) -ForegroundColor Green
    Write-Host ("  Latency SLA    : Server E2E Mean={0}ms | Server E2E P99={1}ms (< 12.0ms) | Compliance={2}%" -f `
        $metrics.http_serving_metrics.server_e2e_mean_ms, `
        $metrics.http_serving_metrics.server_e2e_p99_ms, `
        ($metrics.http_serving_metrics.sla_compliance_rate * 100)) -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_51_FEAST_FEATURE_STORE_VERIFIED (Same features used in train & serve.)" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
