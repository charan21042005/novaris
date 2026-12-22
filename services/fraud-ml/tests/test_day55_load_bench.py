# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Load & Latency Testing Suite)
# FILE: services/fraud-ml/tests/test_day55_load_bench.py
# PURPOSE: Guard Queueing Mathematics, Group M Settings, Pure ASGI Middleware,
#          Multi-Concurrency ASGI Sub-12ms Scaling, Grafana k6 Summary Parser,
#          and CLI 4-Gate Certification (`D55-LOAD-01..04`) Against Regressions!
# ==============================================================================
#
# 📚 TESTING PHILOSOPHY FOR BEGINNERS (WHY TEST BENCHMARK TOOLING IN PYTEST?):
#    Performance instrumentation bugs are silent killers: an inverted utilization
#    formula (`rho >= 1`), a dropped ASGI correlation header, or a regression that
#    re-introduces Starlette `BaseHTTPMiddleware` task churn can push P99 > 12ms!
#    These 4 fast, deterministic pytest checks fail CI immediately if either our
#    queueing math, Pure ASGI telemetry headers, async P99 bounds, or CLI audit break!
# ==============================================================================

from __future__ import annotations

from pathlib import Path

from fastapi.testclient import TestClient
import pytest

from app.benchmark_load import (
    build_realistic_transaction_payload,
    compute_kingman_queue_delay_ms,
    compute_latency_percentiles,
    compute_littles_law_concurrency,
    load_k6_summary_report,
    run_async_concurrency_sweep,
)
from app.cli_load_bench import run_day55_certification
from app.config import Settings
from app.main import create_app


def _day55_test_settings(**overrides) -> Settings:
    """Create isolated Day 55 settings cleanly decoupled from OS `.env` overrides."""
    defaults = dict(
        service_name="novaris-fraud-ml",
        service_version="0.2.8-day55",
        environment="test",
        model_mode="onnx-runtime",
        onnx_model_path="models/xgb_fraud_baseline_v1.onnx",
        shap_model_path="models/xgb_fraud_baseline_v1.json",
        inference_sla_ms=12.0,
        load_bench_target_rps=200,
        load_bench_sla_p99_ms=12.0,
    )
    defaults.update(overrides)
    return Settings(**defaults)


def test_day55_queueing_math_and_percentile_engine() -> None:
    """Verify percentile stats, Little's Law L=lambda*W, and Kingman VUT saturation behavior."""
    # 1. Verify sorted quantile ordering & Squared Coefficient of Variation (CV^2 = Var/Mean^2)
    summary = compute_latency_percentiles([1.0, 2.0, 3.0, 4.0, 10.0])
    assert summary.count == 5
    assert summary.p50_ms == pytest.approx(3.0, abs=1e-4)
    assert summary.p99_ms > summary.p95_ms > summary.p50_ms
    assert summary.cv_squared > 0.0

    # Little's Law: 200 req/s * 2.5 ms = 0.50 concurrent requests in flight
    assert compute_littles_law_concurrency(200.0, 2.5) == pytest.approx(0.50, abs=1e-6)

    # Kingman VUT: Utilization near saturation (0.90) explodes queue wait compared to 0.25!
    low_rho_wait = compute_kingman_queue_delay_ms(0.25, 2.0)
    high_rho_wait = compute_kingman_queue_delay_ms(0.90, 2.0)
    assert high_rho_wait > low_rho_wait * 20.0

    # Guard saturation singularity cleanly: rho = 1.0 makes 1/(1 - rho) undefined!
    with pytest.raises(ValueError):
        compute_kingman_queue_delay_ms(1.0, 2.0)


def test_day55_pure_asgi_middleware_and_latency_telemetry_fields() -> None:
    """Confirm Pure ASGI middleware preserves correlation/timing headers & extended telemetry fields."""
    # Confirm our zero-allocation Pure ASGI middleware still forwards X-Request-ID,
    # measures X-Process-Time-Ms & X-Inference-Time-Ms, and stamps Day 54 Blueprint bands!
    app = create_app(_day55_test_settings())
    with TestClient(app) as client:
        res = client.post(
            "/v1/score",
            headers={"X-Request-ID": "req-day55-asgi-trace"},
            json=build_realistic_transaction_payload(0, tag="hdr"),
        )
        assert res.status_code == 200
        assert res.headers.get("X-Request-ID") == "req-day55-asgi-trace"
        assert float(res.headers["X-Process-Time-Ms"]) >= 0.0
        assert float(res.headers["X-Inference-Time-Ms"]) >= 0.0
        assert res.headers.get("X-Score-Bands") == "0-30/30-70/70-100"
        assert res.headers.get("X-NOVARIS-Service") == "novaris-fraud-ml"

        # Verify Day 55 non-breaking extended fields on GET /v1/metrics/latency:
        lat = client.get("/v1/metrics/latency").json()
        assert lat["total_scored"] >= 1
        assert "e2e_p50_ms" in lat and "e2e_p95_ms" in lat and "e2e_max_ms" in lat
        assert lat["window_size"] == 2048


def test_day55_multi_concurrency_asgi_sweep_holds_sub12ms_p99() -> None:
    """Sweep concurrent async workers (1, 8, 16) across CLEARED/REVIEW/DECLINED/37D traffic."""
    results, ep = run_async_concurrency_sweep(
        settings=_day55_test_settings(),
        concurrency_levels=(1, 8, 16),
        requests_per_level=60,
    )
    assert len(results) == 3
    for row in results:
        assert row.error_count == 0
        assert row.success_200_count == 60
        assert row.ort_compute_p99_ms < 12.0
        assert row.asgi_process_p99_ms < 12.0
        assert row.cleared_count > 0
        assert row.review_count > 0
        assert row.declined_count > 0

    assert ep["spec_endpoint"]["matches_blueprint_0_30_70_100"] is True
    assert float(ep["latency_endpoint"]["e2e_p99_ms"]) < 12.0


def test_day55_k6_digest_loader_and_certification_cli() -> None:
    """Verify Grafana k6 JSON baseline parser + 4-gate Day 55 CLI certification cleanly."""
    k6_json = (
        Path(__file__).resolve().parent.parent.parent.parent
        / "loadtests"
        / "baselines"
        / "k6_day55_fraud_ml_latest.json"
    )
    digest = load_k6_summary_report(k6_json)
    if digest.found:
        assert digest.thresholds_passed is True
        assert digest.ort_compute_p99_ms < 12.0
        assert digest.asgi_process_p99_ms < 12.0
        assert digest.http_score_p99_ms < 12.0
        assert digest.server_5xx_rate == 0.0

    bundle = run_day55_certification(requests_per_level=120, require_k6=digest.found)
    assert bundle.all_passed is True
    assert bundle.outcome_certified == "Sub-12ms P99 achieved."
    assert len(bundle.stages) == 4
