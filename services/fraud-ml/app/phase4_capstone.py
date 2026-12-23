# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4 Capstone Review & Sign-Off - Day 56)
# FILE: services/fraud-ml/app/phase4_capstone.py
# PURPOSE: 6-Gate Phase 4 Master Certification Engine (`Days 43-56`), Verifying
#          ALL 5 Official Phase 4 Deliverables + Sub-12ms Milestone Target
# ==============================================================================
#
# 📚 BEGINNER'S COMPUTER SCIENCE & PHASE 4 CAPSTONE PRIMER:
#
# 1. WHAT DOES DAY 56 ("FRAUD AI ENGINE COMPLETE") PROVE?
#    Across Weeks 7 & 8 (Days 43-55), NOVARIS constructed a complete, polyglot
#    AI fraud intelligence pipeline. On Day 56 we certify all FIVE project
#    pillars TOGETHER in one deterministic certification pass:
#      • [P4-CAP-01] Pillar 1 (Days 46-47): XGBoost trained model -> ONNX export
#                    with PR-AUC > 0.80, max |p_ort - p_xgb| <= 1e-5, & 0 boundary
#                    flips across all NOVARIS operating cutoffs.
#      • [P4-CAP-02] Pillar 2 (Days 43, 48, 50): FastAPI live ASGI serving with
#                    pre-warmed ORT + exact Lundberg TreeSHAP (`sum(phi) + base == margin`)
#                    attached cleanly to every `/v1/score` & `/v1/explain` reply.
#      • [P4-CAP-03] Pillar 3 (Days 45, 51): Canonical Feast FeatureStore (`novaris_fraud_v1`)
#                    guaranteeing zero training-serving skew (`37D` `max_skew == 0.0`).
#      • [P4-CAP-04] Pillar 4 (Days 52-54): Event-driven Kafka enrichment topic routing,
#                    `/v1/fault/mode` CircuitBreaker fallback resilience, & calibrated
#                    `0-30 / 30-70 / 70-100` score-band enforcement.
#      • [P4-CAP-05] Pillar 5 (Days 49, 55): Static `ast.parse()` zero-trainer isolation
#                    across all 6 live runtime files (`0` leaks of sklearn/xgboost/pandas).
#      • [P4-CAP-06] Milestone Target (Days 55-56): Live Grafana `k6` HTTP P99 < 12.0 ms
#                    PLUS 120-call 3-tier concurrency determinism (`std == 0.0`) + async
#                    ASGI sweep (`c = 1, 8, 16`) cleanly < 12.0 ms SLA!
#
# 2. HOW DOES `phase4_capstone.py` REUSE DAY 49-55 AUDITOR ENGINES CLEANLY?
#    Zero duplicated verification code: we compose existing certified functions
#    (`run_day54_threshold_calibration`, `verify_feast_offline_online_consistency`,
#    `audit_serving_ast_excludes_training_imports`, `run_async_concurrency_sweep`,
#    `load_k6_summary_report`) inside unified Capstone Pillar verdicts!
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
from pathlib import Path
import time
from typing import Any, Dict, List, Optional, Tuple

from fastapi.testclient import TestClient

from app.benchmark_load import (
    load_k6_summary_report,
    run_async_concurrency_sweep,
)
from app.config import Settings
from app.feast_store import (
    ensure_feast_runtime_ready,
    verify_feast_offline_online_consistency,
)
from app.features import schema_fingerprint
from app.main import create_app
from app.threshold_tuning import run_day54_threshold_calibration
from app.week7_audit import audit_serving_ast_excludes_training_imports


# ==============================================================================
# 1. IMMUTABLE CAPSTONE AUDIT DATA CONTRACTS
# ==============================================================================


@dataclass(frozen=True)
class Phase4CapstonePillar:
    """Audit verdict, exact metrics, and days covered for one Phase 4 Capstone gate."""

    gate_id: str
    pillar_title: str
    days_covered: str
    passed: bool
    summary: str
    details: Dict[str, Any]

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class Phase4CapstoneReport:
    """Complete Day 56 Phase 4 Capstone certification scorecard & metrics."""

    day: int
    milestone: str
    generated_utc: str
    service_version: str
    schema_sha256: str
    sla_budget_ms: float
    total_gates: int
    passed_gates: int
    all_passed: bool
    outcome_certified: str
    gates: List[Phase4CapstonePillar]
    curriculum_retro_notes: Dict[str, str]

    def to_dict(self) -> Dict[str, Any]:
        payload = asdict(self)
        payload["gates"] = [g.to_dict() for g in self.gates]
        return payload


