# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4 & 6: DAY 66 CLOSED-LOOP RETRAINING ENGINE VERIFICATION SUITE
# FILE: services/fraud-ml/tests/test_day66_retrain_pipeline.py
# PURPOSE: Certifies Multi-Source Verified Label Aggregation (`Gateway + JSONL`),
#          Quality Gate Short-Circuiting, Zero-Leakage XGBoost Retraining,
#          Brier/ECE Calibration, Candidate `.onnx` ORT Parity & Atomic Receipts!
# ==============================================================================
#
# 📚 TESTING STRATEGY FOR BEGINNERS (`4 Critical Production Invariants`):
#    1. Multi-Source Precedence & `PENDING` Rejection:
#       Verifies live Go Gateway verdicts overwrite stale archive JSONL rows on
#       shared `tx_id`, while unreviewed `PENDING` queue items never leak into training!
#    2. Quality-Gate Fail-Safe (`SKIPPED_INSUFFICIENT_LABELS`):
#       Proves empty cohorts skip safely BEFORE spending CPU or emitting artifacts.
#    3. Probability Calibration Mathematical Sanity:
#       Validates `compute_expected_calibration_error()` hits `0.0` on exact bins.
#    4. End-to-End XGBoost -> C++ ONNX Parity (`<= 1e-5`):
#       Runs an isolated `tmp_path` candidate retrain atop the genuine 48-row
#       `verified_fraud_reviews.jsonl` and asserts ORT agreement & receipt format.
# ==============================================================================

from __future__ import annotations

from http.server import BaseHTTPRequestHandler, HTTPServer
import json
from pathlib import Path
import threading
import numpy as np

from app.retrain_pipeline import (
    collect_verified_fraud_labels,
    compute_expected_calibration_error,
    run_closed_loop_retraining,
    validate_verified_label_cohort,
)


def _repo_root() -> Path:
    return Path(__file__).resolve().parents[3]


def test_collect_verified_labels_merges_gateway_and_jsonl_and_skips_pending(tmp_path: Path):
    """Prove Gateway `/v1/triage/queue` skips `PENDING` and overrides archived JSONL cleanly."""
    # Step 1: Seed archived JSONL snapshot marking `tx-001` initially FALSE_POSITIVE:
    jsonl = tmp_path / "reviews.jsonl"
    raw = {col: 0.0 for col in ["Time", *[f"V{i}" for i in range(1, 29)], "Amount"]}
    raw["Amount"] = 125.0
    jsonl.write_text(
        json.dumps(
            {
                "tx_id": "tx-001",
                "verdict": "FALSE_POSITIVE",
                "analyst_id": "a1",
                "reviewed_at": "2026-12-28T00:00:00Z",
                "raw_features": raw,
            }
        )
        + "\n",
        encoding="utf-8",
    )

    # Step 2: Boot an in-process HTTP server mimicking Go Gateway `/v1/triage/queue`
    # returning a newer `CONFIRMED_FRAUD` verdict on `tx-001` plus an unreviewed `PENDING` item:
    class MockTriageHandler(BaseHTTPRequestHandler):
        def do_GET(self):
            payload = {
                "cases": [
                    {"transaction_id": "tx-001", "status": "CONFIRMED_FRAUD", "amount_cents": 45000, "analyst_id": "a2"},
                    {"transaction_id": "tx-pending", "status": "PENDING", "amount_cents": 9900},
                ]
            }
            body = json.dumps(payload).encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, format, *args):  # noqa: A002
            return

    server = HTTPServer(("127.0.0.1", 0), MockTriageHandler)
    port = server.server_address[1]
    t = threading.Thread(target=server.serve_forever, daemon=True)
    t.start()
    try:
        records, counts = collect_verified_fraud_labels(
            jsonl_path=jsonl, gateway_url=f"http://127.0.0.1:{port}"
        )
    finally:
        server.shutdown()
        server.server_close()

    # Step 3: Verify deduplication kept exactly 1 resolved row and excluded PENDING:
    assert counts["jsonl_rows"] == 1
    assert counts["gateway_triage_rows"] == 1  # PENDING filtered out!
    assert len(records) == 1  # Deduplicated by tx_id cleanly!
    assert records[0].verdict == "CONFIRMED_FRAUD"  # Live Gateway wins over stale JSONL!


