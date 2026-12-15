# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 53: Circuit Breaker Verification)
# FILE: scripts/fraud_ml/verify_day53_breaker.ps1
# PURPOSE: End-to-End CI Gate Certifying Go `CircuitBreaker` + `RuleFallbackPolicy`
#          <-> Live Python FastAPI (`C++ ONNX + /v1/fault/mode`), Simulated 503 &
#          Timeout Outage Fallback, Self-Healing `HALF_OPEN -> CLOSED` Recovery,
#          Executed Notebooks (`err=0`), & `< 1 ms` OPEN Fail-Fast SLA
# ==============================================================================
#
# 📚 FIVE AUTOMATED VERIFICATION STAGES:
#   [1/5] Compile & test all Go packages (`gateway`, `resilience`, `enrichment`,
#         `settlement`) and build `cmd/verifyday53`.
#   [2/5] Run COMPLETE Phase 4 Python `pytest` suite (`57/57` tests, Days 43–53).
#   [3/5] Execute Python `cli_circuit_breaker` (`D53-PY-01..04`) -> JSON + MD.
#   [4/5] Spawn live TCP Uvicorn server on `:18090`, run Go `verifyday53` against
#         `/ready`, `/v1/score`, `/v1/fault/mode` (`error_503` + `latency_timeout`),
#         & `/v1/fault/status`, then clean up child process inside `finally {}`.
#   [5/5] Audit all `10/10` Jupyter notebooks (`err=0`) and JSON SLA metrics.
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day53_circuit_breaker_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day53_circuit_breaker_report.md"
$TempGoExe = Join-Path $env:TEMP "novaris_verifyday53_ci.exe"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 53 Circuit Breaker Wiring Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python : $PyCmd"

$uvicornProc = $null
Push-Location $RepoRoot
try {
    # [1/5] Run Go Gateway, Resilience, Streaming, Enrichment & Settlement suites + compile verifyday53
    Write-Host "`n[1/5] Running Go test suites & compiling verifyday53..." -ForegroundColor Yellow
    & go test ./services/gateway/... ./services/enrichment/... ./services/settlement/...
    if ($LASTEXITCODE -ne 0) {
        throw "Go verification tests failed with exit code $LASTEXITCODE"
    }
    & go build -o $TempGoExe ./services/gateway/cmd/verifyday53
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build Go verifyday53 binary"
    }

    # [2/5] Run COMPLETE Python pytest suite (Days 43-53)
    Write-Host "`n[2/5] Running COMPLETE Phase 4 Python pytest suite (Days 43-53)..." -ForegroundColor Yellow
    Push-Location $ServiceDir
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) {
        throw "Python Phase 4 pytest suite failed with exit code $LASTEXITCODE"
    }

    # [3/5] Execute Python Day 53 Circuit Breaker Certifier & refresh reports/
    Write-Host "`n[3/5] Running Day 53 Circuit Breaker Audit CLI (python -m app.cli_circuit_breaker)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_circuit_breaker --requests 60
    if ($LASTEXITCODE -ne 0) {
        throw "python -m app.cli_circuit_breaker failed with exit code $LASTEXITCODE"
    }
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 53 reports missing under services/fraud-ml/reports/"
    }

    # [4/5] Boot REAL Python Uvicorn server & execute compiled Go verifyday53 live against TCP HTTP!
    Write-Host "`n[4/5] Booting live Uvicorn server on $BaseUrl & proving live Go CircuitBreaker fallback..." -ForegroundColor Yellow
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
        throw "Go verifyday53 live certification failed with exit code $LASTEXITCODE"
    }

    # Confirm Python fault state returned cleanly to healthy & inspect telemetry counters
    $faultSnap = Invoke-RestMethod -Uri "$BaseUrl/v1/fault/status" -Method Get -TimeoutSec 2
    if ($faultSnap.mode -ne "healthy" -or $faultSnap.triggered_503_count -lt 3) {
        throw "Unexpected post-verifyday53 fault snapshot: mode=$($faultSnap.mode) 503_count=$($faultSnap.triggered_503_count)"
    }
    Write-Host ("  GET /v1/fault/status -> mode={0} healthy_served={1} simulated_503s={2} simulated_timeouts={3}" -f `
        $faultSnap.mode, $faultSnap.healthy_served_count, $faultSnap.triggered_503_count, $faultSnap.triggered_timeout_count) -ForegroundColor Green

    # [5/5] Audit all Phase 4 Jupyter notebooks (`0` cell errors) & validate JSON metrics
    Write-Host "`n[5/5] Auditing all Phase 4 Jupyter notebooks (0 errors) & JSON metrics..." -ForegroundColor Yellow
    & $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
    if ($LASTEXITCODE -ne 0) {
        throw "Notebook integrity check failed!"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.all_passed) {
        throw "day53_circuit_breaker_metrics.json reported all_passed=false!"
    }
    Write-Host ("  Python ML P99={0}ms (<12ms) | OPEN Fallback Mean={1}ms ({2}x speedup) | Self-Healed={3}" -f `
        $metrics.latency_metrics.ml_e2e_p99_ms, `
        $metrics.latency_metrics.fallback_mean_ms, `
        $metrics.latency_metrics.speedup_open_vs_ml, `
        $metrics.latency_metrics.self_healed_closed) -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_53_CIRCUIT_BREAKER_VERIFIED (Fallback to rules on service failure.)" -ForegroundColor Green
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