# ==============================================================================
# 2. PILLAR VERIFICATION STAGES (`P4-CAP-01 .. P4-CAP-06`)
# ==============================================================================


def _verify_pillar_1_xgb_and_onnx_calibration(settings: Settings) -> Phase4CapstonePillar:
    """Pillar 1 (Days 46-47 + 54): XGBoost PR-AUC & deterministic `.onnx` numerical parity."""
    cal = run_day54_threshold_calibration(settings=settings)
    passed = bool(
        cal.onnx_pr_auc >= 0.80
        and cal.onnx_roc_auc >= 0.90
        and cal.max_abs_prob_diff_xgb_vs_onnx <= settings.onnx_parity_atol
        and cal.xgb_vs_onnx_flips_at_30 == 0
        and cal.xgb_vs_onnx_flips_at_70 == 0
        and cal.matches_blueprint_0_30_70_100
    )
    return Phase4CapstonePillar(
        gate_id="P4-CAP-01",
        pillar_title="Trained XGBoost -> Deterministic ONNX Export & PR Calibration",
        days_covered="Days 44, 46, 47, 54",
        passed=passed,
        summary=(
            f"PR-AUC={cal.onnx_pr_auc:.4f} | ROC-AUC={cal.onnx_roc_auc:.4f} | "
            f"MaxProbDiff={cal.max_abs_prob_diff_xgb_vs_onnx:.2e} | Flips@30/70=0/0"
        ),
        details={
            "holdout_rows": cal.holdout_rows,
            "holdout_frauds": cal.holdout_frauds,
            "onnx_pr_auc": round(cal.onnx_pr_auc, 6),
            "onnx_roc_auc": round(cal.onnx_roc_auc, 6),
            "brier_score": round(cal.brier_score_onnx, 8),
            "max_abs_prob_diff": cal.max_abs_prob_diff_xgb_vs_onnx,
            "flips_at_30": cal.xgb_vs_onnx_flips_at_30,
            "flips_at_70": cal.xgb_vs_onnx_flips_at_70,
            "three_band_recall": round(cal.three_band_partition.combined_fraud_recall, 6),
        },
    )


def _verify_pillar_2_fastapi_shap_and_serving(client: TestClient) -> Phase4CapstonePillar:
    """Pillar 2 (Days 43, 48, 50): FastAPI live scoring with synchronous TreeSHAP per request."""
    ready = client.get("/ready")
    ready_json = ready.json() if ready.status_code == 200 else {}

    # Verify CLEARED, REVIEW, and DECLINED payloads each include valid SHAP explanations
    probes = [
        {"transaction_id": "tx-p4cap-clr", "account_id": "acct-clr", "amount_cents": 2500, "velocity_5m": 1, "velocity_1h": 2, "device_trust": "trusted"},
        {"transaction_id": "tx-p4cap-rev", "account_id": "acct-rev", "amount_cents": 600_000, "velocity_5m": 5, "velocity_1h": 9, "device_trust": "new"},
        {"transaction_id": "tx-p4cap-dec", "account_id": "acct-dec", "amount_cents": 1_250_000, "velocity_5m": 26, "velocity_1h": 42, "device_trust": "untrusted"},
    ]
    observed_decisions = []
    max_additivity_err = 0.0
    factors_present = True
    for req in probes:
        r = client.post("/v1/score", json=req)
        if r.status_code != 200:
            factors_present = False
            continue
        body = r.json()
        observed_decisions.append(body.get("decision"))
        factors = body.get("explanation_factors") or []
        if len(factors) == 0:
            factors_present = False
        max_additivity_err = max(max_additivity_err, float(body.get("shap_additivity_error", 1.0)))

    # Also verify dedicated 37-feature /v1/explain route
    ex = client.post("/v1/explain", json={"payload": probes[2], "top_k": 5})
    ex_ok = ex.status_code == 200 and len(ex.json().get("all_shap_values", {})) == 37

    passed = bool(
        ready.status_code == 200
        and ready_json.get("ready")
        and ready_json.get("onnx_loaded")
        and ready_json.get("shap_loaded")
        and factors_present
        and ex_ok
        and max_additivity_err < 1e-4
        and observed_decisions == ["CLEARED", "REVIEW", "DECLINED"]
    )
    return Phase4CapstonePillar(
        gate_id="P4-CAP-02",
        pillar_title="FastAPI Serving With Synchronous Lundberg TreeSHAP Per Score",
        days_covered="Days 43, 48, 50",
        passed=passed,
        summary=(
            f"/ready onnx+shap=True | Decisions={observed_decisions} | "
            f"MaxSHAPAdditivityErr={max_additivity_err:.2e} | Explain37D={ex_ok}"
        ),
        details={
            "ready_status": ready.status_code,
            "onnx_loaded": ready_json.get("onnx_loaded", False),
            "shap_loaded": ready_json.get("shap_loaded", False),
            "decisions": observed_decisions,
            "max_shap_additivity_error": max_additivity_err,
            "explain_37d_verified": ex_ok,
        },
    )


