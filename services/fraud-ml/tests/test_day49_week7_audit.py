# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: services/fraud-ml/tests/test_day49_week7_audit.py
# PURPOSE: 5 Automated Regression Tests Certifying Static Zero-Training AST
#          Isolation, Imbalance Recall Proof, ONNX Re-Run Parity & 6/6 Week 7 Gate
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
    return Path(__file__).resolve().parent.parent


def test_day49_serving_ast_excludes_training_libraries() -> None:
    """Guarantee live HTTP serving files (`main.py`, `onnx_serving.py`) never import training deps."""
    app_dir = _service_root() / "app"
    violations = audit_serving_ast_excludes_training_imports(app_dir)
    assert violations == [], f"Training dependencies leaked into HTTP serving modules: {violations}"
    # Confirm live package runtime remains decoupled right after import inspection
    assert "app.onnx_serving" in sys.modules


def test_day49_imbalance_and_accuracy_paradox_stage_proves_recall_gap() -> None:
    """Confirm W7-AUD-02 flags <1% fraud rarity and Dummy 0.0 Recall vs balanced Logistic."""
    synth_df = generate_synthetic_kaggle_sample(num_rows=12_000, seed=49)
    stage, snap = _run_stage_02_imbalance_and_paradox(synth_df, "synthetic:day49-test")

    assert stage.passed is True
    assert 0.0 < snap["fraud_rate_pct"] < 1.0
    assert snap["dummy_accuracy"] >= 0.99
    assert snap["dummy_recall"] == 0.0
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

    synth_df = generate_synthetic_kaggle_sample(num_rows=6_000, seed=46)
    feat_df = engineer_tabular_features_batch(synth_df, deduplicate=True)
    X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
    y = feat_df["Class"].to_numpy(dtype=np.int64)
    _, X_test, _, _ = train_test_split(X, y, test_size=0.30, random_state=46, stratify=y)

    if xgb_path.exists() and onnx_path.exists():
        xgb_model = load_xgb_baseline_model(xgb_path)
        stage, details = _run_stage_05_onnx_parity_rerun(xgb_model, X_test, onnx_path)
    else:
        _, xgb_model = train_and_evaluate_xgb_baseline(synthetic_rows=6_000, n_estimators=20)
        temp_onnx = tmp_path / "temp_xgb.onnx"
        proto = convert_xgb_to_onnx_model(xgb_model, feature_count=len(KAGGLE_MODEL_FEATURE_ORDER))
        save_onnx_artifact(proto, temp_onnx, sidecar_metadata={"mode": "unit-test"})
        stage, details = _run_stage_05_onnx_parity_rerun(xgb_model, X_test, temp_onnx)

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
    # Confirm session loads cleanly before HTTP check
    _ = load_onnx_session(onnx_path, intra_op_threads=1)

    synth_df = generate_synthetic_kaggle_sample(num_rows=1_000, seed=49)
    feat_df = engineer_tabular_features_batch(synth_df, deduplicate=True)
    X_test = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)

    stage, details = _run_stage_06_http_serving_stability(
        X_test,
        onnx_path,
        benchmark_requests=30,
    )
    assert stage.passed is True
    assert details["http_vs_offline_risk_diff"] <= 1e-4
    assert details["gateway_low_decision"] == "CLEARED"
    assert details["gateway_high_decision"] == "DECLINED"
    assert details["inference_p99_ms"] < details["sla_budget_ms"]
    assert details["sla_compliance_rate"] == 1.0


def test_day49_full_audit_cli_executes_all_6_stages_and_exports_reports(tmp_path: Path) -> None:
    """Execute full `cli_week7_audit` CLI into temp folder and verify 6/6 stages + reports."""
    out_dir = tmp_path / "day49_reports"
    exit_code = cli_week7_main(["--out-dir", str(out_dir), "--requests", "25"])

    assert exit_code == 0
    json_file = out_dir / "day49_week7_audit_metrics.json"
    md_file = out_dir / "day49_week7_audit_report.md"
    assert json_file.exists() and md_file.exists()

    payload = json.loads(json_file.read_text(encoding="utf-8"))
    assert payload["day"] == 49
    assert payload["total_stages"] == 6
    assert payload["passed_stages"] == 6
    assert payload["all_passed"] is True
    assert payload["outcome_certified"] == "Model + serving path stable"
