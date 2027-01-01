# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 69 END-TO-END MLOPS INTEGRATION AIRFLOW DAG
# FILE: services/mlops/airflow/dags/day69_novaris_mlops_integration_dag.py
# PURPOSE: Scheduled Apache Airflow DAG (`novaris_day69_e2e_mlops_loop`)
#          Orchestrating the Full Retrain -> Register -> Promote -> Deploy ->
#          Live Score -> Rollback Safety Loop End-to-End!
# ==============================================================================
#
# 📚 DAY 69 ORCHESTRATION TOPOLOGY (5-STAGE DETERMINISTIC CLOSED LOOP):
#
#   verify_integration_dag_topology (Stage 1: Kahn O(V+E) + Python venv check)
#                 │
#                 ▼
#   run_closed_loop_integration     (Stage 2: Execute app.cli_mlops_loop E2E)
#                 │
#                 ▼
#   verify_live_scoring_transition  (Stage 3: Assert SHA-256 switched + <12ms SLA)
#                 │
#                 ▼
#   verify_rollback_safety_guard    (Stage 4: Assert v1 rollback & v2 restore OK)
#                 │
#                 ▼
#   emit_integration_loop_receipt   (Stage 5: Atomic .tmp -> JSON topology seal)
#
# 💡 ARCHITECTURE LESSON FOR BEGINNERS (`WHY TASK SEPARATION MATTERS`):
#    Airflow runs inside a lightweight Linux orchestration container/WSL2 venv,
#    while XGBoost, ONNX Runtime, MLflow, and Evidently live in `services/fraud-ml/.venv`.
#    By invoking `cli_mlops_loop` cleanly via `subprocess.run(...)` with XCom-tracked
#    validation gates downstream (Tasks 3–5), Airflow stays slim, restarts are crisp,
#    and partial failures halt before promoting broken badges to Go Gateway!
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

# Canonical Airflow identifier & schedule (runs daily at 03:30 UTC after retraining & drift):
DAG_ID = "novaris_day69_e2e_mlops_loop"
DAG_SCHEDULE = os.environ.get("NOVARIS_DAY69_SCHEDULE", "30 3 * * *")

# Ordered vertices & edges forming a strict 5-stage acyclic integration pipeline:
DAG_NODES = (
    "verify_integration_dag_topology",
    "run_closed_loop_integration",
    "verify_live_scoring_transition",
    "verify_rollback_safety_guard",
    "emit_integration_loop_receipt",
)

DAG_EDGES = (
    ("verify_integration_dag_topology", "run_closed_loop_integration"),
    ("run_closed_loop_integration", "verify_live_scoring_transition"),
    ("verify_live_scoring_transition", "verify_rollback_safety_guard"),
    ("verify_rollback_safety_guard", "emit_integration_loop_receipt"),
)

# UI stage metadata mirrored cleanly onto Go Gateway `/v1/mlops/integration/status`:
DAG_TASK_STAGES = [
    {"task_id": "verify_integration_dag_topology", "stage": "1-kahn-topology"},
    {"task_id": "run_closed_loop_integration", "stage": "2-e2e-loop-exec"},
    {"task_id": "verify_live_scoring_transition", "stage": "3-live-score-gate"},
    {"task_id": "verify_rollback_safety_guard", "stage": "4-rollback-guard"},
    {"task_id": "emit_integration_loop_receipt", "stage": "5-seal-receipt"},
]


def run_verify_integration_dag_topology(run_id: str = "manual__day69") -> dict[str, Any]:
    """Task 1: Prove Kahn O(V+E) acyclicity & locate isolated `fraud-ml` Python binary."""
    # Resolve monorepo root cleanly across both Linux WSL2 `/mnt/...` and Windows `C:\...`:
    root = resolve_repo_root()
    # Formally certify zero cycles before spawning expensive XGBoost/Evidently compute:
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


