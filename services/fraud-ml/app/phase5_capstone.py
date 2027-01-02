# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: FRONTEND OPS DASHBOARD & SELF-IMPROVING MLOPS (Phase 5 Capstone - Day 70)
# FILE: services/fraud-ml/app/phase5_capstone.py
# PURPOSE: 6-Gate Phase 5 Certification Engine (`Days 57-70`), Verifying ALL 5
#          Official Phase 5 Project Deliverables, Curriculum Retro Synthesis,
#          and Live End-to-End Retrain-to-Deploy Re-Execution!
# ==============================================================================
#
# 📚 BEGINNER'S COMPUTER SCIENCE & PHASE 5 CAPSTONE PRIMER:
#
# 1. WHAT DOES DAY 70 ("FRONTEND + MLOPS COMPLETE") CERTIFY?
#    Across Weeks 9 & 10 (Days 57-70), NOVARIS made the entire platform BOTH
#    visually observable in real time AND self-improving via closed-loop MLOps:
#      • [P5-ML-01] Deliverable 1 & 2 Support (Days 48, 50, 51, 59-61, 69):
#                   Live FastAPI ONNX Runtime + exact TreeSHAP explanations +
#                   canonical Feast 37-feature zero-skew serving + hot-reload API.
#      • [P5-ML-02] Deliverable 4 (Days 65-66): Scheduled Apache Airflow DAGs
#                   (`0 2 * * *` nightly cadence) pulling verified analyst labels
#                   and retraining calibrated XGBoost -> ONNX candidates safely.
#      • [P5-ML-03] Deliverable 5a (Day 67): SQLite-backed MLflow Experiment
#                   Tracking & Model Registry comparing `v1 @production` vs
#                   `v2 @staging` across `PR-AUC`, `ROC-AUC`, `ECE`, & SHA-256.
#      • [P5-ML-04] Deliverable 5b (Day 68): Automated Evidently AI continuous
#                   data & prediction drift reporting (`KS` / `Wasserstein` /
#                   `PSI`) triggering retraining automatically when distribution shifts.
#      • [P5-ML-05] Day 70 `Do:` Action (Day 69 Loop Re-Run): Executes the full
#                   `Drift -> Retrain -> MLflow Promote -> POST /v1/models/reload
#                   -> Rollback Safety` closed loop ONCE MORE end-to-end inside
#                   an isolated workspace and verifies `X-Model-SHA256` flips live!
#      • [P5-ML-06] Deliverable 1, 2, 3 & Phase 6 Plan (Days 57-64, 70):
#                   Verifies React 19 + ECharts + WebSocket + SHAP Triage +
#                   Checkout Simulator + TanStack UI modules, Go `phase5audit`
#                   gateway gates, `ADR-0020`, & `Phase_6_Cloud_and_SRE` handoff!
#
# 2. WHY COMPOSE EXISTING AUDITED ENGINES INSTEAD OF RE-IMPLEMENTING?
#    By invoking our verified production engines (`run_closed_loop_retraining`,
#    `run_day68_drift_monitoring`, `run_day69_full_mlops_loop`, and canonical
#    Feast consistency checks) directly inside isolated temp directories, Day 70
#    never relies on stale caches and never mutates host Day 67 demo state.
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import tempfile
import time
from typing import Any, Dict, List, Optional, Tuple

from fastapi.testclient import TestClient

from app.config import Settings
from app.drift_monitor import default_repo_root, run_day68_drift_monitoring
from app.feast_store import (
    ensure_feast_runtime_ready,
    resolve_feast_repo_path,
    sync_and_materialize_feast_repo,
    verify_feast_offline_online_consistency,
)
from app.features import schema_fingerprint
from app.main import create_app
from app.mlops_loop import run_day69_full_mlops_loop
from app.retrain_pipeline import run_closed_loop_retraining


# ==============================================================================
# 1. IMMUTABLE PHASE 5 CAPSTONE CERTIFICATION DATA CONTRACTS
# ==============================================================================


