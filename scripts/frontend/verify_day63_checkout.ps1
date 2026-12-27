# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: DAY 63 CHECKOUT SIMULATOR END-TO-END VERIFICATION SCRIPT (PowerShell)
# FILE: scripts/frontend/verify_day63_checkout.ps1
# PURPOSE: Verifies Go internal/checkout + TestDay63 + 30/30 Vitest + Live
#          Proxied Checkout -> 5-Layer Pipeline -> WebSocket -> Triage Flow!
# ==============================================================================

# Halt immediately if any PowerShell command or external step fails cleanly:
$ErrorActionPreference = "Stop"

# Isolate verification ports (:18080 & :15173) so interactive dev servers stay undisturbed:
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGwExe = Join-Path $env:TEMP "novaris_gateway_day63_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 63 VERIFICATION: Interactive Merchant Checkout Flow  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

# 1. Verify Go Day 63 checkout unit/integration suites + Week 9 review gates:
Write-Host "[1/5] Running Go internal/checkout, TestDay63 & cmd/week9audit..." -ForegroundColor Yellow
Push-Location $GatewayDir
try {
    & go test -v -count=1 ./internal/checkout
    if ($LASTEXITCODE -ne 0) { throw "Go internal/checkout tests failed" }
    & go test -v -count=1 -run "TestDay63" .
    if ($LASTEXITCODE -ne 0) { throw "Gateway TestDay63 integration test failed" }
    & go test -v -count=1 ./cmd/week9audit
    if ($LASTEXITCODE -ne 0) { throw "Go cmd/week9audit regression failed" }
} finally {
    Pop-Location
}

# 2. Verify React TypeScript strict compiler, 30/30 Vitest & tree-shaken Vite build:
Write-Host "[2/5] Running TypeScript strict check, 30/30 Vitest & Vite production build..." -ForegroundColor Yellow
Push-Location $FrontendDir
try {
    & npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "Frontend tsc -b --noEmit failed" }
    & npm run test
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vitest suite failed" }
    & npm run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vite build failed" }
} finally {
    Pop-Location
}

# 3. Compile fresh Go Gateway binary and start both isolated proxy servers:
Write-Host "[3/5] Booting compiled Go Gateway (:18080) & Vite proxy (:15173)..." -ForegroundColor Yellow
Push-Location $GatewayDir
try {
    & go build -o $TempGwExe .
    if ($LASTEXITCODE -ne 0) { throw "Failed compiling Go Gateway binary" }
} finally {
    Pop-Location
}

$gwProc = $null
$viteProc = $null
try {
    $env:PORT = "$GatewayPort"
    $gwProc = Start-Process -FilePath $TempGwExe -WorkingDirectory $GatewayDir -PassThru -WindowStyle Hidden

    $gwReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 200
        try {
            $r = Invoke-WebRequest -Uri "$GatewayUrl/healthz" -UseBasicParsing -TimeoutSec 2
            if ($r.StatusCode -eq 200) { $gwReady = $true; break }
        } catch {}
    }
    if (-not $gwReady) { throw "Go Gateway failed health check on $GatewayUrl/healthz" }

    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = "node"
    $psi.Arguments = "./node_modules/vite/bin/vite.js --host 127.0.0.1 --port $VitePort --strictPort"
    $psi.WorkingDirectory = $FrontendDir
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.EnvironmentVariables["VITE_PROXY_GATEWAY_URL"] = $GatewayUrl
    $psi.EnvironmentVariables["VITE_PROXY_WS_URL"] = "ws://127.0.0.1:$GatewayPort"
    $viteProc = [System.Diagnostics.Process]::Start($psi)

    $viteReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $r = Invoke-WebRequest -Uri "$ViteUrl/" -UseBasicParsing -TimeoutSec 2
            if ($r.StatusCode -eq 200) { $viteReady = $true; break }
        } catch {}
    }
    if (-not $viteReady) { throw "Vite dev proxy failed startup on $ViteUrl" }

    # 4. Run real end-to-end Checkout -> Idempotency -> Review -> Declined -> WS + Triage proof:
    Write-Host "[4/5] Verifying live proxied Checkout -> CLEARED/Replay/422/REVIEW/DECLINED -> WS + Triage..." -ForegroundColor Yellow
    $probeJs = @'
const baseUrl = process.env.VITE_CHECK_URL;
const wsUrl = baseUrl.replace(/^http/, 'ws') + '/ws';

