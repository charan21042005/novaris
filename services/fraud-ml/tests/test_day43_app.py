# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/tests/test_day43_app.py
# PURPOSE: Automated Pytest Verification Suite for FastAPI Routes, Lifespan,
#          Pydantic Validation Contracts & Go-to-Python Schema Parity
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#
# 1. HOW DOES `TestClient` WORK WITHOUT OPENING A NETWORK PORT?
#    FastAPI's `TestClient` wires `httpx` directly into Starlette's ASGI callables
#    (`app(scope, receive, send)`). Every middleware, router rule, Pydantic model,
#    and JSON serializer executes identically to live HTTP — in ~2ms instead of
#    waiting for TCP handshakes!
#
# 2. WHY `with _build_test_client() as client:` MATTERS SO MUCH IN FASTAPI TESTS:
#    Entering the `with` context triggers Starlette's `_lifespan` startup hook
#    (flipping `app.state.ready = True`) and exiting runs teardown (`finally:`
#    setting `ready = False`). Calling `client = TestClient(app)` *without* `with`
#    intentionally leaves startup un-run — which test #3 uses to prove `/ready`
#    safely fails closed (`503`) before initialization finishes!
# ==============================================================================

from fastapi.testclient import TestClient

from app.config import Settings
from app.main import create_app


def _build_test_client() -> TestClient:
    """Create a fresh, isolated FastAPI TestClient per test case (zero state leakage).

    Explicitly injecting `Settings(environment="test")` guarantees this suite never
    depends on a developer's local `.env` or stray shell environment variables.
    """
    cfg = Settings(
        service_name="novaris-fraud-ml",
        service_version="0.1.0-day43",
        environment="test",
        model_mode="day43-stub",
        inference_sla_ms=12.0,
    )
    return TestClient(create_app(cfg))


def test_day43_root_discovery_route_responds() -> None:
    """Day 43 Core Gate: Verify `GET /` returns service identity, routes & telemetry headers."""
    with _build_test_client() as client:
        resp = client.get("/")

    assert resp.status_code == 200
    body = resp.json()
    assert body["service"] == "novaris-fraud-ml"
    assert body["status"] == "online"
    assert body["model_mode"] == "day43-stub"
    assert "/healthz" in body["routes"]
    assert "/v1/score" in body["routes"]
    # Confirm attach_telemetry_headers middleware stamped request ID + sub-ms timing
    assert "X-Request-ID" in resp.headers
    assert float(resp.headers["X-Process-Time-Ms"]) >= 0.0


def test_day43_healthz_liveness_probe() -> None:
    """Verify `GET /healthz` returns HTTP 200 liveness JSON with monotonic uptime."""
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

    # Before entering context manager (`_lifespan` hasn't run): MUST fail closed with 503!
    unstarted_client = TestClient(app)
    pre_resp = unstarted_client.get("/ready")
    assert pre_resp.status_code == 503

    # Inside `with TestClient(app)`, `_lifespan` sets `app.state.ready = True` cleanly
    with TestClient(app) as live_client:
        ready_resp = live_client.get("/ready")
        assert ready_resp.status_code == 200
        body = ready_resp.json()
        assert body["ready"] is True
        assert body["sla_budget_ms"] == 12.0


def test_day43_score_stub_returns_cleared_review_and_declined_tiers() -> None:
    """Verify `POST /v1/score` classifies low/medium/high risk payloads across all 3 ADR-0011 brackets."""
    with _build_test_client() as client:
        # Case 1: Standard low-value legitimate checkout ($25.00, 1 tx/5m) -> CLEARED (< 70)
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

        # Case 2: Elevated value ($6,000.00) + burst (10 tx/5m) -> REVIEW (70..89)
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

        # Case 3: Massive anomalous value ($15,000.00) + 20 burst + emulator -> DECLINED (>= 90)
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
    """Verify Pydantic returns HTTP 422 on negative money (`amount_cents <= 0`) or blank IDs."""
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
    """Verify `X-Request-ID` trace propagation and auto-generated OpenAPI `/openapi.json`."""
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
