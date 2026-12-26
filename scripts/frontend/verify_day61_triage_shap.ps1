# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: ANALYST TRIAGE UI & SHAP VISUALIZATION (Phase 5, Day 61)
# FILE: scripts/frontend/verify_day61_triage_shap.ps1
# PURPOSE: End-to-End Certification: Go /v1/triage/* + Live SHAP WS -> Analyst UI
# ==============================================================================
#
# 📚 5-STAGE ZERO-MOCK CERTIFICATION PIPELINE FOR DAY 61:
#    Stage [1/5]: Run Go triage unit tests (`./internal/triage`), WS unit tests
#                 (`./internal/ws`), & full checkout->SHAP->verdict E2E test (`TestDay61`).
#    Stage [2/5]: Run strict TypeScript check, 23/23 Vitest suite (`triage.test.tsx`),
#                 and production Vite build (`2,874` modules).
#    Stage [3/5]: Boot ephemeral Go Gateway (:18080) & Vite Dev Proxy (:15173) under `try/finally`.
#    Stage [4/5]: Serve `AnalystTriagePane.tsx` + `ShapDriversChart.tsx`, dial WS `/ws`,
#                 seed `POST /api/gateway/v1/triage/probe`, assert `GET /api/gateway/v1/triage/queue`
#                 returns ranked TreeSHAP risk factors, submit `CONFIRMED_FRAUD` verdict via
#                 `POST /verdict`, and verify live `novaris.fraud.triaged` WS broadcast!
#    Stage [5/5]: Emit official verification stamp `DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED`.
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGatewayBin = Join-Path $env:TEMP "novaris_gateway_day61_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 61 VERIFICATION: Analyst Triage Queue + SHAP Display " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$gwProc = $null
$viteProc = $null
$prevPort = $env:PORT
$prevProxyGw = $env:VITE_PROXY_GATEWAY_URL
$prevProxyWs = $env:VITE_PROXY_WS_URL

try {
    Write-Host "[1/5] Running Go internal/triage, internal/ws & TestDay61 E2E checks..." -ForegroundColor Yellow
    Push-Location $GatewayDir
    go test -v -count=1 ./internal/ws ./internal/triage
    if ($LASTEXITCODE -ne 0) { throw "go test ./internal/ws ./internal/triage failed" }
    go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .
    if ($LASTEXITCODE -ne 0) { throw "go test Day 59/60/61 integration failed" }

    Write-Host "[2/5] Running React TypeScript, Vitest (23/23) & Vite production build..." -ForegroundColor Yellow
    Set-Location $FrontendDir
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "Frontend typecheck failed" }
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vitest suite failed" }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vite build failed" }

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

    Write-Host "[4/5] Verifying AnalystTriagePane ESM + live SHAP queue -> POST /verdict -> WS push..." -ForegroundColor Yellow
    $paneResp = Invoke-WebRequest -Uri "$ViteUrl/src/components/AnalystTriagePane.tsx" -UseBasicParsing
    if ($paneResp.StatusCode -ne 200 -or $paneResp.Content -notmatch "AnalystTriagePane") {
        throw "Failed serving AnalystTriagePane.tsx via Vite ESM"
    }

    $e2eJs = @'
const baseUrl = process.env.VITE_CHECK_URL;
const wsUrl = baseUrl.replace("http://", "ws://") + "/ws";
const ws = new WebSocket(wsUrl);
let sawHello = false;
let sawTriagedWs = false;
let activeTxId = null;

await new Promise((resolve, reject) => {
  const timer = setTimeout(() => reject(new Error("Timed out waiting for Day 61 Triage + SHAP E2E")), 10000);
  ws.onmessage = async (ev) => {
    const data = JSON.parse(ev.data);
    if (data.kind === "ws.hello") {
      sawHello = true;
      // 1. Seed flagged REVIEW + DECLINED cases via Vite -> Go Gateway proxy:
      const seedRes = await fetch(baseUrl + "/api/gateway/v1/triage/probe", { method: "POST" });
      if (!seedRes.ok) return reject(new Error("POST /v1/triage/probe HTTP " + seedRes.status));
      const queueRes = await fetch(baseUrl + "/api/gateway/v1/triage/queue");
      const queue = await queueRes.json();
      if (!queue.cases || queue.cases.length < 2) return reject(new Error("Expected >=2 seeded triage cases"));
      const reviewCase = queue.cases.find((c) => c.decision === "REVIEW") || queue.cases[0];
      activeTxId = reviewCase.transaction_id;

      // 2. Inspect single flagged case and verify non-empty TreeSHAP explanation factors:
      const detailRes = await fetch(baseUrl + "/api/gateway/v1/triage/cases/" + encodeURIComponent(activeTxId));
      const detail = await detailRes.json();
      if (!detail.explanation_factors || detail.explanation_factors.length < 3) {
        return reject(new Error("Expected ranked TreeSHAP risk factors on " + activeTxId));
      }

      // 3. Submit analyst verdict CONFIRMED_FRAUD cleanly:
      const verdictRes = await fetch(baseUrl + "/api/gateway/v1/triage/cases/" + encodeURIComponent(activeTxId) + "/verdict", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ verdict: "CONFIRMED_FRAUD", analyst_id: "verify_day61", notes: "Automated SHAP review pass" })
      });
      if (!verdictRes.ok) return reject(new Error("POST /verdict HTTP " + verdictRes.status));
      const updated = await verdictRes.json();
      if (updated.status !== "CONFIRMED_FRAUD") return reject(new Error("Expected CONFIRMED_FRAUD verdict persistence"));
      console.log(`  -> Live SHAP Case OK: tx=${activeTxId} topFactor=${detail.explanation_factors[0].feature} (${detail.explanation_factors[0].shap_log_odds}) status=${updated.status}`);
      return;
    }
    if (data.kind === "tx.event" && data.event_type === "novaris.fraud.triaged" && data.transaction_id === activeTxId) {
      sawTriagedWs = true;
      clearTimeout(timer);
      ws.close(1000);
      resolve();
    }
  };
  ws.onerror = (err) => { clearTimeout(timer); reject(new Error("WebSocket error: " + String(err))); };
});
if (!sawHello || !sawTriagedWs) throw new Error("Missing expected WS hello or triaged broadcast");
'@

    $env:VITE_CHECK_URL = $ViteUrl
    $e2eJs | node -
    if ($LASTEXITCODE -ne 0) { throw "Node Day 61 Triage + SHAP E2E script failed" }

    Write-Host "[5/5] Analyst can see ranked TreeSHAP risk factors per flagged case cleanly." -ForegroundColor Green
    Write-Host "DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED" -ForegroundColor Green
}
finally {
    if ($viteProc -and -not $viteProc.HasExited) { Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue }
    if ($gwProc -and -not $gwProc.HasExited) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    if (Test-Path $TempGatewayBin) { Remove-Item $TempGatewayBin -Force -ErrorAction SilentlyContinue }
    $env:PORT = $prevPort
    $env:VITE_PROXY_GATEWAY_URL = $prevProxyGw
    $env:VITE_PROXY_WS_URL = $prevProxyWs
    Pop-Location -ErrorAction SilentlyContinue
}
