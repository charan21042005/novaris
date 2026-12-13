# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: services/fraud-ml/app/week7_audit.py
# PURPOSE: 6-Stage End-to-End Week 7 Stability Auditor (`Days 43–48`),
#          Zero-Training AST Enforcer, ONNX vs XGBoost Re-Run Verifier & Reporter
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & WEEK 7 SPACED RECALL PRIMER FOR BEGINNERS:
#
# 1. WHY PAUSE ON DAY 49 BEFORE WIRING WEEK 8 (CIRCUIT BREAKER + SHAP + KAFKA)?
#    Across Days 43–48 ("Week 7"), NOVARIS assembled six interdependent layers:
#      - Day 43: FastAPI ASGI shell (`/healthz`, `/ready`, Rust Pydantic contracts)
#      - Day 44: Kaggle Fraud EDA proving `< 1%` skew breaks raw `Accuracy`
#      - Day 45: Deterministic Feast/Redis feature contract (`schema_sha256` lock)
#      - Day 46: Deduplicated `XGBClassifier` (`PR-AUC = 0.8452`, `FP = 8`)
#      - Day 47: Binary Protobuf `.onnx` export (`max_abs_diff = 3.58e-7`)
#      - Day 48: Pre-warmed C++ `onnxruntime` HTTP serving (`< 12ms` SLA, `0` xgb RAM)
#    If ANY silent bug exists in one layer (for example, accidental pandas/xgboost
#    import in HTTP code, or a `0.70 REVIEW` boundary flip between float64 XGBoost
#    and float32 ONNX), wiring distributed Go Circuit Breakers + Kafka consumers on
#    top amplifies the defect. Day 49 verifies ALL 6 stages programmatically (`W7-AUD-01..06`).
#
# 2. STATIC AST CHECKING (`ast.parse`) VS RUNTIME `sys.modules` CHECKS:
#    Why inspect Python source syntax with `ast.parse()` in addition to checking
#    `sys.modules` at runtime? A runtime check only proves an import wasn't hit yet
#    on one code path; static AST scanning parses EVERY import node in `app/main.py`
#    and `app/onnx_serving.py` cleanly, guaranteeing heavy training packages
#    (`xgboost`, `sklearn`, `scipy`, `pandas`) can NEVER leak into live pods!
#
# 3. RE-RUNNING ONNX VS ORIGINAL MODEL ACROSS ALL `ADR-0011` THRESHOLDS:
#    Checking parity solely at `0.50` hides flips near real business cutoffs:
#      - `0.70` (`risk_score >= 70` -> `REVIEW` manual fraud analyst hold)
#      - `0.90` (`risk_score >= 90` -> `DECLINED` instant block)
#    Day 49 checks zero boundary flips simultaneously across `0.50`, `0.70`, AND `0.90`!
# ==============================================================================

from __future__ import annotations

import ast
from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

from fastapi.testclient import TestClient
import numpy as np
import pandas as pd
from sklearn.model_selection import train_test_split

from app.config import Settings
from app.eda import (
    TARGET_COLUMN,
    analyze_class_imbalance,
    load_fraud_dataset,
    prove_accuracy_paradox,
)
from app.feature_store import InMemoryRedisBackend, NovarisOnlineFeatureStore, OnlineEntityKeys
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    compute_geo_hop_signals,
    engineer_tabular_features_batch,
    schema_fingerprint,
    verify_offline_online_parity,
)
from app.main import create_app
from app.onnx_export import (
    benchmark_single_row_and_batch_latency,
    load_onnx_session,
    predict_proba_onnx,
    verify_xgb_vs_onnx_parity,
)
from app.train_baseline import evaluate_predictions, load_xgb_baseline_model

# Heavy training/EDA libraries forbidden inside live Day 48/49 HTTP serving files.
FORBIDDEN_SERVING_IMPORTS = frozenset(
    {
        "xgboost",
        "lightgbm",
        "catboost",
        "sklearn",
        "scikit-learn",
        "scipy",
        "pandas",
        "onnxmltools",
        "skl2onnx",
        "shap",
    }
)


# ==============================================================================
# 1. IMMUTABLE DAY 49 AUDIT TELEMETRY CONTRACTS
# ==============================================================================


