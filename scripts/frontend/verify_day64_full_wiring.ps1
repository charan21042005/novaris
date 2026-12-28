# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: DAY 64 FULL WIRING & ZERO MOCK DATA VERIFICATION SCRIPT (PowerShell)
# FILE: scripts/frontend/verify_day64_full_wiring.ps1
# PURPOSE: Proves Zero Mock Data Remains in `frontend/src`, Runs Go TestDay64 +
#          35/35 Vitest + Vite Build, & Exercises All Live Gateway + WS + Triage Endpoints!
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$SrcDir = Join-Path $FrontendDir "src"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGwExe = Join-Path $env:TEMP "novaris_gateway_day64_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 64 VERIFICATION: Full TanStack Query Wiring (0 Mocks) " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

# [1/5] Static Source Scan confirming NO mock presets or MOCK_/FAKE_ runtime fixtures remain in UI:
Write-Host "[1/5] Scanning frontend/src/ for zero hardcoded mock arrays or fake fixtures..." -ForegroundColor Yellow
$badHits = Get-ChildItem -Path $SrcDir -Recurse -Include *.ts,*.tsx | Select-String -Pattern "DEFAULT_CHECKOUT_PRESETS|\bMOCK_[A-Z0-9_]+\b|\bFAKE_[A-Z0-9_]+\b|\bDUMMY_[A-Z0-9_]+\b"
if ($badHits) {
    $badHits | Format-Table Path, LineNumber, Line -AutoSize
    throw "Zero-mock static verification failed! Hardcoded mock symbol found in frontend/src"
}
Write-Host "  -> Zero mock fixtures found across all frontend/src TypeScript/TSX modules." -ForegroundColor Green

# [2/5] Verify Go Gateway TestDay64 + internal/checkout + cmd/week9audit:
Write-Host "[2/5] Running Go TestDay64, internal/checkout & cmd/week9audit..." -ForegroundColor Yellow
Push-Location $GatewayDir
try {
    & go test -v -count=1 ./internal/checkout
    if ($LASTEXITCODE -ne 0) { throw "Go internal/checkout tests failed" }
    & go test -v -count=1 -run "TestDay64" .
    if ($LASTEXITCODE -ne 0) { throw "Gateway TestDay64 integration suite failed" }
    & go test -v -count=1 ./cmd/week9audit
    if ($LASTEXITCODE -ne 0) { throw "Go cmd/week9audit regression failed" }
} finally {
    Pop-Location
}

# [3/5] Verify TypeScript strict compiler, 35/35 Vitest specs (8 files) & Vite bundle:
Write-Host "[3/5] Running TypeScript strict check, 35/35 Vitest & Vite production build..." -ForegroundColor Yellow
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

# [4/5] Boot compiled Go Gateway (:18080) & Vite Proxy (:15173) and probe ALL live APIs:
Write-Host "[4/5] Booting compiled Go Gateway (:18080) & Vite proxy (:15173)..." -ForegroundColor Yellow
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

    $probeJs = @'
const baseUrl = process.env.VITE_CHECK_URL;
const wsUrl = baseUrl.replace(/^http/, 'ws') + '/ws';

(async () => {
  const ws = new WebSocket(wsUrl);
  let sawHello = false;
  let sawReviewEvent = false;

  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('Day 64 live wiring WS timeout')), 9000);
    ws.onmessage = (m) => {
      const d = JSON.parse(m.data);
      if (d.kind === 'ws.hello') sawHello = true;
      if (d.kind === 'tx.event' && d.fraud_decision === 'REVIEW') sawReviewEvent = true;
      if (sawHello && sawReviewEvent) { clearTimeout(timer); resolve(); }
    };
    ws.onerror = () => { clearTimeout(timer); reject(new Error('WebSocket transport error')); };

    ws.onopen = async () => {
      // Probe every TanStack Query backend route cleanly:
      for (const path of ['/healthz', '/v1/resilience/status', '/v1/ws/status', '/v1/checkout/presets', '/v1/ops/metrics']) {
        const res = await fetch(`${baseUrl}/api/gateway${path}`);
        if (res.status !== 200) throw new Error(`Expected 200 on ${path}, got ${res.status}`);
      }

      const simRes = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          merchant_id: 'merchant_novaris_hardware',
          item_title: 'Day 64 Wired Workstation',
          amount_cents: 625000,
          currency: 'USD',
          device_trust: 'new_device',
          processing_mode: 'event-driven',
        }),
      })).json();
      if (!simRes.ok || simRes.fraud_decision !== 'REVIEW') {
        throw new Error(`Expected REVIEW from live checkout, got ${JSON.stringify(simRes)}`);
      }
      const txId = simRes.payment?.transaction_id;

      // Verify Ops Metrics REST endpoint synced live transaction count >= 1:
      const opsRes = await (await fetch(`${baseUrl}/api/gateway/v1/ops/metrics`)).json();
      if (!opsRes.total_events || opsRes.total_events < 1) {
        throw new Error('Expected live /v1/ops/metrics total_events >= 1');
      }

      // Verify Triage queue + detail hydration + verdict persistence end-to-end:
      const detail = await (await fetch(`${baseUrl}/api/gateway/v1/triage/cases/${encodeURIComponent(txId)}`)).json();
      if (!detail.transaction_id) throw new Error('Expected hydrated triage case detail');

      const verdictRes = await (await fetch(`${baseUrl}/api/gateway/v1/triage/cases/${encodeURIComponent(txId)}/verdict`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ verdict: 'FALSE_POSITIVE', analyst_id: 'analyst-d64', notes: 'Live proxy verdict check' }),
      })).json();
      if (verdictRes.status !== 'FALSE_POSITIVE') {
        throw new Error(`Expected persisted FALSE_POSITIVE status, got ${verdictRes.status}`);
      }
    };
  });

  ws.close(1000);
  console.log('  -> Live Day 64 Full Wiring OK (Zero Mocks + All Gateway/Ops/Checkout/Triage/WS routes synced)');
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
'@
    $env:VITE_CHECK_URL = $ViteUrl
    & node -e $probeJs
    if ($LASTEXITCODE -ne 0) { throw "Node Day 64 full wiring live probe failed" }

    Write-Host "[5/5] All dashboard views wired cleanly to live backend data (No mock data remaining)." -ForegroundColor Green
    Write-Host "DAY_64_FULL_WIRING_VERIFIED" -ForegroundColor Green
} finally {
    if ($viteProc -and -not $viteProc.HasExited) { Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue }
    if ($gwProc -and -not $gwProc.HasExited) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    if (Test-Path $TempGwExe) { Remove-Item $TempGwExe -Force -ErrorAction SilentlyContinue }
    Remove-Item Env:VITE_CHECK_URL -ErrorAction SilentlyContinue
    Remove-Item Env:PORT -ErrorAction SilentlyContinue
}