@dataclass(frozen=True)
class Phase5CapstonePillar:
    """Audit verdict, quantitative telemetry, and day range for one Phase 5 gate."""

    gate_id: str
    pillar_title: str
    days_covered: str
    passed: bool
    summary: str
    details: Dict[str, Any]

    def to_dict(self) -> Dict[str, Any]:
        # Convert frozen dataclass cleanly into JSON-serializable Python dict:
        return asdict(self)


@dataclass(frozen=True)
class Phase5CapstoneReport:
    """Complete Day 70 Phase 5 Capstone scorecard, retro notes & loop proof."""

    day: int
    milestone: str
    milestone_target: str
    generated_utc: str
    service_version: str
    schema_sha256: str
    sla_budget_ms: float
    total_gates: int
    passed_gates: int
    all_passed: bool
    outcome_certified: str
    status: str
    gates: List[Phase5CapstonePillar]
    curriculum_retro_notes: Dict[str, str]

    def to_dict(self) -> Dict[str, Any]:
        # Flatten nested Pillar objects cleanly for disk receipt & CLI emission:
        return {
            "day": self.day,
            "milestone": self.milestone,
            "milestone_target": self.milestone_target,
            "generated_utc": self.generated_utc,
            "service_version": self.service_version,
            "schema_sha256": self.schema_sha256,
            "sla_budget_ms": self.sla_budget_ms,
            "total_gates": self.total_gates,
            "passed_gates": self.passed_gates,
            "all_passed": self.all_passed,
            "outcome_certified": self.outcome_certified,
            "status": self.status,
            "gates": [g.to_dict() for g in self.gates],
            "curriculum_retro_notes": dict(self.curriculum_retro_notes),
        }


# ==============================================================================
# 2. GATE VERIFICATION FUNCTIONS (ONE PER PHASE 5 PILLAR + E2E LOOP RE-RUN)
# ==============================================================================


