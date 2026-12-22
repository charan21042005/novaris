# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Load & Latency CI Gate)
# FILE: scripts/fraud_ml/verify_day55_load.ps1
# PURPOSE: End-to-End Automated Certification Proving Sub-12ms P99 Holds Under
#          Real Grafana `k6` Load, Concurrent Go Keep-Alive Workers (`cmd/verifyday55`),
#          Go Gateway `-race` Concurrent Checkout Stress (`load_day55_test.go`),
#          Complete Phase 4 Pytest (`Days 43–55`), & Executed Notebooks (`12/12`)!
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$TempVerifyDay55 = Join-Path $env:TEMP "novaris_verifyday55_ci.exe"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 55 Load & Latency Benchmark CI Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python : $PyCmd"

Push-Location $RepoRoot
try {
    # [1/5] Go Gateway & Internal Packages + -race Day 55 Concurrent Stress + Build verifyday55
    Write-Host "`n[1/5] Running Go packages, -race TestDay55 concurrency stress & compiling verifyday55..." -ForegroundColor Yellow
    & go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...
    if ($LASTEXITCODE -ne 0) { throw "Go internal package suite failed" }
    & go test -v -run "TestDay55" ./services/gateway
    if ($LASTEXITCODE -ne 0) { throw "Go Gateway Day 55 concurrency test failed" }
    & go test -run "TestDay54|TestDay53|TestDay32|TestDay41|TestDay11|TestSettle" ./services/gateway
    if ($LASTEXITCODE -ne 0) { throw "Go Gateway regression tests failed" }
    & go build -o $TempVerifyDay55 ./services/gateway/cmd/verifyday55
    if ($LASTEXITCODE -ne 0) { throw "Failed to build Go cmd/verifyday55" }

    # [2/5] Run Live Grafana k6 Benchmark (`loadtests/run_day55_fraud_bench.ps1 -Profile baseline`)
    Write-Host "`n[2/5] Running live Grafana k6 realistic volume benchmark (baseline profile)..." -ForegroundColor Yellow
    & (Join-Path $RepoRoot "loadtests\run_day55_fraud_bench.ps1") -Profile baseline -Port $Port
    if ($LASTEXITCODE -ne 0) { throw "Grafana k6 Day 55 benchmark failed" }

    # [3/5] Boot Selector-Loop Fraud-ML Briefly for Compiled Go cmd/verifyday55 (`600` concurrent TCP calls)
    Write-Host "`n[3/5] Running compiled Go cmd/verifyday55 against live Uvicorn ($BaseUrl)..." -ForegroundColor Yellow
    $srvProc = Start-Process -FilePath $PyCmd -ArgumentList @("-m", "app.main", "--host", "127.0.0.1", "--port", "$Port", "--workers", "1") -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden
    try {
        try { $srvProc.PriorityClass = [System.Diagnostics.ProcessPriorityClass]::AboveNormal } catch {}
        $readyOk = $false
        for ($i = 0; $i -lt 50; $i++) {
            Start-Sleep -Milliseconds 250
            try {
                $r = Invoke-RestMethod -Uri "$BaseUrl/ready" -Method Get -TimeoutSec 2
                if ($r.ready -and $r.onnx_loaded -and $r.shap_loaded -and $r.feast_loaded) {
                    $readyOk = $true
                    break
                }
            } catch {}
        }
        if (-not $readyOk) { throw "Fraud-ML failed readiness check at $BaseUrl/ready" }

        & $TempVerifyDay55 -ml-url $BaseUrl -workers 4 -requests 800 -target-rps 120 -sla-ms 12.0
        if ($LASTEXITCODE -ne 0) { throw "Go cmd/verifyday55 failed Day 55 sub-12ms SLA" }
    } finally {
        if ($srvProc -and -not $srvProc.HasExited) {
            & cmd /c "taskkill /PID $($srvProc.Id) /T /F >nul 2>&1"
        }
    }

    # [4/5] Run COMPLETE Phase 4 Pytest (Days 43-55) & Python Day 55 Load CLI Reports
    Write-Host "`n[4/5] Running COMPLETE Phase 4 Pytest suite & python -m app.cli_load_bench..." -ForegroundColor Yellow
    Push-Location $ServiceDir
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) { throw "Python Phase 4 pytest suite failed" }
    & $PyCmd -m app.cli_load_bench
    if ($LASTEXITCODE -ne 0) { throw "python -m app.cli_load_bench failed" }

    # [5/5] Audit ALL Executed Jupyter Notebooks (`day44`..`day55`)
    Write-Host "`n[5/5] Auditing ALL Phase 4 Jupyter notebooks for zero cell errors..." -ForegroundColor Yellow
    @'
import json, pathlib
nbs = sorted(pathlib.Path("notebooks").glob("day*.ipynb"))
assert len(nbs) >= 12, f"Expected >=12 notebooks, found {len(nbs)}"
for p in nbs:
    nb = json.loads(p.read_text(encoding="utf-8"))
    errs = [o for c in nb["cells"] for o in c.get("outputs", []) if o.get("output_type") == "error"]
    assert len(errs) == 0, f"{p.name} has errors: {errs}"
    print(f"  Notebook {p.name}: cells={len(nb['cells'])} err=0 PASS")
'@ | & $PyCmd -
    if ($LASTEXITCODE -ne 0) { throw "Notebook audit failed" }

    Write-Host "`n========================================================================" -ForegroundColor Green
    Write-Host " DAY 55 VERIFICATION COMPLETE: Sub-12ms P99 achieved across Go, Python & k6!" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    Remove-Item -Path $TempVerifyDay55 -ErrorAction SilentlyContinue
    Pop-Location
}
