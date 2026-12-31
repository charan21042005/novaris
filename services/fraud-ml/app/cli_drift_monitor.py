# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4 & 6: DAY 68 EVIDENTLY AI DRIFT MONITORING CLI RUNNER
# FILE: services/fraud-ml/app/cli_drift_monitor.py
# PURPOSE: Zero-Interactive CLI Entrypoint Executing Live Evidently AI (`0.7.23`)
#          Data, Prediction & Classification Drift Surveillance Across NOVARIS
#          Holdout vs Shifted Attack Canary Windows (`HTML + Atomic JSON Seal`)
# ==============================================================================
#
# 📚 HOW THIS CLI BRIDGES DATA SCIENCE -> AIRFLOW -> GO GATEWAY -> CHROME UI:
#    1. Scheduled Execution: Apache Airflow Task 2 (`run_evidently_drift_evaluation`)
#       invokes `python -m app.cli_drift_monitor` inside `services/fraud-ml/.venv`,
#       capturing standard JSON output cleanly via XCom without fragile screen parsing.
#    2. Dual Artifact Output:
#       - Interactive Evidently HTML Dashboards (`services/mlops/reports/*.html`)
#         for visual human drill-downs (gitignored to protect clone size).
#       - Compact Atomic JSON Telemetry (`services/mlops/reports/day68_evidently_drift_report.json`)
#         swapped via `.tmp -> os.replace()` for concurrent Go Gateway polling!
# ==============================================================================

from __future__ import annotations

import argparse
import json
import sys

from app.drift_monitor import run_day68_drift_monitoring


def main(argv: list[str] | None = None) -> int:
    """Parse CLI scheduling flags, execute dual-window Evidently audit & emit JSON."""
    parser = argparse.ArgumentParser(
        description="Run NOVARIS Day 68 Evidently AI Drift Surveillance"
    )
    # Identify producing Airflow DAG & exact execution run (`scheduled__...` or manual):
    parser.add_argument("--dag-id", default="novaris_day68_evidently_drift_monitor")
    parser.add_argument("--run-id", default="manual__cli_day68")
    # Stratified sample size balances ~99.9% KS/PSI statistical power against <15s runtime:
    parser.add_argument("--sample-size", type=int, default=8000)
    args = parser.parse_args(argv)

    # Execute end-to-end reference vs holdout/canary audit and flush atomic HTML + JSON receipts:
    report = run_day68_drift_monitoring(
        dag_id=args.dag_id,
        run_id=args.run_id,
        sample_size=args.sample_size,
    )
    # Print serialized JSON payload cleanly on stdout for shell / Airflow XCom capture:
    print(json.dumps(report.to_dict(), indent=2))
    return 0


if __name__ == "__main__":
    # Propagate explicit POSIX exit code (`0` pass, non-zero failure) to Airflow scheduler:
    sys.exit(main())
