# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/tests/test_day43_app.py
# PURPOSE: Automated Pytest Verification Suite for FastAPI Routes, Lifespan,
#          Pydantic Validation Contracts & Go-to-Python Schema Parity
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#   FastAPI's `TestClient` uses `httpx` + Starlette ASGI transport to fire REAL
#   HTTP requests directly through middleware, FastAPI dependency injection, and
#   Pydantic JSON serialization in memory — AND using `with TestClient(app) as client:`
#   also triggers the exact startup/shutdown `_lifespan` hooks Uvicorn executes!
# ==============================================================================

from fastapi.testclient import TestClient

from app.config import Settings
from app.main import create_app


def _build_test_client() -> TestClient:
    """Create a fresh, isolated FastAPI TestClient per test case (zero state leakage)."""
    cfg = Settings(
        service_name="novaris-fraud-ml",
        service_version="0.1.0-day43",
        environment="test",
        model_mode="day43-stub",
        inference_sla_ms=12.0,
    )
    return TestClient(create_app(cfg))


def test_day43_root_discovery_route_responds() -> None:
    """Day 43 Core Gate: Verify `GET /` returns service identity and available routes."""
    with _build_test_client() as client:
        resp = client.get("/")

    assert resp.status_code == 200
    body = resp.json()
    assert body["service"] == "novaris-fraud-ml"
    assert body["status"] == "online"
    assert body["model_mode"] == "day43-stub"
    assert "/healthz" in body["routes"]
    assert "/v1/score" in body["routes"]
    assert "X-Request-ID" in resp.headers
    assert float(resp.headers["X-Process-Time-Ms"]) >= 0.0


def test_day43_healthz_liveness_probe() -> None:
    """Verify `GET /healthz` returns HTTP 200 liveness JSON with uptime."""
    with _build_test_client() as client:
        resp = client.get("/healthz")

    assert resp.status_code == 200
    body = resp.json()
    assert body["status"] == "ok"
    assert body["service"] == "novaris-fraud-ml"
    assert body["environment"] == "test"
    assert body["uptime_seconds"] >= 0.0


def test_day43_ready_lifespan_state_transitions() -> None:
    """Verify `/ready` rejects traffic (`503`) before lifespan startup and returns `200` inside lifespan."""
    app = create_app()

    # Before lifespan startup, readiness probe MUST fail closed (`503`)
    unstarted_client = TestClient(app)
    pre_resp = unstarted_client.get("/ready")
    assert pre_resp.status_code == 503

    # Inside `with TestClient(app)`, lifespan flips `app.state.ready = True`
    with TestClient(app) as live_client:
        ready_resp = live_client.get("/ready")
        assert ready_resp.status_code == 200
        body = ready_resp.json()
        assert body["ready"] is True
        assert body["sla_budget_ms"] == 12.0


def test_day43_score_stub_returns_cleared_review_and_declined_tiers() -> None:
    """Verify `POST /v1/score` classifies low/medium/high risk payloads deterministically."""
    with _build_test_client() as client:
        # 1. Standard low-value payment -> CLEARED (< 70)
        cleared = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-low-001",
                "account_id": "c0000000-0000-0000-0000-000000000001",
                "amount_cents": 2500,
                "velocity_5m": 1,
                "velocity_1h": 3,
                "device_trust": "trusted",
            },
        )
        assert cleared.status_code == 200
        assert cleared.json()["decision"] == "CLEARED"
        assert cleared.json()["risk_score"] < 70.0
        assert cleared.json()["source"] == "day43-fastapi-stub"

        # 2. High amount + moderate burst -> REVIEW (70..89)
        review = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-med-002",
                "account_id": "c0000000-0000-0000-0000-000000000001",
                "amount_cents": 600000,
                "velocity_5m": 10,
                "velocity_1h": 14,
                "device_trust": "trusted",
            },
        )
        assert review.status_code == 200
        assert review.json()["decision"] == "REVIEW"
        assert 70.0 <= review.json()["risk_score"] < 90.0

        # 3. Massive spike + untrusted device -> DECLINED (>= 90)
        declined = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-high-003",
                "account_id": "c0000000-0000-0000-0000-000000000001",
                "amount_cents": 1500000,
                "velocity_5m": 20,
                "velocity_1h": 45,
                "device_trust": "emulator",
            },
        )
        assert declined.status_code == 200
        assert declined.json()["decision"] == "DECLINED"
        assert declined.json()["risk_score"] >= 90.0


def test_day43_score_pydantic_validation_blocks_invalid_inputs() -> None:
    """Verify Pydantic returns HTTP 422 on non-positive money or blank identifiers."""
    with _build_test_client() as client:
        negative_money = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-bad-amount",
                "account_id": "acct-1",
                "amount_cents": -100,
            },
        )
        assert negative_money.status_code == 422

        blank_tx = client.post(
            "/v1/score",
            json={
                "transaction_id": "   ",
                "account_id": "acct-1",
                "amount_cents": 5000,
            },
        )
        assert blank_tx.status_code == 422


def test_day43_request_id_correlation_and_openapi_schema() -> None:
    """Verify `X-Request-ID` echo propagation and auto-generated OpenAPI `/openapi.json`."""
    with _build_test_client() as client:
        ping = client.get("/healthz", headers={"X-Request-ID": "novaris-day43-trace"})
        assert ping.headers["X-Request-ID"] == "novaris-day43-trace"
        assert ping.headers["X-NOVARIS-Service"] == "novaris-fraud-ml"

        spec = client.get("/openapi.json")
        assert spec.status_code == 200
        openapi = spec.json()
        assert "/v1/score" in openapi["paths"]
        assert "/healthz" in openapi["paths"]
        assert "/ready" in openapi["paths"]
