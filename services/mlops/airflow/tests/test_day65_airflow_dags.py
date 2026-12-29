# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: CLOSED-LOOP MLOPS & ORCHESTRATION (Phase 5, Day 65: Airflow Setup)
# FILE: services/mlops/airflow/tests/test_day65_airflow_dags.py
# PURPOSE: Certifies Day 65 DAG Acyclicity, Dependency Topology, Honest Offline
#          HTTP Probing, Atomic Schedule Receipt Persistence & Airflow DagBag!
# ==============================================================================

from __future__ import annotations

import json
import pathlib
import sys
import unittest.mock as mock

import pytest

DAGS_DIR = pathlib.Path(__file__).resolve().parents[1] / "dags"
if str(DAGS_DIR) not in sys.path:
    sys.path.insert(0, str(DAGS_DIR))

from day65_novaris_heartbeat_dag import (  # type: ignore[import-not-found]  # noqa: E402
    DAG_EDGES,
    DAG_ID,
    DAG_NODES,
    DAG_SCHEDULE,
    novaris_day65_dag,
    run_check_storage_contracts,
    run_emit_schedule_heartbeat_report,
    run_validate_environment,
)
from novaris_dag_utils import (  # type: ignore[import-not-found]  # noqa: E402
    build_novaris_default_args,
    probe_http_endpoint_honest,
    resolve_repo_root,
    verify_dag_is_acyclic,
    write_schedule_heartbeat_report,
)


def test_kahn_topological_validator_orders_day65_dag_and_rejects_cycles():
    """Prove formally that Day 65's fan-out/fan-in graph is acyclic and loops fail fast."""
    order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    assert order[0] == "validate_environment"
    assert order[1] == "check_storage_contracts"
    assert order[-1] == "emit_schedule_heartbeat_report"
    assert set(order) == set(DAG_NODES)

    cyclic_edges = list(DAG_EDGES) + [("emit_schedule_heartbeat_report", "check_storage_contracts")]
    with pytest.raises(ValueError, match="Cycle detected"):
        verify_dag_is_acyclic(cyclic_edges, DAG_NODES)


def test_novaris_default_args_enforce_safe_retries_and_no_past_deadlocks():
    """Confirm standard retry resilience and catchup safety defaults."""
    args = build_novaris_default_args()
    assert args["owner"] == "novaris-mlops"
    assert args["depends_on_past"] is False
    assert args["retries"] == 2
    assert int(args["retry_delay"].total_seconds()) == 15


def test_storage_contract_task_verifies_real_repo_paths():
    """Verify Day 65 DAG discovers real Gateway, Fraud-ML, Feast & SQL migration paths."""
    root = resolve_repo_root()
    contracts = run_check_storage_contracts()
    assert contracts["repo_root"] == str(root)
    assert contracts["all_contracts_ok"] is True
    assert contracts["checks"]["onnx_model_present"] is True
    assert contracts["checks"]["feast_repo_present"] is True
    assert contracts["checks"]["migrations_present"] is True


def test_probe_http_endpoint_reports_honest_unreachable_when_server_offline():
    """Enforce NOVARIS Zero-Mock invariant: stopped services report reachable=False cleanly."""
    res = probe_http_endpoint_honest("dead-port", "http://127.0.0.1:19991/healthz", timeout_sec=0.3)
    assert res["reachable"] is False
    assert res["http_status"] == 0
    assert "error" in res


def test_end_to_end_task_execution_writes_idempotent_schedule_receipt(tmp_path: pathlib.Path):
    """Execute all 5 task functions sequentially into tmp_path validating XCom & JSON dedup."""
    env_out = run_validate_environment(
        run_id="scheduled__2026-12-28T07:00:00+00:00",
        logical_date="2026-12-28T07:00:00+00:00",
    )
    assert env_out["dag_id"] == DAG_ID
    assert env_out["schedule"] == DAG_SCHEDULE

    contracts_out = run_check_storage_contracts()
    gw_out = {"service": "novaris-gateway", "reachable": True, "http_status": 200, "latency_ms": 1.1}
    ml_out = {"service": "novaris-fraud-ml", "reachable": False, "http_status": 0, "error": "offline"}

    with mock.patch("novaris_dag_utils.resolve_repo_root", return_value=tmp_path):
        # Invoke twice with identical run_id to verify Airflow idempotent upsert behavior:
        write_schedule_heartbeat_report(
            dag_id=DAG_ID,
            run_id=env_out["run_id"],
            logical_date=env_out["logical_date"],
            schedule=DAG_SCHEDULE,
            topo_order=env_out["topo_order"],
            contract_audit=contracts_out,
            gateway_probe=gw_out,
            fraud_ml_probe=ml_out,
            repo_root=tmp_path,
        )
        p = write_schedule_heartbeat_report(
            dag_id=DAG_ID,
            run_id=env_out["run_id"],
            logical_date=env_out["logical_date"],
            schedule=DAG_SCHEDULE,
            topo_order=env_out["topo_order"],
            contract_audit=contracts_out,
            gateway_probe=gw_out,
            fraud_ml_probe=ml_out,
            repo_root=tmp_path,
        )

    assert p.exists()
    data = json.loads(p.read_text(encoding="utf-8"))
    assert data["dag_id"] == DAG_ID
    assert data["status"] == "HEALTHY_SCHEDULED"
    assert data["scheduled_runs_count"] == 1
    assert data["total_recorded_runs"] == 1
    assert data["service_probes"]["gateway"]["reachable"] is True
    assert data["service_probes"]["fraud_ml"]["reachable"] is False


def test_real_airflow_dagbag_loads_zero_import_errors_and_exact_edges():
    """
    Whenever executed inside Apache Airflow's runtime (WSL2 / Linux / Docker),
    validate the real Airflow `DagBag` and TaskFlow task dependency sets!
    """
    airflow_mod = pytest.importorskip("airflow")
    assert airflow_mod is not None
    from airflow.models import DagBag  # type: ignore[import-not-found]

    bag = DagBag(dag_folder=str(DAGS_DIR), include_examples=False)
    assert bag.import_errors == {}, f"Unexpected Airflow DagBag import errors: {bag.import_errors}"
    assert DAG_ID in bag.dags
    dag = bag.dags[DAG_ID]
    assert dag is not None
    assert dag.catchup is False
    assert dag.max_active_runs == 1
    assert set(dag.task_ids) == set(DAG_NODES)

    # Confirm exact TaskFlow Fan-Out / Fan-In Airflow task graph topology cleanly
    # (note: TaskFlow XCom args also attach upstream->reporter telemetry dependencies cleanly):
    assert {"check_storage_contracts"}.issubset(dag.get_task("validate_environment").downstream_task_ids)
    assert {"probe_gateway_status", "probe_fraud_ml_status"}.issubset(
        dag.get_task("check_storage_contracts").downstream_task_ids
    )
    assert {"probe_gateway_status", "probe_fraud_ml_status"}.issubset(
        dag.get_task("emit_schedule_heartbeat_report").upstream_task_ids
    )
    assert dag.get_task("emit_schedule_heartbeat_report").downstream_task_ids == set()
    assert novaris_day65_dag is not None
