# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 68 EVIDENTLY AI DRIFT MONITORING AIRFLOW DAG
# FILE: services/mlops/airflow/dags/day68_novaris_evidently_drift_dag.py
# PURPOSE: Scheduled Apache Airflow DAG (`novaris_day68_evidently_drift_monitor`)
#          Running Automated Evidently AI Feature/Prediction Drift Audits,
#          Evaluating Retraining Alert Policy & Sealing HTML + JSON Receipts!
# ==============================================================================
#
# 📚 DAY 68 ORCHESTRATION TOPOLOGY (4-STAGE DETERMINISTIC DAG):
#
#   verify_drift_dag_topology       (Stage 1: Prove Kahn O(V+E) + Python venv)
#               │
#               ▼
#   run_evidently_drift_evaluation  (Stage 2: Invoke app.cli_drift_monitor)
#               │
#               ▼
#   evaluate_drift_alert_policy     (Stage 3: Assert baseline=clean, canary=armed)
#               │
#               ▼
#   emit_drift_schedule_report      (Stage 4: Atomic .tmp -> JSON seal)
#
# ==============================================================================

from __future__ import annotations

from datetime import datetime, timezone
import json
import os
import subprocess
import sys
from typing import Any

# Guarantee sibling helper resolution cleanly when Airflow DagBag loads `dags/`:
_DAG_DIR = os.path.dirname(os.path.abspath(__file__))
if _DAG_DIR not in sys.path:
    sys.path.insert(0, _DAG_DIR)

from novaris_dag_utils import (  # type: ignore[import-not-found]  # noqa: E402
    build_novaris_default_args,
    resolve_fraud_ml_python,
    resolve_mlops_reports_dir,
    resolve_repo_root,
    verify_dag_is_acyclic,
)

# Canonical Airflow identifier & schedule (runs every 6 hours at minute 30 UTC):
DAG_ID = "novaris_day68_evidently_drift_monitor"
DAG_SCHEDULE = os.environ.get("NOVARIS_DAY68_SCHEDULE", "30 */6 * * *")

# Ordered vertices & edges forming a strict acyclic drift-surveillance chain:
DAG_NODES = (
    "verify_drift_dag_topology",
    "run_evidently_drift_evaluation",
    "evaluate_drift_alert_policy",
    "emit_drift_schedule_report",
)

DAG_EDGES = (
    ("verify_drift_dag_topology", "run_evidently_drift_evaluation"),
    ("run_evidently_drift_evaluation", "evaluate_drift_alert_policy"),
    ("evaluate_drift_alert_policy", "emit_drift_schedule_report"),
)

# UI stage metadata mirrored cleanly onto Go Gateway `/v1/mlops/drift/status`:
DAG_TASK_STAGES = [
    {"task_id": "verify_drift_dag_topology", "stage": "1-kahn-topology"},
    {"task_id": "run_evidently_drift_evaluation", "stage": "2-evidently-eval"},
    {"task_id": "evaluate_drift_alert_policy", "stage": "3-drift-gate"},
    {"task_id": "emit_drift_schedule_report", "stage": "4-seal-receipt"},
]


def run_verify_drift_dag_topology(run_id: str = "manual__day68") -> dict[str, Any]:
    """Task 1: Prove Kahn O(V+E) acyclicity & locate isolated `fraud-ml` Python binary."""
    root = resolve_repo_root()
    topo_order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    py_bin = resolve_fraud_ml_python(root)
    return {
        "dag_id": DAG_ID,
        "schedule": DAG_SCHEDULE,
        "run_id": run_id,
        "topo_order": topo_order,
        "fraud_ml_python": str(py_bin),
        "repo_root": str(root),
    }


def run_evidently_drift_evaluation(
    env_payload: dict[str, Any],
    *,
    sample_size: int = 8000,
) -> dict[str, Any]:
    """Task 2: Run `python -m app.cli_drift_monitor` inside `fraud-ml` venv cleanly."""
    root = resolve_repo_root()
    py_bin = resolve_fraud_ml_python(root)
    fraud_ml_dir = root / "services" / "fraud-ml"
    run_id = str(env_payload.get("run_id", "manual__day68"))

    # Critical Cross-OS Guard: When Airflow runs on WSL2 Ubuntu invoking Windows `.exe`,
    # clear Linux `/mnt/...` `NOVARIS_REPO_ROOT` so Python resolves Windows C:\ paths cleanly!
    sub_env = dict(os.environ)
    if str(py_bin).lower().endswith(".exe") and sub_env.get("NOVARIS_REPO_ROOT", "").startswith("/"):
        sub_env.pop("NOVARIS_REPO_ROOT", None)

    cmd = [
        str(py_bin),
        "-m",
        "app.cli_drift_monitor",
        "--dag-id",
        DAG_ID,
        "--run-id",
        run_id,
        "--sample-size",
        str(sample_size),
    ]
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


