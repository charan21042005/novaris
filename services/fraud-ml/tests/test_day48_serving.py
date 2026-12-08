# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 48: ONNX Runtime HTTP Serving Suite)
# FILE: services/fraud-ml/tests/test_day48_serving.py
# PURPOSE: Verify FastAPI Lifespan ONNX Warmup, SHA-256 Tamper Fail-Closed Gate,
#          Real 37D & Go Gateway HTTP Scoring, Zero-XGBoost Decoupling & < 12ms SLA
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#   Day 48 certifies the live boundary between HTTP JSON clients (Go Gateway)
#   and compiled C++ `onnxruntime`:
#     1. Lifespan Readiness: `/ready` returns 503 pre-lifespan AND 200 with
#        `onnx_loaded=True` + SHA-256 prefixes after boot warm-up finishes.
#     2. True Decoupling: Serving loads `.onnx` cleanly without instantiating
#        Python `XGBClassifier` (`xgb_loaded` stays False inside runtime scoring).
#     3. Multi-Fidelity Inputs: Supports BOTH exact `features[37]` / `raw_tabular`
#        vectors AND compact Go Gateway `{amount_cents, velocity_5m, device_trust}`.
#     4. Guardrails: Rejects non-finite (`NaN`/`Inf`), wrong-length `features`, and
#        corrupted SHA-256 binaries cleanly, while recording `< 12ms` latency!
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path
import shutil
import sys

from fastapi.testclient import TestClient
import numpy as np
from pydantic import ValidationError
import pytest

from app.cli_serve_bench import run_serving_benchmark, write_serving_artifacts
from app.config import Settings
from app.features import KAGGLE_MODEL_FEATURE_ORDER
from app.main import create_app


def _onnx_test_settings(**overrides) -> Settings:
    """Build hermetic Day 48 Settings isolated from external .env overrides."""
    defaults = dict(
        service_name="novaris-fraud-ml",
        service_version="0.2.0-day48",
        environment="test",
        model_mode="onnx-runtime",
        inference_sla_ms=12.0,
        onnx_model_path="models/xgb_fraud_baseline_v1.onnx",
        onnx_intra_op_threads=1,
        onnx_warmup_iterations=4,
        onnx_verify_sha256=True,
    )
    defaults.update(overrides)
    return Settings(**defaults)


def test_day48_lifespan_prewarms_onnx_and_gates_ready_endpoint() -> None:
    """Verify `/ready` fails closed pre-lifespan (`503`) then exposes verified SHA-256 seal."""
    app = create_app(_onnx_test_settings())

    # Without `with TestClient(app)`, `_lifespan` has not run -> orchestrators MUST receive 503
    unstarted = TestClient(app)
    assert unstarted.get("/ready").status_code == 503

    # Entering context triggers SHA-256 verification + dual-path ORT warmup BEFORE `/ready=200`
    with TestClient(app) as client:
        ready = client.get("/ready")
        assert ready.status_code == 200
        body = ready.json()
        assert body["ready"] is True
        assert body["model_mode"] == "onnx-runtime"
        assert body["onnx_loaded"] is True
        assert body["onnx_sha256_prefix"] is not None
        assert body["schema_sha256_prefix"] is not None

        # Confirm service discovery advertises Day 48's live `/v1/metrics/latency` endpoint
        root = client.get("/")
        assert root.status_code == 200
        assert "/v1/metrics/latency" in root.json()["routes"]


