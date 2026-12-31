# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4 & 6: DAY 68 EVIDENTLY AI DRIFT MONITORING CLI
# FILE: services/fraud-ml/app/cli_drift_monitor.py
# PURPOSE: Command-Line Runner & Airflow Task 2 Entrypoint Executing Real
#          Evidently AI (`0.7.23`) Data/Model Drift Audits & Emitting Compact JSON
# ==============================================================================

from __future__ import annotations

import argparse
import json
import sys

from app.drift_monitor import run_day68_drift_monitoring


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Run NOVARIS Day 68 Evidently AI Drift Surveillance")
    parser.add_argument("--dag-id", default="novaris_day68_evidently_drift_monitor")
    parser.add_argument("--run-id", default="manual__cli_day68")
    parser.add_argument("--sample-size", type=int, default=8000)
    args = parser.parse_args(argv)

    report = run_day68_drift_monitoring(
        dag_id=args.dag_id,
        run_id=args.run_id,
        sample_size=args.sample_size,
    )
    print(json.dumps(report.to_dict(), indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())
