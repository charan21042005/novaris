#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 56 Phase 4 Capstone Wrapper (`scripts/fraud_ml/`)
# ==============================================================================
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
exec bash "${REPO_ROOT}/scripts/capstone/run_day56_phase4_capstone.sh" "$@"
