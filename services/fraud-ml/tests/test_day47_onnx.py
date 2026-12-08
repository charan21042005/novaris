# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 47: ONNX Export & Parity Pytest Suite)
# FILE: services/fraud-ml/tests/test_day47_onnx.py
# PURPOSE: Verify Deterministic XGBoost -> .onnx Compilation, Protobuf Integrity,
#          Numerical Equality (<= 1e-5), Non-Mutation & Standalone ORT Inference
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#   Day 47 guarantees three ironclad production invariants before serving ONNX live:
#     1. Structural Validity: `onnx.checker.check_model` accepts our compiled graph.
#     2. Numerical Parity: `max |p_onnx - p_xgb| <= 1e-5` with 0 label flips!
#     3. True Decoupling: Deleting the Python `XGBClassifier` and scoring purely via
#        C++ `onnxruntime.InferenceSession` reproduces bit-accurate probabilities.
# ==============================================================================

from __future__ import annotations

import gc
import json
from pathlib import Path

import numpy as np
import onnx
import pytest
from xgboost import XGBClassifier

from app.cli_onnx import write_onnx_artifacts
from app.eda import TARGET_COLUMN, generate_synthetic_kaggle_sample
from app.features import (
    KAGGLE_MODEL_FEATURE_ORDER,
    engineer_tabular_features_batch,
    schema_fingerprint,
)
from app.onnx_export import (
    convert_xgb_to_onnx_model,
    export_and_verify_day47_onnx,
    load_onnx_session,
    predict_proba_onnx,
    save_onnx_artifact,
)


def test_day47_onnx_export_reloads_and_matches_xgb_within_1e_5(tmp_path: Path) -> None:
    """Verify full Day 47 export pipeline validates `.onnx`, reloads & satisfies <= 1e-5 parity."""
    # Use < 1% synthetic fraud prevalence cleanly matching Day 44 domain guard (`< 0.01`)
    sample_df = generate_synthetic_kaggle_sample(num_rows=4500, fraud_rate=0.008, seed=47)
    csv_path = tmp_path / "synthetic_creditcard.csv"
    sample_df.to_csv(csv_path, index=False)

    xgb_path = tmp_path / "models" / "xgb_test.json"
    onnx_path = tmp_path / "models" / "xgb_test.onnx"

    # End-to-end compile -> save `.onnx` + `.onnx.meta.json` -> reload ORT -> verify holdout parity
    report = export_and_verify_day47_onnx(
        xgb_model_path=xgb_path,
        onnx_out_path=onnx_path,
        csv_path=csv_path,
        seed=47,
        target_opset=15,
        parity_atol=1e-5,
        warmup_runs=5,
        benchmark_runs=20,
    )

    # Assert contract metadata, exact probability drift bounds & zero binary label flips
    assert report.day == 47
    assert report.feature_count == 37
    assert report.schema_sha256 == schema_fingerprint()
    assert report.outcome_certified == "ONNX model loads and predicts correctly."
    assert report.parity.parity_passed is True
    assert report.parity.max_abs_diff_prob <= 1e-5
    assert report.parity.label_mismatches == 0
    assert report.parity.label_agreement_rate == 1.0
    assert report.latency.onnx_single_row_mean_ms > 0.0
    assert onnx_path.exists()
    assert Path(f"{onnx_path}.meta.json").exists()

    # Validate compiled Protobuf graph cleanly via official ONNX checker
    loaded_proto = onnx.load(str(onnx_path))
    onnx.checker.check_model(loaded_proto)