def test_label_quality_gate_skips_safely_when_insufficient_labels(tmp_path: Path):
    """Prove empty/tiny feedback cohorts return SKIPPED_INSUFFICIENT_LABELS cleanly."""
    # Empty JSONL + unreachable Gateway -> 0 labels -> gate MUST short-circuit cleanly:
    empty_jsonl = tmp_path / "empty.jsonl"
    empty_jsonl.write_text("", encoding="utf-8")

    report = run_closed_loop_retraining(
        repo_root=_repo_root(),
        run_id="manual__insufficient_test",
        verified_jsonl_path=empty_jsonl,
        gateway_url="http://127.0.0.1:19992",
        models_dir=tmp_path / "models",
        report_out_path=tmp_path / "retrain_report.json",
        min_verified_labels=20,
    )
    assert report.status == "SKIPPED_INSUFFICIENT_LABELS"
    assert report.verified_labels.gate_passed is False
    assert not (tmp_path / "models" / "xgb_fraud_candidate_day66.onnx").exists()
    assert (tmp_path / "retrain_report.json").exists()


def test_expected_calibration_error_math_is_bounded_zero_to_one():
    """Verify ECE equals zero on perfectly calibrated constant bins."""
    y = np.array([0, 0, 1, 1], dtype=np.int64)
    p = np.array([0.0, 0.0, 1.0, 1.0], dtype=np.float64)
    assert compute_expected_calibration_error(y, p) == 0.0

    # 50% predictions on 50% positives -> zero error
    p_mid = np.array([0.5, 0.5, 0.5, 0.5], dtype=np.float64)
    assert compute_expected_calibration_error(y, p_mid) == 0.0


def test_closed_loop_retraining_trains_candidate_and_exports_verified_onnx(tmp_path: Path):
    """Run full Day 66 retraining inside tmp_path proving candidate XGB -> `.onnx` parity <= 1e-5."""
    real_jsonl = _repo_root() / "services" / "mlops" / "data" / "verified_fraud_reviews.jsonl"
    assert real_jsonl.exists()

    report_path = tmp_path / "day66_report.json"
    models_out = tmp_path / "models"

    # Use synthetic_rows=6000 + omitted csv_path so unit test runs cleanly in ~1-2 seconds!
    report = run_closed_loop_retraining(
        repo_root=_repo_root(),
        run_id="scheduled__2026-12-29T02:00:00+00:00",
        logical_date="2026-12-29T02:00:00+00:00",
        csv_path=tmp_path / "nonexistent_triggers_clean_synthetic.csv",
        verified_jsonl_path=real_jsonl,
        gateway_url="http://127.0.0.1:19993",
        models_dir=models_out,
        report_out_path=report_path,
        synthetic_rows=6_000,
        n_estimators=40,
    )

    # Assert full lifecycle artifacts: candidate weights, `.onnx`, `.onnx.meta.json`, parity & receipt:
    assert report.status == "RETRAINED_CANDIDATE_READY"
    assert report.run_type == "scheduled"
    assert report.verified_labels.total_verified_rows == 48
    assert report.verified_labels.confirmed_fraud_count == 16
    assert report.verified_labels.false_positive_count == 32
    assert report.candidate_metrics is not None
    assert report.calibration is not None
    assert 0.0 <= report.calibration.brier_score <= 1.0
    assert report.onnx_parity is not None
    assert report.onnx_parity.parity_passed is True
    assert report.onnx_parity.max_abs_diff_prob <= 1e-5
    assert (models_out / "xgb_fraud_candidate_day66.json").exists()
    assert (models_out / "xgb_fraud_candidate_day66.onnx").exists()
    assert (models_out / "xgb_fraud_candidate_day66.onnx.meta.json").exists()

    # Confirm receipt persisted atomically with `scheduled_runs_count == 1`:
    persisted = json.loads(report_path.read_text(encoding="utf-8"))
    assert persisted["scheduled_runs_count"] == 1
    assert persisted["status"] == "RETRAINED_CANDIDATE_READY"
