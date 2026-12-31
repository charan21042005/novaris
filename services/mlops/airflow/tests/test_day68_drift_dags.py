# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 68 EVIDENTLY AI DRIFT MONITORING AIRFLOW DAG TESTS
# FILE: services/mlops/airflow/tests/test_day68_drift_dags.py
# PURPOSE: Certifies Day 68 DAG Acyclicity (`Kahn O(V+E)`), Policy Validation,
#          Atomic Report Merge & Live Apache Airflow `DagBag` (`0` Import Errors)!
# ==============================================================================
#
# 📚 TESTING STRATEGY FOR BEGINNERS (`4 Pipeline Reliability Invariants`):
#    1. Graph Acyclicity Proof (`Kahn O(V+E)`):
#       Explicitly injects an illegal circular edge (`emit -> run_evidently`) to
#       verify self-deadlocking cron loops fail loudly before scheduling!
#    2. Isolated Runtime Discovery (`fraud-ml/.venv`):
#       Verifies Task 1 resolves the dedicated ML interpreter holding `evidently`
#       and `onnxruntime` without bloating Airflow's slim orchestration container.
#    3. Incomplete-Artifact Gatekeeper (`Task 3`):
#       Ensures missing HTML diagnostics or <5 monitored columns trigger a crisp
#       `RuntimeError` rather than promoting empty green badges to Go Gateway!
#    4. Live Apache Airflow `DagBag` Parse (WSL2 / Linux CI):
#       Imports `day68_novaris_evidently_drift_dag.py` through Airflow's real parser
#       proving `0` syntax/import errors, `catchup=False` & `max_active_runs=1`.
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

from day68_novaris_evidently_drift_dag import (  # type: ignore[import-not-found]  # noqa: E402
    DAG_EDGES,
    DAG_ID,
    DAG_NODES,
    DAG_TASK_STAGES,
    run_emit_drift_schedule_report,
    run_evaluate_drift_alert_policy,
    run_verify_drift_dag_topology,
)
from novaris_dag_utils import verify_dag_is_acyclic  # type: ignore[import-not-found]  # noqa: E402


def test_day68_kahn_topological_order_and_cycle_rejection():
    """Prove formally that Day 68 drift monitoring graph is strictly acyclic."""
    order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    assert order == list(DAG_NODES)

    # Inject illegal back-edge verifying Kahn's algorithm halts cyclic dependencies:
    cyclic = list(DAG_EDGES) + [("emit_drift_schedule_report", "run_evidently_drift_evaluation")]
    with pytest.raises(ValueError, match="Cycle detected"):
        verify_dag_is_acyclic(cyclic, DAG_NODES)


def test_verify_drift_topology_locates_fraud_ml_python():
    """Confirm Task 1 resolves existing `services/fraud-ml` Python runtime cleanly."""
    res = run_verify_drift_dag_topology("manual__pytest")
    assert res["dag_id"] == DAG_ID
    assert res["topo_order"] == list(DAG_NODES)
    assert pathlib.Path(res["fraud_ml_python"]).exists()


def test_evaluate_drift_alert_policy_blocks_missing_html():
    """Verify Task 3 validates generated HTML presence and column monitoring depth."""
    ok = run_evaluate_drift_alert_policy(
        {
            "status": "DRIFT_MONITOR_VERIFIED",
            "html_report_exists": True,
            "monitored_features_count": 13,
            "baseline_drift_detected": False,
            "shifted_drift_detected": True,
            "retraining_recommended": True,
            "retraining_trigger_reason": "EVIDENTLY_DRIFT_SURVEILLANCE_ARMED",
        }
    )
    assert ok["retraining_recommended"] is True
    assert ok["monitored_features_count"] == 13

    # Corrupt/incomplete run missing HTML dashboard must abort before stamping receipt:
    with pytest.raises(RuntimeError, match="incomplete"):
        run_evaluate_drift_alert_policy({"html_report_exists": False, "monitored_features_count": 2})


def test_emit_drift_schedule_report_merges_topology(tmp_path: pathlib.Path, monkeypatch):
    """Verify Task 4 seals atomic Day 68 JSON report with Kahn DAG edges intact."""
    monkeypatch.setenv("NOVARIS_REPO_ROOT", str(tmp_path))
    rep_dir = tmp_path / "services" / "mlops" / "reports"
    rep_dir.mkdir(parents=True, exist_ok=True)
    seed = {"status": "DRIFT_MONITOR_VERIFIED", "monitored_features_count": 13}
    (rep_dir / "day68_evidently_drift_report.json").write_text(json.dumps(seed), encoding="utf-8")

    # Stamp topology stages & edges atomically without losing seeded metric blocks:
    res = run_emit_drift_schedule_report(
        {"topo_order": list(DAG_NODES)},
        seed,
        {"monitored_features_count": 13, "retraining_recommended": True},
    )
    assert res["status"] == "DRIFT_MONITOR_VERIFIED"
    saved = json.loads((rep_dir / "day68_evidently_drift_report.json").read_text(encoding="utf-8"))
    assert saved["dag_id"] == DAG_ID
    assert len(saved["tasks"]) == len(DAG_TASK_STAGES)
    assert len(saved["edges"]) == len(DAG_EDGES)


def test_real_airflow_dagbag_loads_day68_dag_cleanly():
    """Verify genuine Apache Airflow `DagBag` parses Day 68 DAG with zero import errors."""
    pytest.importorskip("airflow")
    from airflow.models import DagBag  # type: ignore[import-not-found]

    bag = DagBag(dag_folder=str(DAGS_DIR), include_examples=False)
    assert bag.import_errors == {}, f"Unexpected Airflow DagBag errors: {bag.import_errors}"
    assert DAG_ID in bag.dags
    dag = bag.dags[DAG_ID]
    assert set(dag.task_ids) == set(DAG_NODES)
    # Catchup=False prevents storm of historical backfills; max_active_runs=1 serializes runs:
    assert dag.catchup is False
    assert dag.max_active_runs == 1
