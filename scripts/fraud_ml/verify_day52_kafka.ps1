# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 52: Kafka Integration Verification)
# FILE: scripts/fraud_ml/verify_day52_kafka.ps1
# PURPOSE: End-to-End CI Gate Certifying Go `segmentio/kafka-go` <-> Live Python
#          FastAPI (`ONNX + TreeSHAP + Feast`), Canonical Decision Topic Routing
#          (`fraud_cleared` / `fraud_reviews` / `declined` + `dlq`), CircuitBreaker
#          503 Protection, Executed Notebooks, & Strict `< 12 ms` Latency SLA
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day52_kafka_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day52_kafka_report.md"
$TempGoExe = Join-Path $env:TEMP "novaris_verifykafkafraud_ci.exe"

Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS Phase 4 - Day 52 Kafka Integration Verification" -ForegroundColor Cyan
Write-Host "========================================================================" -ForegroundColor Cyan
Write-Host "Using Python : $PyCmd"

$uvicornProc = $null
Push-Location $RepoRoot
try {
    # [1/5] Run Go resilience, streaming, enrichment & settlement packages + compile verifykafkafraud
    Write-Host "`n[1/5] Running Go Kafka/Resilience test suites & compiling verifykafkafraud..." -ForegroundColor Yellow
    & go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/enrichment/... ./services/settlement/...
    if ($LASTEXITCODE -ne 0) {
        throw "Go verification tests failed with exit code $LASTEXITCODE"
    }
    & go build -o $TempGoExe ./services/gateway/cmd/verifykafkafraud
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build Go verifykafkafraud binary"
    }
    & go build -o (Join-Path $env:TEMP "novaris_fraudconsumer_ci.exe") ./services/gateway/cmd/fraudconsumer
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build Go fraudconsumer binary"
    }

    # [2/5] Run COMPLETE Python pytest suite (Days 43-52)
    Write-Host "`n[2/5] Running COMPLETE Phase 4 Python pytest suite (Days 43-52)..." -ForegroundColor Yellow
    Push-Location $ServiceDir
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) {
        throw "Python Phase 4 pytest suite failed with exit code $LASTEXITCODE"
    }

    # [3/5] Execute Python Day 52 Kafka Integration Certifier & refresh reports/
    Write-Host "`n[3/5] Running Day 52 Kafka Integration Certifier (python -m app.cli_kafka)..." -ForegroundColor Yellow
    & $PyCmd -m app.cli_kafka --requests 50
    if ($LASTEXITCODE -ne 0) {
        throw "python -m app.cli_kafka failed with exit code $LASTEXITCODE"
    }
    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd)) {
        throw "Expected Day 52 reports missing under services/fraud-ml/reports/"
    }

    # [4/5] Boot REAL Python Uvicorn server & execute compiled Go verifykafkafraud live against TCP HTTP!
    Write-Host "`n[4/5] Booting live Uvicorn server on $BaseUrl & hitting Go <-> Python bridge..." -ForegroundColor Yellow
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

    & $TempGoExe -ml-url $BaseUrl -batch 30
    if ($LASTEXITCODE -ne 0) {
        throw "Go verifykafkafraud live certification failed with exit code $LASTEXITCODE"
    }

    # Also verify Python's direct /v1/kafka/score-enriched Feast fraud lookup over live HTTP
    $feastKafkaEvt = @{
        event_id = "ci-live-kafka-fraud541"
        transaction_id = "tx-kaggle-fraud541"
        payer_id = "acct-impossible-travel"
        payee_id = "acct-mule-999"
        amount_cents = 1500
        use_feast_online = $true
        features = @{
            payer_tx_count_5m = 9
            device_trust_score = 0.20
            geo_hop_risk = $true
        }
    } | ConvertTo-Json -Depth 4
    $liveKafkaRes = Invoke-RestMethod -Uri "$BaseUrl/v1/kafka/score-enriched" -Method Post -ContentType "application/json" -Body $feastKafkaEvt -TimeoutSec 5
    if ($liveKafkaRes.decision -ne "DECLINED" -or $liveKafkaRes.target_topic -ne "novaris.tx.declined") {
        throw "Live /v1/kafka/score-enriched returned unexpected decision=$($liveKafkaRes.decision) topic=$($liveKafkaRes.target_topic)"
    }
    Write-Host ("  POST /v1/kafka/score-enriched -> decision={0} risk={1}% topic={2} part={3}" -f `
        $liveKafkaRes.decision, $liveKafkaRes.risk_score, $liveKafkaRes.target_topic, $liveKafkaRes.kafka_partition) -ForegroundColor Green

    # [5/5] Audit all Phase 4 Jupyter notebooks (`0` cell errors) & validate JSON report
    Write-Host "`n[5/5] Auditing all Phase 4 Jupyter notebooks (0 errors) & JSON metrics..." -ForegroundColor Yellow
    & $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
    if ($LASTEXITCODE -ne 0) {
        throw "Notebook integrity check failed!"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.all_passed) {
        throw "day52_kafka_metrics.json reported all_passed=false!"
    }
    Write-Host ("  Python Kafka Bridge SLA : Mean={0}ms | P99={1}ms (< 12.0ms) | Compliance={2}%" -f `
        $metrics.latency_metrics.server_e2e_mean_ms, `
        $metrics.latency_metrics.server_e2e_p99_ms, `
        ($metrics.latency_metrics.within_sla_rate * 100)) -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
    Write-Host " STATUS: DAY_52_KAFKA_INTEGRATION_VERIFIED (Live transactions get real scores.)" -ForegroundColor Green
    Write-Host "========================================================================" -ForegroundColor Green
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -ErrorAction SilentlyContinue $TempGoExe, (Join-Path $env:TEMP "novaris_fraudconsumer_ci.exe")
    while ((Get-Location).Path -ne $RepoRoot) {
        Pop-Location
    }
}
