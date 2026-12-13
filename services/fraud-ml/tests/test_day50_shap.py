# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 50: Exact SHAP Explainability Tests)
# FILE: services/fraud-ml/tests/test_day50_shap.py
# PURPOSE: Automated Proof of Zero-Training AST Isolation, Efficiency Axiom,
#          Official `shap.TreeExplainer` + `xgb pred_contribs` Parity (`<= 1e-5`),
#          Universal `/v1/score` + `/v1/explain` Coverage & `< 12 ms` HTTP SLA
# ==============================================================================
#
# 📚 HOW TO RUN JUST THIS DAY 50 SUITE:
#   cd services/fraud-ml
#   .\.venv\Scripts\python.exe -m pytest tests/test_day50_shap.py -v
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path
from typing import Dict

from fastapi.testclient import TestClient
import numpy as np
import shap  # type: ignore[import-untyped]
import xgboost as xgb

from app.cli_shap import (
    run_day50_shap_certification,
    write_day50_shap_artifacts,
)
from app.config import Settings
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
from app.main import create_app
from app.shap_explainer import (
    _explain_numba_batch,
    _explain_pure_python,
    compute_shap_explanation,
    load_verified_shap_engine,
)
from app.train_baseline import load_xgb_baseline_model
from app.week7_audit import audit_serving_ast_excludes_training_imports


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` root directory deterministically."""
    return Path(__file__).resolve().parent.parent


def _day50_onnx_shap_settings() -> Settings:
    """Construct isolated test Settings enabling live ONNX + pre-warmed TreeSHAP."""
    root = _service_root()
    return Settings(
        environment="test",
        model_mode="onnx-runtime",
        onnx_model_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx"),
        onnx_meta_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"),
        shap_enabled=True,
        shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json"),
        shap_top_k_factors=5,
        shap_warmup_iterations=2,
    )


def _sample_canonical_fraud_vector() -> np.ndarray:
    """Build deterministic high-risk Kaggle-like vector exercising positive + negative splits."""
    row: Dict[str, float] = {f"V{i}": 0.0 for i in range(1, 29)}
    row["Time"] = 406.0
    row["Amount"] = 0.0  # Known `$0.00` card-testing fraud signal (`is_zero_amount=1.0`)
    # Extreme fraud PCA pattern matching Kaggle Fraud #1 (`row541`)
    row["V1"] = -2.312227
    row["V2"] = 1.951992
    row["V3"] = -1.609851
    row["V4"] = 3.997906
    row["V7"] = -2.537387
    row["V10"] = -2.772272
    row["V11"] = 3.202033
    row["V12"] = -2.899907
    row["V14"] = -4.289254
    row["V17"] = -2.830056
    engineered = engineer_tabular_features_batch(
        __import__("pandas").DataFrame([row]),
        deduplicate=False,
    )
    return engineered.iloc[0][list(KAGGLE_MODEL_FEATURE_ORDER)].to_numpy(dtype=np.float32)


def test_day50_ast_excludes_training_and_shap_libs_from_serving() -> None:
    """Live Day 50 runtime (`main.py`, `onnx_serving.py`, `shap_explainer.py`) imports zero ML trainers."""
    root = _service_root()
    # Parse source ASTs statically without importing them so container slimness stays guaranteed.
    leaked = audit_serving_ast_excludes_training_imports(
        root / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py"),
    )
    assert leaked == [], f"Unexpected training/research imports in serving runtime: {leaked}"


def test_day50_shap_efficiency_additivity_and_baseline_math() -> None:
    """Verify Efficiency Axiom (`phi_0 + sum(phi_j) == margin`) and Numba==Python parity."""
    cfg = _day50_onnx_shap_settings()
    engine = load_verified_shap_engine(cfg)

    # Known expected baseline margin from XGBoost JSON (`init_margin + sum_t E[f_t(X)]`)
    assert engine.tree_count == 100
    assert -8.5 < engine.base_margin < -7.0
    assert 0.01 < engine.baseline_risk_pct < 0.15

    # Construct an explicit IEEE-754 `$0.77` boundary vector to guard against float64 JSON split drift.
    boundary_vec = np.zeros(len(KAGGLE_MODEL_FEATURE_ORDER), dtype=np.float32)
    boundary_vec[KAGGLE_MODEL_FEATURE_ORDER.index("Amount")] = np.float32(0.77)
    boundary_vec[KAGGLE_MODEL_FEATURE_ORDER.index("amount_log1p")] = np.float32(np.log1p(0.77))
    fraud_vec = _sample_canonical_fraud_vector()
    probes = [
        np.zeros(len(KAGGLE_MODEL_FEATURE_ORDER), dtype=np.float32),
        boundary_vec,
        fraud_vec,
    ]

    for vec in probes:
        comp = compute_shap_explanation(engine, vec, top_k=5)
        # Golden Shapley Efficiency conservation: `|phi_0 + sum(phi_j) - raw_margin(x)| <= 1e-10`.
        assert comp.additivity_error <= 1e-10
        assert len(comp.top_factors) == 5
        assert len(comp.shap_values) == 37
        assert "baseline=" in comp.explanation_summary
        assert "top drivers:" in comp.explanation_summary

        # Verify pure-Python reference kernel produces identical values (`<= 1e-10`)
        py_phi = _explain_pure_python(
            engine.left_children,
            engine.right_children,
            engine.split_indices,
            engine.split_conditions,
            engine.base_weights,
            engine.sum_hessian,
            vec,
            len(KAGGLE_MODEL_FEATURE_ORDER),
        )
        if _explain_numba_batch is not None:
            nb_phi = _explain_numba_batch(
                engine.left_children,
                engine.right_children,
                engine.split_indices,
                engine.split_conditions,
                engine.base_weights,
                engine.sum_hessian,
                vec,
                len(KAGGLE_MODEL_FEATURE_ORDER),
            )
            assert float(np.max(np.abs(nb_phi - py_phi))) <= 1e-10


def test_day50_runtime_shap_matches_official_shap_and_xgb_contribs() -> None:
    """Confirm zero-dependency `shap_explainer.py` matches `shap.TreeExplainer` & XGB `pred_contribs`."""
    cfg = _day50_onnx_shap_settings()
    engine = load_verified_shap_engine(cfg)
    # Load official C++ `XGBClassifier` + `shap.TreeExplainer` strictly inside this offline test oracle.
    booster = load_xgb_baseline_model(Path(cfg.shap_model_path)).get_booster()
    ref_explainer = shap.TreeExplainer(booster)

    # Construct diverse probe matrix: normal zeros, canonical fraud pattern, AND `$0.77` boundary row
    rng = np.random.default_rng(50)
    rand_rows = rng.normal(0.0, 1.5, size=(12, len(KAGGLE_MODEL_FEATURE_ORDER))).astype(np.float32)
    boundary_row = np.zeros((1, len(KAGGLE_MODEL_FEATURE_ORDER)), dtype=np.float32)
    boundary_row[0, KAGGLE_MODEL_FEATURE_ORDER.index("Amount")] = np.float32(0.77)
    boundary_row[0, KAGGLE_MODEL_FEATURE_ORDER.index("amount_log1p")] = np.float32(np.log1p(0.77))
    fraud_row = _sample_canonical_fraud_vector().reshape(1, -1)
    probe_matrix = np.vstack([fraud_row, boundary_row, rand_rows])

    ref_shap = np.asarray(ref_explainer.shap_values(probe_matrix), dtype=np.float64)
    if ref_shap.ndim == 3:
        # Handle binary 3D return shape defensively across different `shap` library releases.
        ref_shap = ref_shap[:, :, 1]
    ref_base = float(np.asarray(ref_explainer.expected_value).ravel()[-1])

    # Cross-check against XGBoost's independent native C++ `pred_contribs=True` tree explainer.
    dmat = xgb.DMatrix(probe_matrix, feature_names=list(KAGGLE_MODEL_FEATURE_ORDER))
    xgb_contribs = np.asarray(booster.predict(dmat, pred_contribs=True), dtype=np.float64)[:, :37]

    assert abs(engine.base_margin - ref_base) <= 1e-5
    for idx in range(len(probe_matrix)):
        comp = compute_shap_explanation(engine, probe_matrix[idx], top_k=5)
        rt_vec = np.asarray([comp.shap_values[col] for col in KAGGLE_MODEL_FEATURE_ORDER], dtype=np.float64)
        # Assert tight float32 tolerance against BOTH independent external ground truths.
        assert float(np.max(np.abs(rt_vec - ref_shap[idx]))) <= 1e-5
        assert float(np.max(np.abs(rt_vec - xgb_contribs[idx]))) <= 1e-5
        assert comp.additivity_error <= 1e-5


def test_day50_every_score_and_explain_route_ships_explainable_factors() -> None:
    """Every prediction in both `day43-stub` & `onnx-runtime` modes ships SHAP feature factors."""
    # 1. Verify stub mode (`day43-stub`) also emits structured explainable factors
    stub_app = create_app(custom_settings=Settings(environment="test", model_mode="day43-stub"))
    with TestClient(stub_app) as stub_client:
        r_stub = stub_client.post(
            "/v1/score",
            json={
                "transaction_id": "stub-shap-01",
                "account_id": "acct-stub",
                "amount_cents": 1_500_000,
                "velocity_5m": 12,
                "device_trust": "untrusted",
            },
        )
        assert r_stub.status_code == 200
        d_stub = r_stub.json()
        assert len(d_stub["explanation_factors"]) >= 3
        assert "baseline=" in d_stub["explanation_summary"]
        assert "X-Explain-Time-Ms" in r_stub.headers

    # 2. Verify live ONNX + Exact TreeSHAP mode (`/ready`, `/v1/score`, `/v1/explain`)
    cfg = _day50_onnx_shap_settings()
    live_app = create_app(custom_settings=cfg)
    fraud_vec = _sample_canonical_fraud_vector()
    with TestClient(live_app) as client:
        ready = client.get("/ready").json()
        assert ready["ready"] is True
        assert ready["onnx_loaded"] is True
        assert ready["shap_loaded"] is True

        # Exact 37-feature fraud payload via `/v1/score`
        r_score = client.post(
            "/v1/score",
            json={
                "transaction_id": "onnx-shap-fraud-01",
                "account_id": "acct-fraud-check",
                "amount_cents": 100,
                "velocity_5m": 4,
                "device_trust": "trusted",
                "features": [round(float(x), 6) for x in fraud_vec.tolist()],
            },
        )
        assert r_score.status_code == 200
        assert "X-Explain-Time-Ms" in r_score.headers
        scored = r_score.json()
        assert scored["risk_score"] > 90.0
        assert scored["decision"] == "DECLINED"
        assert len(scored["explanation_factors"]) == 5
        assert scored["top_factors"] if "top_factors" in scored else True
        assert scored["shap_additivity_error"] <= 1e-5
        assert scored["explanation_factors"][0]["feature"] == "V14"

        # Dedicated deep-dive `POST /v1/explain` returning all 37 attributions
        r_exp = client.post(
            "/v1/explain",
            json={
                "payload": {
                    "transaction_id": "onnx-shap-explain-01",
                    "account_id": "acct-fraud-check",
                    "amount_cents": 100,
                    "features": [round(float(x), 6) for x in fraud_vec.tolist()],
                },
                "top_k": 10,
            },
        )
        assert r_exp.status_code == 200
        explained = r_exp.json()
        assert len(explained["top_factors"]) == 10
        assert len(explained["all_shap_values"]) == 37
        assert explained["shap_additivity_error"] <= 1e-5
        assert explained["input_fidelity"] == "exact-vector-37d"


def test_day50_shap_cli_exports_reports_under_12ms_sla(tmp_path: Path) -> None:
    """Day 50 CLI certifier proves parity, exports styled reports, and holds `< 12 ms` SLA."""
    report = run_day50_shap_certification(sample_rows=180, http_burst_requests=60)
    assert report.all_passed is True
    assert report.max_diff_vs_shap_tree_explainer <= 1e-5
    assert report.max_diff_vs_xgb_pred_contribs <= 1e-5
    assert report.max_additivity_error <= 1e-5
    assert report.http_serving_metrics["every_score_had_factors"] is True
    assert report.http_serving_metrics["server_e2e_p99_ms"] < 12.0
    assert report.http_serving_metrics["sla_compliance_rate"] == 1.0

    json_path, md_path = write_day50_shap_artifacts(report, out_dir=tmp_path)
    assert json_path.exists()
    assert md_path.exists()

    parsed = json.loads(json_path.read_text(encoding="utf-8"))
    assert parsed["milestone"] == "SHAP Explainability"
    assert len(parsed["stages"]) == 4

    md_text = md_path.read_text(encoding="utf-8")
    assert "banner.svg" in md_text
    assert "footer.svg" in md_text
    assert "Every score has explainable factors." in md_text