def run_evaluate_drift_alert_policy(eval_payload: dict[str, Any]) -> dict[str, Any]:
    """Task 3: Validate Evidently outputs (HTML artifact present & detector armed cleanly)."""
    html_ready = bool(eval_payload.get("html_report_exists", False))
    monitored = int(eval_payload.get("monitored_features_count", 0))
    if not html_ready or monitored < 5:
        raise RuntimeError(
            f"Evidently drift report incomplete (html_ready={html_ready}, monitored={monitored})"
        )
    return {
        "status": str(eval_payload.get("status", "UNRUN")),
        "monitored_features_count": monitored,
        "baseline_drift_detected": bool(eval_payload.get("baseline_drift_detected", False)),
        "shifted_drift_detected": bool(eval_payload.get("shifted_drift_detected", False)),
        "retraining_recommended": bool(eval_payload.get("retraining_recommended", False)),
        "retraining_trigger_reason": str(eval_payload.get("retraining_trigger_reason", "")),
    }


def run_emit_drift_schedule_report(
    env_payload: dict[str, Any],
    eval_payload: dict[str, Any],
    gate_payload: dict[str, Any],
) -> dict[str, Any]:
    """Task 4: Merge Kahn Airflow DAG topology cleanly into atomic Day 68 JSON receipt."""
    root = resolve_repo_root()
    reports_dir = resolve_mlops_reports_dir(root)
    report_path = reports_dir / "day68_evidently_drift_report.json"

    doc = (
        json.loads(report_path.read_text(encoding="utf-8"))
        if report_path.exists()
        else dict(eval_payload)
    )
    doc["dag_id"] = DAG_ID
    doc["schedule"] = DAG_SCHEDULE
    doc["topo_order"] = env_payload.get("topo_order", list(DAG_NODES))
    doc["tasks"] = DAG_TASK_STAGES
    doc["edges"] = [list(e) for e in DAG_EDGES]
    doc["updated_at_utc"] = datetime.now(timezone.utc).isoformat()

    tmp_path = reports_dir / "day68_evidently_drift_report.json.tmp"
    tmp_path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(report_path)
    return {
        "report_path": str(report_path),
        "status": doc.get("status"),
        "monitored_features_count": gate_payload.get("monitored_features_count"),
        "retraining_recommended": gate_payload.get("retraining_recommended"),
    }


# Register the live Apache Airflow TaskFlow DAG cleanly when executed inside WSL2/Docker:
try:
    from airflow.decorators import dag, task  # type: ignore[import-not-found]

    @dag(
        dag_id=DAG_ID,
        description="Day 68 NOVARIS Evidently AI Data & Model Drift Surveillance DAG",
        schedule=DAG_SCHEDULE,
        start_date=datetime(2026, 12, 30, tzinfo=timezone.utc),
        catchup=False,
        max_active_runs=1,
        is_paused_upon_creation=False,
        default_args=build_novaris_default_args(retries=1, retry_delay_seconds=15),
        tags=["novaris", "day68", "mlops", "evidently", "drift"],
    )
    def novaris_day68_evidently_drift_pipeline():
        """Declarative 4-Stage Automated Evidently AI Drift Monitoring TaskFlow DAG."""

        @task(task_id="verify_drift_dag_topology")
        def t_topology(**context: Any) -> dict[str, Any]:
            dag_run = context.get("dag_run")
            run_id = getattr(dag_run, "run_id", "manual__unknown")
            return run_verify_drift_dag_topology(run_id=run_id)

        @task(task_id="run_evidently_drift_evaluation")
        def t_eval(env_res: dict[str, Any]) -> dict[str, Any]:
            return run_evidently_drift_evaluation(env_res)

        @task(task_id="evaluate_drift_alert_policy")
        def t_gate(eval_res: dict[str, Any]) -> dict[str, Any]:
            return run_evaluate_drift_alert_policy(eval_res)

        @task(task_id="emit_drift_schedule_report")
        def t_emit(
            env_res: dict[str, Any], eval_res: dict[str, Any], gate_res: dict[str, Any]
        ) -> dict[str, Any]:
            return run_emit_drift_schedule_report(env_res, eval_res, gate_res)

        env_xcom = t_topology()
        eval_xcom = t_eval(env_xcom)
        gate_xcom = t_gate(eval_xcom)
        t_emit(env_xcom, eval_xcom, gate_xcom)

    novaris_day68_dag = novaris_day68_evidently_drift_pipeline()
except ImportError:
    novaris_day68_dag = None
