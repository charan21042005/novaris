# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 69 E2E MLOPS INTEGRATION AIRFLOW DAG TESTS
# FILE: services/mlops/airflow/tests/test_day69_integration_dags.py
# PURPOSE: Certifies Day 69 DAG Acyclicity (`Kahn O(V+E)`), Live Scoring Transition
#          Gate, Rollback Guard, Atomic Report Seal & Live Airflow `DagBag` (`0` Errors)!
# ==============================================================================
#
# 📚 TESTING STRATEGY FOR BEGINNERS (`4 Pipeline Safety Invariants`):
#    1. Graph Acyclicity (`test_day69_kahn_topological_order_and_cycle_rejection`):
#       Proves the 5 integration tasks form a strict Directed Acyclic Graph and injects
#       a synthetic cycle (`emit -> run_loop`) confirming Kahn's algorithm raises `ValueError`.
#    2. Python Runtime Bridge (`test_verify_day69_topology_locates_fraud_ml_python`):
#       Verifies Task 1 locates `services/fraud-ml/.venv` reliably across Windows/WSL2.
#    3. Fail-Closed Transition & Rollback Gates (`test_verify_live_scoring_transition_and_rollback_gates`):
#       Ensures stale `SHA-256` hashes or failed rollbacks raise `RuntimeError` immediately.
#    4. Live Airflow `DagBag` Check (`test_real_airflow_dagbag_loads_day69_dag_cleanly`):
#       Parses `day69_novaris_mlops_integration_dag.py` with Apache Airflow's real loader
#       guaranteeing `0` import errors, `catchup=False` & serialized `max_active_runs=1`.
# ==============================================================================

from __future__ import annotations

import json
import pathlib
import sys

import pytest

# Resolve sibling `dags/` directory cleanly so pytest discovers modules outside Airflow home:
DAGS_DIR = pathlib.Path(__file__).resolve().parents[1] / "dags"
if str(DAGS_DIR) not in sys.path:
    sys.path.insert(0, str(DAGS_DIR))

from day69_novaris_mlops_integration_dag import (  # type: ignore[import-not-found]  # noqa: E402
    DAG_EDGES,
    DAG_ID,
    DAG_NODES,
    DAG_TASK_STAGES,
    run_emit_integration_loop_receipt,
    run_verify_integration_dag_topology,
    run_verify_live_scoring_transition,
    run_verify_rollback_safety_guard,
)
from novaris_dag_utils import verify_dag_is_acyclic  # type: ignore[import-not-found]  # noqa: E402


def test_day69_kahn_topological_order_and_cycle_rejection():
    """Prove formally that Day 69 5-stage integration DAG is strictly acyclic."""
    order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    assert order == list(DAG_NODES)

    # Inject illegal circular edge verifying Kahn's algorithm halts cyclic dependencies:
    cyclic = list(DAG_EDGES) + [("emit_integration_loop_receipt", "run_closed_loop_integration")]
    with pytest.raises(ValueError, match="Cycle detected"):
        verify_dag_is_acyclic(cyclic, DAG_NODES)


def test_verify_day69_topology_locates_fraud_ml_python():
    """Confirm Task 1 resolves `services/fraud-ml` Python interpreter cleanly."""
    res = run_verify_integration_dag_topology("manual__pytest_d69")
    assert res["dag_id"] == DAG_ID
    assert res["topo_order"] == list(DAG_NODES)
    assert pathlib.Path(res["fraud_ml_python"]).exists()


def test_verify_live_scoring_transition_and_rollback_gates():
    """Verify Task 3 & Task 4 fail closed when SHA-256 switch or rollback fails."""
    # Construct canonical valid XCom payload representing healthy Drift -> Reload -> Rollback run:
    good_payload = {
        "status": "MLOPS_INTEGRATION_VERIFIED",
        "new_model_reached_scoring_service": True,
        "zero_downtime_verified": True,
        "rollback_restore_verified": True,
        "baseline_onnx_sha256": "a" * 64,
        "promoted_onnx_sha256": "b" * 64,
        "live_after_version": "v2",
        "live_after_sha256_prefix": "b" * 16,
        "rollback_verified_version": "v1",
        "restored_final_version": "v2",
        "scoring_probes": [
            {"probe_name": "p1", "sha256_switched": True, "within_sla_12ms": True},
        ],
    }
    score_ok = run_verify_live_scoring_transition(good_payload)
    assert score_ok["new_model_reached_scoring_service"] is True
    assert score_ok["probe_count"] == 1

    rb_ok = run_verify_rollback_safety_guard(good_payload)
    assert rb_ok["rollback_restore_verified"] is True

    # Identical baseline vs promoted SHA-256 proves weights did NOT change -> must fail closed!
    bad_same_sha = dict(good_payload, promoted_onnx_sha256="a" * 64)
    with pytest.raises(RuntimeError, match="Live scoring transition check failed"):
        run_verify_live_scoring_transition(bad_same_sha)

    # Unverified rollback guard must halt DAG before stamping green receipt:
    bad_rb = dict(good_payload, rollback_restore_verified=False)
    with pytest.raises(RuntimeError, match="rollback"):
        run_verify_rollback_safety_guard(bad_rb)


def test_emit_integration_loop_receipt_merges_topology(tmp_path: pathlib.Path, monkeypatch):
    """Verify Task 5 seals atomic Day 69 receipt with Kahn DAG topology cleanly."""
    # Redirect NOVARIS_REPO_ROOT cleanly into isolated tempdir so host reports stay untouched:
    monkeypatch.setenv("NOVARIS_REPO_ROOT", str(tmp_path))
    rep_dir = tmp_path / "services" / "mlops" / "reports"
    rep_dir.mkdir(parents=True, exist_ok=True)
    seed = {"status": "MLOPS_INTEGRATION_VERIFIED", "live_after_version": "v2"}
    (rep_dir / "day69_mlops_integration_report.json").write_text(
        json.dumps(seed), encoding="utf-8"
    )

    res = run_emit_integration_loop_receipt(
        {"topo_order": list(DAG_NODES)},
        seed,
        {"live_after_version": "v2"},
        {"rollback_restore_verified": True},
    )
    assert res["status"] == "MLOPS_INTEGRATION_VERIFIED"
    saved = json.loads(
        (rep_dir / "day69_mlops_integration_report.json").read_text(encoding="utf-8")
    )
    assert saved["dag_id"] == DAG_ID
    assert len(saved["tasks"]) == len(DAG_TASK_STAGES)
    assert len(saved["edges"]) == len(DAG_EDGES)


def test_real_airflow_dagbag_loads_day69_dag_cleanly():
    """Verify genuine Apache Airflow `DagBag` parses Day 69 DAG with zero import errors."""
    pytest.importorskip("airflow")
    from airflow.models import DagBag  # type: ignore[import-not-found]

    bag = DagBag(dag_folder=str(DAGS_DIR), include_examples=False)
    assert bag.import_errors == {}, f"Unexpected Airflow DagBag errors: {bag.import_errors}"
    assert DAG_ID in bag.dags
    dag = bag.dags[DAG_ID]
    assert set(dag.task_ids) == set(DAG_NODES)
    # Catchup=False blocks historical backfill floods; max_active_runs=1 prevents concurrent reloads:
    assert dag.catchup is False
    assert dag.max_active_runs == 1