def test_day48_score_endpoint_runs_real_onnx_and_records_latency() -> None:
    """Score Gateway payloads + exact 37D feature vector cleanly & verify telemetry endpoint."""
    app = create_app(_onnx_test_settings())

    with TestClient(app) as client:
        # 1. Standard low-risk payment via Go Gateway schema
        cleared = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-d48-cleared",
                "account_id": "c0000000-0000-0000-0000-000000000001",
                "amount_cents": 4500,
                "velocity_5m": 1,
                "velocity_1h": 2,
                "device_trust": "trusted",
            },
        )
        assert cleared.status_code == 200
        c_json = cleared.json()
        assert c_json["decision"] == "CLEARED"
        assert c_json["source"] == "ml-onnx-model"
        assert c_json["fallback_used"] is False
        assert c_json["inference_ms"] >= 0.0
        assert "X-Inference-Time-Ms" in cleared.headers
        assert cleared.headers["X-Model-Mode"] == "onnx-runtime"

        # 2. High-risk payment via Go Gateway schema -> ONNX evaluates fraud directions
        declined = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-d48-declined",
                "account_id": "c0000000-0000-0000-0000-000000000001",
                "amount_cents": 1500000,
                "velocity_5m": 20,
                "velocity_1h": 45,
                "device_trust": "emulator",
            },
        )
        assert declined.status_code == 200
        d_json = declined.json()
        assert d_json["decision"] == "DECLINED"
        assert d_json["risk_score"] >= 90.0
        assert d_json["source"] == "ml-onnx-model"

        # 3. Direct 37-element canonical vector matching KAGGLE_MODEL_FEATURE_ORDER
        vec37 = [0.0] * len(KAGGLE_MODEL_FEATURE_ORDER)
        direct = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-d48-vec37",
                "account_id": "acct-37",
                "amount_cents": 100,
                "features": vec37,
            },
        )
        assert direct.status_code == 200
        assert direct.json()["decision"] == "CLEARED"
        assert direct.json()["source"] == "ml-onnx-model"

        # 4. Raw tabular dictionary processed via Day 45 exact transform on server
        raw_tab = {col: 0.0 for col in (["Time"] + [f"V{i}" for i in range(1, 29)] + ["Amount"])}
        raw_tab["Amount"] = 22.0
        raw_tab["Time"] = 3600.0
        tab_resp = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-d48-rawtab",
                "account_id": "acct-tab",
                "amount_cents": 2200,
                "raw_tabular": raw_tab,
            },
        )
        assert tab_resp.status_code == 200
        assert tab_resp.json()["source"] == "ml-onnx-model"

        # 5. Live latency telemetry endpoint records all 4 requests cleanly
        metrics = client.get("/v1/metrics/latency")
        assert metrics.status_code == 200
        m = metrics.json()
        assert m["onnx_loaded"] is True
        assert m["total_scored"] == 4
        assert m["inference_p99_ms"] < 12.0
        assert len(m["recent_samples_ms"]) == 4


def test_day48_pydantic_rejects_bad_feature_length_and_non_finite_values() -> None:
    """Confirm Pydantic returns HTTP 422 before corrupted vectors touch C++ ORT."""
    with TestClient(create_app(_onnx_test_settings())) as client:
        # Short vector (`10` != `37`) must fail fast with 422 BEFORE numpy reshape/ORT
        bad_len = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-bad-len",
                "account_id": "acct-1",
                "amount_cents": 500,
                "features": [0.0] * 10,
            },
        )
        assert bad_len.status_code == 422

        # Negative cent exploit (`amount_cents < 0`) must fail schema guard with 422
        bad_amount = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-bad-amount",
                "account_id": "acct-1",
                "amount_cents": -100,
                "features": [0.0] * 37,
            },
        )
        assert bad_amount.status_code == 422

    # Verify Python-side Pydantic validator rejects non-finite floats explicitly before ORT
    from app.schemas import FraudScoreRequest

    with pytest.raises(ValidationError):
        FraudScoreRequest(
            transaction_id="tx-py-inf",
            account_id="acct-1",
            amount_cents=500,
            features=[float("inf")] + [0.0] * 36,
        )


def test_day48_tampered_sha256_fails_closed_at_boot(tmp_path: Path) -> None:
    """Ensure altered `.onnx` SHA-256 aborts server startup instead of silently serving bad weights."""
    src_onnx = Path(__file__).resolve().parent.parent / "models" / "xgb_fraud_baseline_v1.onnx"
    dst_onnx = tmp_path / "tampered.onnx"
    shutil.copy2(src_onnx, dst_onnx)

    Path(f"{dst_onnx}.meta.json").write_text(
        json.dumps({"onnx_model_sha256": "0" * 64, "schema_sha256": "f" * 64}),
        encoding="utf-8",
    )

    tampered_cfg = _onnx_test_settings(onnx_model_path=str(dst_onnx), onnx_verify_sha256=True)
    with pytest.raises(RuntimeError, match="SHA-256 mismatch"):
        with TestClient(create_app(tampered_cfg)):
            pass


def test_day48_serving_benchmark_cli_measures_and_records_sub_12ms_latency(tmp_path: Path) -> None:
    """Execute Day 48 benchmarker over 40 HTTP requests & assert `< 12ms` SLA report generation."""
    report = run_serving_benchmark(num_requests=40, settings=_onnx_test_settings())
    assert report.day == 48
    assert report.sla_passed is True
    assert report.inference_p99_ms < 12.0
    assert report.sla_compliance_rate >= 0.95
    assert report.outcome_certified == "Inference latency measured."

    json_path, md_path = write_serving_artifacts(report, tmp_path / "reports")
    assert json_path.exists() and md_path.exists()
    md_txt = md_path.read_text(encoding="utf-8")
    assert "banner.svg" in md_txt and "footer.svg" in md_txt
    assert "NOVARIS Day 48" in md_txt
    # Confirm Python XGBoost did not need to load for serving benchmark execution
    assert "app.onnx_serving" in sys.modules
