# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: CLOSED-LOOP MLOPS & ORCHESTRATION (Phase 5, Day 66: Retraining DAG)
# FILE: services/mlops/airflow/dags/day66_novaris_retraining_dag.py
# PURPOSE: Nightly Automated Retraining Apache Airflow DAG
#          (`novaris_day66_nightly_retraining`) Pulling Verified `fraud_reviews`
#          Labels -> Quality Gate -> Candidate XGBoost Training -> Brier/ECE
#          Calibration -> `.onnx` Export & C++ ORT Parity Verification!
# ==============================================================================
#
# 📚 DAY 66 ARCHITECTURE — 6-STAGE DETERMINISTIC RETRAINING TOPOLOGY:
#
#   verify_retraining_topology
#            │
#            ▼
#    collect_verified_labels        (Postgres / Gateway /v1/triage + JSONL)
#            │
#            ▼
#   validate_label_quality_gate     (Min 20 labels, pos >= 4, neg >= 8)
#            │
#            ▼
#  run_xgboost_retrain_and_onnx_export  (CLI in fraud-ml venv: train + ORT)
#            │
#            ▼
#  verify_candidate_onnx_parity_and_sha256  (Independent SHA-256 lock check)
#            │
#            ▼
#   emit_retraining_schedule_report (Merge DAG topology & atomic JSON seal)
#
# ==============================================================================

from __future__ import annotations

from datetime import datetime, timezone
import json
import os
import subprocess
import sys
from typing import Any

_DAG_DIR = os.path.dirname(os.path.abspath(__file__))
if _DAG_DIR not in sys.path:
    sys.path.insert(0, _DAG_DIR)

from novaris_dag_utils import (  # noqa: E402
    build_novaris_default_args,
    inspect_verified_reviews_count,
    resolve_fraud_ml_python,
    resolve_mlops_reports_dir,
    resolve_repo_root,
    verify_dag_is_acyclic,
    verify_onnx_sha256_sidecar,
)

DAG_ID = "novaris_day66_nightly_retraining"
# Production nightly schedule `0 2 * * *` (`02:00 UTC`), overridable cleanly via
# `NOVARIS_DAY66_SCHEDULE="* * * * *"` during automated local scheduler verification!
DAG_SCHEDULE = os.environ.get("NOVARIS_DAY66_SCHEDULE", "0 2 * * *")

DAG_NODES = (
    "verify_retraining_topology",
    "collect_verified_labels",
    "validate_label_quality_gate",
    "run_xgboost_retrain_and_onnx_export",
    "verify_candidate_onnx_parity_and_sha256",
    "emit_retraining_schedule_report",
)

DAG_EDGES = (
    ("verify_retraining_topology", "collect_verified_labels"),
    ("collect_verified_labels", "validate_label_quality_gate"),
    ("validate_label_quality_gate", "run_xgboost_retrain_and_onnx_export"),
    ("run_xgboost_retrain_and_onnx_export", "verify_candidate_onnx_parity_and_sha256"),
    ("verify_candidate_onnx_parity_and_sha256", "emit_retraining_schedule_report"),
)

DAG_TASK_STAGES = [
    {"task_id": "verify_retraining_topology", "stage": "1-kahn-topology"},
    {"task_id": "collect_verified_labels", "stage": "2-verified-labels"},
    {"task_id": "validate_label_quality_gate", "stage": "3-quality-gate"},
    {"task_id": "run_xgboost_retrain_and_onnx_export", "stage": "4-xgb-retrain"},
    {"task_id": "verify_candidate_onnx_parity_and_sha256", "stage": "5-onnx-sha256"},
    {"task_id": "emit_retraining_schedule_report", "stage": "6-seal-report"},
]


def run_verify_retraining_topology(run_id: str = "manual__day66", logical_date: str = "") -> dict[str, Any]:
    """Task 1: Prove Kahn O(V+E) acyclicity & verify target `fraud-ml` Python binary."""
    root = resolve_repo_root()
    # Formal graph proof BEFORE touching any files or subprocesses:
    topo_order = verify_dag_is_acyclic(DAG_EDGES, DAG_NODES)
    # Locate the isolated `fraud-ml` interpreter holding XGBoost/scikit-learn/ORT:
    py_bin = resolve_fraud_ml_python(root)
    return {
        "dag_id": DAG_ID,
        "schedule": DAG_SCHEDULE,
        "run_id": run_id,
        "logical_date": logical_date or datetime.now(timezone.utc).isoformat(),
        "topo_order": topo_order,
        "fraud_ml_python": str(py_bin),
        "repo_root": str(root),
    }


