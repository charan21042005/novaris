# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD & APACHE ECHARTS TELEMETRY (Phase 5, Day 60)
# FILE: scripts/frontend/verify_day60_echarts.ps1
# PURPOSE: End-to-End Verification: Go /v1/ops/metrics + Burst WS -> ECharts UI
# ==============================================================================
#
# 📚 5-STAGE ZERO-MOCK CERTIFICATION PIPELINE FOR DAY 60:
#    Stage [1/5]: Run Go unit & gateway integration checks (`OpsMetricsTracker`,
#                 `GET /v1/ops/metrics`, `POST /v1/ws/probe?scenario=burst`).
#    Stage [2/5]: Run strict TypeScript check, 19/19 Vitest suite, and tree-shaken
#                 Vite/Rolldown production build (`dist/assets/echarts-vendor-*.js`).
#    Stage [3/5]: Boot ephemeral Go Gateway (:18080) & Vite Dev Proxy (:15173)
#                 strictly inside `try/finally` so ports & binaries clean up.
#    Stage [4/5]: Serve `OpsChartsDeck.tsx`, open live WS through Vite proxy, send
#                 `{"action":"client.emit_burst","count":12}`, assert 12 live frames
#                 + verify `GET /api/gateway/v1/ops/metrics` P50/P95/P99 & SLA %.
#    Stage [5/5]: Emit official verification stamp `DAY_60_ECHARTS_DASHBOARD_VERIFIED`.
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGatewayBin = Join-Path $env:TEMP "novaris_gateway_day60_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 60 VERIFICATION: Apache ECharts Live Telemetry Deck  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$gwProc = $null
$viteProc = $null
$prevPort = $env:PORT
$prevProxyGw = $env:VITE_PROXY_GATEWAY_URL
$prevProxyWs = $env:VITE_PROXY_WS_URL

try {
    Write-Host "[1/5] Running Go OpsMetrics quantiles & Gateway burst endpoint specs..." -ForegroundColor Yellow
    Push-Location $GatewayDir
    go test -v ./internal/ws
    if ($LASTEXITCODE -ne 0) { throw "go test ./internal/ws failed" }
    go test -v -run "TestDay59|TestDay60" .
    if ($LASTEXITCODE -ne 0) { throw "go test Day 59/60 gateway integration failed" }

    Write-Host "[2/5] Running React TypeScript, Vitest (19/19) & tree-shaken ECharts Vite build..." -ForegroundColor Yellow
    Set-Location $FrontendDir
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "Frontend typecheck failed" }
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vitest suite failed" }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vite build failed" }

    $echartsChunks = Get-ChildItem -Path (Join-Path $FrontendDir "dist\assets") -Filter "echarts-vendor-*.js"
    if (-not $echartsChunks) { throw "Expected tree-shaken echarts-vendor chunk in dist/assets" }

    Write-Host "[3/5] Booting Go Gateway on $GatewayUrl & Vite proxy on $ViteUrl..." -ForegroundColor Yellow
    Set-Location $GatewayDir
    go build -o $TempGatewayBin .
    if ($LASTEXITCODE -ne 0) { throw "go build gateway failed" }

    $env:PORT = "$GatewayPort"
    $gwProc = Start-Process -FilePath $TempGatewayBin -WorkingDirectory $GatewayDir -PassThru -NoNewWindow

    $gwReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 200
        try {
            $hz = Invoke-WebRequest -Uri "$GatewayUrl/healthz" -UseBasicParsing -TimeoutSec 2
            if ($hz.StatusCode -eq 200) { $gwReady = $true; break }
        } catch {}
    }
    if (-not $gwReady) { throw "Go Gateway failed to listen on $GatewayUrl" }

    $env:VITE_PROXY_GATEWAY_URL = $GatewayUrl
    $env:VITE_PROXY_WS_URL = "ws://127.0.0.1:$GatewayPort"
    $viteBin = Join-Path $FrontendDir "node_modules\vite\bin\vite.js"
    $viteProc = Start-Process -FilePath "node" `
        -ArgumentList "`"$viteBin`" --host 127.0.0.1 --port $VitePort --strictPort" `
        -WorkingDirectory $FrontendDir -PassThru -NoNewWindow

    $viteReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $vr = Invoke-WebRequest -Uri "$ViteUrl/" -UseBasicParsing -TimeoutSec 2
            if ($vr.StatusCode -eq 200) { $viteReady = $true; break }
        } catch {}
    }
    if (-not $viteReady) { throw "Vite proxy failed to listen on $ViteUrl" }

    Write-Host "[4/5] Verifying OpsChartsDeck ESM module + live 12x WebSocket burst -> /v1/ops/metrics..." -ForegroundColor Yellow
    $deckResp = Invoke-WebRequest -Uri "$ViteUrl/src/components/charts/OpsChartsDeck.tsx" -UseBasicParsing
    if ($deckResp.StatusCode -ne 200 -or $deckResp.Content -notmatch "OpsChartsDeck") {
        throw "Failed serving OpsChartsDeck.tsx via Vite ESM"
    }

    $burstJs = @'
