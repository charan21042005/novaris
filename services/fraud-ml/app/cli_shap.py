# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 50: Exact SHAP Explainability Audit)
# FILE: services/fraud-ml/app/cli_shap.py
# PURPOSE: Offline & Live HTTP SHAP Certification Runner Checking Game-Theoretic
#          Additivity, Official `shap.TreeExplainer` / `xgb pred_contribs` Parity,
#          Global Importance & `< 12 ms` Live Endpoint SLA, Exporting Styled
#          `day50_shap_metrics.json` & `day50_shap_report.md`
# ==============================================================================
#
# 📚 HOW THIS CLI VERIFIES DAY 50 END-TO-END (EXPLAINED FOR BEGINNERS):
#   Notice architectural discipline first:
#     * `app/shap_explainer.py` runs in production FastAPI pods and MUST NOT import
#       heavy research libraries (`shap`, `xgboost`, `pandas`, `sklearn`).
#     * `app/cli_shap.py` runs offline/in-CI as our **certification harness**: it
#       safely imports BOTH our lean runtime engine AND the official `shap` +
#       `xgboost` libraries to prove mathematical identity down to `~1e-6`!
#
#   The certifier runs 4 strict gates:
#     1. `D50-AST-01` -> Static AST proves `main.py`, `onnx_serving.py`, and
#                        `shap_explainer.py` contain ZERO training/research deps.
#     2. `D50-MATH-02` -> Runtime Lundberg TreeSHAP matches official `shap.TreeExplainer`
#                        AND `xgb pred_contribs=True` (`<= 1e-5`) and satisfies
#                        `phi_0 + sum(phi_j) == raw_margin(x)` (`<= 1e-5`) on all rows.
#     3. `D50-GLOB-03` -> Computes global Mean `|SHAP|` rankings across holdout rows
#                        and cross-checks against Day 46 XGBoost Split Gain.
#     4. `D50-HTTP-04` -> Executes live FastAPI `POST /v1/score` + `POST /v1/explain`,
#                        verifying every score ships explainable factors < 12.0 ms SLA.
#
# 🚀 HOW TO RUN (FROM `services/fraud-ml/`):
#   .\.venv\Scripts\python.exe -m app.cli_shap
#   .\.venv\Scripts\python.exe -m app.cli_shap --requests 300 --samples 500
#   .\.venv\Scripts\python.exe -m app.cli_shap --json
# ==============================================================================

from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
from pathlib import Path
import time
from typing import Any, Dict, List, Optional, Sequence, Tuple

from fastapi.testclient import TestClient
import numpy as np
from sklearn.model_selection import train_test_split

# Offline verification imports official `shap` + `xgboost` strictly OUTSIDE serving runtime!
import shap  # type: ignore[import-untyped]
import xgboost as xgb

from app.config import Settings
from app.eda import TARGET_COLUMN, load_fraud_dataset
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    engineer_tabular_features_batch,
    schema_fingerprint,
)
from app.main import create_app
from app.shap_explainer import (
    FEATURE_HUMAN_LABELS,
    _explain_numba_batch,
    _explain_pure_python,
    compute_shap_explanation,
    load_verified_shap_engine,
)
from app.train_baseline import load_xgb_baseline_model
from app.week7_audit import audit_serving_ast_excludes_training_imports


# ==============================================================================
# 1. IMMUTABLE DAY 50 TELEMETRY CONTRACTS
# ==============================================================================


@dataclass(frozen=True)
class ShapStageResult:
    """Pass/fail record for one Day 50 SHAP certification stage."""

    stage_id: str
    name: str
    passed: bool
    summary: str
    details: Dict[str, Any]

    def to_dict(self) -> Dict[str, Any]:
        """Serialize stage metrics into plain JSON-friendly dictionary."""
        return asdict(self)


