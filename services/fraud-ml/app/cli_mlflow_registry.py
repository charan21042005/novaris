# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: MLFLOW REGISTRY CLI ENTRYPOINT (Phase 5, Day 67: MLflow Registry)
# FILE: services/fraud-ml/app/cli_mlflow_registry.py
# PURPOSE: Deterministic Command-Line Sync, Version Comparison & Atomic Promotion
#          Wrapper Invocable Directly or From Apache Airflow Tasks (`Day 67`)
# ==============================================================================

from __future__ import annotations

import argparse
import json
from pathlib import Path
from typing import Optional

from app.mlflow_registry import (
    DEFAULT_EXPERIMENT_NAME,
    DEFAULT_REGISTERED_MODEL_NAME,
    default_repo_root,
    promote_model_version_to_production,
    resolve_mlflow_paths,
    sync_novaris_mlflow_registry,
)


def main(argv: Optional[list[str]] = None) -> int:
    parser = argparse.ArgumentParser(
        description="Synchronize & audit NOVARIS MLflow Model Registry (`Day 67`)."
    )
    parser.add_argument("--repo-root", type=str, default=None, help="NOVARIS repository root.")
    parser.add_argument("--dag-id", type=str, default="novaris_day67_mlflow_registry_sync")
    parser.add_argument("--run-id", type=str, default="manual__day67_cli")
    parser.add_argument("--experiment-name", type=str, default=DEFAULT_EXPERIMENT_NAME)
    parser.add_argument("--model-name", type=str, default=DEFAULT_REGISTERED_MODEL_NAME)
    parser.add_argument(
        "--promote-staging",
        action="store_true",
        help="Promote current @staging version to @production if safety gates pass.",
    )
    parser.add_argument(
        "--skip-challenger",
        action="store_true",
        help="Skip optional Day 67 shadow challenger benchmark logging.",
    )
    args = parser.parse_args(argv)

    root = Path(args.repo_root).resolve() if args.repo_root else default_repo_root()
    report = sync_novaris_mlflow_registry(
        repo_root=root,
        experiment_name=args.experiment_name,
        registered_model_name=args.model_name,
        dag_id=args.dag_id,
        run_id=args.run_id,
        include_challenger_tuning_run=not args.skip_challenger,
    )

    if args.promote_staging and report.staging_version is not None:
        tracking_uri, _, _ = resolve_mlflow_paths(repo_root=root)
        promote_model_version_to_production(
            tracking_uri=tracking_uri,
            registered_model_name=args.model_name,
            candidate_version=report.staging_version,
        )
        report = sync_novaris_mlflow_registry(
            repo_root=root,
            experiment_name=args.experiment_name,
            registered_model_name=args.model_name,
            dag_id=args.dag_id,
            run_id=args.run_id,
            include_challenger_tuning_run=not args.skip_challenger,
        )

    print(json.dumps(report.to_dict(), indent=2))
    return 0 if report.status == "MLFLOW_REGISTRY_VERIFIED" else 1


if __name__ == "__main__":
    raise SystemExit(main())
