# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD (Phase 5, Day 58)
# FILE: scripts/frontend/verify_day58_ui.ps1
# PURPOSE: End-to-End Automated Verification of Tailwind v4, Shadcn UI, Responsive Nav & Themes
# ==============================================================================
#
# HOW THIS 5-STAGE DAY 58 GATE WORKS:
#   Stage [1/5]: Confirms `frontend/components.json` Shadcn manifest presence.
#   Stage [2/5]: Runs `tsc -b --noEmit` guaranteeing zero strict TypeScript errors.
#   Stage [3/5]: Executes `vitest run` (`10/10` specs across App + UI/Theme/Drawer).
#   Stage [4/5]: Builds `vite build` + inspects `dist/assets/*.css` to prove Rust
#                Oxide compiled real responsive & glass Tailwind utilities (`grid-cols-1`,
#                `backdrop-blur`) rather than empty CSS placeholders!
#   Stage [5/5]: Boots live Vite server on dedicated port 15173 (`--strictPort`)
#                probing HTTP 200 delivery of `tokens.css`, `button.tsx` & `SidebarNav.tsx`.
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FrontendDir = Join-Path $RepoRoot "frontend"
# Non-conflicting CI verification port keeping user's interactive `:5173` server intact:
$VitePort = 15173
$BaseUrl = "http://127.0.0.1:$VitePort"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 58 VERIFICATION: TailwindCSS v4 + Shadcn UI Shell    " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

Push-Location $FrontendDir
$viteProc = $null

try {
    if (-not (Test-Path (Join-Path $FrontendDir "node_modules"))) {
        Write-Host "[0/5] Installing npm dependencies cleanly..." -ForegroundColor Yellow
        npm install
        if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
    }

    Write-Host "[1/5] Checking Shadcn components.json contract..." -ForegroundColor Yellow
    if (-not (Test-Path (Join-Path $FrontendDir "components.json"))) {
        throw "Missing frontend/components.json"
    }

    Write-Host "[2/5] Running strict TypeScript check (npm run typecheck)..." -ForegroundColor Yellow
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "TypeScript typecheck failed" }

    Write-Host "[3/5] Running Vitest + Testing Library DOM specs (npm run test)..." -ForegroundColor Yellow
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Vitest suite failed" }

    Write-Host "[4/5] Building production Vite + Tailwind v4 CSS bundle (npm run build)..." -ForegroundColor Yellow
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Vite production build failed" }

    # Prove Tailwind v4 Oxide extracted real responsive grid & backdrop-blur utilities into CSS:
    $cssFiles = Get-ChildItem -Path (Join-Path $FrontendDir "dist\assets") -Filter "*.css"
    if (-not $cssFiles) { throw "Expected compiled Tailwind CSS chunk in dist/assets" }
    $cssText = ($cssFiles | Get-Content -Raw) -join "`n"
    if ($cssText -notmatch "grid-cols-1" -or $cssText -notmatch "backdrop-blur") {
        throw "Compiled TailwindCSS utilities missing from dist/assets/*.css"
    }

    Write-Host "[5/5] Booting live Vite dev server on $BaseUrl and probing Tailwind + Shadcn modules..." -ForegroundColor Yellow
    $viteBin = Join-Path $FrontendDir "node_modules\vite\bin\vite.js"
    $viteProc = Start-Process -FilePath "node" `
        -ArgumentList "`"$viteBin`" --host 127.0.0.1 --port $VitePort --strictPort" `
        -WorkingDirectory $FrontendDir `
        -PassThru `
        -NoNewWindow

    # Poll TCP socket cleanly for up to 10s until Vite dev server answers HTTP 200:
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

    # Probe compiled dual-theme stylesheet, Shadcn Button primitive & responsive SidebarNav over HTTP:
    $cssResp = Invoke-WebRequest -Uri "$BaseUrl/src/styles/tokens.css" -UseBasicParsing
    if ($cssResp.StatusCode -ne 200 -or $cssResp.Content -notmatch "data-theme='light'") {
        throw "/src/styles/tokens.css did not serve compiled Tailwind + dual-theme CSS"
    }

    $btnResp = Invoke-WebRequest -Uri "$BaseUrl/src/components/ui/button.tsx" -UseBasicParsing
    if ($btnResp.StatusCode -ne 200 -or $btnResp.Content -notmatch "buttonVariants") {
        throw "/src/components/ui/button.tsx did not compile via Vite ESM"
    }

    $sidebarResp = Invoke-WebRequest -Uri "$BaseUrl/src/components/SidebarNav.tsx" -UseBasicParsing
    if ($sidebarResp.StatusCode -ne 200 -or $sidebarResp.Content -notmatch "SidebarNav") {
        throw "/src/components/SidebarNav.tsx did not compile via Vite ESM"
    }

    Write-Host "  -> Compiled Tailwind CSS   : Verified grid-cols-1 + backdrop-blur in dist/assets/*.css" -ForegroundColor Green
    Write-Host "  -> GET /tokens.css         : HTTP 200 (Tailwind v4 + dark/light theme tokens compiled)" -ForegroundColor Green
    Write-Host "  -> GET /ui/button.tsx      : HTTP 200 (Shadcn cva + Radix Slot compiled)" -ForegroundColor Green
    Write-Host "  -> GET /SidebarNav.tsx     : HTTP 200 (Responsive nav rail + drawer compiled)" -ForegroundColor Green
    Write-Host "DAY_58_TAILWIND_SHADCN_SHELL_VERIFIED" -ForegroundColor Green
}
finally {
    if ($null -ne $viteProc -and -not $viteProc.HasExited) {
        Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
