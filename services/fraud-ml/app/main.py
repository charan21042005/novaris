# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/app/main.py
# PURPOSE: FastAPI ASGI Application Entrypoint, Lifespan, Middleware & Routes
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & FASTAPI ARCHITECTURE PRIMER FOR BEGINNERS:
#
# 1. HOW DOES FASTAPI DIFFER FROM GO'S `net/http`?
#    - Go spawns lightweight goroutines inside compiled machine code (`main.go`).
#    - FastAPI runs on Python's **ASGI** (Asynchronous Server Gateway Interface) via
#      **Uvicorn**: an `asyncio` event loop dispatches concurrent HTTP requests
#      non-blockingly and routes JSON payloads straight through Starlette +
#      Rust-accelerated Pydantic v2 models!
#
# 2. WHY USE AN EXPLICIT `lifespan` CONTEXT MANAGER + `create_app()` FACTORY?
#    - Startup initialization (loading `.onnx` model weights cleanly ONCE into RAM
#      on Day 48, opening Redis/Kafka clients, warming C++ thread pools) happens
#      BEFORE `app.state.ready = True` turns green!
#    - Wrapping app construction in `create_app(settings)` lets unit tests inspect
#      clean, isolated app instances without leaking global mutable state — the
#      exact same isolation lesson Day 41 taught us in Go!
#
# 3. DAY 43 SCOPE (`FastAPI basics — Service runs, basic route responds`):
#    - Exposes discovery (`GET /`), Kubernetes probes (`GET /healthz`, `GET /ready`),
#      interactive Swagger UI (`GET /docs`), and a clean deterministic placeholder
#      scoring route (`POST /v1/score`) ready for Days 46–48 XGBoost/ONNX models!
# ==============================================================================

from contextlib import asynccontextmanager
import time
import uuid
from typing import AsyncIterator, Optional

from fastapi import FastAPI, HTTPException, Request, Response, status

from app.config import Settings, get_settings
from app.schemas import (
    FraudDecision,
    FraudScoreRequest,
    FraudScoreResponse,
    HealthResponse,
    ReadyResponse,
    RootServiceInfoResponse,
)


def compute_day43_stub_score(req: FraudScoreRequest) -> tuple[float, FraudDecision]:
    """Deterministic placeholder risk heuristic until Day 46–48 XGBoost/ONNX lands.

    Why exist at all on Day 43?
      Proves the entire `POST /v1/score` JSON deserialization -> feature threshold
      evaluation -> ADR-0011 response classification (`CLEARED` / `REVIEW` / `DECLINED`)
      works end-to-end over live HTTP right from Day 43!
    """
    score = 5.0

    # High single-transaction amount signals elevated exposure
    if req.amount_cents >= 1_000_000:  # >= $10,000.00
        score += 55.0
    elif req.amount_cents >= 500_000:  # >= $5,000.00 (matches Go fallback rule)
        score += 35.0
    elif req.amount_cents >= 100_000:  # >= $1,000.00
        score += 15.0

    # Burst velocity escalations matching Phase 2 Redis sliding-window concepts
    if req.velocity_5m >= 15:
        score += 45.0
    elif req.velocity_5m >= 10:
        score += 35.0
    elif req.velocity_5m >= 5:
        score += 15.0

    # Untrusted device signal adds incremental risk
    if req.device_trust and req.device_trust.lower() in {"untrusted", "unknown", "emulator"}:
        score += 20.0

    # Clamp score cleanly into [0.0, 100.0]
    risk_score = round(min(max(score, 0.0), 100.0), 2)

    # Apply ADR-0011 decision boundaries cleanly
    if risk_score >= 90.0:
        return risk_score, FraudDecision.DECLINED
    if risk_score >= 70.0:
        return risk_score, FraudDecision.REVIEW
    return risk_score, FraudDecision.CLEARED


@asynccontextmanager
async def _lifespan(app: FastAPI) -> AsyncIterator[None]:
    """Manage ASGI worker startup warm-up and graceful shutdown cleanup."""
    app.state.started_at = time.monotonic()
    # Day 48 will warm `onnxruntime.InferenceSession` here BEFORE flipping ready=True.
    app.state.ready = True
    try:
        yield
    finally:
        app.state.ready = False


