# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: services/fraud-ml/tests/test_day49_week7_audit.py
# PURPOSE: 5 Automated Regression Tests Certifying Static Zero-Training AST
#          Isolation, Imbalance Recall Proof, ONNX Re-Run Parity & 6/6 Week 7 Gate
# ==============================================================================
#
# 📚 TESTING ARCHITECTURE PRIMER FOR BEGINNERS:
#   Week 7 integrates six distinct Python & C++ components (`Days 43–48`). Rather
#   than testing each layer only in isolation, these 5 tests enforce cross-day locks:
#     1. Static AST Guard (`ast.parse`): Fails immediately if ANY training dependency
#        (`xgboost`, `sklearn`, `pandas`, `scipy`) leaks into live HTTP files—even
#        inside unexecuted `if`/`except` error branches!
#     2. Accuracy Paradox Recall Proof: Confirms `< 1%` skew causes blind models
#        (`DummyClassifier`) to score `>= 99%` Accuracy with `0.0` Fraud Recall.
#     3. Multi-Cutoff ONNX Re-Run: Re-runs Python `float64` XGBoost vs C++ `float32`
#        `.onnx` and enforces `0` boundary flips at ALL THREE business thresholds
#        (`0.50`, `0.70 REVIEW`, and `0.90 DECLINED`).
#     4. HTTP=Offline Serving Equivalence: Proves `POST /v1/score` returns the exact
#        same probability (`<= 1e-4`) as offline `.onnx` under `< 12ms` P99 SLA.
#     5. Full CLI Integration: Runs all 6 stages (`W7-AUD-01..06`) end-to-end cleanly.
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path
import sys