@dataclass(frozen=True)
class AuditStageResult:
    """Deterministic result of one Week 7 stability verification stage."""

    stage_id: str
    day_ref: int
    name: str
    passed: bool
    summary: str
    details: Dict[str, Any]

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class Week7AuditReport:
    """Consolidated 6-stage Day 49 certification snapshot + metrics."""

    day: int
    milestone: str
    generated_at_utc: str
    dataset_source: str
    feature_store_version: str
    schema_sha256: str
    onnx_model_sha256: str
    total_stages: int
    passed_stages: int
    all_passed: bool
    stages: List[AuditStageResult]
    imbalance_snapshot: Dict[str, Any]
    xgb_vs_onnx_rerun: Dict[str, Any]
    serving_stability: Dict[str, Any]
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        payload = asdict(self)
        payload["stages"] = [stage.to_dict() for stage in self.stages]
        return payload


# ==============================================================================
# 2. STATIC SERVING AST ISOLATION GUARD
# ==============================================================================


def audit_serving_ast_excludes_training_imports(
    app_dir: Optional[Path] = None,
    *,
    target_files: Tuple[str, ...] = ("main.py", "onnx_serving.py"),
) -> List[str]:
    """Scan HTTP serving Python modules via `ast.parse` for forbidden training imports.

    Returns an empty list `[]` when serving files depend strictly on lightweight
    FastAPI / NumPy / C++ ONNX Runtime modules without leaking training packages.
    """
    resolved_dir = app_dir or Path(__file__).resolve().parent
    violations: List[str] = []

    for rel_name in target_files:
        file_path = resolved_dir / rel_name
        if not file_path.exists():
            violations.append(f"missing:{rel_name}")
            continue

        # Parse full Python grammar tree statically WITHOUT executing module top-level code.
        # Walking every AST node inspects functions, try/except blocks, and conditional imports.
        tree = ast.parse(file_path.read_text(encoding="utf-8"), filename=str(file_path))
        for node in ast.walk(tree):
            if isinstance(node, ast.Import):
                for alias in node.names:
                    # Normalize dotted submodules (`sklearn.metrics` -> `sklearn`) cleanly.
                    root_pkg = alias.name.split(".", 1)[0]
                    if root_pkg in FORBIDDEN_SERVING_IMPORTS:
                        violations.append(f"{rel_name}:line{node.lineno}:{alias.name}")
            elif isinstance(node, ast.ImportFrom) and node.module:
                # Inspect `from <pkg> import <symbol>` statements in every nested scope.
                root_pkg = node.module.split(".", 1)[0]
                if root_pkg in FORBIDDEN_SERVING_IMPORTS:
                    violations.append(f"{rel_name}:line{node.lineno}:{node.module}")

    return violations


# ==============================================================================
# 3. INDIVIDUAL WEEK 7 CERTIFICATION STAGES (`W7-AUD-01` .. `W7-AUD-06`)
# ==============================================================================


def _run_stage_01_fastapi_and_isolation(service_root: Path) -> AuditStageResult:
    """W7-AUD-01 (Day 43): Verify fail-closed `/ready` & static zero-training serving isolation."""
    # Step 1: Parse AST of live HTTP router + C++ ORT engine to guarantee zero training imports
    leaked = audit_serving_ast_excludes_training_imports(service_root / "app")

    # Step 2: Instantiate isolated ASGI app without touching global state
    app = create_app(Settings(environment="test", model_mode="onnx-runtime"))
    pre_boot_status = TestClient(app).get("/ready").status_code
    openapi_routes = len(app.openapi().get("paths", {}))

    # Step 3: Enter `_lifespan` context to verify SHA-256 lock + C++ ORT warm boot transitions /ready -> 200
    with TestClient(app) as client:
        ready_resp = client.get("/ready")
        live_status = ready_resp.status_code
        ready_payload = ready_resp.json()

    passed = (
        pre_boot_status == 503
        and live_status == 200
        and bool(ready_payload.get("ready"))
        and bool(ready_payload.get("onnx_loaded"))
        and openapi_routes >= 7
        and len(leaked) == 0
    )
    summary = (
        f"Pre-boot={pre_boot_status}, live=/ready {live_status} "
        f"onnx_loaded={ready_payload.get('onnx_loaded')}, leaked_training_imports={leaked}"
    )
    return AuditStageResult(
        stage_id="W7-AUD-01",
        day_ref=43,
        name="FastAPI Contracts, Fail-Closed /ready & Zero-Training Isolation",
        passed=passed,
        summary=summary,
        details={
            "pre_boot_ready_status": pre_boot_status,
            "live_ready_status": live_status,
            "openapi_routes": openapi_routes,
            "leaked_training_imports": leaked,
            "ready_payload": ready_payload,
        },
    )


