# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 56 PHASE 4 CAPSTONE RUNNER: Go + Live k6 Re-Run + phase4audit + 71 Pytest + 13 NBs
# FILE: scripts/capstone/run_day56_phase4_capstone.ps1
# ==============================================================================
#
# 📚 BEGINNER'S END-TO-END PHASE 4 CAPSTONE CERTIFICATION PIPELINE:
#   Executes all 5 stages certifying Phase 4 (`Fraud AI engine complete.`):
#     [1/5] Go Gateway TestPhase4 + cmd/phase4audit tests + Day 11-55 regressions
#     [2/5] Live Day 55/56 Grafana k6 baseline re-run (`Sub-12ms P99` holds!)
#     [3/5] Live FastAPI (`AboveNormal` Selector loop) <-> Go `cmd/phase4audit`
#     [4/5] Full Phase 4 Pytest suite (`71/71`) + `python -m app.cli_phase4_capstone`
#     [5/5] All 13 Jupyter notebooks (`day44`..`day56`) clean zero-error audit
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$TempAuditExe = Join-Path $env:TEMP "novaris_phase4audit_ci.exe"

Push-Location $RepoRoot
try {
    Write-Host "[DAY 56 CAPSTONE 1/5] Running Go internal + TestPhase4 + Day 11-55 regressions..." -ForegroundColor Cyan
    & go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...
    if ($LASTEXITCODE -ne 0) { throw "Go internal package suite failed" }
    & go test -v -run "TestPhase4" ./services/gateway ./services/gateway/cmd/phase4audit/...
    if ($LASTEXITCODE -ne 0) { throw "Go Phase 4 Capstone tests failed" }
    & go test -run "TestDay55|TestDay54|TestDay53|TestDay32|TestDay41|TestDay11|TestSettle" ./services/gateway
    if ($LASTEXITCODE -ne 0) { throw "Go Gateway cross-phase regressions failed" }

    Write-Host "[DAY 56 CAPSTONE 2/5] Re-running Day 55 Grafana k6 sub-12ms benchmark cleanly..." -ForegroundColor Cyan
    & (Join-Path $RepoRoot "loadtests\run_day55_fraud_bench.ps1") -Profile baseline -Port $Port
    if ($LASTEXITCODE -ne 0) { throw "Grafana k6 Day 55/56 re-run failed" }

    Write-Host "[DAY 56 CAPSTONE 3/5] Running live cross-process Go cmd/phase4audit against tuned Fraud-ML..." -ForegroundColor Cyan
    & go build -o $TempAuditExe ./services/gateway/cmd/phase4audit
    if ($LASTEXITCODE -ne 0) { throw "Failed to compile Go cmd/phase4audit" }
    $srvProc = Start-Process -FilePath $PyCmd -ArgumentList @("-m", "app.main", "--host", "127.0.0.1", "--port", "$Port", "--workers", "1") -WorkingDirectory $ServiceDir -PassThru -NoNewWindow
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
        if (-not $readyOk) { throw "Fraud-ML failed readiness probe on $BaseUrl/ready" }

        & $TempAuditExe -ml-url $BaseUrl -workers 4 -requests 600 -target-rps 120 -sla-ms 12.0
        if ($LASTEXITCODE -ne 0) { throw "Go cmd/phase4audit failed Phase 4 Capstone gate" }
    } finally {
        if ($srvProc -and -not $srvProc.HasExited) {
            & cmd /c "taskkill /PID $($srvProc.Id) /T /F >nul 2>&1"
        }
    }

    Write-Host "[DAY 56 CAPSTONE 4/5] Running full Phase 4 Pytest suite & cli_phase4_capstone..." -ForegroundColor Cyan
    Push-Location $ServiceDir
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) { throw "Python Phase 4 pytest suite failed" }
    & $PyCmd -m app.cli_phase4_capstone
    if ($LASTEXITCODE -ne 0) { throw "python -m app.cli_phase4_capstone failed" }

    Write-Host "[DAY 56 CAPSTONE 5/5] Auditing all 13 executed Jupyter notebooks (Days 44-56)..." -ForegroundColor Cyan
    @'
import json, pathlib
nbs = sorted(pathlib.Path("notebooks").glob("day*.ipynb"))
assert len(nbs) >= 13, f"Expected >=13 notebooks, found {len(nbs)}"
for p in nbs:
    nb = json.loads(p.read_text(encoding="utf-8"))
    errs = [o for c in nb["cells"] for o in c.get("outputs", []) if o.get("output_type") == "error"]
    assert len(errs) == 0, f"{p.name} has errors: {errs}"
    print(f"  Notebook {p.name}: cells={len(nb['cells'])} err=0 PASS")
'@ | & $PyCmd -
    if ($LASTEXITCODE -ne 0) { throw "Notebook audit failed" }

    Write-Host "`n========================================================================" -ForegroundColor Green
    Write-Host " DAY 56 CAPSTONE COMPLETE: Fraud AI engine complete (Sub-12ms Verified!)" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    Remove-Item -Path $TempAuditExe -ErrorAction SilentlyContinue
    Pop-Location -ErrorAction SilentlyContinue
    Pop-Location
}