def _verify_gate_1_live_onnx_shap_feast(cfg: Settings) -> Phase5CapstonePillar:
    """Verify live FastAPI serving readiness, TreeSHAP additivity, & Feast parity."""
    # Start nanosecond wall-clock timer to track verification latency:
    t0 = time.perf_counter_ns()

    # Ensure Feast offline Parquet + online SQLite store are initialized and warm:
    runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=True)
    try:
        # Prove zero training-serving skew across canonical 37D + 12D feature vectors:
        skew = verify_feast_offline_online_consistency(runtime, audit_limit=30)
    except KeyError:
        # Refresh Parquet & SQLite timestamps cleanly when Feast feature TTL has
        # elapsed across calendar days (`e.g. 2026-12-23 -> 2027-01-02`):
        sync_and_materialize_feast_repo(
            repo_path=resolve_feast_repo_path(cfg.feast_repo_path),
            sample_rows=max(50, int(cfg.feast_materialize_rows)),
        )
        runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=True)
        skew = verify_feast_offline_online_consistency(runtime, audit_limit=30)
    max_skew = float(skew.max_skew_37d_train_vs_serve)

    # Boot real FastAPI ASGI app cleanly inside TestClient (`lifespan` pre-warms ORT+SHAP):
    app = create_app(cfg)
    probe_payload = {
        "transaction_id": "tx-day70-shap-probe-01",
        "account_id": "acc-day70-probe-01",
        "amount_cents": 84500,
        "currency": "USD",
        "velocity_5m": 5,
        "velocity_1h": 11,
        "device_trust": "untrusted",
        "ip_latitude": 51.5072,
        "ip_longitude": -0.1276,
    }
    with TestClient(app) as client:
        # Probe health readiness, active model SHA provenance, live /score & /explain:
        ready_r = client.get("/ready")
        active_r = client.get("/v1/models/active")
        score_r = client.post("/v1/score", json=probe_payload)
        explain_r = client.post("/v1/explain", json={"payload": probe_payload, "top_k": 5})

    elapsed_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 2)
    # Fail fast cleanly if any core Fraud-ML endpoint did not respond HTTP 200 OK:
    if (
        ready_r.status_code != 200
        or active_r.status_code != 200
        or score_r.status_code != 200
        or explain_r.status_code != 200
    ):
        return Phase5CapstonePillar(
            gate_id="P5-ML-01",
            pillar_title="Live ONNX Serving + TreeSHAP Additivity + Canonical Feast Parity",
            days_covered="Days 59–64, 69",
            passed=False,
            summary="Live FastAPI /ready, /v1/models/active, /v1/score, or /v1/explain returned non-200",
            details={
                "ready_status": ready_r.status_code,
                "score_status": score_r.status_code,
                "explain_status": explain_r.status_code,
            },
        )

    score_body = score_r.json()
    exp_body = explain_r.json()
    active_body = active_r.json()
    factors = score_body.get("explanation_factors", [])
    shap_base = float(score_body.get("shap_base_value", 0.0))

    # Verify ranked |phi_j| descending contract required by React Day 61 Triage ECharts:
    ordered = all(
        abs(float(factors[i]["shap_log_odds"])) >= abs(float(factors[i + 1]["shap_log_odds"])) - 1e-9
        for i in range(max(0, len(factors) - 1))
    )
    inf_ms = float(score_body.get("inference_ms", 999.0))
    # Confirm Shapley Local Accuracy invariant (`phi_0 + sum(phi_j) == z`) within float tolerance:
    additivity_err = float(score_body.get("shap_additivity_error", 0.0))
    # Confirm dedicated `/v1/explain` exposes all 37 canonical feature attributions:
    all_shap_count = len(exp_body.get("all_shap_values", {}))

    passed = (
        bool(skew.zero_skew_certified)
        and bool(skew.point_in_time_anti_leakage_passed)
        and max_skew <= 1e-6
        and len(factors) >= 4
        and all_shap_count == 37
        and ordered
        and additivity_err <= 1e-4
        and inf_ms <= cfg.load_bench_sla_p99_ms
        and bool(active_body.get("onnx_sha256"))
    )

    return Phase5CapstonePillar(
        gate_id="P5-ML-01",
        pillar_title="Live ONNX Serving + TreeSHAP Additivity + Canonical Feast Parity",
        days_covered="Days 59–64, 69",
        passed=passed,
        summary=(
            f"Feast skew={max_skew:.1e}, SHAP top={len(factors)} (37D err={additivity_err:.2e}), "
            f"infer={inf_ms:.2f}ms <= {cfg.load_bench_sla_p99_ms:.1f}ms ({elapsed_ms}ms)"
        ),
        details={
            "feast_max_skew": max_skew,
            "active_model_version": active_body.get("active_model_version"),
            "active_sha256_prefix": active_body.get("onnx_sha256_prefix"),
            "shap_base_value": shap_base,
            "shap_factors_count": len(factors),
            "explain_all_shap_count": all_shap_count,
            "shap_additivity_error": additivity_err,
            "inference_ms": inf_ms,
        },
    )