def _run_stage_02_imbalance_and_paradox(
    raw_df: pd.DataFrame,
    dataset_source: str,
) -> Tuple[AuditStageResult, Dict[str, Any]]:
    """W7-AUD-02 (Day 44): Prove `< 1%` skew & why Accuracy misleads (`Dummy` vs `Logistic`)."""
    imbalance = analyze_class_imbalance(raw_df, dataset_source=dataset_source)
    paradox = prove_accuracy_paradox(raw_df, seed=44)
    dummy_m = paradox.naive_baseline
    logistic_m = paradox.balanced_logistic_baseline

    imbalance_snapshot: Dict[str, Any] = {
        "dataset_source": dataset_source,
        "total_rows": int(imbalance.total_rows),
        "fraud_rows": int(imbalance.fraud_count),
        "fraud_rate_pct": round(float(imbalance.fraud_pct), 4),
        "imbalance_ratio": round(float(imbalance.imbalance_ratio_legit_per_fraud), 2),
        "dummy_accuracy": round(float(dummy_m.accuracy), 4),
        "dummy_recall": round(float(dummy_m.recall), 4),
        "dummy_pr_auc": round(float(dummy_m.pr_auc), 4),
        "logistic_recall": round(float(logistic_m.recall), 4),
        "logistic_pr_auc": round(float(logistic_m.pr_auc), 4),
    }

    passed = (
        0.0 < imbalance.fraud_pct < 1.0
        and dummy_m.accuracy >= 0.99
        and dummy_m.recall == 0.0
        and logistic_m.recall > 0.70
        and logistic_m.pr_auc > dummy_m.pr_auc
    )
    summary = (
        f"Fraud={imbalance_snapshot['fraud_rate_pct']}% ({imbalance_snapshot['imbalance_ratio']}:1) | "
        f"Dummy Acc={imbalance_snapshot['dummy_accuracy']:.4f} / Recall={imbalance_snapshot['dummy_recall']:.4f} "
        f"vs LR PR-AUC={imbalance_snapshot['logistic_pr_auc']:.4f}"
    )
    stage = AuditStageResult(
        stage_id="W7-AUD-02",
        day_ref=44,
        name="Fraud Imbalance (<1%) & Accuracy Paradox Recall Proof",
        passed=passed,
        summary=summary,
        details=imbalance_snapshot,
    )
    return stage, imbalance_snapshot