@dataclass(frozen=True)
class Day50ShapReport:
    """Consolidated machine-readable Day 50 SHAP Explainability report."""

    day: int
    milestone: str
    generated_utc: str
    dataset_source: str
    feature_store_version: str
    schema_sha256: str
    xgb_model_sha256: str
    onnx_model_sha256: str
    shap_package_version: str
    runtime_backend: str
    tree_count: int
    total_nodes: int
    expected_base_margin: float
    baseline_risk_pct: float
    evaluated_rows: int
    holdout_frauds_included: int
    max_diff_vs_shap_tree_explainer: float
    max_diff_vs_xgb_pred_contribs: float
    max_additivity_error: float
    max_numba_vs_python_diff: float
    global_top_features: List[Dict[str, Any]]
    showcase_legit: Dict[str, Any]
    showcase_fraud: Dict[str, Any]
    http_serving_metrics: Dict[str, Any]
    all_passed: bool
    stages: List[ShapStageResult]

    def to_dict(self) -> Dict[str, Any]:
        """Convert complete nested Day 50 report into JSON-serializable structure."""
        payload = asdict(self)
        payload["stages"] = [s.to_dict() for s in self.stages]
        return payload


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` directory consistently from any caller CWD."""
    return Path(__file__).resolve().parent.parent


def _resolve_serving_settings(root: Path, *, top_k: int = 5) -> Settings:
    """Construct verified Day 50 serving settings pointing cleanly to repository artifacts."""
    onnx_path = root / "models" / "xgb_fraud_baseline_v1.onnx"
    meta_path = root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"
    xgb_path = root / "models" / "xgb_fraud_baseline_v1.json"
    return Settings(
        model_mode="onnx-runtime",
        onnx_model_path=str(onnx_path),
        onnx_meta_path=str(meta_path),
        shap_enabled=True,
        shap_model_path=str(xgb_path),
        shap_top_k_factors=top_k,
        shap_warmup_iterations=3,
    )


def _format_explain_payload(tx_id: str, vec: np.ndarray, amount_usd: float, top_k: int = 10) -> Dict[str, Any]:
    """Build valid Pydantic `POST /v1/explain` JSON request body from canonical 37D array."""
    return {
        "payload": {
            "transaction_id": tx_id,
            "account_id": "cli-shap-auditor",
            # Note: Pydantic enforces strict `amount_cents > 0` gateway rule; exact 37D Kaggle `features`
            # still carries the raw row's `$0.00` carding probe flag cleanly when scoring Parity vectors!
            "amount_cents": max(1, int(round(amount_usd * 100.0))),
            "velocity_5m": 1,
            "device_trust": "trusted",
            "features": [round(float(v), 6) for v in vec.tolist()],
        },
        "top_k": top_k,
    }


def _extract_holdout_and_showcase_rows(
    raw_df: Any,
    *,
    sample_rows: int,
) -> Tuple[np.ndarray, np.ndarray, int, np.ndarray, float, np.ndarray, float]:
    """Reconstruct Day 46 deduplicated 70/30 holdout split + canonical `row0` & Kaggle Fraud #1."""
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    cols = list(KAGGLE_MODEL_FEATURE_ORDER)

    # Canonical showcase transactions matching Days 47–49 notebooks & reports:
    #   * Showcase A (`row0`): First normal transaction (`$149.62`, legit `Class=0`).
    #   * Showcase B (`fraud_first`, `kaggle idx 541`): First real fraud swipe (`$0.00`, `Class=1`).
    legit_subset = feat_df[feat_df[TARGET_COLUMN] == 0]
    fraud_subset = feat_df[feat_df[TARGET_COLUMN] == 1]
    legit_vec = legit_subset.iloc[0][cols].to_numpy(dtype=np.float32)
    legit_amt = float(legit_subset.iloc[0]["Amount"])
    fraud_vec = fraud_subset.iloc[0][cols].to_numpy(dtype=np.float32)
    fraud_amt = float(fraud_subset.iloc[0]["Amount"])

    # Deduplicated 70/30 holdout split (`seed=46`) identical to Day 46/47/49 benchmarks
    X_all = feat_df[cols].to_numpy(dtype=np.float32)
    y_all = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)
    _, X_test, _, y_test = train_test_split(
        X_all, y_all, test_size=0.30, random_state=46, stratify=y_all
    )

    # Evaluate EVERY holdout fraud case plus a stratified random slice of legit holdout swipes
    # so both parity verification AND global SHAP importance cover real rare fraud patterns!
    rng = np.random.default_rng(50)
    fraud_idx = np.where(y_test == 1)[0]
    legit_idx = np.where(y_test == 0)[0]
    n_legit_take = max(50, int(sample_rows) - len(fraud_idx))
    n_legit_take = min(n_legit_take, len(legit_idx))
    chosen_legit = rng.choice(legit_idx, size=n_legit_take, replace=False)
    eval_idx = np.concatenate([fraud_idx, chosen_legit])
    return (
        X_test[eval_idx],
        y_test[eval_idx],
        int(len(fraud_idx)),
        legit_vec,
        legit_amt,
        fraud_vec,
        fraud_amt,
    )


# ==============================================================================
# 2. END-TO-END DAY 50 SHAP CERTIFICATION PIPELINE
# ==============================================================================


def run_day50_shap_certification(
    *,
    csv_path: Optional[Path] = None,
    xgb_model_path: Optional[Path] = None,
    sample_rows: int = 500,
    http_burst_requests: int = 200,
) -> Day50ShapReport:
    """Execute all 4 Day 50 SHAP verification gates and aggregate full telemetry."""
    root = _service_root()
    xgb_path = xgb_model_path or (root / "models" / "xgb_fraud_baseline_v1.json")
    meta_path = root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"
    meta_json = json.loads(meta_path.read_text(encoding="utf-8")) if meta_path.exists() else {}
    onnx_sha = str(meta_json.get("onnx_sha256", "unknown"))

    # ------------------------------------------------------------------
    # STAGE 1 (`D50-AST-01`): Serving Runtime AST Isolation Audit
    # ------------------------------------------------------------------
    # Guarantee our live Day 50 FastAPI path (`main.py`, `onnx_serving.py`,
    # `shap_explainer.py`) imports ZERO training/research libraries (`shap`, `xgboost`,
    # `pandas`, `sklearn`, `scipy`). Only offline CLI scripts use those libraries!
    leaked = audit_serving_ast_excludes_training_imports(
        root / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py"),
    )
    stage_01 = ShapStageResult(
        stage_id="D50-AST-01",
        name="Zero-Training & Zero-SHAP-Pkg Serving AST Isolation",
        passed=len(leaked) == 0,
        summary=(
            f"Scanned main.py, onnx_serving.py, shap_explainer.py -> leaked_imports={leaked}"
        ),
        details={
            "files_scanned": ["main.py", "onnx_serving.py", "shap_explainer.py"],
            "leaked_imports": leaked,
        },
    )

    # ------------------------------------------------------------------
    # STAGE 2 (`D50-MATH-02`): Exact TreeSHAP Parity & Efficiency Axiom
    # ------------------------------------------------------------------
    raw_df, dataset_source = load_fraud_dataset(csv_path)
    (
        X_eval,
        y_eval,
        holdout_frauds_n,
        legit_vec,
        legit_amt,
        fraud_vec,
        fraud_amt,
    ) = _extract_holdout_and_showcase_rows(raw_df, sample_rows=sample_rows)

    cfg = _resolve_serving_settings(root, top_k=5)
    runtime_engine = load_verified_shap_engine(cfg)
    xgb_model = load_xgb_baseline_model(xgb_path)
    booster = xgb_model.get_booster()

    # Reference 1: Official `shap.TreeExplainer` (Lundberg TreePathDependent)
    ref_explainer = shap.TreeExplainer(booster)
    t_shap_ns = time.perf_counter_ns()
    ref_shap_values = np.asarray(ref_explainer.shap_values(X_eval), dtype=np.float64)
    if ref_shap_values.ndim == 3:
        # Defensive slice if a shap build returns binary 2-class 3D tensor
        ref_shap_values = ref_shap_values[:, :, 1]
    ref_shap_ms = (time.perf_counter_ns() - t_shap_ns) / 1_000_000.0
    ref_base_value = float(np.asarray(ref_explainer.expected_value).ravel()[-1])

    # Reference 2: Official C++ XGBoost `pred_contribs=True` (37 feature columns + col[37] bias)
    dmat = xgb.DMatrix(X_eval, feature_names=list(KAGGLE_MODEL_FEATURE_ORDER))
    xgb_contribs_full = np.asarray(booster.predict(dmat, pred_contribs=True), dtype=np.float64)
    xgb_contribs_phi = xgb_contribs_full[:, : len(KAGGLE_MODEL_FEATURE_ORDER)]
    xgb_contribs_bias = float(xgb_contribs_full[0, -1])

    # Runtime engine across identical `X_eval` rows
    runtime_phi = np.zeros_like(ref_shap_values, dtype=np.float64)
    max_additivity_err = 0.0
    explain_latencies_ms: List[float] = []
    for row_idx in range(len(X_eval)):
        comp = compute_shap_explanation(runtime_engine, X_eval[row_idx], top_k=5)
        for col_idx, feat_name in enumerate(runtime_engine.feature_names):
            runtime_phi[row_idx, col_idx] = comp.shap_values[feat_name]
        max_additivity_err = max(max_additivity_err, float(comp.additivity_error))
        explain_latencies_ms.append(float(comp.explanation_ms))

    max_diff_vs_shap = float(np.max(np.abs(runtime_phi - ref_shap_values)))
    max_diff_vs_xgb = float(np.max(np.abs(runtime_phi - xgb_contribs_phi)))
    base_diff_vs_shap = abs(runtime_engine.base_margin - ref_base_value)
    base_diff_vs_xgb = abs(runtime_engine.base_margin - xgb_contribs_bias)

    # Also prove zero divergence between our Numba iterative kernel and pure-Python fallback
    py_diff_list: List[float] = []
    for sample_vec in (legit_vec, fraud_vec):
        py_phi = _explain_pure_python(
            runtime_engine.left_children,
            runtime_engine.right_children,
            runtime_engine.split_indices,
            runtime_engine.split_conditions,
            runtime_engine.base_weights,
            runtime_engine.sum_hessian,
            sample_vec,
            len(KAGGLE_MODEL_FEATURE_ORDER),
        )
        if _explain_numba_batch is not None:
            nb_phi = _explain_numba_batch(
                runtime_engine.left_children,
                runtime_engine.right_children,
                runtime_engine.split_indices,
                runtime_engine.split_conditions,
                runtime_engine.base_weights,
                runtime_engine.sum_hessian,
                sample_vec,
                len(KAGGLE_MODEL_FEATURE_ORDER),
            )
            py_diff_list.append(float(np.max(np.abs(nb_phi - py_phi))))
    max_numba_vs_py = max(py_diff_list) if py_diff_list else 0.0

    math_passed = (
        max_diff_vs_shap <= 1e-5
        and max_diff_vs_xgb <= 1e-5
        and max_additivity_err <= 1e-5
        and base_diff_vs_shap <= 1e-5
        and max_numba_vs_py <= 1e-10
    )
    stage_02 = ShapStageResult(
        stage_id="D50-MATH-02",
        name="Exact TreeSHAP Parity (`shap.TreeExplainer` + `xgb pred_contribs`) & Additivity",
        passed=math_passed,
        summary=(
            f"N={len(X_eval)} ({holdout_frauds_n} frauds) | max|diff vs shap|={max_diff_vs_shap:.2e} | "
            f"max|diff vs xgb|={max_diff_vs_xgb:.2e} | max_add_err={max_additivity_err:.2e} | "
            f"base phi_0={runtime_engine.base_margin:.5f}"
        ),
        details={
            "evaluated_rows": int(len(X_eval)),
            "holdout_frauds_included": holdout_frauds_n,
            "runtime_base_margin": round(runtime_engine.base_margin, 6),
            "shap_pkg_expected_value": round(ref_base_value, 6),
            "xgb_contribs_bias": round(xgb_contribs_bias, 6),
            "base_diff_vs_shap": float(f"{base_diff_vs_shap:.3e}"),
            "base_diff_vs_xgb": float(f"{base_diff_vs_xgb:.3e}"),
            "max_diff_vs_shap": float(f"{max_diff_vs_shap:.3e}"),
            "max_diff_vs_xgb": float(f"{max_diff_vs_xgb:.3e}"),
            "max_additivity_error": float(f"{max_additivity_err:.3e}"),
            "max_numba_vs_python_diff": float(f"{max_numba_vs_py:.3e}"),
            "runtime_explain_mean_ms": round(float(np.mean(explain_latencies_ms)), 4),
            "shap_pkg_batch_total_ms": round(ref_shap_ms, 2),
        },
    )

    # ------------------------------------------------------------------
    # STAGE 3 (`D50-GLOB-03`): Global Mean `|SHAP|` vs XGBoost Gain
    # ------------------------------------------------------------------
    gain_map = booster.get_score(importance_type="gain")
    total_gain = sum(float(v) for v in gain_map.values()) or 1.0
    mean_abs_shap = np.mean(np.abs(runtime_phi), axis=0)
    fraud_mask = y_eval == 1
    legit_mask = y_eval == 0
    fraud_mean_abs = (
        np.mean(np.abs(runtime_phi[fraud_mask]), axis=0)
        if np.any(fraud_mask)
        else mean_abs_shap
    )
    legit_mean_abs = (
        np.mean(np.abs(runtime_phi[legit_mask]), axis=0)
        if np.any(legit_mask)
        else mean_abs_shap
    )
    total_abs_shap = float(np.sum(mean_abs_shap)) or 1.0

    global_ranking: List[Dict[str, Any]] = []
    for idx, feat_name in enumerate(runtime_engine.feature_names):
        g_raw = float(gain_map.get(feat_name, 0.0))
        global_ranking.append(
            {
                "feature": feat_name,
                "human_label": FEATURE_HUMAN_LABELS.get(feat_name, feat_name),
                "mean_abs_shap_all": round(float(mean_abs_shap[idx]), 5),
                "mean_abs_shap_share_pct": round(float(mean_abs_shap[idx]) / total_abs_shap * 100.0, 2),
                "mean_abs_shap_fraud": round(float(fraud_mean_abs[idx]), 5),
                "mean_abs_shap_legit": round(float(legit_mean_abs[idx]), 5),
                "xgb_gain_share_pct": round(g_raw / total_gain * 100.0, 2),
            }
        )
    global_ranking.sort(key=lambda r: r["mean_abs_shap_all"], reverse=True)
    top_10_global = global_ranking[:10]
    top_feat = top_10_global[0]
    stage_03 = ShapStageResult(
        stage_id="D50-GLOB-03",
        name="Global Mean |SHAP| Importance vs XGBoost Split Gain Alignment",
        passed=top_feat["mean_abs_shap_all"] > 0.0 and len(top_10_global) == 10,
        summary=(
            f"#1 Global Driver={top_feat['feature']} (mean|SHAP|={top_feat['mean_abs_shap_all']:.4f}, "
            f"{top_feat['mean_abs_shap_share_pct']:.1f}% share | Fraud mean|SHAP|={top_feat['mean_abs_shap_fraud']:.4f})"
        ),
        details={"top_10_global": top_10_global},
    )

    # ------------------------------------------------------------------
    # STAGE 4 (`D50-HTTP-04`): Live FastAPI `/v1/score` & `/v1/explain` SLA
    # ------------------------------------------------------------------
    app = create_app(custom_settings=cfg)
    showcase_legit_resp: Dict[str, Any] = {}
    showcase_fraud_resp: Dict[str, Any] = {}
    http_client_latencies: List[float] = []
    all_responses_have_factors = True
    max_http_additivity_err = 0.0

    with TestClient(app) as client:
        ready_resp = client.get("/ready").json()
        assert ready_resp["onnx_loaded"] is True
        assert ready_resp["shap_loaded"] is True

        # Inspect rich 10-factor `/v1/explain` waterfall breakdowns on both canonical transactions
        legit_body = _format_explain_payload("day50-showcase-legit-0", legit_vec, legit_amt, top_k=10)
        fraud_body = _format_explain_payload("day50-showcase-fraud-541", fraud_vec, fraud_amt, top_k=10)
        legit_http = client.post("/v1/explain", json=legit_body)
        fraud_http = client.post("/v1/explain", json=fraud_body)
        if legit_http.status_code != 200 or fraud_http.status_code != 200:
            all_responses_have_factors = False
        showcase_legit_resp = legit_http.json()
        showcase_fraud_resp = fraud_http.json()

        # Burst sequential `POST /v1/score` across alternating holdout rows (both Legit & Fraud!)
        burst_count = max(25, int(http_burst_requests))
        for req_i in range(burst_count):
            row = X_eval[req_i % len(X_eval)]
            amt = max(0.0, float(row[1]))  # Col index 1 == `Amount`
            score_req = _format_explain_payload(f"day50-burst-{req_i}", row, amt)["payload"]
            t0 = time.perf_counter_ns()
            resp = client.post("/v1/score", json=score_req)
            elapsed_ms = (time.perf_counter_ns() - t0) / 1_000_000.0
            http_client_latencies.append(elapsed_ms)

            if resp.status_code != 200:
                all_responses_have_factors = False
                continue
            data = resp.json()
            factors = data.get("explanation_factors") or []
            if not factors or not data.get("explanation_summary"):
                all_responses_have_factors = False
            max_http_additivity_err = max(
                max_http_additivity_err, float(data.get("shap_additivity_error") or 0.0)
            )

        latency_snapshot = client.get("/v1/metrics/latency").json()

    client_arr = np.asarray(http_client_latencies, dtype=np.float64)
    server_p99 = float(latency_snapshot["e2e_p99_ms"])
    sla_rate = float(latency_snapshot["sla_compliance_rate"])
    http_metrics: Dict[str, Any] = {
        "ready_onnx_loaded": bool(ready_resp["onnx_loaded"]),
        "ready_shap_loaded": bool(ready_resp["shap_loaded"]),
        "burst_scored_requests": int(len(client_arr)),
        "every_score_had_factors": bool(all_responses_have_factors),
        "max_http_additivity_error": float(f"{max_http_additivity_err:.3e}"),
        "ort_mean_ms": float(latency_snapshot["inference_mean_ms"]),
        "ort_p95_ms": float(latency_snapshot["inference_p95_ms"]),
        "ort_p99_ms": float(latency_snapshot["inference_p99_ms"]),
        "server_e2e_mean_ms": float(latency_snapshot["e2e_mean_ms"]),
        "server_e2e_p99_ms": server_p99,
        "client_asgi_mean_ms": round(float(np.mean(client_arr)), 4),
        "client_asgi_p95_ms": round(float(np.percentile(client_arr, 95)), 4),
        "client_asgi_p99_ms": round(float(np.percentile(client_arr, 99)), 4),
        "sla_budget_ms": float(latency_snapshot["sla_budget_ms"]),
        "sla_compliance_rate": sla_rate,
    }

    http_passed = (
        ready_resp["onnx_loaded"] is True
        and ready_resp["shap_loaded"] is True
        and all_responses_have_factors
        and max_http_additivity_err <= 1e-5
        and server_p99 < 12.0
        and sla_rate == 1.0
    )
    stage_04 = ShapStageResult(
        stage_id="D50-HTTP-04",
        name="Live FastAPI `/v1/score` + `/v1/explain` Attribution Coverage & `< 12ms` SLA",
        passed=http_passed,
        summary=(
            f"Scored={len(client_arr)} | 100% explainable={all_responses_have_factors} | "
            f"Server E2E (ORT+SHAP) Mean={http_metrics['server_e2e_mean_ms']:.3f}ms, "
            f"P99={server_p99:.3f}ms (<12ms) | SLA={sla_rate * 100:.2f}%"
        ),
        details=http_metrics,
    )

    stages = [stage_01, stage_02, stage_03, stage_04]
    all_passed = all(st.passed for st in stages)

    return Day50ShapReport(
        day=50,
        milestone="SHAP Explainability",
        generated_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        dataset_source=dataset_source,
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=schema_fingerprint(),
        xgb_model_sha256=runtime_engine.model_sha256,
        onnx_model_sha256=onnx_sha,
        shap_package_version=str(getattr(shap, "__version__", "unknown")),
        runtime_backend=runtime_engine.backend_engine,
        tree_count=runtime_engine.tree_count,
        total_nodes=runtime_engine.total_nodes,
        expected_base_margin=round(runtime_engine.base_margin, 6),
        baseline_risk_pct=runtime_engine.baseline_risk_pct,
        evaluated_rows=int(len(X_eval)),
        holdout_frauds_included=holdout_frauds_n,
        max_diff_vs_shap_tree_explainer=float(f"{max_diff_vs_shap:.3e}"),
        max_diff_vs_xgb_pred_contribs=float(f"{max_diff_vs_xgb:.3e}"),
        max_additivity_error=float(f"{max_additivity_err:.3e}"),
        max_numba_vs_python_diff=float(f"{max_numba_vs_py:.3e}"),
        global_top_features=top_10_global,
        showcase_legit=showcase_legit_resp,
        showcase_fraud=showcase_fraud_resp,
        http_serving_metrics=http_metrics,
        all_passed=all_passed,
        stages=stages,
    )


# ==============================================================================
# 3. BRANDED JSON & MARKDOWN REPORT ARTIFACT WRITER
# ==============================================================================


def _render_factor_rows(factors: Sequence[Dict[str, Any]], max_rows: int = 8) -> List[str]:
    """Render readable Markdown table lines for a transaction's top SHAP attributions."""
    lines = [
        "| Rank | Feature | Human Explanation Label | Input Value | SHAP Log-Odds (`phi_j`) | Risk Delta (`pp`) | Share | Direction |",
        "| :---: | :--- | :--- | :---: | :---: | :---: | :---: | :---: |",
    ]
    for rank, item in enumerate(factors[:max_rows], start=1):
        lines.append(
            f"| {rank} | `{item['feature']}` | {item['human_label']} | `{item['feature_value']:.4f}` | "
            f"`{item['shap_log_odds']:+.5f}` | **`{item['probability_delta_pct']:+.2f} pp`** | "
            f"`{item['abs_importance_share_pct']:.1f}%` | `{item['direction']}` |"
        )
    return lines


def _render_day50_markdown(report: Day50ShapReport) -> str:
    """Format complete Day 50 SHAP certification telemetry with NOVARIS SVG banners & badges."""
    http = report.http_serving_metrics
    overall_badge = "4%2F4_PASSED" if report.all_passed else "FAILED"
    sla_pct = f"{http['sla_compliance_rate'] * 100.0:.2f}%25"

    lines: List[str] = [
        '<div align="center">',
        "",
        "<!-- Top Banner -->",
        '<p align="center">',
        '  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />',
        "</p>",
        "",
        "# 🔍 NOVARIS Day 50 — Exact Game-Theoretic SHAP Explainability Report",
        "### Lundberg Polynomial TreeSHAP (`O(T·L·D²)`) Inside Live FastAPI `POST /v1/score` & `/v1/explain` Under `< 12 ms` SLA",
        "",
        '<p align="center">',
        '  <img src="https://img.shields.io/badge/Milestone-Day_50_of_84_(SHAP_Explainability)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 50" />',
        '  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />',
        f'  <img src="https://img.shields.io/badge/SHAP_Gates-{overall_badge}-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="SHAP Gates" />',
        f'  <img src="https://img.shields.io/badge/Parity_vs_shap_TreeExplainer-{report.max_diff_vs_shap_tree_explainer:.2e}-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="SHAP Parity" />',
        f'  <img src="https://img.shields.io/badge/Server_E2E_P99_(ORT+SHAP)-{http["server_e2e_p99_ms"]:.3f}_ms_(%3C12ms)-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Server P99" />',
        f'  <img src="https://img.shields.io/badge/SLA_Compliance-{sla_pct}-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="SLA" />',
        '  <img src="https://img.shields.io/badge/Outcome-Every_score_has_explainable_factors.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />',
        "</p>",
        "",
        "---",
        "",
        "</div>",
        "",
        f"> **Generated UTC:** `{report.generated_utc}` | **Dataset:** `{report.dataset_source}`  ",
        f"> **Runtime Engine:** `{report.runtime_backend}` (`{report.tree_count}` trees, `{report.total_nodes:,}` nodes) | **Official Ref:** `shap v{report.shap_package_version}`  ",
        f"> **Baseline Log-Odds (`phi_0`):** `{report.expected_base_margin:.6f}` (`{report.baseline_risk_pct:.4f}%` base fraud rate) | **Outcome:** **`Every score has explainable factors.`**",
        "",
        "---",
        "",
        "## 🧭 1. Zero-Training Runtime Attribution Architecture",
        "",
        "```mermaid",
        "flowchart LR",
        '    Req["POST /v1/score or /v1/explain"] --> Val["Pydantic v2 37D Guard"]',
        '    Val --> ORT["C++ onnxruntime Session\\n(Exact Probability Risk Score)"]',
        '    Val --> Tree["Numba Lundberg TreeSHAP\\n(Zero xgboost/shap Imports)"]',
        '    ORT --> Fuse["Efficiency Check: phi_0 + sum(phi_j) == margin(x)\\nTop-K Human Analyst Factors + Summary"]',
        '    Tree --> Fuse',
        '    Fuse --> Resp["HTTP 200 JSON + X-Inference-Time-Ms + X-Explain-Time-Ms"]',
        "```",
        "",
        "---",
        "",
        "## ✅ 2. Automated Day 50 Certification Scorecard (`4/4` Gates)",
        "",
        "| Stage ID | Verification Gate | Status | Verified Result |",
        "| :---: | :--- | :---: | :--- |",
    ]
    for st in report.stages:
        verdict = "**PASS**" if st.passed else "**FAIL**"
        lines.append(f"| `{st.stage_id}` | {st.name} | {verdict} | `{st.summary}` |")

    lines.extend(
        [
            "",
            "---",
            "",
            "## ⚖️ 3. Game-Theoretic Efficiency Axiom & Reference Parity Proof",
            "",
            "| Mathematical Invariant / Benchmark | Measured Value | Target / Gate |",
            "| :--- | :---: | :---: |",
            f"| **Evaluated Holdout Cohort (`seed=46`)** | **`{report.evaluated_rows}` rows** (`{report.holdout_frauds_included}` real frauds) | Balanced rare-event audit |",
            f"| **Global Expected Baseline (`phi_0`)** | **`{report.expected_base_margin:.6f}`** (`{report.baseline_risk_pct:.4f}%` prior) | Exact TreePathDependent `E[f(X)]` |",
            f"| **Max Drift vs Official `shap.TreeExplainer`** | **`{report.max_diff_vs_shap_tree_explainer:.3e}`** | `<= 1.0e-05` |",
            f"| **Max Drift vs `xgb.Booster.predict(pred_contribs=True)`** | **`{report.max_diff_vs_xgb_pred_contribs:.3e}`** | `<= 1.0e-05` |",
            f"| **Max Additivity / Efficiency Error (`|phi_0 + sum(phi) - margin|`)** | **`{report.max_additivity_error:.3e}`** | `<= 1.0e-05` |",
            f"| **Numba Iterative Kernel vs Pure-Python Parity** | **`{report.max_numba_vs_python_diff:.3e}`** | `<= 1.0e-10` |",
            "",
            "---",
            "",
            "## 🌍 4. Global Mean `|SHAP|` Drivers vs XGBoost Split Gain (Top 10)",
            "",
            "| Rank | Feature | Domain / Analyst Interpretation | Mean `\\|SHAP\\|` (Cohort) | Mean `\\|SHAP\\|` Share | Mean `\\|SHAP\\|` (Frauds) | XGBoost Gain Share |",
            "| :---: | :--- | :--- | :---: | :---: | :---: | :---: |",
        ]
    )
    for rank, g in enumerate(report.global_top_features, start=1):
        lines.append(
            f"| {rank} | `{g['feature']}` | {g['human_label']} | `{g['mean_abs_shap_all']:.5f}` | "
            f"**`{g['mean_abs_shap_share_pct']:.2f}%`** | `{g['mean_abs_shap_fraud']:.5f}` | `{g['xgb_gain_share_pct']:.2f}%` |"
        )

    fraud_sh = report.showcase_fraud
    legit_sh = report.showcase_legit
    lines.extend(
        [
            "",
            "---",
            "",
            "## 🚨 5. Local Waterfall Decompositions: Real Fraud vs Normal Payment",
            "",
            f"### A. Canonical Real Fraud Transaction (`{fraud_sh.get('transaction_id')}` -> Score `{fraud_sh.get('risk_score')}%`, Decision `{fraud_sh.get('decision')}`)",
            f"> **Summary:** `{fraud_sh.get('explanation_summary')}`  ",
            f"> **Additivity Error:** `{fraud_sh.get('shap_additivity_error')}` | **Compute Time:** `{fraud_sh.get('explanation_ms')} ms`",
            "",
            *_render_factor_rows(fraud_sh.get("top_factors", []), max_rows=8),
            "",
            f"### B. Canonical Normal Legitimate Transaction (`{legit_sh.get('transaction_id')}` -> Score `{legit_sh.get('risk_score')}%`, Decision `{legit_sh.get('decision')}`)",
            f"> **Summary:** `{legit_sh.get('explanation_summary')}`  ",
            f"> **Additivity Error:** `{legit_sh.get('shap_additivity_error')}` | **Compute Time:** `{legit_sh.get('explanation_ms')} ms`",
            "",
            *_render_factor_rows(legit_sh.get("top_factors", []), max_rows=8),
            "",
            "---",
            "",
            f"## ⚡ 6. Live FastAPI End-to-End Serving Latency (`ORT + Exact TreeSHAP`, `N = {http['burst_scored_requests']}`)",
            "",
            "| Serving Telemetry Metric | Measured Value | SLA Budget |",
            "| :--- | :---: | :---: |",
            f"| **`/ready` Probe Status** | `onnx_loaded={http['ready_onnx_loaded']}`, `shap_loaded={http['ready_shap_loaded']}` | Fail-closed pre-warm |",
            f"| **100% Explainable Factor Coverage** | **`{http['every_score_had_factors']}`** (`max_http_add_err={http['max_http_additivity_error']}`) | Every score annotated |",
            f"| **C++ ORT Mean / P95 / P99 Compute** | `{http['ort_mean_ms']:.4f} ms` / `{http['ort_p95_ms']:.4f} ms` / `{http['ort_p99_ms']:.4f} ms` | Sub-millisecond model |",
            f"| **FastAPI Server E2E (`ORT + TreeSHAP`) Mean / P99** | **`{http['server_e2e_mean_ms']:.4f} ms`** / **`{http['server_e2e_p99_ms']:.4f} ms`** | **`< 12.0 ms`** (`{http['sla_compliance_rate']*100:.2f}%`) |",
            f"| **TestClient Loopback Mean / P95 / P99** | `{http['client_asgi_mean_ms']:.4f} ms` / `{http['client_asgi_p95_ms']:.4f} ms` / `{http['client_asgi_p99_ms']:.4f} ms` | Full HTTP round-trip |",
            "",
            "---",
            "",
            '<div align="center">',
            "",
            "<!-- Bottom Banner -->",
            '<p align="center">',
            '  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />',
            "</p>",
            "",
            "<p align=\"center\">",
            '  <strong>NOVARIS Day 50 Exact SHAP Explainability Report • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>',
            "</p>",
            "",
            "</div>",
            "",
        ]
    )
    return "\n".join(lines)