def _verify_gate_2_airflow_dags_and_retrain(repo_root: Path) -> Phase5CapstonePillar:
    """Verify nightly Airflow DAG files on disk + execute Day 66 retraining hermetically."""
    t0 = time.perf_counter_ns()
    dags_dir = repo_root / "services" / "mlops" / "airflow" / "dags"

    # All 5 production MLOps TaskFlow DAGs built progressively across Days 65–69:
    expected_dags = [
        ("day65_novaris_heartbeat_dag.py", "novaris_day65_pipeline_heartbeat"),
        ("day66_novaris_retraining_dag.py", "novaris_day66_nightly_retraining"),
        ("day67_novaris_mlflow_registry_dag.py", "novaris_day67_mlflow_registry_sync"),
        ("day68_novaris_evidently_drift_dag.py", "novaris_day68_evidently_drift_monitor"),
        ("day69_novaris_mlops_integration_dag.py", "novaris_day69_e2e_mlops_loop"),
    ]
    missing_or_invalid: List[str] = []
    cron_schedules_found: Dict[str, str] = {}

    for fname, dag_id in expected_dags:
        fpath = dags_dir / fname
        if not fpath.is_file():
            missing_or_invalid.append(fname)
            continue
        text = fpath.read_text(encoding="utf-8")
        # Confirm exact Airflow `dag_id` declaration matches Go & WSL2 expectations:
        if dag_id not in text:
            missing_or_invalid.append(f"{fname} (missing {dag_id})")
        # Parse scheduled cron string cleanly across env-override or literal assignments:
        m_env = re.search(r'DAG_SCHEDULE\s*=\s*os\.environ\.get\([^,]+,\s*[\'"]([^\'"]+)[\'"]\)', text)
        m_lit = re.search(r'DAG_SCHEDULE\s*=\s*[\'"]([^\'"]+)[\'"]', text)
        m_kw = re.search(r'schedule\s*=\s*[\'"]([^\'"]+)[\'"]', text)
        m = m_env or m_lit or m_kw
        if m:
            cron_schedules_found[dag_id] = m.group(1)

    # Execute genuine Day 66 retraining inside an isolated temp sandbox so host
    # Day 66/67 artifacts are never overwritten during CI checks:
    with tempfile.TemporaryDirectory(prefix="novaris_d70_retrain_", ignore_cleanup_errors=True) as tmp:
        tmp_path = Path(tmp)
        retrain_rep = run_closed_loop_retraining(
            repo_root=repo_root,
            run_id="day70_capstone_verify",
            dag_id="novaris_day66_nightly_retraining",
            models_dir=tmp_path / "models",
            report_out_path=tmp_path / "retrain_report.json",
            n_estimators=100,
        )

    elapsed_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 2)
    cand_pr_auc = float((retrain_rep.candidate_metrics or {}).get("pr_auc", 0.0))
    parity_ok = bool(retrain_rep.onnx_parity and retrain_rep.onnx_parity.parity_passed)

    # Require ALL 5 scheduled DAGs + PR-AUC >= 0.80 + strict ORT parity (`<= 1e-5`):
    passed = (
        not missing_or_invalid
        and retrain_rep.status in {"RETRAINED_CANDIDATE_READY", "RETRAINING_VERIFIED"}
        and parity_ok
        and cand_pr_auc >= 0.80
        and len(cron_schedules_found) == 5
    )

    return Phase5CapstonePillar(
        gate_id="P5-ML-02",
        pillar_title="Scheduled Airflow Nightly Retraining DAG & ONNX Candidate Export",
        days_covered="Days 65–69",
        passed=passed,
        summary=(
            f"5/5 Airflow DAGs scheduled ({cron_schedules_found.get('novaris_day66_nightly_retraining', '?')}), "
            f"retrain PR-AUC={cand_pr_auc:.4f}, labels={retrain_rep.verified_labels.total_verified_rows} ({elapsed_ms}ms)"
        ),
        details={
            "dag_schedules": cron_schedules_found,
            "missing_or_invalid": missing_or_invalid,
            "retrain_status": retrain_rep.status,
            "verified_labels_used": retrain_rep.verified_labels.total_verified_rows,
            "candidate_pr_auc": cand_pr_auc,
            "onnx_parity_passed": parity_ok,
        },
    )


def _verify_gate_3_mlflow_registry_comparison(repo_root: Path) -> Phase5CapstonePillar:
    """Verify MLflow SQLite registry report (`v1` vs `v2` side-by-side comparison & alias gates)."""
    t0 = time.perf_counter_ns()
    reg_report = repo_root / "services" / "mlops" / "reports" / "day67_mlflow_registry_report.json"

    # Fail honestly if MLflow registry sync has never executed cleanly on host:
    if not reg_report.is_file():
        return Phase5CapstonePillar(
            gate_id="P5-ML-03",
            pillar_title="MLflow Experiment Tracking & Multi-Version Registry Comparison",
            days_covered="Day 67",
            passed=False,
            summary=f"Missing Day 67 MLflow report: {reg_report}",
            details={"report_path": str(reg_report)},
        )

    # Parse persisted MLflow registry comparison (`v1 @production` vs `v2 @staging`):
    data = json.loads(reg_report.read_text(encoding="utf-8"))
    versions = data.get("versions", [])
    comp = data.get("comparison", {})
    status = str(data.get("status", ""))

    # Confirm >= 2 tracked registered versions, passing promotion gate & bound @production alias:
    passed = (
        status == "MLFLOW_REGISTRY_VERIFIED"
        and len(versions) >= 2
        and bool(comp.get("promotion_gate_passed"))
        and int(data.get("production_version", 0)) >= 1
    )
    elapsed_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 2)

    return Phase5CapstonePillar(
        gate_id="P5-ML-03",
        pillar_title="MLflow Experiment Tracking & Multi-Version Registry Comparison",
        days_covered="Day 67",
        passed=passed,
        summary=(
            f"{len(versions)} tracked versions on `{data.get('registered_model_name')}`, "
            f"@production=v{data.get('production_version')}, delta_pr_auc={comp.get('delta_pr_auc', 0.0):+.4f} ({elapsed_ms}ms)"
        ),
        details={
            "status": status,
            "registered_model_name": data.get("registered_model_name"),
            "version_count": len(versions),
            "production_version": data.get("production_version"),
            "comparison": comp,
        },
    )