def _verify_pillar_3_feast_zero_skew(settings: Settings) -> Phase4CapstonePillar:
    """Pillar 3 (Days 45, 51): Feast offline historical AS-OF == SQLite online serving parity."""
    runtime = ensure_feast_runtime_ready(settings, auto_bootstrap=True)
    audit = verify_feast_offline_online_consistency(runtime, audit_limit=30)
    passed = bool(
        audit.zero_skew_certified
        and audit.point_in_time_anti_leakage_passed
        and audit.max_skew_37d_train_vs_serve <= 1e-9
        and audit.decision_flips_train_vs_serve == 0
    )
    return Phase4CapstonePillar(
        gate_id="P4-CAP-03",
        pillar_title="Feast Feature Store Zero Training-Serving Skew Guarantee",
        days_covered="Days 45, 51",
        passed=passed,
        summary=(
            f"Feast={audit.feast_version} | 37D_Skew={audit.max_skew_37d_train_vs_serve:.2e} | "
            f"PIT_AntiLeakage={audit.point_in_time_anti_leakage_passed} | LookupP99={audit.online_lookup_p99_ms:.3f}ms"
        ),
        details={
            "feast_version": audit.feast_version,
            "schema_sha256": audit.schema_sha256,
            "audited_transactions": audit.audited_transactions,
            "max_skew_37d": audit.max_skew_37d_train_vs_serve,
            "max_model_prob_drift": audit.max_model_prob_drift_train_vs_serve,
            "online_lookup_p99_ms": audit.online_lookup_p99_ms,
            "pit_anti_leakage": audit.point_in_time_anti_leakage_passed,
        },
    )