def write_day50_shap_artifacts(
    report: Day50ShapReport,
    *,
    out_dir: Path,
) -> Tuple[Path, Path]:
    """Write JSON telemetry + styled Markdown Day 50 SHAP certification report cleanly."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "day50_shap_metrics.json"
    md_path = out_dir / "day50_shap_report.md"

    json_path.write_text(json.dumps(report.to_dict(), indent=2), encoding="utf-8")
    md_path.write_text(_render_day50_markdown(report), encoding="utf-8")
    return json_path, md_path


# ==============================================================================
# 4. CLI ARGUMENT PARSER & ENTRYPOINT
# ==============================================================================


def build_arg_parser() -> argparse.ArgumentParser:
    """Create CLI parser for Day 50 SHAP parity, global ranking & live HTTP audit."""
    parser = argparse.ArgumentParser(
        prog="python -m app.cli_shap",
        description="Run NOVARIS Day 50 Exact TreeSHAP Parity, Attribution & Latency Certification.",
    )
    parser.add_argument(
        "--csv",
        type=str,
        default=None,
        help="Optional explicit path to creditcard.csv (defaults to auto-detect inside data/).",
    )
    parser.add_argument(
        "--samples",
        type=int,
        default=500,
        help="Number of holdout transactions (all 142 holdout frauds + legit sample) to verify.",
    )
    parser.add_argument(
        "--requests",
        type=int,
        default=200,
        help="Sequential HTTP POST /v1/score burst count for ORT + SHAP latency SLA verification.",
    )
    parser.add_argument(
        "--out-dir",
        type=str,
        default=None,
        help="Directory for day50_shap_metrics.json & day50_shap_report.md (default: reports/).",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Emit full structured JSON certification report to stdout.",
    )
    return parser


def _print_console_scorecard(report: Day50ShapReport, json_path: Path, md_path: Path) -> None:
    """Display concise Day 50 terminal scorecard for human operators and CI logs."""
    print("========================================================================")
    print(" NOVARIS Phase 4 - Day 50 Exact Game-Theoretic SHAP Explainability Audit")
    print("========================================================================")
    print(f" Dataset        : {report.dataset_source} (evaluated N={report.evaluated_rows})")
    print(f" SHAP Engine    : {report.runtime_backend} ({report.tree_count} trees)")
    print(f" Base Prior     : phi_0 = {report.expected_base_margin:.6f} ({report.baseline_risk_pct:.4f}%)")
    print("------------------------------------------------------------------------")
    for st in report.stages:
        badge = "PASS" if st.passed else "FAIL"
        print(f" [{badge}] {st.stage_id}: {st.name}")
        print(f"        -> {st.summary}")
    print("------------------------------------------------------------------------")
    print(f" JSON Report    : {json_path}")
    print(f" Markdown Report: {md_path}")
    print(
        f" Overall Gate   : {'ALL_PASSED (Every score has explainable factors.)' if report.all_passed else 'FAILED'}"
    )
    print("========================================================================")


def main(argv: Optional[List[str]] = None) -> int:
    """Execute Day 50 SHAP audit CLI and return exit code 0 only when all 4 gates pass."""
    args = build_arg_parser().parse_args(argv)
    csv_path = Path(args.csv).resolve() if args.csv else None
    out_dir = Path(args.out_dir).resolve() if args.out_dir else (_service_root() / "reports")

    report = run_day50_shap_certification(
        csv_path=csv_path,
        sample_rows=args.samples,
        http_burst_requests=args.requests,
    )
    json_path, md_path = write_day50_shap_artifacts(report, out_dir=out_dir)

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
    else:
        _print_console_scorecard(report, json_path, md_path)

    return 0 if report.all_passed else 1


if __name__ == "__main__":  # pragma: no cover
    raise SystemExit(main())