def run_closed_loop_integration(
    env_payload: dict[str, Any],
    *,
    sample_size: int = 4000,
    n_estimators: int = 120,
) -> dict[str, Any]:
    """Task 2: Run `python -m app.cli_mlops_loop` inside `fraud-ml` venv and read receipt."""
    root = resolve_repo_root()
    py_bin = resolve_fraud_ml_python(root)
    fraud_ml_dir = root / "services" / "fraud-ml"
    reports_dir = resolve_mlops_reports_dir(root)
    report_path = reports_dir / "day69_mlops_integration_report.json"
    run_id = str(env_payload.get("run_id", "manual__day69"))

    # Cross-OS Guard: When Airflow runs on WSL2 Ubuntu invoking Windows `.exe`,
    # clear Linux `/mnt/...` NOVARIS_REPO_ROOT so Python resolves Windows paths cleanly!
    sub_env = dict(os.environ)
    if str(py_bin).lower().endswith(".exe") and sub_env.get("NOVARIS_REPO_ROOT", "").startswith("/"):
        sub_env.pop("NOVARIS_REPO_ROOT", None)

    cmd = [
        str(py_bin),
        "-m",
        "app.cli_mlops_loop",
        "--dag-id",
        DAG_ID,
        "--run-id",
        run_id,
        "--sample-size",
        str(sample_size),
        "--n-estimators",
        str(n_estimators),
    ]
    # Execute full 5-stage Python E2E harness cleanly; `check=True` aborts DAG on non-zero exit:
    subprocess.run(
        cmd,
        cwd=str(fraud_ml_dir),
        env=sub_env,
        capture_output=True,
        text=True,
        check=True,
        timeout=300,
    )
    if not report_path.is_file():
        raise FileNotFoundError(f"Expected Day 69 receipt missing after CLI run: {report_path}")
    # Return decoded dictionary over Airflow XCom so Tasks 3–4 audit quantitative metrics directly:
    return json.loads(report_path.read_text(encoding="utf-8"))


def run_verify_live_scoring_transition(loop_payload: dict[str, Any]) -> dict[str, Any]:
    """Task 3: Assert the promoted model SHA-256 & version reached `/v1/score` under SLA."""
    reached = bool(loop_payload.get("new_model_reached_scoring_service", False))
    zero_down = bool(loop_payload.get("zero_downtime_verified", False))
    base_sha = str(loop_payload.get("baseline_onnx_sha256", ""))
    prom_sha = str(loop_payload.get("promoted_onnx_sha256", ""))
    probes = loop_payload.get("scoring_probes") or []

    # Guard against stale reloads: candidate SHA-256 MUST differ cryptographically from baseline!
    if not reached or not zero_down or not base_sha or not prom_sha or base_sha == prom_sha:
        raise RuntimeError(
            f"Live scoring transition check failed (reached={reached}, "
            f"zero_downtime={zero_down}, sha_changed={base_sha != prom_sha})"
        )
    # Require EVERY live probe to prove switched HTTP headers AND sub-12ms ORT latency:
    if not probes or not all(
        bool(p.get("sha256_switched")) and bool(p.get("within_sla_12ms")) for p in probes
    ):
        raise RuntimeError("One or more live /v1/score probes failed SHA-256 switch or <=12ms SLA.")

    return {
        "new_model_reached_scoring_service": True,
        "zero_downtime_verified": True,
        "live_after_version": str(loop_payload.get("live_after_version", "")),
        "live_after_sha256_prefix": str(loop_payload.get("live_after_sha256_prefix", "")),
        "probe_count": len(probes),
    }


def run_verify_rollback_safety_guard(loop_payload: dict[str, Any]) -> dict[str, Any]:
    """Task 4: Certify instant rollback to v1 & atomic restoration to promoted v2 succeeded."""
    # Never declare integration complete unless emergency fallback revert `v2 -> v1` works!
    rb_ok = bool(loop_payload.get("rollback_restore_verified", False))
    if not rb_ok:
        raise RuntimeError("Day 69 emergency rollback & restore safety invariant failed!")
    return {
        "rollback_restore_verified": True,
        "rollback_verified_version": str(loop_payload.get("rollback_verified_version", "")),
        "restored_final_version": str(loop_payload.get("restored_final_version", "")),
    }


