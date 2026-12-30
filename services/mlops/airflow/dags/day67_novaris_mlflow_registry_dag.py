# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 67 MLFLOW MODEL REGISTRY AIRFLOW DAG & SYNC ORCHESTRATION
# FILE: services/mlops/airflow/dags/day67_novaris_mlflow_registry_dag.py
# PURPOSE: Scheduled Apache Airflow DAG (`novaris_day67_mlflow_registry_sync`)
#          Synchronizing Training Runs, ONNX Artifacts, Aliases (`@production`,
#          `@staging`) & Quantitative Version Comparisons Inside MLflow Registry!
# ==============================================================================
#
# 📚 DAY 67 ORCHESTRATION TOPOLOGY (4-STAGE DETERMINISTIC DAG):
#
#   verify_mlflow_dag_topology        (Stage 1: Prove Kahn acyclicity + venv bin)
#               │
#               ▼
#   sync_versions_to_mlflow_registry  (Stage 2: Invoke app.cli_mlflow_registry)
#               │
#               ▼
#   audit_staging_vs_production_comparison  (Stage 3: Assert >=2 tracked versions)
#               │
#               ▼
#   emit_mlflow_registry_schedule_report    (Stage 4: Atomic .tmp -> JSON seal)
#
# ==============================================================================

from __future__ import annotations

from datetime import datetime, timezone
import json
import os
import subprocess
import sys
from typing import Any

# Guarantee helper resolution when Apache Airflow's DagBag imports directly from `dags/`:
_DAG_DIR = os.path.dirname(os.path.abspath(__file__))
if _DAG_DIR not in sys.path:
    sys.path.insert(0, _DAG_DIR)

from novaris_dag_utils import (  # noqa: E402
    build_novaris_default_args,
    resolve_fraud_ml_python,
    resolve_mlops_reports_dir,
    resolve_repo_root,
    verify_dag_is_acyclic,
)

# Canonical Airflow identifier & schedule (15 minutes after Day 66's 02:00 UTC retrain):
DAG_ID = "novaris_day67_mlflow_registry_sync"
DAG_SCHEDULE = os.environ.get("NOVARIS_DAY67_SCHEDULE", "15 2 * * *")

# Ordered vertices and directed edges forming a strict acyclic chain:
DAG_NODES = (
    "verify_mlflow_dag_topology",
    "sync_versions_to_mlflow_registry",
    "audit_staging_vs_production_comparison",
    "emit_mlflow_registry_schedule_report",
)

DAG_EDGES = (
    ("verify_mlflow_dag_topology", "sync_versions_to_mlflow_registry"),
    ("sync_versions_to_mlflow_registry", "audit_staging_vs_production_comparison"),
    ("audit_staging_vs_production_comparison", "emit_mlflow_registry_schedule_report"),
)

# UI stage metadata mirrored cleanly onto Go Gateway `/v1/mlops/mlflow/registry`:
DAG_TASK_STAGES = [
    {"task_id": "verify_mlflow_dag_topology", "stage": "1-kahn-topology"},
    {"task_id": "sync_versions_to_mlflow_registry", "stage": "2-mlflow-sync"},
    {"task_id": "audit_staging_vs_production_comparison", "stage": "3-version-audit"},
    {"task_id": "emit_mlflow_registry_schedule_report", "stage": "4-seal-receipt"},
]


def run_verify_mlflow_dag_topology(run_id: str = "manual__day67") -> dict[str, Any]:
    """Task 1: Prove Kahn O(V+E) acyclicity & confirm `fraud-ml` MLflow Python binary exists."""
    root = resolve_repo_root()
    # Validate graph invariants BEFORE executing any subprocess or SQLite write:
    topo_order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    # Locate isolated `services/fraud-ml/.venv` holding `mlflow`, `onnx`, & `xgboost`:
    py_bin = resolve_fraud_ml_python(root)
    return {
        "dag_id": DAG_ID,
        "schedule": DAG_SCHEDULE,
        "run_id": run_id,
        "topo_order": topo_order,
        "fraud_ml_python": str(py_bin),
        "repo_root": str(root),
    }


def run_sync_versions_to_mlflow_registry(env_payload: dict[str, Any]) -> dict[str, Any]:
    """Task 2: Invoke `app.cli_mlflow_registry` inside `fraud-ml` venv & parse JSON receipt."""
    root = resolve_repo_root()
    py_bin = resolve_fraud_ml_python(root)
    fraud_ml_dir = root / "services" / "fraud-ml"
    run_id = str(env_payload.get("run_id", "manual__day67"))

    # Critical Cross-OS Guard: When Airflow runs in WSL2 Ubuntu while invoking Windows `.exe`,
    # clear any Linux `/mnt/c/...` `NOVARIS_REPO_ROOT` env var so Python resolves Windows C:\ paths cleanly!
    sub_env = dict(os.environ)
    if str(py_bin).lower().endswith(".exe") and sub_env.get("NOVARIS_REPO_ROOT", "").startswith("/"):
        sub_env.pop("NOVARIS_REPO_ROOT", None)

    cmd = [
        str(py_bin),
        "-m",
        "app.cli_mlflow_registry",
        "--dag-id",
        DAG_ID,
        "--run-id",
        run_id,
    ]
    # Bounded 180s timeout prevents hung SQLite/process locks from wedging scheduler workers:
    proc = subprocess.run(
        cmd,
        cwd=str(fraud_ml_dir),
        env=sub_env,
        capture_output=True,
        text=True,
        check=True,
        timeout=180,
    )
    return json.loads(proc.stdout)


