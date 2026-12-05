# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 37 RESOURCE R1 + LAB L2: Automated Delve (dlv) Concurrency Debug Session
# FILE: scripts/debug/delve_debug_race.ps1
# ==============================================================================
#
# 📚 BEGINNER DELVE DEBUGGER GUIDE:
#   Delve (`dlv`) is the official Go source-level debugger allowing engineers to pause
#   running goroutines at any critical section (`LockOrGet`, `ExecuteSettlement`),
#   inspect mutex-protected maps, dump ALL live goroutine call stacks (`goroutines`),
#   and inspect local variables (`locals`) right when concurrency bugs occur!
#
# Usage:
#   .\scripts\debug\delve_debug_race.ps1              # Runs automated headless Delve trace
#   .\scripts\debug\delve_debug_race.ps1 -Interactive # Launches interactive `(dlv)` shell
# ==============================================================================
param(
    [switch]$Interactive
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $RepoRoot

$DlvExe = $null
$PathDlv = Get-Command "dlv" -ErrorAction SilentlyContinue
if ($PathDlv) {
    $DlvExe = $PathDlv.Source
} else {
    $GoPathDlv = Join-Path (go env GOPATH) "bin\dlv.exe"
    if (Test-Path $GoPathDlv) { $DlvExe = $GoPathDlv }
}
if (-not $DlvExe) {
    throw "Delve (dlv) not found. Install via: `$env:CGO_ENABLED='0'; go install github.com/go-delve/delve/cmd/dlv@latest"
}

Write-Host "[DAY 37 DELVE] Using Delve binary: $DlvExe" -ForegroundColor Cyan
& $DlvExe version

if ($Interactive) {
    Write-Host "[DAY 37 DELVE] Opening interactive debugger on services/gateway..." -ForegroundColor Yellow
    & $DlvExe test ./services/gateway -- -test.run TestDay37_AllKnownRacesResolvedMasterSuite
    exit $LASTEXITCODE
}

# Build headless Delve command script verifying live breakpoint inspection on LockOrGet.
# Beginner Note:
#   `break` pauses the test the exact nanosecond ANY goroutine enters `LockOrGet`,
#   `frame 0` selects the top stack frame (inside LockOrGet),
#   `locals` prints stack variables like `trimmedKey` and `now`,
#   `args` prints the incoming function arguments (`key`, `ttl`),
#   `goroutines -t` dumps every live goroutine stack trace across the entire process!
$InitScript = Join-Path $env:TEMP "novaris_d37_dlv_init.txt"
@"
break github.com/charan21042005/novaris/services/gateway.(*InMemoryIdempotencyStore).LockOrGet
continue
frame 0
locals
args
goroutines -t
clearall
continue
exit
"@ | Set-Content -Path $InitScript -Encoding Ascii

try {
    Write-Host "[DAY 37 DELVE] Attaching Delve breakpoint onto InMemoryIdempotencyStore.LockOrGet & inspecting live stack..." -ForegroundColor Green
    # Pass --allow-non-terminal-interactive=true so automated CI/terminal runners can execute --init scripts without a TTY,
    # and quote '-test.run=...' as one literal Go flag token so PowerShell does not split on '.run'.
    & $DlvExe test ./services/gateway --allow-non-terminal-interactive=true --init $InitScript -- "-test.run=TestDay37_AllKnownRacesResolvedMasterSuite/Subtest1"
    if ($LASTEXITCODE -ne 0) { throw "Delve headless session exited with code $LASTEXITCODE" }
    Write-Host "[CERTIFIED] Delve live breakpoint inspection & TestDay37 passed cleanly!" -ForegroundColor Green
} finally {
    Remove-Item $InitScript -Force -ErrorAction SilentlyContinue
}