def run_collect_verified_labels() -> dict[str, Any]:
    """Task 2: Count & validate real verified `fraud_reviews` inputs before compute."""
    root = resolve_repo_root()
    # Keep pre-flight lightweight inside Airflow's slim venv (stdlib JSON + urllib only!):
    gw_url = os.environ.get("NOVARIS_GATEWAY_URL", "http://127.0.0.1:8080")
    return inspect_verified_reviews_count(repo_root=root, gateway_url=gw_url)


def run_validate_label_quality_gate(
    label_summary: dict[str, Any], *, min_total: int = 20, min_pos: int = 4, min_neg: int = 8
) -> dict[str, Any]:
    """Task 3: Gatekeeper rejecting empty or single-class feedback cohorts cleanly."""
    total = int(label_summary.get("total_verified_rows", 0))
    pos = int(label_summary.get("confirmed_fraud_count", 0))
    neg = int(label_summary.get("false_positive_count", 0))

    # Require minimum volume AND non-trivial class representation before XGBoost fitting:
    passed = total >= min_total and pos >= min_pos and neg >= min_neg
    reason = "GATE_PASSED" if passed else f"INSUFFICIENT_VERIFIED_LABELS(total={total},pos={pos},neg={neg})"
    return {**label_summary, "gate_passed": passed, "gate_reason": reason}


