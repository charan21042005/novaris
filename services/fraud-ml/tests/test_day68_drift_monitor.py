# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 68 EVIDENTLY AI DRIFT MONITORING TEST SUITE
# FILE: services/fraud-ml/tests/test_day68_drift_monitor.py
# PURPOSE: Certifies Both Baseline Stability (Zero False Drift Alarms) AND
#          Shifted Attack Detection (`Evidently 0.7.23` + PSI + HTML + JSON),
#          Plus Live End-to-End Integration Against NOVARIS Host ONNX Artifacts!
# ==============================================================================
#
# 📚 TESTING STRATEGY FOR BEGINNERS (`3 Complementary Verification Guarantees`):
#    1. Mathematical Numerics Guard (`compute_psi_smoothed`):
#       Verifies Population Stability Index stays near zero (`< 0.05`) on normal
#       noisy samples while crossing critical `>= 0.25` bounds on real distribution
#       shifts — without ever crashing on empty bins (`ln(0)` guarded via `eps=1e-6`).
#    2. Sensitivity vs Specificity Proof (`evaluate_evidently_drift` Dual Window):
#       Proves Evidently AI triggers ZERO false dataset alarms on healthy traffic
#       yet immediately flags `dataset_drift_detected = True` on injected shifts,
#       emitting standalone Plotly HTML dashboards (`> 10 KB`).
#    3. Full Production Host Integration (`run_day68_drift_monitoring` in `tmp_path`):
#       Evaluates genuine deduplicated `creditcard.csv`, `@production` `.onnx`, and
#       live `verified_fraud_reviews.jsonl` inside temporary scratch dirs cleanly
#       without corrupting committed host reports!
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path
import numpy as np
import pandas as pd
import pytest

from app.drift_monitor import (
    DEFAULT_MONITORED_FEATURES,
    compute_psi_smoothed,
    evaluate_evidently_drift,
    run_day68_drift_monitoring,
)


def _repo_root() -> Path:
    """Resolve NOVARIS repository root cleanly upward from `services/fraud-ml/tests/`."""
    return Path(__file__).resolve().parents[3]


def _synthetic_fraud_frame(seed: int, n: int = 800, *, shift_scale: float = 0.0) -> pd.DataFrame:
    """Generate schema-compatible 12-feature + prediction DataFrame with optional attack shift."""
    rng = np.random.default_rng(seed)
    data = {col: rng.normal(0.0, 1.0, size=n) for col in DEFAULT_MONITORED_FEATURES}
    if shift_scale != 0.0:
        # Inject systematic covariate displacement across dominant PCA & amount dimensions:
        for col in ("V14", "V17", "V12", "V10", "V4", "V11", "V3", "amount_log1p"):
            data[col] = data[col] + shift_scale
    df = pd.DataFrame(data)
    # Emulate calibrated sigmoid risk output coupled smoothly to V14 & true label `y`:
    y = (rng.random(n) < 0.06).astype(int)
    logit = -2.8 + 1.4 * y - 0.6 * df["V14"].to_numpy()
    prob = 1.0 / (1.0 + np.exp(-logit))
    df["Class"] = y
    df["prediction"] = np.clip(prob, 0.0, 1.0)
    return df


def test_psi_smoothed_handles_stable_and_drifted_distributions():
    """Confirm Laplace-smoothed PSI separates stationary noise (`<0.05`) from real shift (`>=0.25`)."""
    rng = np.random.default_rng(1)
    ref = rng.normal(0.0, 1.0, size=2000)
    cur_ok = rng.normal(0.02, 1.02, size=2000)
    cur_bad = rng.normal(1.6, 1.3, size=2000)
    # Healthy stationary draw must stay well below warning limit (0.10):
    assert compute_psi_smoothed(ref, cur_ok) < 0.05
    # Major +1.6 SD shift must trip critical retrain PSI threshold (>= 0.25):
    assert compute_psi_smoothed(ref, cur_bad) >= 0.25


def test_evidently_distinguishes_healthy_baseline_from_shifted_window(tmp_path: Path):
    """Prove Evidently AI reports zero dataset drift on unshifted data AND triggers on shift."""
    ref = _synthetic_fraud_frame(10, n=700, shift_scale=0.0)
    cur_ok = _synthetic_fraud_frame(11, n=700, shift_scale=0.0)
    cur_bad = _synthetic_fraud_frame(12, n=700, shift_scale=2.2)

    ok_html = tmp_path / "ok.html"
    bad_html = tmp_path / "bad.html"

    # Run genuine Evidently `DataDriftPreset + ClassificationPreset` on both windows:
    res_ok = evaluate_evidently_drift(
        reference_df=ref, current_df=cur_ok, scenario_name="ok", html_report_path=ok_html
    )
    res_bad = evaluate_evidently_drift(
        reference_df=ref, current_df=cur_bad, scenario_name="bad", html_report_path=bad_html
    )

    # Confirm non-empty standalone HTML dashboards emitted on disk cleanly:
    assert ok_html.is_file() and ok_html.stat().st_size > 10_000
    assert bad_html.is_file() and bad_html.stat().st_size > 10_000
    # Specificity check — zero false dataset alarm on healthy control:
    assert res_ok.dataset_drift_detected is False
    assert res_ok.drift_share < 0.25
    # Sensitivity check — dataset drift & elevated prediction PSI confirmed on attack window:
    assert res_bad.dataset_drift_detected is True
    assert res_bad.drift_share >= 0.50
    assert res_bad.prediction_psi > res_ok.prediction_psi


def test_day68_end_to_end_live_novaris_drift_monitoring(tmp_path: Path):
    """Run Day 68 surveillance end-to-end against real Kaggle CSV & Day 46 ONNX model."""
    root = _repo_root()
    if not (root / "services" / "fraud-ml" / "data" / "creditcard.csv").is_file():
        pytest.skip("Kaggle creditcard.csv not mounted on test host")

    # Redirect outputs safely into pytest `tmp_path` preserving host artifacts cleanly:
    json_out = tmp_path / "day68_drift.json"
    base_html = tmp_path / "base.html"
    shift_html = tmp_path / "shift.html"

    report = run_day68_drift_monitoring(
        repo_root=root,
        run_id="manual__pytest_day68",
        sample_size=3000,
        report_out_path=json_out,
        baseline_html_path=base_html,
        shifted_html_path=shift_html,
    )

    # Assert contract fields, dual-window invariants, retraining flag & verified label count:
    assert report.status == "DRIFT_MONITOR_VERIFIED"
    assert report.outcome_certified == "Drift reports generated automatically."
    assert report.html_report_exists is True
    assert report.baseline_drift_detected is False
    assert report.shifted_drift_detected is True
    assert report.retraining_recommended is True
    assert report.verified_labels_total >= 48
    assert json_out.is_file()
    loaded = json.loads(json_out.read_text(encoding="utf-8"))
    assert loaded["status"] == "DRIFT_MONITOR_VERIFIED"
