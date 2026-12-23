# ==============================================================================
# NOVARIS: Day 56 Phase 4 Capstone Wrapper (`scripts/fraud_ml/`)
# Delegates cleanly to `scripts/capstone/run_day56_phase4_capstone.ps1`.
# ==============================================================================
$ErrorActionPreference = "Stop"
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
& (Join-Path $RepoRoot "scripts\capstone\run_day56_phase4_capstone.ps1")
exit $LASTEXITCODE
