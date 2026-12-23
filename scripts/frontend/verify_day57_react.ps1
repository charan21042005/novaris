# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD (Phase 5, Day 57)
# FILE: scripts/frontend/verify_day57_react.ps1
# PURPOSE: End-to-End Automated Verification of TypeScript, Vitest, Build & Live Vite Server
# ==============================================================================
#
# HOW THIS 4-STAGE CI VERIFICATION WORKS:
#   Stage [1/4]: `npm run typecheck` (`tsc -b --noEmit`) proves zero strict TS errors.
#   Stage [2/4]: `npm run test` (`vitest run`) executes all 5 JSDOM Virtual DOM specs.
#   Stage [3/4]: `npm run build` proves TypeScript + Vite Rolldown emit `dist/index.html`.
#   Stage [4/4]: Boots an isolated live Vite ESM server on port 15173 (`--strictPort`)
#                and fetches `/`, `/@vite/client`, `/src/main.tsx`, and `/src/App.tsx`
#                over real HTTP TCP sockets, cleanly stopping the PID in `finally`.
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FrontendDir = Join-Path $RepoRoot "frontend"
# Dedicated non-conflicting verification port so interactive `5173` dev tabs stay untouched:
$VitePort = 15173
$BaseUrl = "http://127.0.0.1:$VitePort"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 57 VERIFICATION: React 19 + TypeScript + Vite Shell  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

Push-Location $FrontendDir
$viteProc = $null

try {
    if (-not (Test-Path (Join-Path $FrontendDir "node_modules"))) {
        Write-Host "[0/4] Installing npm dependencies cleanly..." -ForegroundColor Yellow
        npm install
        if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
    }

    Write-Host "[1/4] Running strict TypeScript check (npm run typecheck)..." -ForegroundColor Yellow
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "TypeScript typecheck failed" }

    Write-Host "[2/4] Running Vitest + Testing Library DOM specs (npm run test)..." -ForegroundColor Yellow
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Vitest suite failed" }

    Write-Host "[3/4] Building production Vite bundle (npm run build)..." -ForegroundColor Yellow
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Vite production build failed" }
    if (-not (Test-Path (Join-Path $FrontendDir "dist\index.html"))) {
        throw "Expected dist/index.html after Vite build"
    }

    Write-Host "[4/4] Booting live Vite dev server on $BaseUrl and probing ESM delivery..." -ForegroundColor Yellow
    $viteBin = Join-Path $FrontendDir "node_modules\vite\bin\vite.js"
    # Bind explicitly to IPv4 127.0.0.1 with --strictPort so Windows DNS never delays on ::1:
    $viteProc = Start-Process -FilePath "node" `
        -ArgumentList "`"$viteBin`" --host 127.0.0.1 --port $VitePort --strictPort" `
        -WorkingDirectory $FrontendDir `
        -PassThru `
        -NoNewWindow

    # Poll TCP socket cleanly for up to 10 seconds (40 x 250ms) until Vite responds HTTP 200:
    $ready = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $resp = Invoke-WebRequest -Uri "$BaseUrl/" -UseBasicParsing -TimeoutSec 2
            if ($resp.StatusCode -eq 200) {
                $ready = $true
                break
            }
        } catch {
            # Wait for Vite socket bind
        }
    }
    if (-not $ready) { throw "Vite dev server failed to respond on $BaseUrl within 10s" }

    # Probe 1: Single-root HTML entry page contains <div id="root"></div> and ESM script tag:
    $htmlResp = Invoke-WebRequest -Uri "$BaseUrl/" -UseBasicParsing
    if ($htmlResp.Content -notmatch '<div id="root"></div>') {
        throw "index.html missing <div id='root'></div>"
    }
    if ($htmlResp.Content -notmatch '/src/main\.tsx') {
        throw "index.html missing /src/main.tsx ESM entrypoint"
    }

    # Probe 2: Vite HMR runtime module answers over HTTP:
    $clientResp = Invoke-WebRequest -Uri "$BaseUrl/@vite/client" -UseBasicParsing
    if ($clientResp.StatusCode -ne 200) {
        throw "/@vite/client HMR module failed with status $($clientResp.StatusCode)"
    }

    # Probe 3 & 4: Native TSX files compile on demand to browser-executable JavaScript:
    $mainTsxResp = Invoke-WebRequest -Uri "$BaseUrl/src/main.tsx" -UseBasicParsing
    if ($mainTsxResp.StatusCode -ne 200 -or $mainTsxResp.Content -notmatch 'createRoot') {
        throw "/src/main.tsx did not compile cleanly via Vite ESM"
    }

    $appTsxResp = Invoke-WebRequest -Uri "$BaseUrl/src/App.tsx" -UseBasicParsing
    if ($appTsxResp.StatusCode -ne 200 -or $appTsxResp.Content -notmatch 'BlankWorkspaceCanvas') {
        throw "/src/App.tsx did not serve expected compiled component tree"
    }

    Write-Host "  -> GET /                  : HTTP 200 (<div id='root'></div> verified)" -ForegroundColor Green
    Write-Host "  -> GET /@vite/client      : HTTP 200 (HMR client active)" -ForegroundColor Green
    Write-Host "  -> GET /src/main.tsx      : HTTP 200 (React 19 createRoot compiled)" -ForegroundColor Green
    Write-Host "  -> GET /src/App.tsx       : HTTP 200 (Blank shell JSX compiled)" -ForegroundColor Green
    Write-Host "DAY_57_REACT_VITE_SHELL_VERIFIED" -ForegroundColor Green
}
finally {
    # Always terminate ephemeral background Vite server cleanly on both pass and fail:
    if ($null -ne $viteProc -and -not $viteProc.HasExited) {
        Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
