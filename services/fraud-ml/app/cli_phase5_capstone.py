# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: PHASE 5 CAPSTONE CLI SIGN-OFF RUNNER (Day 70)
# FILE: services/fraud-ml/app/cli_phase5_capstone.py
# USAGE: python -m app.cli_phase5_capstone [--out-dir services/fraud-ml/reports/day70]
# ==============================================================================
#
# 📚 BEGINNER'S CLI ENTRYPOINT GUIDE:
#    Invokes `run_phase5_capstone_audit()` across all 6 Python/MLOps/Contract
#    gates (including a live Day 70 end-to-end retrain -> MLflow promote ->
#    Evidently drift -> FastAPI hot-reload re-run), writes machine-readable JSON
#    + styled Markdown artifacts, and exits 0 ONLY when 6/6 gates certify green!
# ==============================================================================

from __future__ import annotations

import argparse
from pathlib import Path
import sys
from typing import List, Optional

from app.drift_monitor import default_repo_root
from app.phase5_capstone import (
    run_phase5_capstone_audit,
    write_phase5_capstone_artifacts,
)


def main(argv: Optional[List[str]] = None) -> int:
    repo_root = default_repo_root()
    parser = argparse.ArgumentParser(
        description="Run NOVARIS Day 70 Phase 5 Capstone Sign-Off & Full MLOps Loop Re-Run",
    )
    parser.add_argument(
        "--out-dir",
        type=Path,
        default=repo_root / "services" / "fraud-ml" / "reports" / "day70",
        help="Directory to write phase5_capstone_metrics.json & phase5_capstone_report.md",
    )
    parser.add_argument(
        "--canonical-report",
        type=Path,
        default=repo_root / "services" / "mlops" / "reports" / "day70_phase5_capstone_report.json",
        help="Canonical JSON report path read by cross-OS verifiers",
    )
    args = parser.parse_args(argv)

    print("==============================================================================")
    print(" NOVARIS DAY 70 :: PHASE 5 CAPSTONE SIGN-OFF (FRONTEND + MLOPS COMPLETE)")
    print("==============================================================================")
    report = run_phase5_capstone_audit(repo_root=repo_root)
    json_path, md_path = write_phase5_capstone_artifacts(
        report,
        args.out_dir,
        canonical_report_path=args.canonical_report,
    )

    for g in report.gates:
        badge = "PASS" if g.passed else "FAIL"
        print(f" [{badge}] {g.gate_id} ({g.days_covered}) :: {g.pillar_title}")
        print(f"        -> {g.summary}")

    print("------------------------------------------------------------------------------")
    print(f" Result   : {report.passed_gates}/{report.total_gates} gates passed ({report.status})")
    print(f" Outcome  : {report.outcome_certified}")
    print(f" Artifact : {json_path}")
    print(f" Markdown : {md_path}")
    print("==============================================================================")
    return 0 if report.all_passed else 1


if __name__ == "__main__":
    sys.exit(main())