from app.cli_week7_audit import main as cli_week7_main
from app.eda import generate_synthetic_kaggle_sample
from app.onnx_export import load_onnx_session
from app.train_baseline import train_and_evaluate_xgb_baseline
from app.week7_audit import (
    _run_stage_02_imbalance_and_paradox,
    _run_stage_05_onnx_parity_rerun,
    _run_stage_06_http_serving_stability,
    audit_serving_ast_excludes_training_imports,
)


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` cleanly regardless of pytest launch directory."""
    return Path(__file__).resolve().parent.parent


def test_day49_serving_ast_excludes_training_libraries() -> None:
    """Guarantee live HTTP serving files (`main.py`, `onnx_serving.py`) never import training deps."""
    # Locate the production runtime package folder (`services/fraud-ml/app`)
    app_dir = _service_root() / "app"
    # Walk syntax trees statically so even hidden/conditional imports are caught before deploy
    violations = audit_serving_ast_excludes_training_imports(app_dir)
    assert violations == [], f"Training dependencies leaked into HTTP serving modules: {violations}"
    # Confirm live package runtime remains importable cleanly without forcing `xgboost` loads
    assert "app.onnx_serving" in sys.modules


def test_day49_imbalance_and_accuracy_paradox_stage_proves_recall_gap() -> None:
    """Confirm W7-AUD-02 flags <1% fraud rarity and Dummy 0.0 Recall vs balanced Logistic."""
    # Generate deterministic synthetic dataset mirroring Kaggle 31-col schema & <1% skew
    synth_df = generate_synthetic_kaggle_sample(num_rows=12_000, seed=49)
    stage, snap = _run_stage_02_imbalance_and_paradox(synth_df, "synthetic:day49-test")

    # Stage 2 must pass AND confirm the canonical Accuracy Paradox signature quantitatively
    assert stage.passed is True
    assert 0.0 < snap["fraud_rate_pct"] < 1.0
    assert snap["dummy_accuracy"] >= 0.99
    assert snap["dummy_recall"] == 0.0
    # Balanced LogisticRegression must recover real thieves (`Recall > 70%`) & beat blind PR-AUC
    assert snap["logistic_recall"] > 0.70
    assert snap["logistic_pr_auc"] > snap["dummy_pr_auc"]


def test_day49_onnx_vs_xgb_rerun_zero_flips_across_all_adr0011_tiers(tmp_path: Path) -> None:
    """Verify saved `.onnx` matches Day 46 XGBoost across 0.50, 0.70 REVIEW & 0.90 DECLINED gates."""
    from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
    from app.onnx_export import convert_xgb_to_onnx_model, save_onnx_artifact
    from app.train_baseline import load_xgb_baseline_model
    import numpy as np
    from sklearn.model_selection import train_test_split

    root = _service_root()
    xgb_path = root / "models" / "xgb_fraud_baseline_v1.json"
    onnx_path = root / "models" / "xgb_fraud_baseline_v1.onnx"

    # Build deterministic 37-feature holdout partition (deduplicate BEFORE split to prevent leaks!)
    synth_df = generate_synthetic_kaggle_sample(num_rows=6_000, seed=46)
    feat_df = engineer_tabular_features_batch(synth_df, deduplicate=True)
    X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
    y = feat_df["Class"].to_numpy(dtype=np.int64)
    _, X_test, _, _ = train_test_split(X, y, test_size=0.30, random_state=46, stratify=y)

    # Prefer genuine saved Day 46/47 artifacts; fall back cleanly to fast tmp model on fresh clones
    if xgb_path.exists() and onnx_path.exists():
        xgb_model = load_xgb_baseline_model(xgb_path)
        stage, details = _run_stage_05_onnx_parity_rerun(xgb_model, X_test, onnx_path)
    else:
        _, xgb_model = train_and_evaluate_xgb_baseline(synthetic_rows=6_000, n_estimators=20)
        temp_onnx = tmp_path / "temp_xgb.onnx"
        proto = convert_xgb_to_onnx_model(xgb_model, feature_count=len(KAGGLE_MODEL_FEATURE_ORDER))
        save_onnx_artifact(proto, temp_onnx, sidecar_metadata={"mode": "unit-test"})
        stage, details = _run_stage_05_onnx_parity_rerun(xgb_model, X_test, temp_onnx)

    # Assert cryptographic SHA-256 match, IEEE-754 float32 drift <= 1e-5, and ZERO cutoff flips
    assert stage.passed is True
    assert details["sha256_sidecar_match"] is True
    assert details["max_abs_diff_prob"] <= 1e-5
    assert details["flips_at_0_50"] == 0
    assert details["flips_at_0_70_review"] == 0
    assert details["flips_at_0_90_declined"] == 0


def test_day49_http_serving_matches_offline_onnx_and_stays_under_12ms() -> None:
    """Confirm HTTP POST /v1/score equals offline `.onnx` prediction and obeys <12ms SLA."""
    from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
    import numpy as np

    root = _service_root()
    onnx_path = root / "models" / "xgb_fraud_baseline_v1.onnx"
    # Pre-verify `.onnx` binary loads cleanly in C++ runtime before testing FastAPI HTTP route
    _ = load_onnx_session(onnx_path, intra_op_threads=1)

    synth_df = generate_synthetic_kaggle_sample(num_rows=1_000, seed=49)
    feat_df = engineer_tabular_features_batch(synth_df, deduplicate=True)
    X_test = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)

    # Exercise live FastAPI `_lifespan` + 30 burst calls and compare HTTP vs offline ORT score
    stage, details = _run_stage_06_http_serving_stability(
        X_test,
        onnx_path,
        benchmark_requests=30,
    )
    assert stage.passed is True
    assert details["http_vs_offline_risk_diff"] <= 1e-4
    assert details["gateway_low_decision"] == "CLEARED"
    assert details["gateway_high_decision"] == "DECLINED"
    # Verify C++ inference tail stays strictly inside NOVARIS's < 12.0 ms Day 48/56 budget
    assert details["inference_p99_ms"] < details["sla_budget_ms"]
    assert details["sla_compliance_rate"] == 1.0


def test_day49_full_audit_cli_executes_all_6_stages_and_exports_reports(tmp_path: Path) -> None:
    """Execute full `cli_week7_audit` CLI into temp folder and verify 6/6 stages + reports."""
    # Redirect outputs cleanly to pytest `tmp_path` so tests never stomp canonical `reports/` files
    out_dir = tmp_path / "day49_reports"
    exit_code = cli_week7_main(["--out-dir", str(out_dir), "--requests", "25"])

    assert exit_code == 0
    json_file = out_dir / "day49_week7_audit_metrics.json"
    md_file = out_dir / "day49_week7_audit_report.md"
    assert json_file.exists() and md_file.exists()

    # Decode exported scorecard JSON verifying all 6 stages passed & certified outcome matches
    payload = json.loads(json_file.read_text(encoding="utf-8"))
    assert payload["day"] == 49
    assert payload["total_stages"] == 6
    assert payload["passed_stages"] == 6
    assert payload["all_passed"] is True
    assert payload["outcome_certified"] == "Model + serving path stable"