def run_xgboost_retrain_and_onnx_export(
    env_payload: dict[str, Any],
    *,
    n_estimators: int = 120,
    min_labels: int = 20,
) -> dict[str, Any]:
    """Task 4: Invoke `services/fraud-ml` CLI (`app.cli_retrain`) returning structured JSON."""
    root = resolve_repo_root()
    py_bin = resolve_fraud_ml_python(root)
    fraud_ml_dir = root / "services" / "fraud-ml"
    run_id = str(env_payload.get("run_id", "manual__day66"))
    logical_date = str(env_payload.get("logical_date", ""))

    # Clear NOVARIS_REPO_ROOT if it holds a WSL `/mnt/...` path before invoking Windows `.exe`,
    # letting `cli_retrain._default_repo_root()` resolve its native OS repo path cleanly!
    sub_env = dict(os.environ)
    if str(py_bin).lower().endswith(".exe") and sub_env.get("NOVARIS_REPO_ROOT", "").startswith("/"):
        sub_env.pop("NOVARIS_REPO_ROOT", None)

    cmd = [
        str(py_bin),
        "-m",
        "app.cli_retrain",
        "--run-id",
        run_id,
        "--logical-date",
        logical_date,
        "--dag-id",
        DAG_ID,
        "--schedule",
        DAG_SCHEDULE,
        "--min-labels",
        str(min_labels),
        "--n-estimators",
        str(n_estimators),
        "--json",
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


def run_verify_candidate_onnx_parity_and_sha256(train_payload: dict[str, Any]) -> dict[str, Any]:
    """Task 5: Independently verify compiled candidate `.onnx` SHA-256 & ORT parity."""
    root = resolve_repo_root()
    sha_check = verify_onnx_sha256_sidecar(root)
    parity = train_payload.get("onnx_parity") or {}
    parity_ok = bool(parity.get("parity_passed", False))
    verified = bool(sha_check.get("verified", False) and parity_ok)
    if not verified:
        raise RuntimeError(
            f"Candidate ONNX verification failed cleanly: sha={sha_check}, parity={parity}"
        )
    return {**sha_check, "parity": parity, "verified": True}


def run_emit_retraining_schedule_report(
    env_payload: dict[str, Any],
    train_payload: dict[str, Any],
    sha_payload: dict[str, Any],
) -> dict[str, Any]:
    """Task 6: Seal DAG topology + edge metadata cleanly alongside training telemetry."""
    root = resolve_repo_root()
    reports_dir = resolve_mlops_reports_dir(root)
    report_path = reports_dir / "day66_retraining_report.json"

    # Re-read base receipt emitted by `cli_retrain` cleanly and stamp canonical DAG metadata:
    doc: dict[str, Any] = {}
    if report_path.exists():
        doc = json.loads(report_path.read_text(encoding="utf-8"))
    else:
        doc = dict(train_payload)

    doc["dag_id"] = DAG_ID
    doc["schedule"] = DAG_SCHEDULE
    doc["topo_order"] = env_payload.get("topo_order", list(DAG_NODES))
    doc["tasks"] = DAG_TASK_STAGES
    doc["edges"] = [list(e) for e in DAG_EDGES]
    doc["sha256_verified"] = bool(sha_payload.get("verified", False))
    doc["updated_at_utc"] = datetime.now(timezone.utc).isoformat()

    # Atomic temp swap avoids partial JSON reads by concurrent Go Gateway `/v1/mlops/retraining/status`:
    tmp_path = reports_dir / "day66_retraining_report.json.tmp"
    tmp_path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(report_path)
    return {
        "report_path": str(report_path),
        "run_id": doc.get("latest_run_id"),
        "status": doc.get("status"),
        "scheduled_runs_count": doc.get("scheduled_runs_count", 0),
        "sha256_verified": doc["sha256_verified"],
    }


try:
    from airflow.decorators import dag, task  # type: ignore[import-not-found]
    from airflow.exceptions import AirflowSkipException  # type: ignore[import-not-found]

    @dag(
        dag_id=DAG_ID,
        description="Day 66 NOVARIS Nightly Retraining DAG: verified fraud_reviews -> XGBoost -> calibrated .onnx",
        schedule=DAG_SCHEDULE,
        start_date=datetime(2026, 12, 29, tzinfo=timezone.utc),
        catchup=False,
        max_active_runs=1,
        is_paused_upon_creation=False,
        default_args=build_novaris_default_args(retries=1, retry_delay_seconds=15),
        tags=["novaris", "day66", "mlops", "retraining"],
    )
    def novaris_day66_retraining_pipeline():
        """Declarative 6-Stage Nightly Retraining TaskFlow DAG."""

        @task(task_id="verify_retraining_topology")
        def t_verify_topology(**context: Any) -> dict[str, Any]:
            dag_run = context.get("dag_run")
            run_id = getattr(dag_run, "run_id", "manual__unknown")
            logical_dt = str(context.get("logical_date", ""))
            return run_verify_retraining_topology(run_id=run_id, logical_date=logical_dt)

        @task(task_id="collect_verified_labels")
        def t_collect_labels(_env: dict[str, Any]) -> dict[str, Any]:
            return run_collect_verified_labels()

        @task(task_id="validate_label_quality_gate")
        def t_quality_gate(label_summary: dict[str, Any]) -> dict[str, Any]:
            gate = run_validate_label_quality_gate(label_summary)
            if not gate["gate_passed"]:
                raise AirflowSkipException(gate["gate_reason"])
            return gate

        @task(task_id="run_xgboost_retrain_and_onnx_export")
        def t_train_and_export(env_res: dict[str, Any], _gate: dict[str, Any]) -> dict[str, Any]:
            return run_xgboost_retrain_and_onnx_export(env_res)

        @task(task_id="verify_candidate_onnx_parity_and_sha256")
        def t_verify_onnx(train_res: dict[str, Any]) -> dict[str, Any]:
            return run_verify_candidate_onnx_parity_and_sha256(train_res)

        @task(task_id="emit_retraining_schedule_report")
        def t_emit_report(
            env_res: dict[str, Any], train_res: dict[str, Any], sha_res: dict[str, Any]
        ) -> dict[str, Any]:
            return run_emit_retraining_schedule_report(env_res, train_res, sha_res)

        env_xcom = t_verify_topology()
        labels_xcom = t_collect_labels(env_xcom)
        gate_xcom = t_quality_gate(labels_xcom)
        train_xcom = t_train_and_export(env_xcom, gate_xcom)
        sha_xcom = t_verify_onnx(train_xcom)
        t_emit_report(env_xcom, train_xcom, sha_xcom)

    novaris_day66_dag = novaris_day66_retraining_pipeline()
except ImportError:
    novaris_day66_dag = None