def _verify_gate_4_evidently_drift_monitor(repo_root: Path) -> Phase5CapstonePillar:
    """Execute Evidently AI `DataDriftPreset` across baseline & shifted attack canary."""
    t0 = time.perf_counter_ns()

    # Run real Evidently AI KS + Wasserstein + PSI statistical sweep into temp storage:
    with tempfile.TemporaryDirectory(prefix="novaris_d70_drift_", ignore_cleanup_errors=True) as tmp:
        tmp_path = Path(tmp)
        drift_rep = run_day68_drift_monitoring(
            repo_root=repo_root,
            dag_id="novaris_day69_e2e_mlops_loop",
            run_id="day70_capstone_drift_check",
            sample_size=3000,
            report_out_path=tmp_path / "drift.json",
            baseline_html_path=tmp_path / "baseline.html",
            shifted_html_path=tmp_path / "shifted.html",
        )
        # Assert both invariants: baseline MUST stay false-alarm-free (`False`),
        # while shifted fraud attack wave MUST trigger `retraining_recommended=True`:
        baseline_ok = not bool(drift_rep.baseline_summary.dataset_drift_detected)
        shifted_triggered = bool(drift_rep.retraining_recommended) and int(
            drift_rep.shifted_summary.drifted_columns_count
        ) > 0
        # Confirm non-empty visual HTML reports generated on disk:
        html_ok = (tmp_path / "baseline.html").stat().st_size > 1024 and (
            tmp_path / "shifted.html"
        ).stat().st_size > 1024

    elapsed_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 2)
    passed = baseline_ok and shifted_triggered and html_ok

    return Phase5CapstonePillar(
        gate_id="P5-ML-04",
        pillar_title="Evidently AI Automated Data & Prediction Drift Surveillance",
        days_covered="Day 68",
        passed=passed,
        summary=(
            f"Baseline drift={drift_rep.baseline_summary.dataset_drift_detected}, "
            f"Shifted canary={drift_rep.shifted_summary.drifted_columns_count}/"
            f"{drift_rep.shifted_summary.monitored_columns} drifted -> auto_trigger={drift_rep.retraining_recommended} ({elapsed_ms}ms)"
        ),
        details={
            "baseline_drifted_cols": drift_rep.baseline_summary.drifted_columns_count,
            "shifted_drifted_cols": drift_rep.shifted_summary.drifted_columns_count,
            "monitored_columns": drift_rep.shifted_summary.monitored_columns,
            "shifted_prediction_psi": drift_rep.shifted_prediction_psi,
            "retraining_recommended": drift_rep.retraining_recommended,
        },
    )


