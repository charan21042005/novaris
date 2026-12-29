# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: CLOSED-LOOP MLOPS & ORCHESTRATION (Phase 5, Day 65: Airflow Setup)
# FILE: services/mlops/airflow/dags/day65_novaris_heartbeat_dag.py
# PURPOSE: First Scheduled NOVARIS Apache Airflow DAG (`novaris_day65_pipeline_heartbeat`)
#          Proving Topological Dependency Ordering, Fan-Out / Fan-In TaskFlow,
#          XCom Metadata Passing, Retries, & Verified Scheduled Execution!
# ==============================================================================
#
# 📚 DAY 65 CONCEPT — DIRECTED ACYCLIC GRAPH (DAG):
#    Every node is an atomic idempotent unit of work (`Task`), and every `>>`
#    arrow is a strict upstream-before-downstream dependency edge:
#
#      validate_environment
#              │
#              ▼
#      check_storage_contracts
#         ┌─────────┴─────────┐
#         ▼                   ▼
#   probe_gateway       probe_fraud_ml      <── Parallel Fan-Out Tasks
#         └─────────┬─────────┘
#                   ▼
#      emit_schedule_heartbeat_report        <── Fan-In Synchronization Gate
#
#    Why `catchup=False` & `max_active_runs=1`?
#      1. `catchup=False` prevents Airflow from suddenly launching dozens of old
#         missed cron runs between `start_date` and today when first unpaused!
#      2. `max_active_runs=1` guarantees serialized execution so concurrent ticks
#         never overlap or race on model/report artifacts.
# ==============================================================================

from __future__ import annotations

from datetime import datetime, timezone
import os
import sys
from typing import Any

# Ensure sibling `novaris_dag_utils` imports reliably across both Airflow DagBag
# dynamic Python imports AND direct `pytest` invocation from any working dir:
_DAG_DIR = os.path.dirname(os.path.abspath(__file__))
if _DAG_DIR not in sys.path:
    sys.path.insert(0, _DAG_DIR)

from novaris_dag_utils import (  # noqa: E402
    build_novaris_default_args,
    check_storage_and_model_contracts,
    probe_http_endpoint_honest,
    verify_dag_is_acyclic,
    write_schedule_heartbeat_report,
)

DAG_ID = "novaris_day65_pipeline_heartbeat"
# Cron `* * * * *` schedules every minute (`60s`) so Day 65 local scheduler verification
# observes a genuine wall-clock `scheduled__...` execution automatically without waiting 24h!
DAG_SCHEDULE = "* * * * *"
DAG_NODES = (
    "validate_environment",
    "check_storage_contracts",
    "probe_gateway_status",
    "probe_fraud_ml_status",
    "emit_schedule_heartbeat_report",
)
DAG_EDGES = (
    ("validate_environment", "check_storage_contracts"),
    ("check_storage_contracts", "probe_gateway_status"),
    ("check_storage_contracts", "probe_fraud_ml_status"),
    ("probe_gateway_status", "emit_schedule_heartbeat_report"),
    ("probe_fraud_ml_status", "emit_schedule_heartbeat_report"),
)


def run_validate_environment(run_id: str = "local", logical_date: str = "") -> dict[str, Any]:
    """Task 1: Verify topological graph acyclicity (`Kahn's Algorithm`) & execution context."""
    topo_order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    return {
        "dag_id": DAG_ID,
        "schedule": DAG_SCHEDULE,
        "run_id": run_id,
        "logical_date": logical_date or datetime.now(timezone.utc).isoformat(),
        "topo_order": topo_order,
        "python_version": sys.version.split()[0],
    }


def run_check_storage_contracts() -> dict[str, Any]:
    """Task 2: Audit ONNX weights, Feast feature_store.yaml, SQL migrations & Gateway tree."""
    return check_storage_and_model_contracts()


def run_probe_gateway_status() -> dict[str, Any]:
    """Task 3a (Fan-Out): Probe Go Gateway `/healthz` honestly with zero mock fallback."""
    gw_base = os.environ.get("NOVARIS_GATEWAY_URL", "http://127.0.0.1:8080").rstrip("/")
    return probe_http_endpoint_honest("novaris-gateway", f"{gw_base}/healthz")


