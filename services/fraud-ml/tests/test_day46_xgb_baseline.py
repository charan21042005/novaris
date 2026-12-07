# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 46: XGBoost Baseline Pytest Suite)
# FILE: services/fraud-ml/tests/test_day46_xgb_baseline.py
# PURPOSE: Verify XGBoost Training Pipeline, Imbalance Metrics, Model Persistence,
#          Reload Numerical Parity & Reproducible CLI Metrics Recording
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#   Getting a reliable Day 46 baseline requires more than just calling `.fit()`:
#     1. `scale_pos_weight` MUST come only from training split ratios cleanly.
#     2. Non-linear XGBoost baseline MUST beat blind Dummy guessing AND deliver
#        meaningful Precision/Recall/ROC-AUC/PR-AUC metrics cleanly.
#     3. Saving XGBoost to JSON (`xgb_fraud_baseline_v1.json`) and reloading it MUST
#        reproduce bit-identical predicted fraud probabilities (`<= 1e-6`), ready
#        for Day 47 `.onnx` serialization parity checks!
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path

import numpy as np
import pytest

from app.cli_train import write_baseline_artifacts
from app.eda import generate_synthetic_kaggle_sample
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch, schema_fingerprint
from app.train_baseline import (
    evaluate_threshold_sweep,
    load_xgb_baseline_model,
    train_and_evaluate_xgb_baseline,
)


def test_day46_xgb_baseline_trains_and_beats_dummy_on_metrics(tmp_path: Path) -> None:
    """Verify Day 46 records Precision, Recall, ROC-AUC, PR-AUC & beats naive baselines."""
    # Generate a clean synthetic Kaggle-schema CSV inside tmp_path for <3s deterministic CI speed
    sample_df = generate_synthetic_kaggle_sample(num_rows=6000, fraud_rate=0.008, seed=46)
    csv_path = tmp_path / "synthetic_creditcard.csv"
    sample_df.to_csv(csv_path, index=False)

    model_file = tmp_path / "models" / "xgb_baseline.json"
    report, trained_model = train_and_evaluate_xgb_baseline(
        csv_path=csv_path,
        seed=46,
        n_estimators=50,
        max_depth=4,
        model_out_path=model_file,
    )

    assert report.day == 46
    assert report.feature_count == 37
    assert report.schema_sha256 == schema_fingerprint()
    assert report.outcome_certified == "Precision/recall/AUC baseline recorded."

    # Gate 1: Default XGBoost MUST crush blind Dummy guessing on PR-AUC & sustain solid ROC/Precision.
    # Weighted XGBoost (`scale_pos_weight`) emphasizes Recall capture (`>= 80%`).
    xd = report.xgb_default_baseline
    xw = report.xgb_weighted_baseline
    dummy = report.dummy_baseline
    assert xd.pr_auc > dummy.pr_auc
    assert xd.roc_auc >= 0.90
    assert xd.precision > 0.50
    assert xw.recall >= 0.80
    assert len(report.top_gain_features) == 10
    assert model_file.exists()
    assert model_file.with_suffix(".meta.json").exists()

    # Gate 2: Verify JSON save/reload prediction parity (`<= 1e-6`), essential for Day 47 `.onnx` export!
    reloaded = load_xgb_baseline_model(model_file)
    feat_X = engineer_tabular_features_batch(sample_df.head(50), deduplicate=False)[
        list(KAGGLE_MODEL_FEATURE_ORDER)
    ].astype(np.float64)
    p_orig = trained_model.predict_proba(feat_X)[:, 1]
    p_load = reloaded.predict_proba(feat_X)[:, 1]
    assert np.allclose(p_orig, p_load, atol=1e-6)


def test_day46_threshold_sweep_and_report_artifacts_export(tmp_path: Path) -> None:
    """Verify threshold trade-offs (Precision rises at high cutoffs) & JSON/MD export."""
    # Isolated synthetic dataset in `tmp_path` keeps production `models/` & `reports/` untouched during CI
    sample_df = generate_synthetic_kaggle_sample(num_rows=4000, fraud_rate=0.008, seed=99)
    csv_path = tmp_path / "credit_sample.csv"
    sample_df.to_csv(csv_path, index=False)

    report, _ = train_and_evaluate_xgb_baseline(
        csv_path=csv_path,
        seed=99,
        n_estimators=40,
        max_depth=4,
        model_out_path=tmp_path / "m.json",
    )
    sweep = report.threshold_sweep
    assert [pt.threshold for pt in sweep] == [0.20, 0.50, 0.70, 0.90]
    # Higher risk cutoffs produce strictly fewer or equal alert volumes (`FP + TP`)
    assert sweep[0].alert_volume >= sweep[-1].alert_volume

    # Verify both structured JSON telemetry & bannered Markdown audit reports serialize cleanly
    json_path, md_path = write_baseline_artifacts(report, tmp_path / "reports")
    assert json_path.exists()
    assert md_path.exists()
    parsed = json.loads(json_path.read_text(encoding="utf-8"))
    assert parsed["outcome_certified"] == "Precision/recall/AUC baseline recorded."
    md_text = md_path.read_text(encoding="utf-8")
    assert "banner.svg" in md_text and "footer.svg" in md_text


def test_day46_missing_model_artifact_fails_clearly(tmp_path: Path) -> None:
    """Confirm loading an absent model artifact raises FileNotFoundError explicitly."""
    # Fail-fast guarantee so serving startup crashes noisily instead of falling back silently
    with pytest.raises(FileNotFoundError):
        load_xgb_baseline_model(tmp_path / "missing_model.json")


def test_day46_threshold_sweep_unit_behavior() -> None:
    """Verify exact TP/FP/FN algebra across custom probability arrays cleanly."""
    # Deterministic hand-checkable 4-row array verifying `>= thr` boundary classification math
    y_true = np.array([0, 0, 1, 1], dtype=np.int64)
    y_prob = np.array([0.10, 0.65, 0.75, 0.95], dtype=np.float64)
    pts = evaluate_threshold_sweep(y_true, y_prob, thresholds=(0.50, 0.90))
    # At 0.50: pred=[0, 1, 1, 1] -> TP=2, FP=1, FN=0
    assert pts[0].true_positives == 2
    assert pts[0].false_positives == 1
    assert pts[0].false_negatives == 0
    # At 0.90: pred=[0, 0, 0, 1] -> TP=1, FP=0, FN=1
    assert pts[1].true_positives == 1
    assert pts[1].false_positives == 0
    assert pts[1].false_negatives == 1