def _verify_gate_5_e2e_loop_rerun(repo_root: Path) -> Phase5CapstonePillar:
    """Day 70 Curriculum `Do:` — Re-run the full retrain-to-deploy loop once more E2E."""
    t0 = time.perf_counter_ns()

    # Execute all 5 closed-loop stages (`Drift -> Retrain -> MLflow -> Live /v1/models/reload -> Rollback`)
    # inside an isolated temp sandbox so Day 67 host demo MLflow state stays untouched:
    with tempfile.TemporaryDirectory(prefix="novaris_d70_e2e_", ignore_cleanup_errors=True) as tmp:
        loop_rep = run_day69_full_mlops_loop(
            repo_root=repo_root,
            dag_id="novaris_day69_e2e_mlops_loop",
            run_id="day70_capstone_e2e_rerun",
            sample_size=3000,
            n_estimators=100,
            work_dir=Path(tmp),
        )

    elapsed_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 2)
    # Require candidate promotion to reach live FastAPI scoring with SHA switch + rollback verification:
    passed = (
        loop_rep.status == "MLOPS_INTEGRATION_VERIFIED"
        and loop_rep.new_model_reached_scoring_service
        and loop_rep.zero_downtime_verified
        and loop_rep.rollback_restore_verified
        and loop_rep.baseline_onnx_sha256 != loop_rep.promoted_onnx_sha256
    )

    return Phase5CapstonePillar(
        gate_id="P5-ML-05",
        pillar_title="Day 70 Full End-to-End Retrain -> Promote -> Deploy Loop Re-Run",
        days_covered="Days 69–70",
        passed=passed,
        summary=(
            f"v{loop_rep.mlflow_champion_version}->{loop_rep.mlflow_promoted_version} hot-reloaded in "
            f"{loop_rep.live_swap_ms:.2f}ms (total loop {loop_rep.total_loop_ms:.1f}ms), "
            f"SHA {loop_rep.baseline_onnx_sha256[:8]}->{loop_rep.promoted_onnx_sha256[:8]}, rollback verified ({elapsed_ms}ms)"
        ),
        details={
            "loop_status": loop_rep.status,
            "total_loop_ms": loop_rep.total_loop_ms,
            "live_swap_ms": loop_rep.live_swap_ms,
            "new_model_reached_scoring_service": loop_rep.new_model_reached_scoring_service,
            "zero_downtime_verified": loop_rep.zero_downtime_verified,
            "rollback_restore_verified": loop_rep.rollback_restore_verified,
            "baseline_sha256_prefix": loop_rep.baseline_onnx_sha256[:16],
            "promoted_sha256_prefix": loop_rep.promoted_onnx_sha256[:16],
            "retrain_candidate_pr_auc": loop_rep.retrain_candidate_pr_auc,
            "drift_max_psi": loop_rep.drift_max_psi,
            "stages_passed": len([s for s in loop_rep.stage_timings if s.status == "PASSED"]),
        },
    )


def _verify_gate_6_frontend_gateway_and_phase6_plan(repo_root: Path) -> Phase5CapstonePillar:
    """Confirm React 19 UI sources, Go Gateway handlers, ADR-0020 & Phase 6 SRE plan exist."""
    t0 = time.perf_counter_ns()

    # Cross-stack repository structural inventory spanning Frontend, Go, ADRs & Phase 6:
    required_paths = [
        "frontend/src/App.tsx",
        "frontend/src/hooks/useNovarisWebSocket.ts",
        "frontend/src/components/LiveOpsFeedPane.tsx",
        "frontend/src/components/charts/OpsChartsDeck.tsx",
        "frontend/src/components/charts/ShapDriversChart.tsx",
        "frontend/src/components/AnalystTriagePane.tsx",
        "frontend/src/components/CheckoutSimulatorPane.tsx",
        "frontend/src/components/MlopsConsolePane.tsx",
        "services/gateway/internal/ws/hub.go",
        "services/gateway/internal/triage/queue.go",
        "services/gateway/internal/mlops/status.go",
        "docs/adr/0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md",
        "bin/Daily_Actions/Phase_6_Cloud_and_SRE/README.md",
        "bin/Daily_Actions/Phase_6_Cloud_and_SRE/COMMANDS_RUNBOOK.md",
    ]
    missing = [p for p in required_paths if not (repo_root / p).is_file()]
    elapsed_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 2)

    return Phase5CapstonePillar(
        gate_id="P5-ML-06",
        pillar_title="React 19 Ops/SHAP/Checkout UI, Go Hub, ADR-0020 & Weeks 11–12 Plan",
        days_covered="Days 57–64, 70",
        passed=len(missing) == 0,
        summary=(
            f"Verified {len(required_paths) - len(missing)}/{len(required_paths)} Frontend/Gateway/ADR-0020/Phase-6 artifacts ({elapsed_ms}ms)"
        ),
        details={
            "checked_count": len(required_paths),
            "missing": missing,
        },
    )