def run_audit_staging_vs_production_comparison(sync_payload: dict[str, Any]) -> dict[str, Any]:
    """Task 3: Assert >= 2 registered versions exist & safety comparison was evaluated."""
    total_versions = int(sync_payload.get("total_versions", 0))
    comparison = sync_payload.get("comparison") or {}
    # Reject degenerate single-version registries where `@staging` vs `@production` cannot compare:
    if total_versions < 2 or not comparison:
        raise RuntimeError(
            f"MLflow registry must track >= 2 comparable versions, got {total_versions}"
        )
    return {
        "total_versions": total_versions,
        "production_version": sync_payload.get("production_version"),
        "staging_version": sync_payload.get("staging_version"),
        "promotion_gate_passed": bool(comparison.get("promotion_gate_passed", False)),
        "gate_reason": str(comparison.get("gate_reason", "")),
    }


def run_emit_mlflow_registry_schedule_report(
    env_payload: dict[str, Any],
    sync_payload: dict[str, Any],
    audit_payload: dict[str, Any],
) -> dict[str, Any]:
    """Task 4: Merge Kahn Airflow DAG topology metadata cleanly into atomic JSON receipt."""
    root = resolve_repo_root()
    reports_dir = resolve_mlops_reports_dir(root)
    report_path = reports_dir / "day67_mlflow_registry_report.json"

    # Preserve complete version comparison block written by Task 2, adding DAG edges & timestamps:
    doc = (
        json.loads(report_path.read_text(encoding="utf-8"))
        if report_path.exists()
        else dict(sync_payload)
    )
    doc["dag_id"] = DAG_ID
    doc["schedule"] = DAG_SCHEDULE
    doc["topo_order"] = env_payload.get("topo_order", list(DAG_NODES))
    doc["tasks"] = DAG_TASK_STAGES
    doc["edges"] = [list(e) for e in DAG_EDGES]
    doc["updated_at_utc"] = datetime.now(timezone.utc).isoformat()

    # Atomic `.tmp -> replace()` avoids torn HTTP reads by concurrent Go Gateway `/v1/mlops/mlflow/registry`:
    tmp_path = reports_dir / "day67_mlflow_registry_report.json.tmp"
    tmp_path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(report_path)
    return {
        "report_path": str(report_path),
        "status": doc.get("status"),
        "total_versions": audit_payload.get("total_versions"),
        "promotion_gate_passed": audit_payload.get("promotion_gate_passed"),
    }


# Register the live Airflow TaskFlow DAG only when running inside an Airflow runtime (WSL2/Docker),
# keeping Windows pytest imports zero-dependency for pure task logic validation:
try:
    from airflow.decorators import dag, task  # type: ignore[import-not-found]

    @dag(
        dag_id=DAG_ID,
        description="Day 67 NOVARIS MLflow Model Registry Sync & Version Comparison DAG",
        schedule=DAG_SCHEDULE,
        start_date=datetime(2026, 12, 29, tzinfo=timezone.utc),
        catchup=False,
        max_active_runs=1,
        is_paused_upon_creation=False,
        default_args=build_novaris_default_args(retries=1, retry_delay_seconds=15),
        tags=["novaris", "day67", "mlops", "mlflow"],
    )
    def novaris_day67_mlflow_registry_pipeline():
        """Declarative 4-Stage MLflow Registry Sync & Version Comparison TaskFlow DAG."""

        @task(task_id="verify_mlflow_dag_topology")
        def t_topology(**context: Any) -> dict[str, Any]:
            dag_run = context.get("dag_run")
            run_id = getattr(dag_run, "run_id", "manual__unknown")
            return run_verify_mlflow_dag_topology(run_id=run_id)

        @task(task_id="sync_versions_to_mlflow_registry")
        def t_sync(env_res: dict[str, Any]) -> dict[str, Any]:
            return run_sync_versions_to_mlflow_registry(env_res)

        @task(task_id="audit_staging_vs_production_comparison")
        def t_audit(sync_res: dict[str, Any]) -> dict[str, Any]:
            return run_audit_staging_vs_production_comparison(sync_res)

        @task(task_id="emit_mlflow_registry_schedule_report")
        def t_emit(
            env_res: dict[str, Any], sync_res: dict[str, Any], audit_res: dict[str, Any]
        ) -> dict[str, Any]:
            return run_emit_mlflow_registry_schedule_report(env_res, sync_res, audit_res)

        env_xcom = t_topology()
        sync_xcom = t_sync(env_xcom)
        audit_xcom = t_audit(sync_xcom)
        t_emit(env_xcom, sync_xcom, audit_xcom)

    novaris_day67_dag = novaris_day67_mlflow_registry_pipeline()
except ImportError:
    novaris_day67_dag = None