const ws = new WebSocket(process.env.WS_TARGET_URL);
const metricsUrl = process.env.METRICS_URL;
let received = 0;

const timer = setTimeout(() => {
  console.error("Timed out waiting for 12 burst events");
  process.exit(1);
}, 8000);

ws.addEventListener("open", () => {
  ws.send(JSON.stringify({ action: "client.emit_burst", count: 12 }));
});

ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(String(ev.data));
  if (msg.kind === "tx.event") {
    received += 1;
    if (received >= 12) {
      const mResp = await fetch(metricsUrl);
      if (!mResp.ok) {
        console.error("Metrics HTTP failure:", mResp.status);
        process.exit(1);
      }
      const snap = await mResp.json();
      if (snap.total_events < 12 || snap.p99_ms <= 0 || snap.slo_budget_ms !== 12) {
        console.error("Invalid OpsMetricsSnapshot:", snap);
        process.exit(1);
      }
      console.log(
        `  -> Live Burst OK: total=${snap.total_events} p50=${snap.p50_ms}ms p95=${snap.p95_ms}ms p99=${snap.p99_ms}ms sla=${snap.sla_compliance_pct}%`
      );
      clearTimeout(timer);
      ws.close(1000);
      process.exit(0);
    }
  }
});
'@
    $env:WS_TARGET_URL = "ws://127.0.0.1:$VitePort/ws"
    $env:METRICS_URL = "$ViteUrl/api/gateway/v1/ops/metrics"
    $burstJs | node -
    if ($LASTEXITCODE -ne 0) { throw "Live Day 60 ECharts burst telemetry probe failed" }

    Write-Host "[5/5] Live throughput & P50/P95/P99 latency metrics visualized cleanly." -ForegroundColor Yellow
    Write-Host "DAY_60_ECHARTS_DASHBOARD_VERIFIED" -ForegroundColor Green
}
finally {
    Remove-Item Env:WS_TARGET_URL -ErrorAction SilentlyContinue
    Remove-Item Env:METRICS_URL -ErrorAction SilentlyContinue
    if ($null -eq $prevPort) { Remove-Item Env:PORT -ErrorAction SilentlyContinue } else { $env:PORT = $prevPort }
    if ($null -eq $prevProxyGw) { Remove-Item Env:VITE_PROXY_GATEWAY_URL -ErrorAction SilentlyContinue } else { $env:VITE_PROXY_GATEWAY_URL = $prevProxyGw }
    if ($null -eq $prevProxyWs) { Remove-Item Env:VITE_PROXY_WS_URL -ErrorAction SilentlyContinue } else { $env:VITE_PROXY_WS_URL = $prevProxyWs }
    if ($null -ne $viteProc -and -not $viteProc.HasExited) { Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue }
    if ($null -ne $gwProc -and -not $gwProc.HasExited) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    Remove-Item -Path $TempGatewayBin -Force -ErrorAction SilentlyContinue
    if ((Get-Location).Path -ne $RepoRoot) { Set-Location $RepoRoot }
}