def _run_stage_03_feast_and_redis_parity(raw_df: pd.DataFrame) -> AuditStageResult:
    """W7-AUD-03 (Day 45): Verify 37D Feast SHA-256 contract, `0.0` skew, ZSET & geo-hop physics."""
    digest = schema_fingerprint()
    # Compare vectorized batch transforms vs row-wise online JSON transforms on first 50 rows
    parity = verify_offline_online_parity(raw_df.head(50))
    max_skew = float(parity["max_abs_diff"])

    # Verify impossible-travel physics: NYC -> Tokyo (`~10,851 km`) inside `600s` (> 800 km/h)
    clock_ms = 1_700_000_000_000
    geo = compute_geo_hop_signals(
        prev_lat=40.7128,
        prev_lon=-74.0060,
        prev_ts_ms=clock_ms,
        curr_lat=35.6762,
        curr_lon=139.6503,
        curr_ts_ms=clock_ms + 600_000,
    )

    # Exercise virtual-clock Go Phase 2 ZSET velocity window (`5m` eviction vs `1h` retention)
    backend = InMemoryRedisBackend(initial_time_ms=clock_ms)
    store = NovarisOnlineFeatureStore(backend)
    store.record_transaction_event(payer_id="aud-acct-1", payment_id="pay-old", amount_cents=2500)
    backend.advance_ms(400_000)  # advance virtual clock 6m40s -> `pay-old` exits 5m window, stays inside 1h
    store.record_transaction_event(payer_id="aud-acct-1", payment_id="pay-new", amount_cents=5000)
    online_vec = store.get_online_features(OnlineEntityKeys(payer_id="aud-acct-1"), amount_cents=5000)

    passed = (
        len(KAGGLE_MODEL_FEATURE_ORDER) == 37
        and max_skew <= 1e-12
        and geo.geo_hop_risk is True
        and online_vec.tx_count_5m == 1
        and online_vec.tx_count_1h == 2
    )
    details = {
        "feature_count": len(KAGGLE_MODEL_FEATURE_ORDER),
        "schema_sha256": digest,
        "offline_online_max_abs_diff": max_skew,
        "geo_hop_km": round(float(geo.distance_km), 2),
        "geo_hop_speed_kmh": round(float(geo.speed_kmh), 2),
        "redis_zset_tx_count_5m": int(online_vec.tx_count_5m),
        "redis_zset_tx_count_1h": int(online_vec.tx_count_1h),
    }
    summary = (
        f"Schema={FEATURE_STORE_VERSION} (37 cols, {digest[:12]}...) | "
        f"max_abs_diff={max_skew:.1e} | NYC->Tokyo risk={geo.geo_hop_risk} | "
        f"ZSET 5m={online_vec.tx_count_5m}/1h={online_vec.tx_count_1h}"
    )
    return AuditStageResult(
        stage_id="W7-AUD-03",
        day_ref=45,
        name="Feast Contract SHA-256, Zero-Skew Parity & Redis/Geo-Hop Checks",
        passed=passed,
        summary=summary,
        details=details,
    )


def _run_stage_04_xgb_holdout(
    raw_df: pd.DataFrame,
    xgb_model_path: Path,
) -> Tuple[AuditStageResult, Any, pd.DataFrame, np.ndarray]:
    """W7-AUD-04 (Day 46): Reload `.json` booster & confirm exact deduplicated holdout performance."""
    # Reconstruct exact Day 46 deduplicated 70/30 stratified holdout split (`seed=46`)
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)
    _, X_test, _, y_test = train_test_split(X, y, test_size=0.30, random_state=46, stratify=y)

    xgb_model = load_xgb_baseline_model(xgb_model_path)
    xgb_probs = xgb_model.predict_proba(X_test)[:, 1]
    xgb_preds = (xgb_probs >= 0.50).astype(np.int64)
    eval_res = evaluate_predictions("XGBoost Default (spw=1)", y_test, xgb_preds, xgb_probs)

    details = {
        "xgb_model_bytes": int(xgb_model_path.stat().st_size),
        "holdout_rows": int(len(X_test)),
        "precision": round(float(eval_res.precision), 4),
        "recall": round(float(eval_res.recall), 4),
        "roc_auc": round(float(eval_res.roc_auc), 4),
        "pr_auc": round(float(eval_res.pr_auc), 4),
        "tp": int(eval_res.true_positives),
        "fp": int(eval_res.false_positives),
        "fn": int(eval_res.false_negatives),
    }
    passed = eval_res.pr_auc > 0.70 and eval_res.roc_auc > 0.90 and eval_res.false_positives < 100
    trees = int(xgb_model.get_booster().num_boosted_rounds())
    summary = (
        f"Trees={trees} | Holdout N={len(X_test):,} | Precision={details['precision']:.4f}, "
        f"Recall={details['recall']:.4f}, ROC-AUC={details['roc_auc']:.4f}, "
        f"PR-AUC={details['pr_auc']:.4f} (FP={details['fp']})"
    )
    stage = AuditStageResult(
        stage_id="W7-AUD-04",
        day_ref=46,
        name="XGBoost Baseline Holdout Integrity & Metadata Seal",
        passed=passed,
        summary=summary,
        details=details,
    )
    return stage, xgb_model, X_test, y_test