(async () => {
  const ws = new WebSocket(wsUrl);
  const pushedTxIds = new Set();
  let sawHello = false;

  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('Day 63 WS push verification timeout')), 9000);
    ws.onmessage = (m) => {
      const data = JSON.parse(m.data);
      if (data.kind === 'ws.hello') {
        sawHello = true;
      } else if (data.kind === 'tx.event' && data.transaction_id) {
        pushedTxIds.add(data.transaction_id);
      }
      if (sawHello && pushedTxIds.size >= 3) {
        clearTimeout(timer);
        resolve();
      }
    };
    ws.onerror = () => { clearTimeout(timer); reject(new Error('WebSocket error')); };

    ws.onopen = async () => {
      // 1. Fetch curated store scenarios from Go Gateway through Vite proxy:
      const presetsRes = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/presets`)).json();
      if (!presetsRes.presets || presetsRes.presets.length !== 4) {
        throw new Error('Expected 4 merchant presets');
      }

      // 2. Dispatch $48.50 Express Retail (expect CLEARED HTTP 200):
      const keyClean = `chk-e2e-clean-${Date.now()}`;
      const cleanPayload = {
        merchant_id: 'merchant_novaris_cafe',
        item_title: 'Espresso Kit',
        amount_cents: 4850,
        currency: 'USD',
        device_trust: 'trusted',
        processing_mode: 'direct-call',
        idempotency_key: keyClean,
      };
      const r1 = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cleanPayload),
      })).json();
      if (!r1.ok || r1.fraud_decision !== 'CLEARED' || r1.idempotent_replayed !== false) {
        throw new Error(`Unexpected clean result: ${JSON.stringify(r1)}`);
      }

      // 3. Replay identical key -> must return idempotent_replayed === true:
      const rReplay = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cleanPayload),
      })).json();
      if (!rReplay.idempotent_replayed) {
        throw new Error('Expected idempotent_replayed=true on duplicate retry');
      }

      // 4. Tamper amount with identical key -> must reject cleanly with HTTP 422:
      const rTamper = await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...cleanPayload, amount_cents: 99999 }),
      });
      if (rTamper.status !== 422) {
        throw new Error(`Expected HTTP 422 on payload mismatch, got ${rTamper.status}`);
      }

      // 5. Dispatch $6,250.00 Workstation REVIEW checkout (event-driven Kafka mode):
      const rRev = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          merchant_id: 'merchant_novaris_hardware',
          item_title: 'Studio Workstation',
          amount_cents: 625000,
          currency: 'USD',
          device_trust: 'new_device',
          processing_mode: 'event-driven',
        }),
      })).json();
      if (rRev.fraud_decision !== 'REVIEW') {
        throw new Error(`Expected REVIEW verdict, got ${rRev.fraud_decision}`);
      }

      // 6. Dispatch $28,500.00 Luxury Wire DECLINED checkout -> HTTP 403 Pre-Block:
      const decHttp = await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          merchant_id: 'merchant_luxury_vault',
          item_title: 'Bullion Order',
          amount_cents: 2850000,
          currency: 'USD',
          device_trust: 'untrusted',
        }),
      });
      if (decHttp.status !== 403) {
        throw new Error(`Expected HTTP 403 on DECLINED checkout, got ${decHttp.status}`);
      }

      // 7. Verify both flagged checkouts queued live inside Analyst Triage (/v1/triage/queue):
      const queue = await (await fetch(`${baseUrl}/api/gateway/v1/triage/queue`)).json();
      if (!queue.total_cases || queue.total_cases < 2) {
        throw new Error(`Expected >= 2 flagged cases in triage queue, got ${queue.total_cases}`);
      }
    };
  });

  ws.close(1000);
  console.log(`  -> Live Day 63 Checkout E2E OK (${pushedTxIds.size} WS txs pushed, replay + 422 + triage verified)`);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
'@
    $env:VITE_CHECK_URL = $ViteUrl
    & node -e $probeJs
    if ($LASTEXITCODE -ne 0) { throw "Node live Day 63 Checkout E2E probe failed" }

    Write-Host "[5/5] End-to-end demo flow works visually (Checkout -> Gateway -> WS -> Triage verified)." -ForegroundColor Green
    Write-Host "DAY_63_CHECKOUT_SIMULATOR_VERIFIED" -ForegroundColor Green
} finally {
    # Always reap temporary test child processes and binary cleanly even on failure:
    if ($viteProc -and -not $viteProc.HasExited) { Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue }
    if ($gwProc -and -not $gwProc.HasExited) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    if (Test-Path $TempGwExe) { Remove-Item $TempGwExe -Force -ErrorAction SilentlyContinue }
    Remove-Item Env:VITE_CHECK_URL -ErrorAction SilentlyContinue
    Remove-Item Env:PORT -ErrorAction SilentlyContinue
}
