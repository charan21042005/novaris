# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Grafana k6 Load Runner — Windows)
# FILE: loadtests/run_day55_fraud_bench.ps1
# PURPOSE: Boots Pre-Warmed Python FastAPI Uvicorn, Verifies `/ready` + `/v1/thresholds/spec`,
#          Executes `k6_fraud_scoring_benchmark.js`, Collects `/v1/metrics/latency`,
#          and Tears Down Ephemeral Server Cleanly!
# ==============================================================================
param(
    [ValidateSet("smoke", "baseline", "stress")]
    [string]$Profile = "baseline",
    [string]$MlUrl = "",
    [int]$Port = 18090,
    [int]$Workers = 1
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }

$BaselineDir = Join-Path $PSScriptRoot "baselines"
if (-not (Test-Path $BaselineDir)) {
    New-Item -ItemType Directory -Path $BaselineDir -Force | Out-Null
}

# Locate Grafana k6 binary on PATH or GOPATH\bin:
$K6Exe = $null
$PathCmd = Get-Command "k6" -ErrorAction SilentlyContinue
if ($PathCmd) {
    $K6Exe = $PathCmd.Source
} else {
    $GoPathK6 = Join-Path (go env GOPATH) "bin\k6.exe"
    if (Test-Path $GoPathK6) {
        $K6Exe = $GoPathK6
    }
}
if (-not $K6Exe) {
    throw "Grafana k6 binary not found on PATH or GOPATH\bin."
}

$StartedServer = $null
Push-Location $RepoRoot
try {
    if ([string]::IsNullOrWhiteSpace($MlUrl)) {
        $MlUrl = "http://127.0.0.1:$Port"
        Write-Host "[DAY 55] Booting live Uvicorn fraud-ml ($Workers worker(s)) on $MlUrl..." -ForegroundColor Cyan
        $uvicornArgs = @("-m", "app.main", "--host", "127.0.0.1", "--port", "$Port", "--workers", "$Workers")
        $StartedServer = Start-Process -FilePath $PyCmd -ArgumentList $uvicornArgs -WorkingDirectory $ServiceDir -PassThru -NoNewWindow
        try {
            # Keep ephemeral Uvicorn on Windows Performance cores cleanly (no hidden-window EcoQoS throttle):
            $StartedServer.PriorityClass = [System.Diagnostics.ProcessPriorityClass]::AboveNormal
        } catch {}

        $readyOk = $false
        for ($i = 0; $i -lt 50; $i++) {
            Start-Sleep -Milliseconds 300
            try {
                $resp = Invoke-RestMethod -Uri "$MlUrl/ready" -Method Get -TimeoutSec 2
                if ($resp.ready -and $resp.onnx_loaded -and $resp.shap_loaded -and $resp.feast_loaded) {
                    $readyOk = $true
                    break
                }
            } catch {
                # Wait for ONNX + TreeSHAP + Feast startup warmup
            }
        }
        if (-not $readyOk) {
            throw "Uvicorn failed readiness check at $MlUrl/ready"
        }
        # Pre-warm CPython PEP 659 specializing bytecode & Pydantic serializers prior to measurement:
        $warmBody = '{"transaction_id":"tx-d55-warm","account_id":"acct-warm","amount_cents":2500,"velocity_5m":1,"velocity_1h":2,"device_trust":"trusted"}'
        for ($w = 0; $w -lt 25; $w++) {
            $null = Invoke-RestMethod -Uri "$MlUrl/v1/score" -Method Post -ContentType "application/json" -Body $warmBody -TimeoutSec 2
            if ($w -lt 5) {
                $null = Invoke-RestMethod -Uri "$MlUrl/v1/thresholds/evaluate" -Method Post -ContentType "application/json" -Body '{"risk_score":15.0}' -TimeoutSec 2
            }
        }
        Write-Host "  GET /ready -> onnx=$($resp.onnx_loaded) shap=$($resp.shap_loaded) feast=$($resp.feast_loaded) (warmed 25x)" -ForegroundColor Green
    }

    $SummaryJson = "loadtests/baselines/k6_day55_fraud_ml_latest.json"
    $SummaryMd = "loadtests/baselines/k6_day55_fraud_ml_summary.md"

    Write-Host "[DAY 55] Executing Grafana k6 load profile '$Profile' against $MlUrl..." -ForegroundColor Yellow
    try {
        [System.Diagnostics.Process]::GetCurrentProcess().PriorityClass = [System.Diagnostics.ProcessPriorityClass]::AboveNormal
    } catch {}
    & $K6Exe run `
        -e "PROFILE=$Profile" `
        -e "ML_URL=$MlUrl" `
        -e "SUMMARY_JSON=$SummaryJson" `
        -e "SUMMARY_MD=$SummaryMd" `
        loadtests/k6_fraud_scoring_benchmark.js
    if ($LASTEXITCODE -ne 0) {
        throw "Grafana k6 Day 55 benchmark failed SLA gates with exit code $LASTEXITCODE"
    }

    # Fetch live post-load sliding-window metrics from /v1/metrics/latency:
    $latencySnap = Invoke-RestMethod -Uri "$MlUrl/v1/metrics/latency" -Method Get -TimeoutSec 5
    Write-Host ("  Server /v1/metrics/latency -> total_scored={0} ORT_P99={1}ms E2E_P99={2}ms SLA={3}%" -f `
        $latencySnap.total_scored, $latencySnap.inference_p99_ms, $latencySnap.e2e_p99_ms, ([math]::Round($latencySnap.sla_compliance_rate * 100, 2))) -ForegroundColor Green
    Write-Host "[DAY 55] Grafana k6 baseline artifacts persisted -> $SummaryJson & $SummaryMd" -ForegroundColor Green
} finally {
    if ($StartedServer -and -not $StartedServer.HasExited) {
        # Use /T process-tree kill on Windows so all spawned Uvicorn worker processes exit cleanly:
        & cmd /c "taskkill /PID $($StartedServer.Id) /T /F >nul 2>&1"
        Write-Host "[DAY 55] Ephemeral Uvicorn server ($Workers worker(s)) stopped cleanly." -ForegroundColor DarkGray
    }
    Pop-Location
}
