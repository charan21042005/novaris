#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 41 Full Integrated Phases 1–3 Regression Runner (Bash / WSL2 / CI)
# FILE: scripts/regression/run_day41_full_regression.sh
# ==============================================================================
# Beginner Note:
#   Runs full 64-bit `-race` tests across ALL 3 Go workspace modules
#   (`services/gateway`, `services/settlement`, `services/enrichment`), optional live `k6`
#   if installed, and finishes with `go run ./services/gateway/cmd/verifyregression`!
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

echo "[DAY 41 REGRESSION] 1/3 Running full -race Go regression across ALL 3 workspace modules..."
go test -race -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...

echo "[DAY 41 REGRESSION] 2/3 Running integrated Phases 1-3 E2E test with -race..."
go test -race -v -count=1 -run "TestDay41_Phases1To3IntegratedRegressionSuite" ./services/gateway

echo "[DAY 41 REGRESSION] 3/3 Running 6-Stage verifyregression certification CLI..."
go run ./services/gateway/cmd/verifyregression
