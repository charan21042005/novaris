# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4 Capstone Review & Sign-Off - Day 56)
# FILE: services/fraud-ml/app/cli_phase4_capstone.py
# USAGE: .\.venv\Scripts\python.exe -m app.cli_phase4_capstone [--json]
# ==============================================================================
#
# 📚 BEGINNER'S CLI GUIDE TO `cli_phase4_capstone.py`:
#   Executes all 6 formal Phase 4 Capstone certification checks (`P4-CAP-01..06`),
#   writes `services/fraud-ml/reports/phase4_capstone_metrics.json` &
#   `services/fraud-ml/reports/phase4_capstone_report.md`, prints clean pass/fail
#   gate lines (or pure JSON via `--json` for CI dashboards), and exits non-zero
#   automatically if any Phase 4 milestone gate fails!
# ==============================================================================

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys

from app.config import Settings
from app.phase4_capstone import (
    run_phase4_capstone_audit,
    write_phase4_capstone_artifacts,
)


def main(argv: list[str] | None = None) -> int:
    """Parse flags, run Phase 4 Capstone gates, export reports & enforce exit code."""
    parser = argparse.ArgumentParser(
        description="Execute NOVARIS Day 56 Phase 4 Capstone 6-Gate Certification."
    )
    parser.add_argument(
        "--out-dir",
        default="reports",
        help="Output directory relative to `services/fraud-ml` for JSON/MD capstone reports.",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Emit pure JSON certification output cleanly to stdout for CI pipelines.",
    )
    args = parser.parse_args(argv)

    service_root = Path(__file__).resolve().parent.parent
    out_dir = Path(args.out_dir)
    if not out_dir.is_absolute():
        out_dir = service_root / out_dir

    cfg = Settings(environment="test")
    report = run_phase4_capstone_audit(settings=cfg, service_root=service_root)
    json_path, md_path = write_phase4_capstone_artifacts(report, out_dir)

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
    else:
        print("=" * 72)
        print(" NOVARIS PHASE 4 DAY 56 : FRAUD AI ENGINE CAPSTONE CERTIFICATION")
        print("=" * 72)
        for gate in report.gates:
            tag = "[PASS]" if gate.passed else "[FAIL]"
            print(f"{tag} {gate.gate_id} ({gate.days_covered}): {gate.summary}")
        print(f"Reports written -> {json_path} & {md_path}")
        print(f"Outcome: {report.outcome_certified}")

    return 0 if report.all_passed else 1


if __name__ == "__main__":
    sys.exit(main())
