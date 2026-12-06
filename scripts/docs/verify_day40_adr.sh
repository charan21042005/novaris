#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 40 Concurrency ADR-002 Publication & Code-Parity Verifier
# FILE: scripts/docs/verify_day40_adr.sh
# ==============================================================================
# Beginner Note:
#   Verifies `docs/ADR-002-concurrency-design-decisions.md` & vault ADR-0015,
#   runs `-race` parity tests in `internal/concurrency` + `cmd/verifyadr`, and
#   executes `verifyadr` (`Outcome: ADR-002 published.`).
# ==============================================================================
set -euo pipefail

# Resolve repository root reliably whether invoked directly or from a subshell:
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

echo "[DAY 40 ADR] 1/3 Checking docs/ADR-002 publication files..."
test -s "docs/ADR-002-concurrency-design-decisions.md"
test -s "docs/adr/0015-concurrency-design-decisions-adr002.md"
ls -lh "docs/ADR-002-concurrency-design-decisions.md" "docs/adr/0015-concurrency-design-decisions-adr002.md"

echo "[DAY 40 ADR] 2/3 Running -race ADR parity & Spaced Recall unit tests..."
go test -race -v -count=1 ./services/gateway/internal/concurrency/... ./services/gateway/cmd/verifyadr/...

echo "[DAY 40 ADR] 3/3 Running 5-stage verifyadr certification CLI..."
go run ./services/gateway/cmd/verifyadr