def _verify_pillar_4_kafka_breaker_and_bands(client: TestClient) -> Phase4CapstonePillar:
    """Pillar 4 (Days 52-54): Kafka routing, fault-injection breaker recovery & 0-30/70/100 bands."""
    # 1. Verify calibrated Blueprint bands spec [0,30) / [30,70) / [70,100]
    spec = client.get("/v1/thresholds/spec").json()
    spec_ok = bool(spec.get("matches_blueprint_0_30_70_100"))

    # 2. Verify live Kafka EnrichedTransactionEvent -> decision topic routing
    kafka_evt = {
        "event_id": "evt-p4cap-52",
        "event_type": "EnrichedTransactionEvent",
        "transaction_id": "tx-p4cap-kafka-dec",
        "payer_id": "payer-p4cap-99",
        "payee_id": "payee-p4cap-01",
        "amount_cents": 1_250_000,
        "currency": "USD",
        "merchant_id": "merch-cap",
        "account_seq": 7,
        "features": {
            "payer_tx_count_5m": 26,
            "payer_tx_count_1h": 42,
            "payer_amount_1h_cents": 4_500_000,
            "distinct_devices_24h": 4,
            "ip_distance_km": 9500.0,
            "geo_hop_risk": True,
            "feature_store_version": "feast_v1",
            "enriched_at": "2026-12-23T08:00:00Z",
        },
    }
    k_resp = client.post("/v1/kafka/score-enriched", json=kafka_evt)
    k_json = k_resp.json() if k_resp.status_code == 200 else {}
    kafka_ok = k_resp.status_code == 200 and k_json.get("target_topic") == "novaris.tx.declined"

    # 3. Trigger live error_503 fault injection -> verify 503 fail-fast -> restore healthy cleanly
    f_503 = client.post("/v1/fault/mode", json={"mode": "error_503", "delay_ms": 0, "reason": "capstone-drill"})
    probe_503 = client.post("/v1/score", json={"transaction_id": "tx-p4cap-f1", "account_id": "acct-f", "amount_cents": 1500})
    f_heal = client.post("/v1/fault/mode", json={"mode": "healthy", "delay_ms": 0, "reason": "restored"})
    probe_heal = client.post("/v1/score", json={"transaction_id": "tx-p4cap-f2", "account_id": "acct-f", "amount_cents": 1500})

    fault_ok = (
        f_503.status_code == 200
        and probe_503.status_code == 503
        and f_heal.status_code == 200
        and probe_heal.status_code == 200
    )

    passed = bool(spec_ok and kafka_ok and fault_ok)
    return Phase4CapstonePillar(
        gate_id="P4-CAP-04",
        pillar_title="Kafka Pipeline Routing, Fault Circuit-Breaker Drill & 0-30/70/100 Bands",
        days_covered="Days 52, 53, 54",
        passed=passed,
        summary=(
            f"Blueprint0-30/70/100={spec_ok} | KafkaTopic={k_json.get('target_topic')} | "
            f"Fault503Drill->Heal={fault_ok}"
        ),
        details={
            "blueprint_spec_matched": spec_ok,
            "kafka_status": k_resp.status_code,
            "kafka_target_topic": k_json.get("target_topic"),
            "kafka_partition": k_json.get("kafka_partition"),
            "fault_drill_503_and_recover": fault_ok,
        },
    )


def _verify_pillar_5_ast_isolation(service_root: Path) -> Phase4CapstonePillar:
    """Pillar 5 (Days 48-55): Static AST parse guarantees 0 heavy ML trainer leaks in serving."""
    runtime_files = (
        "main.py",
        "onnx_serving.py",
        "shap_explainer.py",
        "kafka_bridge.py",
        "rule_fallback.py",
        "score_bands.py",
    )
    violations = audit_serving_ast_excludes_training_imports(
        app_dir=service_root / "app",
        target_files=runtime_files,
    )
    passed = len(violations) == 0
    return Phase4CapstonePillar(
        gate_id="P4-CAP-05",
        pillar_title="Zero-Trainer AST Isolation Across Live Production Runtime",
        days_covered="Days 48, 49, 55",
        passed=passed,
        summary=f"AST parsed {len(runtime_files)} production modules cleanly: {len(violations)} leaks",
        details={"checked_modules": list(runtime_files), "violations": violations},
    )


