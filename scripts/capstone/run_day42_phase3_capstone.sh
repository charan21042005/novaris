#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 42 CAPSTONE RUNNER (Linux / macOS / WSL2 64-Bit -race Full Verification)
# FILE: scripts/capstone/run_day42_phase3_capstone.sh
# ==============================================================================
# Runs full LLVM/Go dynamic race detection (`-race`) across:
#   - 10x Phase 3 Capstone Master Suite (`TestPhase3_CapstoneMasterCertification`)
#   - Cross-Phase Integrated Regression (`TestDay41_`) + 100-Test Catalog (`TestDay38_`)
#   - `cmd/phase3audit`, `cmd/verifyregression`, `cmd/verifytests`
#   - Independent `services/settlement` & `services/enrichment` workspace modules!
# ==============================================================================

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
export PATH="/usr/local/go/bin:${HOME}/go/bin:${PATH}"
cd "${REPO_ROOT}"

echo "[DAY 42 -race] 1/4 Running 10x Phase 3 Capstone + Day 41 + Day 38 -race suites..."
go test -race -count=1 -run "TestPhase3_CapstoneMasterCertification|TestDay41_|TestDay38_|TestDay39_" ./services/gateway

echo "[DAY 42 -race] 2/4 Running phase3audit, verifyregression, and verifytests under -race..."
go test -race -p 1 -count=1 ./services/gateway/cmd/phase3audit/... ./services/gateway/cmd/verifyregression/... ./services/gateway/cmd/verifytests/...

echo "[DAY 42 -race] 3/4 Running all Gateway internal packages & companion workspace modules under -race..."
go test -race -p 1 -count=1 ./services/gateway/internal/... ./services/settlement/... ./services/enrichment/...

echo "[DAY 42 -race] 4/4 Printing Final Phase 3 Capstone Certification..."
go run ./services/gateway/cmd/phase3audit

echo "[DAY 42 -race] PASS: ZERO RACE CONDITIONS VERIFIED ACROSS ALL 3 WORKSPACE MODULES!"