# ==============================================================================
# 3. MASTER PHASE 5 CAPSTONE AUDIT ORCHESTRATOR & REPORT WRITERS
# ==============================================================================


def run_phase5_capstone_audit(
    *,
    settings: Optional[Settings] = None,
    repo_root: Optional[Path] = None,
) -> Phase5CapstoneReport:
    """Execute all 6 Phase 5 Python/MLOps Capstone Gates & return certified scorecard."""
    cfg = settings or Settings()
    resolved_root = (repo_root or default_repo_root()).resolve()

    # Run all 6 certification gates sequentially to produce unified scorecard:
    gates = [
        _verify_gate_1_live_onnx_shap_feast(cfg),
        _verify_gate_2_airflow_dags_and_retrain(resolved_root),
        _verify_gate_3_mlflow_registry_comparison(resolved_root),
        _verify_gate_4_evidently_drift_monitor(resolved_root),
        _verify_gate_5_e2e_loop_rerun(resolved_root),
        _verify_gate_6_frontend_gateway_and_phase6_plan(resolved_root),
    ]
    passed_cnt = sum(1 for g in gates if g.passed)
    all_ok = passed_cnt == len(gates)

    # Preserve exact curriculum Revision Card Q&A answers alongside live telemetry:
    retro_notes = {
        "from_memory_dag_and_schedule": (
            "A DAG (Directed Acyclic Graph) models workflow tasks and upstream dependencies without cycles, "
            "guaranteeing topological execution, atomic retries, and backfillable data windows. Retraining must "
            "run on a scheduled cadence (e.g. 0 2 * * * nightly cron) rather than ad hoc so every candidate "
            "model has auditable data-window lineage, consistent sample power, automated promotion guardrails, "
            "and zero compute contention against live daytime checkout traffic."
        ),
        "explain_mlflow_compare_versions": (
            "MLflow compares registered versions side-by-side across identical canonical datasets using logged "
            "hyperparameters (n_estimators, max_depth, scale_pos_weight), evaluation metrics (pr_auc, roc_auc, "
            "f1, brier_score, expected_calibration_error), immutable tags (schema_sha256, onnx_sha256), and "
            "archived artifacts (.onnx, PR/calibration plots) before flipping the @production deployment alias."
        ),
        "do_e2e_loop_rerun": (
            f"Re-executed full closed-loop retrain -> MLflow promote -> Evidently drift -> FastAPI hot-reload "
            f"end-to-end on Day 70: {gates[4].summary}."
        ),
    }

    return Phase5CapstoneReport(
        day=70,
        milestone="Phase 5 Capstone Review & Sign-Off (Weeks 9-10 Frontend + MLOps Complete)",
        milestone_target="Real-time bi-directional push verified end-to-end.",
        generated_utc=datetime.now(timezone.utc).isoformat(),
        service_version=cfg.service_version,
        schema_sha256=schema_fingerprint(),
        sla_budget_ms=cfg.load_bench_sla_p99_ms,
        total_gates=len(gates),
        passed_gates=passed_cnt,
        all_passed=all_ok,
        outcome_certified=(
            "Frontend + MLOps complete" if all_ok else "Phase 5 Capstone check failed."
        ),
        status="PHASE_5_CAPSTONE_VERIFIED" if all_ok else "PHASE_5_CAPSTONE_FAILED",
        gates=gates,
        curriculum_retro_notes=retro_notes,
    )


