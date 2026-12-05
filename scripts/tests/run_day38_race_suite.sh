#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 38 Full-Suite `-race` Detector Runner (Linux / macOS / WSL2 Bash)
# FILE: scripts/tests/run_day38_race_suite.sh
# ==============================================================================
# Beginner Note:
#   `-race` enables Go's ThreadSanitizer runtime engine on 64-bit Linux/macOS.
#   `-p 1` builds and executes packages sequentially for deterministic RAM usage.
#   `-count=1` disables Go test caching so every run executes live from scratch.
# ==============================================================================
set -euo pipefail
export PATH="${PATH}:/usr/local/go/bin"
export PATH="${PATH}:$(go env GOPATH)/bin"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

echo "[DAY 38] 1/3 Validating 5-Stage Day 38 Test Audit CLI (verifytests)..."
go run ./services/gateway/cmd/verifytests

echo "[DAY 38] 2/3 Running 100-Test Expanded Concurrent Suite (TestDay38_) with -race..."
go test -race -v -count=1 -run "TestDay38_" ./services/gateway

echo "[DAY 38] 3/3 Running Full Multi-Module Suite with -race..."
go test -race -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...

echo "[CERTIFIED] Full NOVARIS multi-module suite + 100 Day 38 concurrent tests PASSED with -race!"
