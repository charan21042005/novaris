# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD & REAL-TIME WEBSOCKET HUB (Phase 5, Day 59)
# FILE: scripts/frontend/verify_day59_websocket.ps1
# PURPOSE: Full-Stack E2E Proof: Go RFC 6455 WS Hub <-> Vite /ws Proxy <-> Client
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGatewayBin = Join-Path $env:TEMP "novaris_gateway_day59_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 59 VERIFICATION: Full-Duplex Go WS Hub + React Live  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$gwProc = $null
$viteProc = $null
$prevPort = $env:PORT
$prevProxyGw = $env:VITE_PROXY_GATEWAY_URL
$prevProxyWs = $env:VITE_PROXY_WS_URL

try {
    Write-Host "[1/5] Running Go RFC 6455 codec & Gateway /ws broadcast tests..." -ForegroundColor Yellow
    Push-Location $GatewayDir
    go test ./internal/ws
    if ($LASTEXITCODE -ne 0) { throw "go test ./internal/ws failed" }
    go test -run TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes .
    if ($LASTEXITCODE -ne 0) { throw "go test Day 59 gateway integration failed" }

    Write-Host "[2/5] Running React TypeScript, Vitest (15/15) & Vite production build..." -ForegroundColor Yellow
    Set-Location $FrontendDir
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "Frontend typecheck failed" }
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vitest suite failed" }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vite build failed" }

    Write-Host "[3/5] Building & booting Go Gateway WS Hub on $GatewayUrl..." -ForegroundColor Yellow
    Set-Location $GatewayDir
    go build -o $TempGatewayBin .
    if ($LASTEXITCODE -ne 0) { throw "go build gateway failed" }

    $env:PORT = "$GatewayPort"
    $gwProc = Start-Process -FilePath $TempGatewayBin `
        -WorkingDirectory $GatewayDir `
        -PassThru `
        -NoNewWindow

    $gwReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 200
        try {
            $hz = Invoke-WebRequest -Uri "$GatewayUrl/healthz" -UseBasicParsing -TimeoutSec 2
            if ($hz.StatusCode -eq 200) { $gwReady = $true; break }
        } catch {}
    }
    if (-not $gwReady) { throw "Go Gateway failed to listen on $GatewayUrl" }

    Write-Host "[4/5] Booting Vite dev proxy on $ViteUrl (/ws -> ws://127.0.0.1:$GatewayPort)..." -ForegroundColor Yellow
    $env:VITE_PROXY_GATEWAY_URL = $GatewayUrl
    $env:VITE_PROXY_WS_URL = "ws://127.0.0.1:$GatewayPort"

    $viteBin = Join-Path $FrontendDir "node_modules\vite\bin\vite.js"
    $viteProc = Start-Process -FilePath "node" `
        -ArgumentList "`"$viteBin`" --host 127.0.0.1 --port $VitePort --strictPort" `
        -WorkingDirectory $FrontendDir `
        -PassThru `
        -NoNewWindow

    $viteReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $vr = Invoke-WebRequest -Uri "$ViteUrl/" -UseBasicParsing -TimeoutSec 2
            if ($vr.StatusCode -eq 200) { $viteReady = $true; break }
        } catch {}
    }
    if (-not $viteReady) { throw "Vite proxy failed to listen on $ViteUrl" }

    Write-Host "[5/5] Executing live WebSocket handshake, ping/pong & unsolicited broadcast via Vite /ws..." -ForegroundColor Yellow
    $probeJs = @'
const wsUrl = process.env.WS_TARGET_URL;
const probeUrl = process.env.PROBE_HTTP_URL;

const ws = new WebSocket(wsUrl);
let sawHello = false;
let sawPong = false;
let sawBroadcast = false;

const timeout = setTimeout(() => {
  console.error("Timed out waiting for live WebSocket push verification");
  process.exit(1);
}, 8000);

ws.addEventListener("open", () => {
  ws.send(JSON.stringify({ action: "client.ping", client_sent_at: Date.now() }));
});

ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(String(ev.data));
  if (msg.kind === "ws.hello") {
    sawHello = true;
    console.log("  -> WS Hello   : session=" + msg.session_id + " protocol=" + msg.protocol);
  } else if (msg.kind === "server.pong") {
    sawPong = true;
    console.log("  -> WS Pong RTT: server sequence=#" + msg.sequence + " clients=" + msg.connected_clients);
    const resp = await fetch(probeUrl, { method: "POST" });
    if (!resp.ok) {
      console.error("Failed triggering /v1/ws/probe:", resp.status);
      process.exit(1);
    }
  } else if (msg.kind === "tx.event" && msg.fraud_decision === "REVIEW") {
    sawBroadcast = true;
    console.log("  -> Live Push  : tx=" + msg.transaction_id + " amount_cents=" + msg.amount_cents + " decision=" + msg.fraud_decision + " seq=#" + msg.sequence);
    if (sawHello && sawPong && sawBroadcast) {
      clearTimeout(timeout);
      ws.close(1000, "Day 59 verification complete");
      process.exit(0);
    }
  }
});

ws.addEventListener("error", (err) => {
  console.error("WebSocket client error:", err);
  process.exit(1);
});
'@
    $env:WS_TARGET_URL = "ws://127.0.0.1:$VitePort/ws"
    $env:PROBE_HTTP_URL = "$GatewayUrl/v1/ws/probe?scenario=review"
    $probeJs | node -
    if ($LASTEXITCODE -ne 0) { throw "Live proxied WebSocket E2E test failed" }

    Write-Host "DAY_59_WEBSOCKET_LIVE_VERIFIED" -ForegroundColor Green
}
finally {
    Remove-Item Env:WS_TARGET_URL -ErrorAction SilentlyContinue
    Remove-Item Env:PROBE_HTTP_URL -ErrorAction SilentlyContinue
    if ($null -eq $prevPort) { Remove-Item Env:PORT -ErrorAction SilentlyContinue } else { $env:PORT = $prevPort }
    if ($null -eq $prevProxyGw) { Remove-Item Env:VITE_PROXY_GATEWAY_URL -ErrorAction SilentlyContinue } else { $env:VITE_PROXY_GATEWAY_URL = $prevProxyGw }
    if ($null -eq $prevProxyWs) { Remove-Item Env:VITE_PROXY_WS_URL -ErrorAction SilentlyContinue } else { $env:VITE_PROXY_WS_URL = $prevProxyWs }

    if ($null -ne $viteProc -and -not $viteProc.HasExited) {
        Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue
    }
    if ($null -ne $gwProc -and -not $gwProc.HasExited) {
        Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -Path $TempGatewayBin -Force -ErrorAction SilentlyContinue
    if ((Get-Location).Path -ne $RepoRoot) {
        Set-Location $RepoRoot
    }
}
