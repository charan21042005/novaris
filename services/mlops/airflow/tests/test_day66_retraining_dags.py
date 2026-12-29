# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: CLOSED-LOOP MLOPS & ORCHESTRATION (Phase 5, Day 66: Retraining DAG)
# FILE: services/mlops/airflow/tests/test_day66_retraining_dags.py
# PURPOSE: Certifies Day 66 6-Stage Retraining DAG Acyclicity (`Kahn O(V+E)`),
#          Verified `fraud_reviews` Quality Gate, Subprocess Python Resolver,
#          Atomic Schedule Receipt & Live Apache Airflow `DagBag` (`0` Errors)!
# ==============================================================================

from __future__ import annotations

import json
import pathlib
import sys

import pytest

DAGS_DIR = pathlib.Path(__file__).resolve().parents[1] / "dags"
if str(DAGS_DIR) not in sys.path:
    sys.path.insert(0, str(DAGS_DIR))

from day66_novaris_retraining_dag import (  # type: ignore[import-not-found]  # noqa: E402
    DAG_EDGES,
    DAG_ID,
    DAG_NODES,
    DAG_TASK_STAGES,
    run_collect_verified_labels,
    run_emit_retraining_schedule_report,
    run_validate_label_quality_gate,
    run_verify_retraining_topology,
)
from novaris_dag_utils import (  # type: ignore[import-not-found]  # noqa: E402
    inspect_verified_reviews_count,
    resolve_fraud_ml_python,
    resolve_repo_root,
    verify_dag_is_acyclic,
)


def test_day66_kahn_topological_order_and_cycle_rejection():
    """Prove formally that Day 66 6-stage retraining graph is strictly acyclic."""
    order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    assert order == list(DAG_NODES)

    cyclic = list(DAG_EDGES) + [("emit_retraining_schedule_report", "collect_verified_labels")]
    with pytest.raises(ValueError, match="Cycle detected"):
        verify_dag_is_acyclic(cyclic, DAG_NODES)


def test_resolve_fraud_ml_python_locates_ml_venv():
    """Confirm cross-platform resolver locates existing `services/fraud-ml` Python binary."""
    root = resolve_repo_root()
    py_bin = resolve_fraud_ml_python(root)
    assert py_bin.exists()


def test_verified_reviews_counter_reads_real_48_row_jsonl():
    """Verify Day 66 DAG reads the genuine 48-row `verified_fraud_reviews.jsonl` store."""
    root = resolve_repo_root()
    summary = inspect_verified_reviews_count(repo_root=root, gateway_url="http://127.0.0.1:19994")
    assert summary["jsonl_exists"] is True
    assert summary["total_verified_rows"] == 48
    assert summary["confirmed_fraud_count"] == 16
    assert summary["false_positive_count"] == 32


def test_quality_gate_passes_on_real_cohort_and_blocks_empty_batch():
    """Verify quality gate enforces minimum label count & balanced fraud/false-positive classes."""
    real_summary = run_collect_verified_labels()
    passed = run_validate_label_quality_gate(real_summary)
    assert passed["gate_passed"] is True

    empty_blocked = run_validate_label_quality_gate(
        {"total_verified_rows": 5, "confirmed_fraud_count": 1, "false_positive_count": 4}
    )
    assert empty_blocked["gate_passed"] is False
    assert "INSUFFICIENT_VERIFIED_LABELS" in empty_blocked["gate_reason"]


def test_emit_retraining_schedule_report_writes_atomic_topology_seal(tmp_path: pathlib.Path, monkeypatch):
    """Verify Task 6 merges Kahn topology stages & edges cleanly into atomic JSON."""
    monkeypatch.setenv("NOVARIS_REPO_ROOT", str(tmp_path))
    rep_dir = tmp_path / "services" / "mlops" / "reports"
    rep_dir.mkdir(parents=True, exist_ok=True)
    seed_report = {
        "status": "RETRAINED_CANDIDATE_READY",
        "latest_run_id": "scheduled__2026-12-29T02:00:00+00:00",
        "scheduled_runs_count": 1,
    }
    (rep_dir / "day66_retraining_report.json").write_text(json.dumps(seed_report), encoding="utf-8")

    # Point validate topology to real repo temporarily only for DAG nodes:
    env_payload = {"topo_order": list(DAG_NODES)}
    res = run_emit_retraining_schedule_report(env_payload, seed_report, {"verified": True})
    assert res["sha256_verified"] is True
    assert res["status"] == "RETRAINED_CANDIDATE_READY"

    persisted = json.loads((rep_dir / "day66_retraining_report.json").read_text(encoding="utf-8"))
    assert persisted["dag_id"] == DAG_ID
    assert persisted["topo_order"] == list(DAG_NODES)
    assert len(persisted["tasks"]) == len(DAG_TASK_STAGES)
    assert len(persisted["edges"]) == len(DAG_EDGES)


def test_real_airflow_dagbag_loads_day66_dag_with_zero_import_errors():
    """Verify genuine Apache Airflow `DagBag` parses Day 66 DAG with zero import errors."""
    airflow_mod = pytest.importorskip("airflow")
    assert airflow_mod is not None
    from airflow.models import DagBag  # type: ignore[import-not-found]

    bag = DagBag(dag_folder=str(DAGS_DIR), include_examples=False)
    assert bag.import_errors == {}, f"Unexpected Airflow DagBag errors: {bag.import_errors}"
    assert DAG_ID in bag.dags
    dag = bag.dags[DAG_ID]
    assert set(dag.task_ids) == set(DAG_NODES)
    assert dag.catchup is False
    assert dag.max_active_runs == 1