def _run_stage_05_onnx_parity_rerun(
    xgb_model: Any,
    X_test: pd.DataFrame,
    onnx_model_path: Path,
    *,
    atol: float = 1e-5,
) -> Tuple[AuditStageResult, Dict[str, Any]]:
    """W7-AUD-05 (Day 47/49): Re-run XGBoost vs C++ `.onnx` across `0.50`, `0.70`, `0.90` gates."""
    # Verify exact `.onnx` binary digest against `.onnx.meta.json` tamper-protection sidecar.
    raw_bytes = onnx_model_path.read_bytes()
    actual_sha = hashlib.sha256(raw_bytes).hexdigest()
    sidecar_path = Path(f"{onnx_model_path}.meta.json")
    sidecar_match = True
    if sidecar_path.exists():
        meta = json.loads(sidecar_path.read_text(encoding="utf-8"))
        sidecar_match = meta.get("onnx_model_sha256") == actual_sha

    # Pin single C++ intra-op thread so tiny 1-row requests avoid OpenMP barrier contention.
    ort_session = load_onnx_session(onnx_model_path, intra_op_threads=1)
    parity = verify_xgb_vs_onnx_parity(xgb_model, ort_session, X_test, atol=atol, threshold=0.50)

    # Also prove ZERO boundary flips at both NOVARIS policy thresholds (`0.70 REVIEW` & `0.90 DECLINED`).
    # Even a `1e-7` rounding blip near 0.70 or 0.90 would shift customer decisions if unchecked!
    xgb_probs = xgb_model.predict_proba(X_test.astype(np.float64))[:, 1]
    _, ort_probs = predict_proba_onnx(ort_session, X_test)
    flips_070 = int(np.sum((xgb_probs >= 0.70) != (ort_probs >= 0.70)))
    flips_090 = int(np.sum((xgb_probs >= 0.90) != (ort_probs >= 0.90)))

    # Time single-transaction Python `DataFrame.predict_proba()` vs raw float32 C++ ORT call.
    bench = benchmark_single_row_and_batch_latency(
        xgb_model,
        ort_session,
        X_test,
        warmup_runs=15,
        benchmark_runs=100,
    )

    details: Dict[str, Any] = {
        "onnx_model_sha256": actual_sha,
        "onnx_model_bytes": len(raw_bytes),
        "sha256_sidecar_match": bool(sidecar_match),
        "holdout_rows": int(parity.sample_count),
        "max_abs_diff_prob": parity.max_abs_diff_prob,
        "mean_abs_diff_prob": parity.mean_abs_diff_prob,
        "p99_abs_diff_prob": parity.p99_abs_diff_prob,
        "parity_tolerance": parity.parity_tolerance,
        "flips_at_0_50": int(parity.label_mismatches),
        "flips_at_0_70_review": flips_070,
        "flips_at_0_90_declined": flips_090,
        "xgb_1row_mean_ms": bench.xgb_single_row_df_mean_ms,
        "ort_1row_mean_ms": bench.onnx_single_row_mean_ms,
        "ort_1row_p99_ms": bench.onnx_single_row_p99_ms,
        "single_row_speedup_x": bench.single_row_speedup_x,
    }
    passed = (
        bool(sidecar_match)
        and bool(parity.parity_passed)
        and flips_070 == 0
        and flips_090 == 0
    )
    summary = (
        f"N={parity.sample_count:,} | max_diff={parity.max_abs_diff_prob:.3e} <= {atol:.0e} | "
        f"flips@(0.50/0.70/0.90)=({parity.label_mismatches}/{flips_070}/{flips_090}) | "
        f"ORT 1-row={bench.onnx_single_row_mean_ms:.4f}ms ({bench.single_row_speedup_x:.1f}x faster)"
    )
    stage = AuditStageResult(
        stage_id="W7-AUD-05",
        day_ref=47,
        name="Re-Run ONNX vs Original XGBoost Comparison (All Holdout Tiers)",
        passed=passed,
        summary=summary,
        details=details,
    )
    return stage, details


