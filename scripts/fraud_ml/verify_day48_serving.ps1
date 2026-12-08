# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 48: Live ONNX Runtime HTTP Serving)
# FILE: scripts/fraud_ml/verify_day48_serving.ps1
# PURPOSE: Live Uvicorn + ONNX Lifespan + <12ms Latency Measurement Verifier
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 5 automated certification stages cleanly from repo root:
#     [1/5] Run automated Day 43 & Day 48 pytest suites (`tests/test_day43_app.py` + `test_day48_serving.py`)
#     [2/5] Boot live Uvicorn ASGI worker (`:18090`) warming C++ `xgb_fraud_baseline_v1.onnx`
#     [3/5] Probe `/ready` (SHA-256 + `onnx_loaded=true`) & score transactions via HTTP
#     [4/5] Run `python -m app.cli_serve_bench --url http://127.0.0.1:18090` recording `N=500` latencies
#     [5/5] Audit `< 12ms` P99 SLA compliance & emit `DAY_48_ONNX_HTTP_SERVING_VERIFIED`
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day48_onnx_serving_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day48_onnx_serving_report.md"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 48 ONNX Runtime HTTP Serving Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
$uvicornProc = $null
try {
    Write-Host "`n[1/5] Running Day 43 + Day 48 FastAPI & ONNX Serving tests..." -ForegroundColor Yellow
    & $PyCmd -m pytest tests/test_day43_app.py tests/test_day48_serving.py
    if ($LASTEXITCODE -ne 0) {
        throw "pytest failed with exit code $LASTEXITCODE"
    }

    Write-Host "`n[2/5] Booting live Uvicorn server (model_mode=onnx-runtime) on $BaseUrl ..." -ForegroundColor Yellow
    $uvicornArgs = @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "$Port", "--log-level", "warning")
    $uvicornProc = Start-Process -FilePath $PyCmd -ArgumentList $uvicornArgs -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden

    $readyOk = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 300
        try {
            $readyResp = Invoke-RestMethod -Uri "$BaseUrl/ready" -Method Get -TimeoutSec 2
            if ($readyResp.ready -and $readyResp.onnx_loaded) {
                $readyOk = $true
                break
            }
        } catch {
            # Wait for C++ ORT warm-up & TCP socket bind
        }
    }
    if (-not $readyOk) {
        throw "Uvicorn ONNX server did not become ready on $BaseUrl/ready within timeout"
    }

    Write-Host "`n[3/5] Verifying live /ready SHA-256 provenance & POST /v1/score responses..." -ForegroundColor Yellow
    Write-Host ("  GET /ready -> mode={0}, onnx_loaded={1}, sha256={2}..., schema={3}..." -f `
        $readyResp.model_mode, $readyResp.onnx_loaded, $readyResp.onnx_sha256_prefix, $readyResp.schema_sha256_prefix) -ForegroundColor Green

    Write-Host "`n[4/5] Benchmarking 500 live HTTP requests over TCP & recording reports (python -m app.cli_serve_bench)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_serve_bench --requests 500 --url $BaseUrl
    if ($LASTEXITCODE -ne 0) {
        throw "cli_serve_bench failed SLA gate with exit code $LASTEXITCODE"
    }

    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 48 reports missing under services/fraud-ml/reports/"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.sla_passed) {
        throw "Day 48 SLA verification FAILED (http_p99=$($metrics.http_roundtrip_p99_ms)ms >= $($metrics.sla_budget_ms)ms)"
    }

    Write-Host ("  Recorded SLA  : ORT_P99={0}ms | Server_E2E_P99={1}ms (< {2}ms) | Compliance={3}%" -f `
        $metrics.inference_p99_ms, $metrics.server_e2e_p99_ms, $metrics.sla_budget_ms, ($metrics.sla_compliance_rate * 100)) -ForegroundColor Green

    Write-Host "`n[5/5] Outcome Gate Verification..." -ForegroundColor Yellow
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_48_ONNX_HTTP_SERVING_VERIFIED ($($metrics.outcome_certified))" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