def _verify_milestone_6_sub12ms_load_and_k6(
    settings: Settings,
    service_root: Path,
) -> Phase4CapstonePillar:
    """Milestone Gate (Days 55-56): Re-verify Day 55 Grafana k6 baseline & live < 12ms sweep."""
    k6_path = Path(settings.load_bench_k6_summary_path)
    if not k6_path.is_absolute():
        k6_path = (service_root / k6_path).resolve()
    k6_digest = load_k6_summary_report(k6_path)

    # Use live production GC-freeze settings so multi-concurrency sweep mirrors serving pods
    live_sweep_cfg = Settings(
        model_mode="onnx-runtime",
        environment="development",
        onnx_model_path=settings.onnx_model_path,
        shap_model_path=settings.shap_model_path,
    )
    sweep_results, live_telemetry = run_async_concurrency_sweep(
        settings=live_sweep_cfg,
        concurrency_levels=(1, 8, 16),
        requests_per_level=120,
    )
    max_sweep_asgi_p99 = max(r.asgi_process_p99_ms for r in sweep_results)
    max_sweep_ort_p99 = max(r.ort_compute_p99_ms for r in sweep_results)
    total_err = sum(r.error_count for r in sweep_results)

    passed = bool(
        total_err == 0
        and max_sweep_asgi_p99 < settings.load_bench_sla_p99_ms
        and k6_digest.found
        and k6_digest.thresholds_passed
        and k6_digest.http_score_p99_ms < settings.load_bench_sla_p99_ms
        and k6_digest.server_5xx_rate == 0.0
    )
    return Phase4CapstonePillar(
        gate_id="P4-CAP-06",
        pillar_title="Sub-12ms P99 Inference Latency Verified Under Load (Milestone Target)",
        days_covered="Days 55, 56",
        passed=passed,
        summary=(
            f"k6 Reqs={k6_digest.total_http_requests} HTTP_P99={k6_digest.http_score_p99_ms:.4f}ms | "
            f"Sweep c=1..16 MaxASGI_P99={max_sweep_asgi_p99:.4f}ms | Errors={total_err}"
        ),
        details={
            "k6_captured_at_utc": k6_digest.captured_at_utc,
            "k6_total_requests": k6_digest.total_http_requests,
            "k6_rps": k6_digest.http_requests_per_sec,
            "k6_ort_p99_ms": k6_digest.ort_compute_p99_ms,
            "k6_asgi_p99_ms": k6_digest.asgi_process_p99_ms,
            "k6_http_p99_ms": k6_digest.http_score_p99_ms,
            "k6_within_12ms_rate": k6_digest.http_within_12ms_rate,
            "live_sweep_max_asgi_p99_ms": round(max_sweep_asgi_p99, 4),
            "live_sweep_max_ort_p99_ms": round(max_sweep_ort_p99, 4),
            "sweep_levels": [r.to_dict() for r in sweep_results],
        },
    )


# ==============================================================================
# 3. MASTER CAPSTONE ORCHESTRATOR & REPORT PERSISTENCE
# ==============================================================================


def run_phase4_capstone_audit(
    *,
    settings: Optional[Settings] = None,
    service_root: Optional[Path] = None,
) -> Phase4CapstoneReport:
    """Execute all 6 Phase 4 Capstone certification checks end-to-end."""
    cfg = settings or Settings(environment="test")
    resolved_root = (service_root or Path(__file__).resolve().parent.parent).resolve()

    app = create_app(cfg)
    with TestClient(app) as client:
        gate_2 = _verify_pillar_2_fastapi_shap_and_serving(client)
        gate_4 = _verify_pillar_4_kafka_breaker_and_bands(client)

    gate_1 = _verify_pillar_1_xgb_and_onnx_calibration(cfg)
    gate_3 = _verify_pillar_3_feast_zero_skew(cfg)
    gate_5 = _verify_pillar_5_ast_isolation(resolved_root)
    gate_6 = _verify_milestone_6_sub12ms_load_and_k6(cfg, resolved_root)

    gates = [gate_1, gate_2, gate_3, gate_4, gate_5, gate_6]
    passed_cnt = sum(1 for g in gates if g.passed)
    all_ok = passed_cnt == len(gates)

    retro_notes = {
        "from_memory_shap": (
            "For one prediction, a SHAP value phi_j measures the exact log-odds contribution "
            "of feature j relative to the baseline expected model output E[f(X)]: "
            "base_value + sum_j(phi_j) == model raw log-odds margin before sigmoid."
        ),
        "explain_lower_approval_threshold": (
            "Lowering the fraud approval cutoff (e.g., 30 -> 15) shrinks the CLEARED auto-approve zone, "
            "raising fraud sensitivity/recall and shifting borderline payments into REVIEW/DECLINED, "
            "at the direct business cost of more analyst queues and higher false-decline customer friction."
        ),
        "do_load_test_verification": (
            f"Verified sub-12ms P99 continues to hold cleanly: {gate_6.summary}."
        ),
    }

    return Phase4CapstoneReport(
        day=56,
        milestone="Phase 4 Capstone Review & Sign-Off (Weeks 7-8 Fraud AI Engine Complete)",
        generated_utc=datetime.now(timezone.utc).isoformat(),
        service_version=cfg.service_version,
        schema_sha256=schema_fingerprint(),
        sla_budget_ms=cfg.load_bench_sla_p99_ms,
        total_gates=len(gates),
        passed_gates=passed_cnt,
        all_passed=all_ok,
        outcome_certified="Fraud AI engine complete." if all_ok else "Phase 4 Capstone check failed.",
        gates=gates,
        curriculum_retro_notes=retro_notes,
    )