def test_day47_converter_does_not_mutate_xgb_names_and_supports_1d_vectors(tmp_path: Path) -> None:
    """Confirm converter keeps original booster feature names intact & scores 1D/2D buffers cleanly."""
    df = generate_synthetic_kaggle_sample(num_rows=1200, fraud_rate=0.008, seed=11)
    feat_df = engineer_tabular_features_batch(df, deduplicate=True)
    cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    X = feat_df[cols].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    clf = XGBClassifier(n_estimators=20, max_depth=3, random_state=11, tree_method="hist")
    clf.fit(X, y)
    original_names = list(clf.get_booster().feature_names or [])

    onnx_proto = convert_xgb_to_onnx_model(clf, feature_count=len(cols), target_opset=15)
    # Original caller XGBClassifier retains named columns (needed by Day 51 TreeSHAP!)
    assert list(clf.get_booster().feature_names or []) == original_names

    onnx_file = tmp_path / "non_mutating.onnx"
    save_onnx_artifact(onnx_proto, onnx_file)
    session = load_onnx_session(onnx_file)

    # Test BOTH 2D batch input AND 1D single-row vector input seamlessly
    labels_2d, probs_2d = predict_proba_onnx(session, X.iloc[:5])
    labels_1d, probs_1d = predict_proba_onnx(session, X.iloc[0].to_numpy(dtype=np.float32))
    assert probs_2d.shape == (5,)
    assert labels_2d.shape == (5,)
    assert np.isclose(probs_1d[0], probs_2d[0], atol=1e-6)
    assert int(labels_1d[0]) == int(labels_2d[0])


def test_day47_standalone_ort_predicts_without_xgb_in_memory(tmp_path: Path) -> None:
    """Verify `.onnx` binary loads & scores cleanly even after deleting Python XGBoost model."""
    df = generate_synthetic_kaggle_sample(num_rows=1500, fraud_rate=0.008, seed=77)
    feat_df = engineer_tabular_features_batch(df, deduplicate=True)
    X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    clf = XGBClassifier(n_estimators=25, max_depth=3, random_state=77, tree_method="hist")
    clf.fit(X, y)
    expected_probs = clf.predict_proba(X.iloc[:20])[:, 1]

    onnx_file = tmp_path / "standalone.onnx"
    save_onnx_artifact(convert_xgb_to_onnx_model(clf, feature_count=37), onnx_file)
    # Remove Python XGBoost object completely before instantiating ORT InferenceSession
    del clf
    gc.collect()

    # Load fresh C++ runtime strictly from `.onnx` file & assert identical predictions
    sess = load_onnx_session(onnx_file, intra_op_threads=1)
    _, actual_probs = predict_proba_onnx(sess, X.iloc[:20])
    assert np.allclose(actual_probs, expected_probs, atol=1e-5)


def test_day47_artifacts_export_creates_styled_report_and_json(tmp_path: Path) -> None:
    """Confirm Day 47 CLI artifact writer emits parity JSON and SVG-styled Markdown report."""
    sample_df = generate_synthetic_kaggle_sample(num_rows=2000, fraud_rate=0.008, seed=47)
    csv_path = tmp_path / "credit.csv"
    sample_df.to_csv(csv_path, index=False)

    report = export_and_verify_day47_onnx(
        xgb_model_path=tmp_path / "models" / "src.json",
        onnx_out_path=tmp_path / "models" / "dst.onnx",
        csv_path=csv_path,
        seed=47,
        warmup_runs=2,
        benchmark_runs=10,
    )
    # Verify both structured telemetry JSON & top/bottom SVG-bannered Markdown render cleanly
    json_path, md_path = write_onnx_artifacts(report, tmp_path / "reports")
    assert json_path.exists()
    assert md_path.exists()
    parsed = json.loads(json_path.read_text(encoding="utf-8"))
    assert parsed["outcome_certified"] == "ONNX model loads and predicts correctly."
    md_text = md_path.read_text(encoding="utf-8")
    assert "banner.svg" in md_text and "footer.svg" in md_text


def test_day47_missing_onnx_artifact_fails_clearly(tmp_path: Path) -> None:
    """Ensure attempting to load a missing `.onnx` graph raises FileNotFoundError explicitly."""
    # Guarantees fail-fast serving startup if `.onnx` artifact was omitted from image
    with pytest.raises(FileNotFoundError):
        load_onnx_session(tmp_path / "nonexistent_fraud_model.onnx")