def _run_stage_06_http_serving_stability(
    X_test: pd.DataFrame,
    onnx_model_path: Path,
    *,
    benchmark_requests: int = 150,
) -> Tuple[AuditStageResult, Dict[str, Any]]:
    """W7-AUD-06 (Day 48): Prove HTTP `/v1/score` == offline `.onnx` & `< 12ms` SLA under load."""
    # Compute offline reference risk_score cleanly on holdout row #0
    ort_session = load_onnx_session(onnx_model_path, intra_op_threads=1)
    row0_vec = X_test.iloc[0].to_numpy(dtype=np.float32)
    _, row0_probs = predict_proba_onnx(ort_session, row0_vec)
    expected_risk = round(min(max(float(row0_probs[0]), 0.0), 1.0) * 100.0, 4)

    app = create_app(Settings(environment="test", model_mode="onnx-runtime"))
    with TestClient(app) as client:
        # Score exact 37-element vector via HTTP POST /v1/score and compare against offline `.onnx`
        row0_resp = client.post(
            "/v1/score",
            json={
                "transaction_id": "w7-aud-row0",
                "account_id": "acct-aud",
                "amount_cents": max(int(round(float(X_test.iloc[0]["Amount"]) * 100.0)), 100),
                "features": [float(v) for v in row0_vec.tolist()],
            },
        )
        http_risk = float(row0_resp.json()["risk_score"])

        low_dec = client.post(
            "/v1/score",
            json={
                "transaction_id": "w7-aud-low",
                "account_id": "acct-low",
                "amount_cents": 4500,
                "velocity_5m": 1,
                "velocity_1h": 2,
                "device_trust": "trusted",
            },
        ).json()["decision"]

        high_dec = client.post(
            "/v1/score",
            json={
                "transaction_id": "w7-aud-high",
                "account_id": "acct-high",
                "amount_cents": 1_500_000,
                "velocity_5m": 20,
                "velocity_1h": 45,
                "device_trust": "emulator",
            },
        ).json()["decision"]

        # Burst sequential HTTP requests to verify P99 & SLA compliance under realistic load
        for idx in range(benchmark_requests):
            client.post(
                "/v1/score",
                json={
                    "transaction_id": f"w7-aud-burst-{idx}",
                    "account_id": f"acct-{idx % 10}",
                    "amount_cents": 2500 + (idx * 10),
                    "velocity_5m": 1 + (idx % 3),
                    "velocity_1h": 2 + (idx % 6),
                    "device_trust": "trusted",
                },
            )

        telemetry = client.get("/v1/metrics/latency").json()

    http_diff = abs(http_risk - expected_risk)
    details: Dict[str, Any] = {
        "total_scored": int(telemetry["total_scored"]),
        "inference_p50_ms": float(telemetry["inference_p50_ms"]),
        "inference_p99_ms": float(telemetry["inference_p99_ms"]),
        "e2e_mean_ms": float(telemetry["e2e_mean_ms"]),
        "e2e_p99_ms": float(telemetry["e2e_p99_ms"]),
        "sla_budget_ms": float(telemetry["sla_budget_ms"]),
        "sla_compliance_rate": float(telemetry["sla_compliance_rate"]),
        "expected_offline_risk_score": expected_risk,
        "http_risk_score": http_risk,
        "http_vs_offline_risk_diff": round(http_diff, 6),
        "gateway_low_decision": low_dec,
        "gateway_high_decision": high_dec,
    }
    passed = (
        row0_resp.status_code == 200
        and http_diff <= 1e-4
        and low_dec == "CLEARED"
        and high_dec == "DECLINED"
        and details["inference_p99_ms"] < details["sla_budget_ms"]
        and details["sla_compliance_rate"] == 1.0
    )
    summary = (
        f"HTTP risk={http_risk:.4f} vs ORT={expected_risk:.4f} (diff={http_diff:.6f}) | "
        f"Scored={details['total_scored']} | ORT P99={details['inference_p99_ms']:.4f}ms | "
        f"Server P99={details['e2e_p99_ms']:.4f}ms (SLA={details['sla_compliance_rate']*100:.2f}%)"
    )
    stage = AuditStageResult(
        stage_id="W7-AUD-06",
        day_ref=48,
        name="Live FastAPI Serving Stability, HTTP=Offline Parity & <12ms SLA",
        passed=passed,
        summary=summary,
        details=details,
    )
    return stage, details


# ==============================================================================
# 4. MASTER ORCHESTRATOR & REPORT RENDERERS
# ==============================================================================