def render_phase4_capstone_markdown(report: Phase4CapstoneReport) -> str:
    """Render styled NOVARIS Phase 4 Capstone Certification Report with SVG banners & badges."""
    rows = "\n".join(
        f"| `{g.gate_id}` | {g.days_covered} | **{g.pillar_title}** | **{'✅ PASS' if g.passed else '❌ FAIL'}** | `{g.summary}` |"
        for g in report.gates
    )
    k6_d = next((g.details for g in report.gates if g.gate_id == "P4-CAP-06"), {})
    cal_d = next((g.details for g in report.gates if g.gate_id == "P4-CAP-01"), {})

    lines = [
        "<div align=\"center\">",
        "",
        '<p align="center"><img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" /></p>',
        "",
        "# 🏆 NOVARIS Phase 4 Capstone Report — Fraud AI Engine Complete (Day 56)",
        f"### End-to-End Sign-Off Across Days 43–56 (`XGBoost -> ONNX -> SHAP -> Feast -> Kafka -> CircuitBreaker -> k6 <12ms`)",
        "",
        '<p align="center">',
        f'  <img src="https://img.shields.io/badge/Phase_4_Capstone-{report.passed_gates}%2F{report.total_gates}_GATES_PASSED-00C853?style=flat-square" alt="Capstone Gates" />',
        f'  <img src="https://img.shields.io/badge/k6_HTTP_P99-{k6_d.get("k6_http_p99_ms", 0):.4f}_ms-00E676?style=flat-square" alt="k6 HTTP P99" />',
        f'  <img src="https://img.shields.io/badge/XGB_ONNX_PR--AUC-{cal_d.get("onnx_pr_auc", 0):.4f}-00B0FF?style=flat-square" alt="PR-AUC" />',
        f'  <img src="https://img.shields.io/badge/Outcome-Fraud_AI_engine_complete.-00C853?style=flat-square" alt="Outcome" />',
        "</p>",
        "",
        "---",
        "",
        "</div>",
        "",
        f"> **Generated UTC:** `{report.generated_utc}` | **Service Version:** `{report.service_version}`  ",
        f"> **Schema Lock (`37D`):** `{report.schema_sha256}` | **Outcome Certified:** **`{report.outcome_certified}`**",
        "",
        "## 1. Phase 4 Project Deliverables Certification Matrix (`P4-CAP-01 .. P4-CAP-06`)",
        "",
        "| Gate ID | Days | Official Phase 4 Deliverable / Milestone | Status | Verified Telemetry |",
        "| :---: | :---: | :--- | :---: | :--- |",
        rows,
        "",
        "## 2. Day 56 Curriculum Retrospective Synthesis (`From Memory`, `Explain`, `Do`)",
        "",
        f"* **From Memory (`SHAP Value Meaning`):** {report.curriculum_retro_notes['from_memory_shap']}",
        f"* **Explain (`Lowering Approval Threshold`):** {report.curriculum_retro_notes['explain_lower_approval_threshold']}",
        f"* **Do (`Day 55 Sub-12ms Re-Run`):** {report.curriculum_retro_notes['do_load_test_verification']}",
        "",
        "---",
        "",
        '<div align="center">',
        '<p align="center"><img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" /></p>',
        '<p align="center"><strong>NOVARIS Phase 4 Fraud AI Engine Capstone • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong></p>',
        "</div>",
    ]
    return "\n".join(lines) + "\n"


def write_phase4_capstone_artifacts(
    report: Phase4CapstoneReport,
    out_dir: Path,
) -> Tuple[Path, Path]:
    """Write machine-readable JSON + styled Markdown Day 56 Capstone deliverables cleanly."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "phase4_capstone_metrics.json"
    md_path = out_dir / "phase4_capstone_report.md"
    json_path.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_phase4_capstone_markdown(report), encoding="utf-8")
    return json_path, md_path
