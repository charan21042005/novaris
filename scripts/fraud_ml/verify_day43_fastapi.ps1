# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: scripts/fraud_ml/verify_day43_fastapi.ps1
# PURPOSE: Live FastAPI + Uvicorn + Pytest End-to-End Verification Runner
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 43 FastAPI Service Verification (Python/Uvicorn)" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python: $PyCmd"

Push-Location $ServiceDir
$uvicornProc = $null
try {
    Write-Host "`n[1/5] Running automated pytest verification suite..." -ForegroundColor Yellow
    & $PyCmd -m pytest
    if ($LASTEXITCODE -ne 0) {
        throw "pytest failed with exit code $LASTEXITCODE"
    }

    Write-Host "`n[2/5] Booting live Uvicorn ASGI server on $BaseUrl ..." -ForegroundColor Yellow
    $uvicornArgs = @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "$Port", "--log-level", "warning")
    $uvicornProc = Start-Process -FilePath $PyCmd -ArgumentList $uvicornArgs -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden

    $healthy = $false
    for ($i = 0; $i -lt 30; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $probe = Invoke-RestMethod -Uri "$BaseUrl/healthz" -Method Get -TimeoutSec 2
            if ($probe.status -eq "ok") {
                $healthy = $true
                break
            }
        } catch {
            # Wait for Uvicorn socket bind
        }
    }
    if (-not $healthy) {
        throw "Uvicorn server did not respond on $BaseUrl/healthz within timeout"
    }

    Write-Host "`n[3/5] Probing basic FastAPI discovery & Kubernetes endpoints..." -ForegroundColor Yellow
    $rootResp = Invoke-RestMethod -Uri "$BaseUrl/" -Method Get -TimeoutSec 5
    $healthResp = Invoke-RestMethod -Uri "$BaseUrl/healthz" -Method Get -TimeoutSec 5
    $readyResp = Invoke-RestMethod -Uri "$BaseUrl/ready" -Method Get -TimeoutSec 5
    $openapiResp = Invoke-RestMethod -Uri "$BaseUrl/openapi.json" -Method Get -TimeoutSec 5

    Write-Host ("  GET /        -> service={0}, status={1}, model_mode={2}" -f $rootResp.service, $rootResp.status, $rootResp.model_mode) -ForegroundColor Green
    Write-Host ("  GET /healthz -> status={0}, version={1}, uptime={2}s" -f $healthResp.status, $healthResp.version, $healthResp.uptime_seconds) -ForegroundColor Green
    Write-Host ("  GET /ready   -> ready={0}, sla_budget_ms={1}ms" -f $readyResp.ready, $readyResp.sla_budget_ms) -ForegroundColor Green
    Write-Host ("  GET /openapi.json -> title='{0}', paths={1}" -f $openapiResp.info.title, ($openapiResp.paths.PSObject.Properties.Name -join ", ")) -ForegroundColor Green

    if (-not $readyResp.ready) {
        throw "/ready returned ready=false"
    }

    Write-Host "`n[4/5] Probing live POST /v1/score (CLEARED + DECLINED + 422 guard)..." -ForegroundColor Yellow
    $lowPayload = @{
        transaction_id = "tx-live-day43-cleared"
        account_id     = "c0000000-0000-0000-0000-000000000001"
        amount_cents   = 4500
        velocity_5m    = 1
        velocity_1h    = 2
        device_trust   = "trusted"
    } | ConvertTo-Json
    $lowResp = Invoke-RestMethod -Uri "$BaseUrl/v1/score" -Method Post -ContentType "application/json" -Body $lowPayload -TimeoutSec 5
    Write-Host ("  POST /v1/score (low)  -> decision={0}, risk_score={1}, source={2}, inference_ms={3}ms" -f $lowResp.decision, $lowResp.risk_score, $lowResp.source, $lowResp.inference_ms) -ForegroundColor Green
    if ($lowResp.decision -ne "CLEARED") { throw "Expected CLEARED, got $($lowResp.decision)" }

    $highPayload = @{
        transaction_id = "tx-live-day43-declined"
        account_id     = "c0000000-0000-0000-0000-000000000001"
        amount_cents   = 1500000
        velocity_5m    = 20
        velocity_1h    = 40
        device_trust   = "emulator"
    } | ConvertTo-Json
    $highResp = Invoke-RestMethod -Uri "$BaseUrl/v1/score" -Method Post -ContentType "application/json" -Body $highPayload -TimeoutSec 5
    Write-Host ("  POST /v1/score (high) -> decision={0}, risk_score={1}, source={2}, inference_ms={3}ms" -f $highResp.decision, $highResp.risk_score, $highResp.source, $highResp.inference_ms) -ForegroundColor Green
    if ($highResp.decision -ne "DECLINED") { throw "Expected DECLINED, got $($highResp.decision)" }

    Write-Host "`n[5/5] Verifying Pydantic 422 rejection on invalid negative amount_cents..." -ForegroundColor Yellow
    $badPayload = @{
        transaction_id = "tx-live-day43-invalid"
        account_id     = "acct-1"
        amount_cents   = -50
    } | ConvertTo-Json
    $got422 = $false
    try {
        $null = Invoke-RestMethod -Uri "$BaseUrl/v1/score" -Method Post -ContentType "application/json" -Body $badPayload -TimeoutSec 5
    } catch {
        if ($_.Exception.Response.StatusCode.value__ -eq 422) {
            $got422 = $true
        } else {
            throw
        }
    }
    if (-not $got422) { throw "Expected HTTP 422 validation error for negative amount_cents" }
    Write-Host "  POST /v1/score (negative amount) -> HTTP 422 Unprocessable Entity (Blocked cleanly!)" -ForegroundColor Green

    Write-Host "`n========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_43_FASTAPI_SCAFFOLD_VERIFIED (Service runs, routes respond!)" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