def run_probe_fraud_ml_status() -> dict[str, Any]:
    """Task 3b (Fan-Out): Probe Python Fraud-ML `/ready` honestly with zero mock fallback."""
    ml_base = os.environ.get("NOVARIS_FRAUD_ML_URL", "http://127.0.0.1:8090").rstrip("/")
    return probe_http_endpoint_honest("novaris-fraud-ml", f"{ml_base}/ready")


def run_emit_schedule_heartbeat_report(
    env_payload: dict[str, Any],
    contract_payload: dict[str, Any],
    gw_payload: dict[str, Any],
    ml_payload: dict[str, Any],
) -> dict[str, Any]:
    """Task 4 (Fan-In): Merge upstream XCom results and emit persisted JSON schedule seal."""
    report_path = write_schedule_heartbeat_report(
        dag_id=DAG_ID,
        run_id=str(env_payload.get("run_id", "local")),
        logical_date=str(env_payload.get("logical_date", "")),
        schedule=DAG_SCHEDULE,
        topo_order=env_payload.get("topo_order", list(DAG_NODES)),
        contract_audit=contract_payload,
        gateway_probe=gw_payload,
        fraud_ml_probe=ml_payload,
    )
    return {
        "report_path": str(report_path),
        "run_id": env_payload.get("run_id"),
        "all_contracts_ok": contract_payload.get("all_contracts_ok"),
    }


# Register the live Apache Airflow DAG only when `airflow` is present in the runtime
# (allows lightweight Windows hosts to unit-test task functions seamlessly via pytest!):
try:
    from airflow.decorators import dag, task  # type: ignore[import-not-found]

    @dag(
        dag_id=DAG_ID,
        description="Day 65 NOVARIS Airflow Setup: fan-out/fan-in pipeline validation & scheduled heartbeat",
        schedule=DAG_SCHEDULE,
        start_date=datetime(2026, 12, 28, tzinfo=timezone.utc),
        catchup=False,
        max_active_runs=1,
        is_paused_upon_creation=False,
        default_args=build_novaris_default_args(retries=2, retry_delay_seconds=15),
        tags=["novaris", "day65", "mlops", "airflow-setup"],
    )
    def novaris_day65_heartbeat_pipeline():
        """Declarative Airflow TaskFlow DAG (`validate -> contracts -> [gw, ml] -> seal`)."""

        @task(task_id="validate_environment")
        def validate_environment_task(**context: Any) -> dict[str, Any]:
            dag_run = context.get("dag_run")
            run_id = getattr(dag_run, "run_id", "manual__unknown")
            logical_dt = str(context.get("logical_date", ""))
            return run_validate_environment(run_id=run_id, logical_date=logical_dt)

        @task(task_id="check_storage_contracts")
        def check_storage_contracts_task(_env: dict[str, Any]) -> dict[str, Any]:
            return run_check_storage_contracts()

        @task(task_id="probe_gateway_status")
        def probe_gateway_status_task(_contracts: dict[str, Any]) -> dict[str, Any]:
            return run_probe_gateway_status()

        @task(task_id="probe_fraud_ml_status")
        def probe_fraud_ml_status_task(_contracts: dict[str, Any]) -> dict[str, Any]:
            return run_probe_fraud_ml_status()

        @task(task_id="emit_schedule_heartbeat_report")
        def emit_schedule_heartbeat_report_task(
            env_res: dict[str, Any],
            contract_res: dict[str, Any],
            gw_res: dict[str, Any],
            ml_res: dict[str, Any],
        ) -> dict[str, Any]:
            return run_emit_schedule_heartbeat_report(env_res, contract_res, gw_res, ml_res)

        env_xcom = validate_environment_task()
        contracts_xcom = check_storage_contracts_task(env_xcom)
        gw_xcom = probe_gateway_status_task(contracts_xcom)
        ml_xcom = probe_fraud_ml_status_task(contracts_xcom)
        emit_schedule_heartbeat_report_task(env_xcom, contracts_xcom, gw_xcom, ml_xcom)

    novaris_day65_dag = novaris_day65_heartbeat_pipeline()
except ImportError:
    novaris_day65_dag = None
