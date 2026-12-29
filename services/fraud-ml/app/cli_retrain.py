# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4 & 6: CLOSED-LOOP RETRAINING CLI RUNNER (Phase 5, Day 66)
# FILE: services/fraud-ml/app/cli_retrain.py
# USAGE: python -m app.cli_retrain [--run-id scheduled__...] [--json]
# PURPOSE: Entrypoint Invoked Both by Humans AND Apache Airflow Task 4 Subprocess
# ==============================================================================

from __future__ import annotations

import argparse
import os
from pathlib import Path
import json
from typing import List, Optional

from app.retrain_pipeline import run_closed_loop_retraining


def _default_repo_root() -> Path:
    # `<repo>/services/fraud-ml/app/cli_retrain.py` -> parents[3] == `<repo>`
    env_val = os.environ.get("NOVARIS_REPO_ROOT", "").strip()
    if env_val and Path(env_val).exists():
        return Path(env_val)
    return Path(__file__).resolve().parents[3]


def build_arg_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="NOVARIS Day 66 Closed-Loop XGBoost + ONNX Retraining CLI"
    )
    parser.add_argument(
        "--run-id",
        type=str,
        default="manual__day66_cli",
        help="Airflow or CLI execution identifier (`scheduled__...` or `manual__...`).",
    )
    parser.add_argument(
        "--logical-date",
        type=str,
        default="",
        help="ISO-8601 UTC logical interval timestamp passed from Airflow context.",
    )
    parser.add_argument(
        "--dag-id",
        type=str,
        default="novaris_day66_nightly_retraining",
        help="Airflow DAG identifier stamped inside JSON receipt.",
    )
    parser.add_argument(
        "--schedule",
        type=str,
        default=os.environ.get("NOVARIS_DAY66_SCHEDULE", "0 2 * * *"),
        help="Cron expression associated with the retraining schedule.",
    )
    parser.add_argument(
        "--min-labels",
        type=int,
        default=20,
        help="Minimum verified analyst verdicts required before retraining fires.",
    )
    parser.add_argument(
        "--n-estimators",
        type=int,
        default=120,
        help="Candidate XGBoost boosting tree count.",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Print structured JSON summary strictly onto stdout cleanly for Airflow XCom.",
    )
    return parser


def main(argv: Optional[List[str]] = None) -> int:
    args = build_arg_parser().parse_args(argv)
    repo_root = _default_repo_root()
    gw_url = os.environ.get("NOVARIS_GATEWAY_URL", "http://127.0.0.1:8080")
    pg_dsn = os.environ.get("NOVARIS_POSTGRES_DSN") or os.environ.get("DATABASE_URL")

    report = run_closed_loop_retraining(
        repo_root=repo_root,
        run_id=args.run_id,
        logical_date=args.logical_date,
        dag_id=args.dag_id,
        schedule=args.schedule,
        gateway_url=gw_url,
        postgres_dsn=pg_dsn,
        min_verified_labels=args.min_labels,
        n_estimators=args.n_estimators,
    )

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
        return 0

    vl = report.verified_labels
    cm = report.candidate_metrics or {}
    cal = report.calibration
    op = report.onnx_parity
    print("========================================================================")
    print(" NOVARIS Phase 5 - Day 66 Closed-Loop XGBoost + ONNX Retraining")
    print("========================================================================")
    print(f"DAG / Run ID     : {report.dag_id} ({report.run_id})")
    print(f"Status           : {report.status}")
    print(
        f"Verified Labels  : total={vl.total_verified_rows} "
        f"(CONFIRMED_FRAUD={vl.confirmed_fraud_count}, FALSE_POSITIVE={vl.false_positive_count})"
    )
    if cm:
        print(
            f"Candidate Holdout: PR-AUC={cm.get('pr_auc'):.4f} ROC={cm.get('roc_auc'):.4f} "
            f"P={cm.get('precision'):.4f} R={cm.get('recall'):.4f} F1={cm.get('f1'):.4f}"
        )
    if cal:
        print(
            f"Calibration      : Brier={cal.brier_score:.6f} LogLoss={cal.log_loss_value:.6f} "
            f"ECE={cal.expected_calibration_error:.6f}"
        )
    if op:
        print(
            f"Candidate ONNX   : {report.candidate_onnx_path} ({report.candidate_onnx_bytes:,} B, "
            f"sha256={report.candidate_onnx_sha256[:12]}..., max_diff={op.max_abs_diff_prob:.2e})"
        )
    print(f"Outcome Gate     : {report.outcome_certified}")
    print("========================================================================")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