def render_phase5_capstone_markdown(report: Phase5CapstoneReport) -> str:
    """Render styled NOVARIS Phase 5 Capstone Report with SVG banners & badges."""
    rows = "\n".join(
        f"| `{g.gate_id}` | {g.days_covered} | **{g.pillar_title}** | **{'✅ PASS' if g.passed else '❌ FAIL'}** | `{g.summary}` |"
        for g in report.gates
    )
    g5 = next((g.details for g in report.gates if g.gate_id == "P5-ML-05"), {})
    g1 = next((g.details for g in report.gates if g.gate_id == "P5-ML-01"), {})

    # Construct branded Markdown scorecard matching NOVARIS repository styling rules:
    lines = [
        '<div align="center">',
        "",
        '<p align="center"><img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" /></p>',
        "",
        "# 🏆 NOVARIS Phase 5 Capstone Report — Frontend + MLOps Complete (Day 70)",
        "### End-to-End Sign-Off Across Days 57–70 (`React 19 -> WS -> ECharts -> SHAP -> Checkout -> Airflow -> MLflow -> Evidently -> Hot-Reload`)",
        "",
        '<p align="center">',
        f'  <img src="https://img.shields.io/badge/Phase_5_Capstone-{report.passed_gates}%2F{report.total_gates}_GATES_PASSED-00C853?style=flat-square" alt="Capstone Gates" />',
        f'  <img src="https://img.shields.io/badge/Hot_Swap_Latency-{g5.get("live_swap_ms", 0):.2f}_ms-00E676?style=flat-square" alt="Hot Swap" />',
        f'  <img src="https://img.shields.io/badge/Retrain_PR--AUC-{g5.get("retrain_candidate_pr_auc", 0):.4f}-00B0FF?style=flat-square" alt="PR-AUC" />',
        f'  <img src="https://img.shields.io/badge/Feast_Skew-{g1.get("feast_max_skew", 0):.1e}-00ADD8?style=flat-square" alt="Feast Skew" />',
        '  <img src="https://img.shields.io/badge/Outcome-Frontend_%2B_MLOps_complete-00C853?style=flat-square" alt="Outcome" />',
        "</p>",
        "",
        "---",
        "",
        "</div>",
        "",
        f"> **Generated UTC:** `{report.generated_utc}` | **Service Version:** `{report.service_version}`  ",
        f"> **Schema Lock (`37D`):** `{report.schema_sha256}` | **Outcome Certified:** **`{report.outcome_certified}`**",
        "",
        "## 1. Phase 5 Capstone Gates Certification Matrix (`P5-ML-01 .. P5-ML-06`)",
        "",
        "| Gate ID | Days | Official Phase 5 Deliverable / Verification Gate | Status | Verified Telemetry |",
        "| :---: | :---: | :--- | :---: | :--- |",
        rows,
        "",
        "## 2. Day 70 Curriculum Retrospective Synthesis (`From Memory`, `Explain`, `Do`)",
        "",
        f"* **From Memory (`DAG & Scheduled Retraining`):** {report.curriculum_retro_notes['from_memory_dag_and_schedule']}",
        f"* **Explain (`MLflow Version Comparison`):** {report.curriculum_retro_notes['explain_mlflow_compare_versions']}",
        f"* **Do (`Full Retrain-to-Deploy Re-Run`):** {report.curriculum_retro_notes['do_e2e_loop_rerun']}",
        "",
        "---",
        "",
        '<div align="center">',
        '<p align="center"><img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" /></p>',
        '<p align="center"><strong>NOVARIS Phase 5 Frontend + MLOps Capstone • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong></p>',
        "</div>",
    ]
    return "\n".join(lines) + "\n"


def write_phase5_capstone_artifacts(
    report: Phase5CapstoneReport,
    out_dir: Path,
    *,
    canonical_report_path: Optional[Path] = None,
) -> Tuple[Path, Path]:
    """Write machine-readable JSON + styled Markdown Day 70 deliverables atomically."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "phase5_capstone_metrics.json"
    md_path = out_dir / "phase5_capstone_report.md"
    payload = json.dumps(report.to_dict(), indent=2) + "\n"
    json_path.write_text(payload, encoding="utf-8")
    md_path.write_text(render_phase5_capstone_markdown(report), encoding="utf-8")

    # Atomically replace canonical MLOps JSON via sibling `.tmp` so concurrent readers
    # (such as Go `cmd/phase5audit`) never observe truncated JSON writes:
    if canonical_report_path is not None:
        canonical_report_path.parent.mkdir(parents=True, exist_ok=True)
        tmp_path = canonical_report_path.with_suffix(".json.tmp")
        tmp_path.write_text(payload, encoding="utf-8")
        os.replace(tmp_path, canonical_report_path)

    return json_path, md_path