def create_app(custom_settings: Optional[Settings] = None) -> FastAPI:
    """Construct and configure an isolated FastAPI application instance."""
    settings = custom_settings or get_settings()

    application = FastAPI(
        title="NOVARIS Adaptive Fraud AI Engine",
        description=(
            "Phase 4 Python ML scoring microservice (`services/fraud-ml`). "
            "Day 43 stands up the FastAPI ASGI core, health/readiness probes, "
            "and Pydantic contracts aligned with Go's Circuit Breaker."
        ),
        version=settings.service_version,
        lifespan=_lifespan,
    )

    # Initialize defaults defensively so even non-lifespan direct unit calls work cleanly
    application.state.settings = settings
    application.state.started_at = time.monotonic()
    application.state.ready = False

    @application.middleware("http")
    async def attach_telemetry_headers(request: Request, call_next) -> Response:
        """Stamp every HTTP response with request correlation ID & sub-ms timing."""
        request_id = request.headers.get("X-Request-ID") or str(uuid.uuid4())
        start_ns = time.perf_counter_ns()

        response = await call_next(request)

        elapsed_ms = (time.perf_counter_ns() - start_ns) / 1_000_000.0
        response.headers["X-Request-ID"] = request_id
        response.headers["X-Process-Time-Ms"] = f"{elapsed_ms:.3f}"
        response.headers["X-NOVARIS-Service"] = settings.service_name
        return response

    @application.get(
        "/",
        response_model=RootServiceInfoResponse,
        tags=["Discovery"],
        summary="Root service discovery & route index",
    )
    async def root(request: Request) -> RootServiceInfoResponse:
        """Return active service identity, Phase 4 milestone badge, and registered routes."""
        cfg: Settings = request.app.state.settings
        return RootServiceInfoResponse(
            service=cfg.service_name,
            phase="Phase 4: Fraud AI Engine (Day 43)",
            status="online",
            model_mode=cfg.model_mode,
            docs_url="/docs",
        )

    @application.get(
        "/healthz",
        response_model=HealthResponse,
        tags=["Observability"],
        summary="Kubernetes / Docker container liveness probe",
    )
    async def healthz(request: Request) -> HealthResponse:
        """Confirm the FastAPI asyncio event loop is alive and answering HTTP requests."""
        cfg: Settings = request.app.state.settings
        uptime = max(0.0, time.monotonic() - request.app.state.started_at)
        return HealthResponse(
            status="ok",
            service=cfg.service_name,
            version=cfg.service_version,
            environment=cfg.environment,
            uptime_seconds=round(uptime, 3),
        )

    @application.get(
        "/ready",
        response_model=ReadyResponse,
        tags=["Observability"],
        summary="Readiness gate before routing live transaction scoring traffic",
    )
    async def ready(request: Request) -> ReadyResponse:
        """Return HTTP 200 when initialized, or HTTP 503 during startup/shutdown."""
        cfg: Settings = request.app.state.settings
        if not bool(getattr(request.app.state, "ready", False)):
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="fraud-ml service is not yet ready to accept traffic",
            )
        return ReadyResponse(
            ready=True,
            service=cfg.service_name,
            model_mode=cfg.model_mode,
            sla_budget_ms=cfg.inference_sla_ms,
        )

    @application.post(
        "/v1/score",
        response_model=FraudScoreResponse,
        tags=["Fraud Scoring"],
        summary="Score a payment transaction (Day 43 deterministic FastAPI stub -> ONNX Day 48)",
    )
    async def score_transaction(
        payload: FraudScoreRequest, request: Request
    ) -> FraudScoreResponse:
        """Validate transaction payload via Pydantic and emit ADR-0011 risk verdict."""
        cfg: Settings = request.app.state.settings
        start_ns = time.perf_counter_ns()

        risk_score, decision = compute_day43_stub_score(payload)

        inference_ms = round((time.perf_counter_ns() - start_ns) / 1_000_000.0, 4)
        return FraudScoreResponse(
            transaction_id=payload.transaction_id,
            risk_score=risk_score,
            decision=decision,
            fallback_used=False,
            source="day43-fastapi-stub",
            model_version=cfg.service_version,
            inference_ms=inference_ms,
        )

    return application


# Canonical ASGI object imported by `uvicorn app.main:app --host 0.0.0.0 --port 8090`
app = create_app()