def run_emit_integration_loop_receipt(
    env_payload: dict[str, Any],
    loop_payload: dict[str, Any],
    score_gate: dict[str, Any],
    rollback_gate: dict[str, Any],
) -> dict[str, Any]:
    """Task 5: Seal Kahn Airflow DAG topology cleanly into atomic Day 69 JSON receipt."""
    root = resolve_repo_root()
    reports_dir = resolve_mlops_reports_dir(root)
    report_path = reports_dir / "day69_mlops_integration_report.json"

    # Merge Airflow DAG vertices/edges into persisted receipt so React renders live DAG metadata:
    doc = (
        json.loads(report_path.read_text(encoding="utf-8"))
        if report_path.exists()
        else dict(loop_payload)
    )
    doc["dag_id"] = DAG_ID
    doc["schedule"] = DAG_SCHEDULE
    doc["topo_order"] = env_payload.get("topo_order", list(DAG_NODES))
    doc["tasks"] = DAG_TASK_STAGES
    doc["edges"] = [list(e) for e in DAG_EDGES]
    doc["updated_at_utc"] = datetime.now(timezone.utc).isoformat()

    # POSIX atomic write-temp-and-replace prevents Go Gateway from reading half-written JSON:
    tmp_path = reports_dir / "day69_mlops_integration_report.json.tmp"
    tmp_path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(report_path)
    return {
        "report_path": str(report_path),
        "status": doc.get("status"),
        "live_after_version": score_gate.get("live_after_version"),
        "rollback_restore_verified": rollback_gate.get("rollback_restore_verified"),
    }


# Register the live Apache Airflow TaskFlow DAG cleanly when executed inside WSL2/Docker:
try:
    from airflow.decorators import dag, task  # type: ignore[import-not-found]

    @dag(
        dag_id=DAG_ID,
        description="Day 69 NOVARIS Closed-Loop MLOps End-to-End Integration Verification DAG",
        schedule=DAG_SCHEDULE,
        start_date=datetime(2027, 1, 1, tzinfo=timezone.utc),
        catchup=False,
        max_active_runs=1,
        is_paused_upon_creation=False,
        default_args=build_novaris_default_args(retries=1, retry_delay_seconds=15),
        tags=["novaris", "day69", "mlops", "integration", "hot-reload"],
    )
    def novaris_day69_e2e_mlops_integration_pipeline():
        """Declarative 5-Stage End-to-End Retrain -> MLflow -> Live Score TaskFlow DAG."""

        @task(task_id="verify_integration_dag_topology")
        def t_topology(**context: Any) -> dict[str, Any]:
            dag_run = context.get("dag_run")
            run_id = getattr(dag_run, "run_id", "manual__unknown")
            return run_verify_integration_dag_topology(run_id=run_id)

        @task(task_id="run_closed_loop_integration")
        def t_loop(env_res: dict[str, Any]) -> dict[str, Any]:
            return run_closed_loop_integration(env_res)

        @task(task_id="verify_live_scoring_transition")
        def t_score_gate(loop_res: dict[str, Any]) -> dict[str, Any]:
            return run_verify_live_scoring_transition(loop_res)

        @task(task_id="verify_rollback_safety_guard")
        def t_rollback_gate(
            loop_res: dict[str, Any], _score_gate: dict[str, Any]
        ) -> dict[str, Any]:
            return run_verify_rollback_safety_guard(loop_res)

        @task(task_id="emit_integration_loop_receipt")
        def t_emit(
            env_res: dict[str, Any],
            loop_res: dict[str, Any],
            score_gate: dict[str, Any],
            rollback_gate: dict[str, Any],
        ) -> dict[str, Any]:
            return run_emit_integration_loop_receipt(
                env_res, loop_res, score_gate, rollback_gate
            )

        # Explicitly wire acyclic dependency graph cleanly via TaskFlow XCom futures:
        env_xcom = t_topology()
        loop_xcom = t_loop(env_xcom)
        score_xcom = t_score_gate(loop_xcom)
        rb_xcom = t_rollback_gate(loop_xcom, score_xcom)
        t_emit(env_xcom, loop_xcom, score_xcom, rb_xcom)

    novaris_day69_dag = novaris_day69_e2e_mlops_integration_pipeline()
except ImportError:
    # Allow pure-Python Windows unit environments without Apache Airflow installed to import `run_*`:
    novaris_day69_dag = None
