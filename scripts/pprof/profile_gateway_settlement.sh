#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 39 Automated Gateway & Settlement Worker `go tool pprof` Runner
# FILE: scripts/pprof/profile_gateway_settlement.sh
# ==============================================================================
# Beginner Note:
#   Captures CPU + Heap protobuf profiles (`cpu.pprof`, `mem.pprof`) for both
#   Gateway & Settlement Worker, prints Top-12 cumulative bottlenecks via
#   `go tool pprof -top`, and certifies Day 39 via `cmd/verifypprof`.
#   Compiling `-o "${OUT_DIR}/gateway.test"` keeps test binaries out of repo root!
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

OUT_DIR="${TMPDIR:-/tmp}/novaris_pprof_day39"
TEST_BIN="${OUT_DIR}/gateway.test"
mkdir -p "${OUT_DIR}"

echo "[DAY 39 PPROF] 1/3 Capturing Gateway CPU & Heap profiles..."
# `-run=^$` skips non-benchmark unit tests so profiles measure only the benchmark loop:
go test "-o=${TEST_BIN}" -run='^$' -bench='BenchmarkDay39_GatewayFullPipelineProfile' -benchtime=2s -benchmem \
  "-cpuprofile=${OUT_DIR}/gateway_cpu.pprof" "-memprofile=${OUT_DIR}/gateway_mem.pprof" ./services/gateway

echo "[DAY 39 PPROF] Gateway CPU Top-12 (-cum):"
go tool pprof -top -cum -nodecount=12 "${TEST_BIN}" "${OUT_DIR}/gateway_cpu.pprof"

echo "[DAY 39 PPROF] 2/3 Capturing Settlement Worker CPU & Heap profiles..."
go test "-o=${TEST_BIN}" -run='^$' -bench='BenchmarkDay39_SettlementWorkerProfile' -benchtime=2s -benchmem \
  "-cpuprofile=${OUT_DIR}/settlement_cpu.pprof" "-memprofile=${OUT_DIR}/settlement_mem.pprof" ./services/gateway

echo "[DAY 39 PPROF] Settlement Alloc Objects Top-12:"
go tool pprof -top -alloc_objects -nodecount=12 "${TEST_BIN}" "${OUT_DIR}/settlement_mem.pprof"

echo "[DAY 39 PPROF] 3/3 Running verifypprof CLI certification..."
go run ./services/gateway/cmd/verifypprof
