# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 67 MLFLOW MODEL REGISTRY AIRFLOW DAG TESTS
# FILE: services/mlops/airflow/tests/test_day67_mlflow_dags.py
# PURPOSE: Certifies Day 67 DAG Acyclicity (`Kahn O(V+E)`), Audit Gate Validation,
#          Atomic Report Merge & Live Apache Airflow `DagBag` (`0` Import Errors)!
# ==============================================================================
#
# 📚 TESTING DISCIPLINE FOR BEGINNERS:
#    1. Decoupled Pure-Python Task Tests: Tests Tasks 1, 3 & 4 in milliseconds
#       without spinning up a heavy Airflow database on Windows!
#    2. Cycle Proof (`Kahn`): Explicitly injects a forbidden back-edge
#       (`emit -> sync`) guaranteeing circular pipelines crash loudly at parse time.
#    3. Live `DagBag` Verification: Inside WSL2 Ubuntu / CI where `apache-airflow`
#       is installed, parses `day67_novaris_mlflow_registry_dag.py` verifying
#       `0` import errors, exact task set, `catchup=False`, & `max_active_runs=1`.
# ==============================================================================

from __future__ import annotations

import json
import pathlib
import sys

import pytest

# Add sibling `dags/` folder cleanly for standalone pytest discovery:
DAGS_DIR = pathlib.Path(__file__).resolve().parents[1] / "dags"
if str(DAGS_DIR) not in sys.path:
    sys.path.insert(0, str(DAGS_DIR))

from day67_novaris_mlflow_registry_dag import (  # type: ignore[import-not-found]  # noqa: E402
    DAG_EDGES,
    DAG_ID,
    DAG_NODES,
    DAG_TASK_STAGES,
    run_audit_staging_vs_production_comparison,
    run_emit_mlflow_registry_schedule_report,
    run_verify_mlflow_dag_topology,
)
from novaris_dag_utils import verify_dag_is_acyclic  # type: ignore[import-not-found]  # noqa: E402


def test_day67_kahn_topological_order_and_cycle_rejection():
    """Prove formally that Day 67 MLflow registry sync graph is strictly acyclic."""
    order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    assert order == list(DAG_NODES)

    # Inject illegal circular edge verifying Kahn topological validator rejects loops:
    cyclic = list(DAG_EDGES) + [("emit_mlflow_registry_schedule_report", "sync_versions_to_mlflow_registry")]
    with pytest.raises(ValueError, match="Cycle detected"):
        verify_dag_is_acyclic(cyclic, DAG_NODES)


def test_verify_mlflow_topology_locates_fraud_ml_python():
    """Confirm Task 1 resolves existing `services/fraud-ml` MLflow runtime binary cleanly."""
    res = run_verify_mlflow_dag_topology("manual__pytest")
    assert res["dag_id"] == DAG_ID
    assert res["topo_order"] == list(DAG_NODES)
    assert pathlib.Path(res["fraud_ml_python"]).exists()


def test_audit_gate_requires_comparable_versions():
    """Verify Task 3 enforces >= 2 registered versions and comparison summary block."""
    ok = run_audit_staging_vs_production_comparison(
        {
            "total_versions": 3,
            "production_version": 1,
            "staging_version": 2,
            "comparison": {"promotion_gate_passed": True, "gate_reason": "PROMOTION_GATE_PASSED"},
        }
    )
    assert ok["total_versions"] == 3
    assert ok["promotion_gate_passed"] is True

    # Degenerate 1-version registry cannot compare @staging vs @production -> must fail loudly:
    with pytest.raises(RuntimeError, match=">= 2 comparable versions"):
        run_audit_staging_vs_production_comparison({"total_versions": 1, "comparison": {}})


def test_emit_mlflow_registry_schedule_report_merges_topology(tmp_path: pathlib.Path, monkeypatch):
    """Verify Task 4 preserves MLflow payload while stamping Kahn topology atomically."""
    monkeypatch.setenv("NOVARIS_REPO_ROOT", str(tmp_path))
    rep_dir = tmp_path / "services" / "mlops" / "reports"
    rep_dir.mkdir(parents=True, exist_ok=True)
    seed = {"status": "MLFLOW_REGISTRY_VERIFIED", "total_versions": 3}
    (rep_dir / "day67_mlflow_registry_report.json").write_text(json.dumps(seed), encoding="utf-8")

    res = run_emit_mlflow_registry_schedule_report(
        {"topo_order": list(DAG_NODES)},
        seed,
        {"total_versions": 3, "promotion_gate_passed": True},
    )
    assert res["status"] == "MLFLOW_REGISTRY_VERIFIED"
    saved = json.loads((rep_dir / "day67_mlflow_registry_report.json").read_text(encoding="utf-8"))
    assert saved["dag_id"] == DAG_ID
    assert len(saved["tasks"]) == len(DAG_TASK_STAGES)
    assert len(saved["edges"]) == len(DAG_EDGES)


def test_real_airflow_dagbag_loads_day67_dag_cleanly():
    """Verify genuine Apache Airflow `DagBag` parses Day 67 DAG with zero import errors."""
    pytest.importorskip("airflow")
    from airflow.models import DagBag  # type: ignore[import-not-found]

    bag = DagBag(dag_folder=str(DAGS_DIR), include_examples=False)
    assert bag.import_errors == {}, f"Unexpected Airflow DagBag errors: {bag.import_errors}"
    assert DAG_ID in bag.dags
    dag = bag.dags[DAG_ID]
    assert set(dag.task_ids) == set(DAG_NODES)
    assert dag.catchup is False
    assert dag.max_active_runs == 1