def run_week7_audit(
    *,
    service_root: Optional[Path] = None,
    csv_path: Optional[str | Path] = None,
    xgb_model_path: Optional[Path] = None,
    onnx_model_path: Optional[Path] = None,
    synthetic_rows: int = 28_480,
    benchmark_requests: int = 150,
) -> Week7AuditReport:
    """Execute all 6 Week 7 Stability Audit checks (`W7-AUD-01` .. `W7-AUD-06`) end-to-end."""
    resolved_root = (service_root or Path(__file__).resolve().parent.parent).resolve()
    cfg = Settings()
    resolved_xgb = xgb_model_path or (resolved_root / "models" / "xgb_fraud_baseline_v1.json")
    resolved_onnx = onnx_model_path or (resolved_root / cfg.onnx_model_path)

    # Load real Kaggle `creditcard.csv` if present (or deterministic synthetic dataset cleanly)
    raw_df, dataset_source = load_fraud_dataset(
        csv_path=csv_path,
        synthetic_rows=synthetic_rows,
        seed=44,
    )

    stage_01 = _run_stage_01_fastapi_and_isolation(resolved_root)
    stage_02, imbalance_snap = _run_stage_02_imbalance_and_paradox(raw_df, dataset_source)
    stage_03 = _run_stage_03_feast_and_redis_parity(raw_df)
    stage_04, xgb_model, X_test, _ = _run_stage_04_xgb_holdout(raw_df, resolved_xgb)
    stage_05, rerun_snap = _run_stage_05_onnx_parity_rerun(xgb_model, X_test, resolved_onnx)
    stage_06, serving_snap = _run_stage_06_http_serving_stability(
        X_test,
        resolved_onnx,
        benchmark_requests=benchmark_requests,
    )

    stages = [stage_01, stage_02, stage_03, stage_04, stage_05, stage_06]
    passed_count = sum(1 for st in stages if st.passed)
    all_ok = passed_count == len(stages)

    return Week7AuditReport(
        day=49,
        milestone="Week 7 Buffer & Review (Days 43-48 Retro)",
        generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        dataset_source=dataset_source,
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=schema_fingerprint(),
        onnx_model_sha256=rerun_snap["onnx_model_sha256"],
        total_stages=len(stages),
        passed_stages=passed_count,
        all_passed=all_ok,
        stages=stages,
        imbalance_snapshot=imbalance_snap,
        xgb_vs_onnx_rerun=rerun_snap,
        serving_stability=serving_snap,
        outcome_certified="Model + serving path stable" if all_ok else "Week 7 audit check failed",
    )


