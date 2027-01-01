# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: MLOPS & FRONTEND CONSOLE (Phase 5, Day 69: MLOps Integration)
# FILE: services/fraud-ml/app/cli_mlops_loop.py
# PURPOSE: Standalone CLI & Airflow PythonOperator Target Executing Full E2E
#          Closed-Loop Integration (Drift -> Retrain -> MLflow -> Live Reload)
# ==============================================================================
"""CLI runner driving NOVARIS Day 69 End-to-End Closed-Loop Verification."""

from __future__ import annotations

import argparse
from pathlib import Path
import sys
from typing import Optional

from .drift_monitor import default_repo_root
from .mlops_loop import run_day69_full_mlops_loop


def parse_args(argv: Optional[list[str]] = None) -> argparse.Namespace:
    """Parse CLI arguments cleanly for both Windows PowerShell and WSL2 Airflow."""
    parser = argparse.ArgumentParser(
        description="Execute full NOVARIS Day 69 Retrain -> MLflow -> Live Scoring loop."
    )
    parser.add_argument(
        "--repo-root",
        type=Path,
        default=None,
        help="Optional explicit repository root (defaults to auto-detected NOVARIS root).",
    )
    parser.add_argument(
        "--dag-id",
        type=str,
        default="novaris_day69_e2e_mlops_loop",
        help="Airflow DAG identifier stamped onto atomic JSON receipt.",
    )
    parser.add_argument(
        "--run-id",
        type=str,
        default="manual__day69_cli",
        help="Airflow/CLI execution run identifier.",
    )
    parser.add_argument(
        "--sample-size",
        type=int,
        default=4000,
        help="Window row size for Day 68 Evidently Drift Surveillance trigger.",
    )
    parser.add_argument(
        "--n-estimators",
        type=int,
        default=120,
        help="XGBoost boosting rounds for Day 66 candidate training.",
    )
    parser.add_argument(
        "--scoring-url",
        type=str,
        default=None,
        help="Optional live HTTP scoring URL (e.g. http://127.0.0.1:8090); uses ASGI TestClient when omitted.",
    )
    parser.add_argument(
        "--report-out",
        type=Path,
        default=None,
        help="Optional custom output path for Day 69 atomic JSON receipt.",
    )
    return parser.parse_args(argv)


def main(argv: Optional[list[str]] = None) -> int:
    """Run Day 69 E2E integration verification and emit concise operator report."""
    args = parse_args(argv)
    root = args.repo_root.resolve() if args.repo_root else default_repo_root()

    report = run_day69_full_mlops_loop(
        repo_root=root,
        dag_id=args.dag_id,
        run_id=args.run_id,
        sample_size=args.sample_size,
        n_estimators=args.n_estimators,
        scoring_base_url=args.scoring_url,
        report_out_path=args.report_out,
    )

    print(
        f"[NOVARIS Day 69] status={report.status} | "
        f"new_model_reached_scoring_service={report.new_model_reached_scoring_service} | "
        f"zero_downtime={report.zero_downtime_verified} | "
        f"rollback_restore={report.rollback_restore_verified}"
    )
    print(
        f"[NOVARIS Day 69] promoted=v{report.mlflow_promoted_version} "
        f"sha256={report.live_after_sha256_prefix} "
        f"swap_ms={report.live_swap_ms:.2f}ms total_loop_ms={report.total_loop_ms:.1f}ms"
    )
    for st in report.stage_timings:
        print(f"  - [{st.status}] {st.stage_name} ({st.duration_ms:.1f}ms): {st.summary}")
    return 0 if report.status == "MLOPS_INTEGRATION_VERIFIED" else 1


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
