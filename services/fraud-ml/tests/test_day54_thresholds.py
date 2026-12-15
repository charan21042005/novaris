# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 54: Threshold Calibration Test Suite)
# FILE: services/fraud-ml/tests/test_day54_thresholds.py
# PURPOSE: Certify `scikit-learn` Precision-Recall Threshold Calibration, Exact
#          Blueprint `0-30 / 30-70 / 70-100` Band Partitioning, Zero Float32/Float64
#          Boundary Flips at `0.30` & `0.70`, Live FastAPI `/v1/thresholds/*`
#          Endpoints, & Zero-Trainer AST Isolation (`W7-AUD-01`)
# ==============================================================================
#
# 🚀 HOW TO RUN JUST THIS DAY 54 TEST SUITE:
#   Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
#   .\.venv\Scripts\python.exe -m pytest tests/test_day54_thresholds.py -v
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path

from fastapi.testclient import TestClient
import pytest

from app.cli_thresholds import run_day54_cli_certification, write_day54_reports
from app.config import Settings
from app.main import create_app
from app.onnx_serving import classify_probability_to_decision
from app.score_bands import classify_score_to_band
from app.week7_audit import audit_serving_ast_excludes_training_imports


def test_day54_score_bands_module_ast_zero_trainer_clean() -> None:
    """W7-AUD-01 Guarantee: `score_bands.py` + `main.py` + `onnx_serving.py` contain zero sklearn/xgb imports."""
    # Parse Python AST statically (never executing imports) so even lazy/conditional training imports fail loudly:
    app_dir = Path(__file__).resolve().parent.parent / "app"
    violations = audit_serving_ast_excludes_training_imports(
        app_dir,
        target_files=(
            "main.py",
            "onnx_serving.py",
            "shap_explainer.py",
            "kafka_bridge.py",
            "rule_fallback.py",
            "score_bands.py",
        ),
    )
    assert violations == [], f"Unexpected training library leaks on live path: {violations}"


def test_day54_blueprint_bands_0_30_70_100_boundaries() -> None:
    """Confirm `[0-30) APPROVE / [30-70) REVIEW / [70-100] DECLINE` across all boundary edges."""
    # Exhaustive epsilon probes (`29.9999` vs `30.0`, `69.9999` vs `70.0`) guarantee zero off-by-one boundary bugs:
    expected = [
        (0.0, "CLEARED", "APPROVE", "0-30"),
        (12.45, "CLEARED", "APPROVE", "0-30"),
        (29.9999, "CLEARED", "APPROVE", "0-30"),
        (30.0, "REVIEW", "REVIEW", "30-70"),
        (50.0, "REVIEW", "REVIEW", "30-70"),
        (69.9999, "REVIEW", "REVIEW", "30-70"),
        (70.0, "DECLINED", "DECLINE", "70-100"),
        (89.99, "DECLINED", "DECLINE", "70-100"),
        (100.0, "DECLINED", "DECLINE", "70-100"),
    ]
    for raw_score, want_dec, want_band, want_range in expected:
        res = classify_score_to_band(raw_score)
        assert res.decision.value == want_dec
        assert res.band_label == want_band
        assert res.band_range == want_range
        assert res.matches_blueprint_spec is True

    # Confirm classify_probability_to_decision matches Blueprint cutoffs symmetrically:
    assert classify_probability_to_decision(0.29)[1].value == "CLEARED"
    assert classify_probability_to_decision(0.30)[1].value == "REVIEW"
    assert classify_probability_to_decision(0.699)[1].value == "REVIEW"
    assert classify_probability_to_decision(0.70)[1].value == "DECLINED"


def test_day54_settings_rejects_inverted_thresholds() -> None:
    """Settings validator must fail fast if approve_upper_threshold >= decline_lower_threshold."""
    with pytest.raises(ValueError, match="approve_upper_threshold"):
        Settings(approve_upper_threshold=70.0, decline_lower_threshold=30.0)


def test_day54_live_fastapi_thresholds_routes_and_onnx_header() -> None:
    """Verify GET /v1/thresholds/spec, POST /v1/thresholds/evaluate & X-Score-Bands header."""
    app = create_app(Settings(environment="test"))
    with TestClient(app) as client:
        spec = client.get("/v1/thresholds/spec")
        assert spec.status_code == 200
        spec_json = spec.json()
        assert spec_json["matches_blueprint_0_30_70_100"] is True
        assert spec_json["approve_upper_threshold"] == 30.0
        assert spec_json["decline_lower_threshold"] == 70.0
        assert [b["range_label"] for b in spec_json["blueprint_bands"]] == ["0-30", "30-70", "70-100"]

        # Probability input (0.45 -> 45.0 REVIEW 30-70)
        ev_prob = client.post("/v1/thresholds/evaluate", json={"fraud_probability": 0.45})
        assert ev_prob.status_code == 200
        assert ev_prob.json()["decision"] == "REVIEW"
        assert ev_prob.json()["band_range"] == "30-70"

        # Empty input must fail closed (`HTTP 422`)
        assert client.post("/v1/thresholds/evaluate", json={}).status_code == 422

        # Live C++ ONNX route must emit X-Score-Bands: 0-30/30-70/70-100 cleanly
        scored = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-d54-test-live",
                "account_id": "acct-d54",
                "amount_cents": 3500,
                "velocity_5m": 1,
                "device_trust": "trusted",
            },
        )
        assert scored.status_code == 200
        assert scored.headers.get("X-Score-Bands") == "0-30/30-70/70-100"
        assert scored.json()["decision"] == "CLEARED"


def test_day54_cli_threshold_calibration_and_reports_generation() -> None:
    """Execute full sklearn PR-curve calibration CLI and verify persisted JSON + MD artifacts."""
    root = Path(__file__).resolve().parent.parent
    bundle = run_day54_cli_certification(service_root=root)
    assert bundle.all_passed is True
    assert len(bundle.stages) == 4
    assert bundle.calibration.matches_blueprint_0_30_70_100 is True
    assert bundle.calibration.xgb_vs_onnx_flips_at_30 == 0
    assert bundle.calibration.xgb_vs_onnx_flips_at_70 == 0

    json_path, md_path = write_day54_reports(bundle, service_root=root)
    assert json_path.exists()
    assert md_path.exists()

    parsed = json.loads(json_path.read_text(encoding="utf-8"))
    assert parsed["all_passed"] is True
    md_text = md_path.read_text(encoding="utf-8")
    assert "Score bands tuned to blueprint spec." in md_text
    assert "0-30" in md_text and "30-70" in md_text and "70-100" in md_text
    assert "banner.svg" in md_text and "footer.svg" in md_text