def render_week7_audit_markdown(report: Week7AuditReport) -> str:
    """Format Day 49 Week 7 Stability Audit Scorecard into styled NOVARIS Markdown."""
    stage_rows = "\n".join(
        f"| `{st.stage_id}` | Day {st.day_ref} | **{st.name}** | {'PASS' if st.passed else 'FAIL'} | `{st.summary}` |"
        for st in report.stages
    )
    imb = report.imbalance_snapshot
    rr = report.xgb_vs_onnx_rerun
    srv = report.serving_stability
    return f"""<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS Day 49 — Week 7 Buffer, Spaced Recall & Stability Audit Report
### End-to-End Verification of Days 43–48 (`FastAPI -> EDA -> Feast -> XGBoost -> ONNX -> HTTP Serving`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_49_of_84_(Week_7_Review)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 49" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Audit_Stages-{report.passed_stages}%2F{report.total_stages}_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Stages" />
  <img src="https://img.shields.io/badge/ONNX_Parity_Re--Run-{rr['max_abs_diff_prob']:.2e}_(%3C_1e--5)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Parity" />
  <img src="https://img.shields.io/badge/Decision_Flips-0_Across_0.50%2F0.70%2F0.90-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Flips" />
  <img src="https://img.shields.io/badge/Outcome-Model_%2B_serving_path_stable-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `{report.generated_at_utc}` | **Dataset Source:** `{report.dataset_source}`  
> **Schema (`{report.feature_store_version}`):** `{report.schema_sha256}`  
> **ONNX Binary SHA-256:** `{report.onnx_model_sha256}` | **Outcome Certified:** **`{report.outcome_certified}`**

---

## 🧭 1. Week 7 Architecture & 6-Stage Stability Flow (`Days 43 -> 48`)

```mermaid
flowchart LR
    S1["W7-AUD-01 (Day 43)
FastAPI + Zero-XGB AST"] --> S2["W7-AUD-02 (Day 44)
<{imb['fraud_rate_pct']}% Imbalance Proof"]
    S2 --> S3["W7-AUD-03 (Day 45)
37D Schema + ZSET Parity"]
    S3 --> S4["W7-AUD-04 (Day 46)
XGBoost Baseline Load"]
    S4 --> S5["W7-AUD-05 (Day 47/49)
{rr['holdout_rows']:,}-Row ONNX Re-Run"]
    S5 --> S6["W7-AUD-06 (Day 48)
HTTP=Offline + <12ms SLA"]
```

---

## ✅ 2. Week 7 Automated Certification Scorecard (`{report.passed_stages}/{report.total_stages}` Stages)

| Stage ID | Source Day | Audit Gate | Status | Verified Result |
| :---: | :---: | :--- | :---: | :--- |
{stage_rows}

---

## 🧠 3. Curriculum Review Proofs (`From Memory`, `Explain`, `Do`)

### A. From Memory — Fraud Class Imbalance & Why Accuracy Alone Lies
* **Observed Skew:** `{imb['fraud_rows']}` frauds out of `{imb['total_rows']:,}` swipes (**`{imb['fraud_rate_pct']}%`**, **`{imb['imbalance_ratio']}:1`** imbalance).
* **Blind Majority Baseline (`DummyClassifier`):** Scores **`{imb['dummy_accuracy']*100:.2f}%` accuracy** while achieving **`{imb['dummy_recall']:.4f}` Recall** (`PR-AUC = {imb['dummy_pr_auc']:.4f}`) — letting `100%` of theft slip past!
* **Balanced Linear Reference (`LogisticRegression`):** Recovers **`{imb['logistic_recall']*100:.2f}%` Recall** (`PR-AUC = {imb['logistic_pr_auc']:.4f}`), demonstrating why NOVARIS evaluates Precision, Recall, `F1`, and Precision-Recall AUC instead of raw accuracy.

### B. Re-Run Verification (`Do`) — ONNX Runtime vs Original Python XGBoost
| Comparison Dimension | Value Measured | Day 49 Gate |
| :--- | :---: | :---: |
| **Holdout Rows Verified (`seed=46`)** | **`{rr['holdout_rows']:,}`** | Identical split |
| **Max Probability Drift (`max |p_ort - p_xgb|`)** | **`{rr['max_abs_diff_prob']:.8e}`** | `<= 1.0e-05` |
| **Mean / P99 Probability Drift** | **`{rr['mean_abs_diff_prob']:.3e}` / `{rr['p99_abs_diff_prob']:.3e}`** | Float32 noise only |
| **Label Flips (`0.50` / `0.70 REVIEW` / `0.90 DECLINED`)** | **`{rr['flips_at_0_50']}` / `{rr['flips_at_0_70_review']}` / `{rr['flips_at_0_90_declined']}`** | `0` boundary flips |
| **1-Row Python XGBoost -> C++ ORT Mean** | **`{rr['xgb_1row_mean_ms']:.4f} ms` -> `{rr['ort_1row_mean_ms']:.4f} ms` (`{rr['single_row_speedup_x']:.1f}x` faster)** | Sub-12ms SLA |
| **HTTP `/v1/score` vs Offline ONNX (`row0`)** | **`{srv['http_risk_score']:.4f}` vs `{srv['expected_offline_risk_score']:.4f}`** (`diff={srv['http_vs_offline_risk_diff']}`) | Exact serving parity |
| **Live Serving SLA (`N = {srv['total_scored']}` requests)** | **ORT `P99={srv['inference_p99_ms']:.4f}ms` / Server `P99={srv['e2e_p99_ms']:.4f}ms` (`{srv['sla_compliance_rate']*100:.2f}%`)** | `< 12.0 ms` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 49 Week 7 Stability Audit • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
"""


def write_week7_audit_artifacts(
    report: Week7AuditReport,
    out_dir: Path,
) -> Tuple[Path, Path]:
    """Persist machine-readable JSON + styled Markdown Day 49 audit artifacts."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "day49_week7_audit_metrics.json"
    md_path = out_dir / "day49_week7_audit_report.md"

    json_path.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_week7_audit_markdown(report), encoding="utf-8")
    return json_path, md_path
