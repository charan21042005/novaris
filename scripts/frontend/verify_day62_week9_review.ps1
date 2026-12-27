# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: WEEK 9 REVIEW & FRONTEND CORE SIGN-OFF (Phase 5, Day 62)
# FILE: scripts/frontend/verify_day62_week9_review.ps1
# PURPOSE: Cumulative Week 9 Verification: cmd/week9audit + 25/25 Vitest + Live
#          Zero-Refresh WS -> ECharts OpsMetrics -> TreeSHAP Triage Verdict E2E
# ==============================================================================

# Halt immediately if any PowerShell cmdlet throws an unhandled exception:
$ErrorActionPreference = "Stop"

# Resolve workspace directories & isolated verification ports (never clobbering user :8080/:5173):
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGwExe = Join-Path $env:TEMP "novaris_gateway_day62_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 62 VERIFICATION: Week 9 Buffer, Review & Core Proof  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

# 1. Execute Go cmd/week9audit 6-stage CLI + unit/integration suites:
Write-Host "[1/5] Running Go cmd/week9audit, internal/ws, internal/triage & Day 59-61 tests..." -ForegroundColor Yellow
Push-Location $GatewayDir
try {
    & go run ./cmd/week9audit
    if ($LASTEXITCODE -ne 0) { throw "cmd/week9audit CLI failed ($LASTEXITCODE)" }
    & go test -v -count=1 ./cmd/week9audit ./internal/ws ./internal/triage
    if ($LASTEXITCODE -ne 0) { throw "Go cmd/week9audit / ws / triage unit tests failed" }
    & go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .
    if ($LASTEXITCODE -ne 0) { throw "Gateway Day 59-61 integration tests failed" }
} finally {
    Pop-Location
}

# 2. Verify React strict TypeScript, Vitest (App + UI + WS + ECharts + Triage + Week 9) & Vite build:
Write-Host "[2/5] Running React TypeScript strict check, Vitest & Vite production build..." -ForegroundColor Yellow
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

# 3. Compile Go Gateway binary & launch Vite reverse-proxy server cleanly:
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
    # Launch compiled Go Gateway on isolated port :18080 cleanly inside background process:
    $env:PORT = "$GatewayPort"
    $gwProc = Start-Process -FilePath $TempGwExe -WorkingDirectory $GatewayDir -PassThru -WindowStyle Hidden

    # Poll /healthz up to 8 seconds before handing traffic over to Vite proxy:
    $gwReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 200
        try {
            $r = Invoke-WebRequest -Uri "$GatewayUrl/healthz" -UseBasicParsing -TimeoutSec 2
            if ($r.StatusCode -eq 200) { $gwReady = $true; break }
        } catch {}
    }
    if (-not $gwReady) { throw "Go Gateway failed health check on $GatewayUrl/healthz" }

    # Configure Vite reverse proxy (`--strictPort` prevents silent port fallback hiding conflicts):
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = "node"
    $psi.Arguments = "./node_modules/vite/bin/vite.js --host 127.0.0.1 --port $VitePort --strictPort"
    $psi.WorkingDirectory = $FrontendDir
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.EnvironmentVariables["VITE_PROXY_GATEWAY_URL"] = $GatewayUrl
    $psi.EnvironmentVariables["VITE_PROXY_WS_URL"] = "ws://127.0.0.1:$GatewayPort"
    $viteProc = [System.Diagnostics.Process]::Start($psi)

    # Wait until Vite serves React index shell cleanly on :15173:
    $viteReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $r = Invoke-WebRequest -Uri "$ViteUrl/" -UseBasicParsing -TimeoutSec 2
            if ($r.StatusCode -eq 200) { $viteReady = $true; break }
        } catch {}
    }
    if (-not $viteReady) { throw "Vite dev proxy failed startup on $ViteUrl" }

    # 4. Run single uninterrupted Node.js zero-refresh E2E proof across BOTH Day 60 Charts + Day 61 SHAP Triage:
    Write-Host "[4/5] Verifying live zero-refresh WS push -> /v1/ops/metrics + /v1/triage/* -> verdict..." -ForegroundColor Yellow
    $probeJs = @'
const baseUrl = process.env.VITE_CHECK_URL;
const wsUrl = baseUrl.replace(/^http/, 'ws') + '/ws';

(async () => {
  const ws = new WebSocket(wsUrl);
  let sawHello = false;
  let sawProbeTx = false;
  let sawTriagedPush = false;

  const done = new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('Timed out waiting for live WS events')), 8000);

    ws.onmessage = (msg) => {
      const data = JSON.parse(msg.data);
      if (data.kind === 'ws.hello') {
        sawHello = true;
      } else if (data.kind === 'tx.event') {
        if (data.event_type === 'novaris.fraud.triaged') {
          sawTriagedPush = true;
        } else {
          sawProbeTx = true;
        }
        if (sawHello && sawProbeTx && sawTriagedPush) {
          clearTimeout(timer);
          resolve();
        }
      }
    };
    ws.onerror = (err) => {
      clearTimeout(timer);
      reject(new Error('WebSocket error during Day 62 live audit'));
    };

    ws.onopen = async () => {
      // Trigger Day 60 6-event burst & Day 61 TreeSHAP review probes cleanly:
      await fetch(`${baseUrl}/api/gateway/v1/ws/probe?scenario=burst&count=6`, { method: 'POST' });
      const probe = await (await fetch(`${baseUrl}/api/gateway/v1/triage/probe`, { method: 'POST' })).json();
      if (!probe.cases || probe.cases.length < 2) throw new Error('Expected seeded SHAP cases');
      const targetId = probe.cases[0].transaction_id;

      const metrics = await (await fetch(`${baseUrl}/api/gateway/v1/ops/metrics`)).json();
      if (metrics.total_events < 6 || metrics.p99_ms <= 0) {
        throw new Error(`Invalid live ops metrics: ${JSON.stringify(metrics)}`);
      }

      const verdict = await (await fetch(`${baseUrl}/api/gateway/v1/triage/cases/${encodeURIComponent(targetId)}/verdict`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ verdict: 'CONFIRMED_FRAUD', analyst_id: 'day62_week9_e2e' }),
      })).json();
      if (verdict.status !== 'CONFIRMED_FRAUD') {
        throw new Error(`Expected CONFIRMED_FRAUD verdict, got ${verdict.status}`);
      }
    };
  });

  await done;
  ws.close(1000);
  console.log('  -> Live Week 9 E2E Zero-Refresh OK (hello + burst + /ops/metrics + /triage + novaris.fraud.triaged)');
})().catch((e) => {
  console.error(e);
  process.exit(1);
});
'@
    $env:VITE_CHECK_URL = $ViteUrl
    & node -e $probeJs
    if ($LASTEXITCODE -ne 0) { throw "Node live Week 9 zero-refresh verification failed" }

    Write-Host "[5/5] Frontend core functional (Week 9 live charts & SHAP triage zero-refresh verified)." -ForegroundColor Green
    Write-Host "DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL" -ForegroundColor Green
} finally {
    # Always reap child processes, temp executable, and ephemeral env vars even on script failure:
    if ($viteProc -and -not $viteProc.HasExited) { Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue }
    if ($gwProc -and -not $gwProc.HasExited) { Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue }
    if (Test-Path $TempGwExe) { Remove-Item $TempGwExe -Force -ErrorAction SilentlyContinue }
    Remove-Item Env:VITE_CHECK_URL -ErrorAction SilentlyContinue
    Remove-Item Env:PORT -ErrorAction SilentlyContinue
}
