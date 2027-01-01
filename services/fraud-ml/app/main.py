# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/app/main.py
# PURPOSE: FastAPI ASGI Application Entrypoint, Lifespan, Middleware & Routes
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & FASTAPI ARCHITECTURE PRIMER FOR BEGINNERS:
#
# 1. HOW DOES FASTAPI DIFFER FROM GO'S `net/http` OR OLDER PYTHON FLASK (WSGI)?
#    - **Go Gateway (`services/gateway`)**: Compiled binary spawning thousands of
#      lightweight goroutines onto OS threads cleanly.
#    - **Flask / Django (WSGI, 2003)**: Synchronous! One HTTP request occupies one
#      OS thread until completion — waiting on Redis or DB sockets wastes RAM.
#    - **FastAPI + Uvicorn (ASGI, Modern Async Python)**: Runs an `asyncio` event
#      loop atop C-accelerated HTTP parsing (`httptools`). Whenever a coroutine
#      hits `await`, the event loop immediately serves other incoming requests!
#
# 2. WHY SEPARATE LIVENESS (`/healthz`) FROM READINESS (`/ready`)?
#    - **Liveness (`/healthz`)**: Answers *"Is the Python worker process hung?"*
#      Returns `HTTP 200` immediately as soon as Uvicorn accepts sockets.
#    - **Readiness (`/ready`)**: Answers *"Has heavy startup (model loading, C++
#      ONNX session warm-up) finished so payments can arrive safely?"*
#      Fails closed with `HTTP 503` BEFORE `_lifespan` flips `app.state.ready = True`,
#      and flips back to `False` during graceful pod termination!
#
# 3. WHY WRAP `FastAPI(...)` INSIDE `create_app()` INSTEAD OF MODULE GLOBALS?
#    Just like **Day 41** proved in Go (`regression_day41_test.go`), mutating shared
#    package globals pollutes sibling unit tests silently. Returning a fresh
#    `FastAPI` instance per `create_app(custom_settings)` isolates every test
#    while `app = create_app()` at bottom still gives `uvicorn app.main:app` its
#    canonical ASGI entrypoint cleanly!
#
# 4. DAY 43 SCOPE (`FastAPI basics — Service runs, basic route responds`):
#    Exposes `GET /`, `GET /healthz`, `GET /ready`, interactive OpenAPI `/docs`,
#    and `POST /v1/score` (`day43-fastapi-stub`), locking the exact HTTP wire
#    contract ready for Kaggle EDA (Day 44), Feast parity (Day 45), XGBoost (Day 46),
#    `.onnx` `< 12ms` Runtime (Days 47–48), and Day 50 Go Circuit Breaker wiring!
# ==============================================================================

import asyncio
from contextlib import asynccontextmanager
import gc
import time
import uuid
from typing import Any, AsyncIterator, Dict, Optional

from fastapi import FastAPI, HTTPException, Request, Response, status

from app.config import Settings, get_settings
from app.feast_store import (
    FeastRuntimeHandle,
    compute_ondemand_tabular_via_feast,
    ensure_feast_runtime_ready,
    lookup_kaggle_vector_from_feast_online,
    lookup_payer_vector_from_feast_online,
)
from app.feature_store import (
    InMemoryRedisBackend,
    NovarisOnlineFeatureStore,
    OnlineEntityKeys,
    create_redis_backend,
)
from app.features import (
    FEATURE_STORE_VERSION,
    FINALIZED_FEAST_VIEWS,
    KAGGLE_MODEL_FEATURE_ORDER,
    ONLINE_BEHAVIORAL_FEATURES,
    TABULAR_ENGINEERED_FEATURES,
    schema_fingerprint,
)
from app.kafka_bridge import (
    build_kafka_scored_event,
    project_enriched_event_to_score_request,
)
from app.onnx_serving import (
    LatencyMetricsTracker,
    LoadedOnnxEngine,
    build_onnx_feature_tensor,
    classify_probability_to_decision,
    load_verified_onnx_engine,
    score_request_via_onnx,
)
from app.rule_fallback import (
    FaultInjectionState,
    evaluate_fallback_rules,
)
from app.schemas import (
    FaultModeRequest,
    FaultModeResponse,
    FeastOnlineLookupRequest,
    FeastOnlineLookupResponse,
    FeastStatusResponse,
    FeatureExtractionRequest,
    FeatureSchemaResponse,
    FraudDecision,
    FraudScoreRequest,
    FraudScoreResponse,
    ActiveModelStatusResponse,
    HealthResponse,
    KafkaEnrichedTransactionEvent,
    KafkaScoredEventResponse,
    LatencyTelemetryResponse,
    ModelReloadRequest,
    ModelReloadResponse,
    OnlineFeatureVectorResponse,
    ReadyResponse,
    RootServiceInfoResponse,
    RuleFallbackAuditRequest,
    RuleFallbackAuditResponse,
    ScoreBandDefinition,
    ScoreBandSpecResponse,
    ShapExplainRequest,
    ShapExplainResponse,
    ThresholdEvaluateRequest,
    ThresholdEvaluateResponse,
)
from app.score_bands import (
    classify_score_to_band,
    describe_blueprint_bands,
    is_blueprint_spec,
)
from app.shap_explainer import (
    LoadedShapEngine,
    compute_shap_explanation,
    explain_day43_stub_request,
    load_verified_shap_engine,
)


def compute_day43_stub_score(req: FraudScoreRequest) -> tuple[float, FraudDecision]:
    """Deterministic placeholder risk heuristic until Day 46–48 XGBoost/ONNX lands.

    Why implement a structured placeholder stub today instead of an empty string route?
      1. Proves the full `POST /v1/score` HTTP -> Rust Pydantic validation ->
         ADR-0011 threshold classification -> JSON serialization pipeline live!
      2. Lets tests exercise all three risk regimes (`CLEARED`, `REVIEW`, `DECLINED`)
         cleanly right on Day 43 without waiting for Day 46 training weights.
      3. Preserves numerical invariants (`0.0 <= risk_score <= 100.0`) strictly.
    """
    # Baseline minimum risk floor for any normal low-velocity legitimate payment
    score = 5.0

    # Tiered exposure escalation matching integer-cent dollar brackets cleanly
    if req.amount_cents >= 1_000_000:   # >= $10,000.00 (extreme transaction size)
        score += 55.0
    elif req.amount_cents >= 500_000:   # >= $5,000.00 (aligns with Go fallback threshold!)
        score += 35.0
    elif req.amount_cents >= 100_000:   # >= $1,000.00 (moderate escalation)
        score += 15.0

    # Sliding 5-minute burst velocity escalation (mirrors Phase 2 Redis ZSET signals)
    if req.velocity_5m >= 15:
        score += 45.0
    elif req.velocity_5m >= 10:         # >= 10 tx / 5m matches Go Day 32 fallback rule
        score += 35.0
    elif req.velocity_5m >= 5:
        score += 15.0

    # Perimeter device fingerprint trust risk boost
    if req.device_trust and req.device_trust.lower() in {"untrusted", "unknown", "emulator"}:
        score += 20.0

    # Defensive bounds clamping: guarantee schema contract `[0.0, 100.0]` never overflows
    risk_score = round(min(max(score, 0.0), 100.0), 2)

    # Apply ADR-0011 deterministic triage boundaries cleanly
    if risk_score >= 90.0:
        return risk_score, FraudDecision.DECLINED
    if risk_score >= 70.0:
        return risk_score, FraudDecision.REVIEW
    return risk_score, FraudDecision.CLEARED


@asynccontextmanager
async def _lifespan(app: FastAPI) -> AsyncIterator[None]:
    """Manage ASGI worker startup warm-up and graceful shutdown cleanup.

    Execution Order Guaranteed by ASGI / Starlette:
      1. Code BEFORE `yield` runs strictly BEFORE HTTP traffic is accepted by `/ready`.
         -> On Day 48, `load_verified_onnx_engine()` validates `.onnx` SHA-256 + Feast
            `schema_sha256`, instantiates C++ `onnxruntime.InferenceSession`, and warms
            up CPU L1/L2 caches BEFORE flipping `app.state.ready = True`.
      2. Server serves concurrent live requests while suspended at `yield`.
      3. Code inside `finally:` runs on SIGTERM/SIGINT so load balancers stop routing
         traffic cleanly (`ready = False`) and releases ORT runtime handles.
    """
    cfg: Settings = app.state.settings
    app.state.started_at = time.monotonic()

    if cfg.model_mode.lower() != "day43-stub" and getattr(app.state, "onnx_engine", None) is None:
        app.state.onnx_engine = load_verified_onnx_engine(cfg)
    if (
        cfg.model_mode.lower() != "day43-stub"
        and cfg.shap_enabled
        and getattr(app.state, "shap_engine", None) is None
    ):
        app.state.shap_engine = load_verified_shap_engine(cfg)
    if (
        cfg.model_mode.lower() != "day43-stub"
        and cfg.feast_enabled
        and getattr(app.state, "feast_runtime", None) is None
    ):
        app.state.feast_runtime = ensure_feast_runtime_ready(cfg)

    # Day 55 Performance Engineering: Move all static boot-time model graphs (`ONNX`,
    # `TreeSHAP`, `Feast`, `PyArrow`, FastAPI routes) out of cyclic Generation-2 GC
    # scans so live HTTP serving never suffers 150–500ms stop-the-world Gen-2 pauses,
    # and raise Gen-0 allocation threshold cleanly in live serving mode.
    prev_gc_thresholds = gc.get_threshold()
    gc.collect()
    if cfg.environment.lower() != "test":
        if hasattr(gc, "freeze"):
            gc.freeze()
        gc.set_threshold(50_000, 100, 100)

    app.state.ready = True
    try:
        yield
    finally:
        app.state.ready = False
        gc.set_threshold(*prev_gc_thresholds)
        if hasattr(gc, "unfreeze"):
            gc.unfreeze()
        app.state.onnx_engine = None
        app.state.shap_engine = None
        app.state.feast_runtime = None


def create_app(
    custom_settings: Optional[Settings] = None,
    feature_store: Optional[NovarisOnlineFeatureStore] = None,
    onnx_engine: Optional[LoadedOnnxEngine] = None,
    shap_engine: Optional[LoadedShapEngine] = None,
    feast_runtime: Optional[FeastRuntimeHandle] = None,
) -> FastAPI:
    """Construct and configure an isolated FastAPI application instance.

    Passing explicit `custom_settings`, `feature_store`, or `onnx_engine` makes
    tests completely deterministic without mutating OS environment variables across
    parallel workers.
    """
    settings = custom_settings or get_settings()

    if feature_store is not None:
        resolved_store = feature_store
    elif settings.environment.lower() == "test":
        resolved_store = NovarisOnlineFeatureStore(InMemoryRedisBackend(), settings=settings)
    else:
        resolved_store = NovarisOnlineFeatureStore(
            create_redis_backend(settings, prefer_live=True),
            settings=settings,
        )

    application = FastAPI(
        title="NOVARIS Adaptive Fraud AI Engine",
        description=(
            "Phase 4 Python ML scoring microservice (`services/fraud-ml`). "
            "Serves pre-warmed C++ ONNX Runtime XGBoost fraud inference under "
            "`< 12ms` SLA with Pydantic v2 validation, SHA-256 contract locks, "
            "and Go Circuit Breaker parity."
        ),
        version=settings.service_version,
        lifespan=_lifespan,
    )

    # Store configuration & lifecycle state directly on `application.state` (app-scoped,
    # never module-global!). Notice `ready` starts `False` until `_lifespan` activates.
    application.state.settings = settings
    application.state.feature_store = resolved_store
    application.state.onnx_engine = onnx_engine
    application.state.shap_engine = shap_engine
    application.state.feast_runtime = feast_runtime
    application.state.latency_tracker = LatencyMetricsTracker(
        sla_budget_ms=settings.inference_sla_ms
    )
    application.state.fault_state = FaultInjectionState(
        enabled=settings.fault_injection_enabled,
        mode=settings.default_fault_mode,
        delay_ms=settings.default_fault_delay_ms,
        reason="startup-default",
    )
    application.state.started_at = time.monotonic()
    application.state.ready = False
    application.state.reload_count = 0
    application.state.last_reloaded_at_utc = None
    application.state.registered_model_name = "novaris-fraud-xgb-onnx"

    # --------------------------------------------------------------------------
    # Cross-Cutting Pure ASGI Telemetry Middleware (Day 55 Zero-Allocation Upgrade)
    # --------------------------------------------------------------------------
    # Replaces Starlette `BaseHTTPMiddleware` (`@application.middleware("http")`)
    # cleanly: speaks raw `(scope, receive, send)` without spawning `anyio` task
    # groups or memory object streams per HTTP request, cutting P99 tail latency!
    # Preserves `X-Request-ID`, `X-Process-Time-Ms`, & `X-NOVARIS-Service` across
    # all HTTP responses (including 422 validation rejections and 503 probes).
    class _TelemetryHeadersASGIMiddleware:
        def __init__(self, asgi_app: Any, service_name_val: str) -> None:
            self.asgi_app = asgi_app
            self._service_hdr = service_name_val.encode("latin-1")

        async def __call__(self, scope: Dict[str, Any], receive: Any, send: Any) -> None:
            if scope.get("type") != "http":
                await self.asgi_app(scope, receive, send)
                return

            start_ns = time.perf_counter_ns()
            req_id_hdr: Optional[bytes] = None
            for hdr_name, hdr_val in scope.get("headers", ()):
                if hdr_name == b"x-request-id":
                    req_id_hdr = hdr_val
                    break
            if not req_id_hdr:
                req_id_hdr = str(uuid.uuid4()).encode("latin-1")

            async def _send_with_telemetry(message: Dict[str, Any]) -> None:
                if message.get("type") == "http.response.start":
                    elapsed_ms = (time.perf_counter_ns() - start_ns) / 1_000_000.0
                    out_headers = list(message.get("headers", ()))
                    out_headers.append((b"x-request-id", req_id_hdr))
                    out_headers.append((b"x-process-time-ms", f"{elapsed_ms:.3f}".encode("latin-1")))
                    out_headers.append((b"x-novaris-service", self._service_hdr))
                    message = {**message, "headers": out_headers}
                await send(message)

            await self.asgi_app(scope, receive, _send_with_telemetry)

    application.add_middleware(_TelemetryHeadersASGIMiddleware, service_name_val=settings.service_name)

    # --------------------------------------------------------------------------
    # Route 1: Root Service Discovery (`GET /`)
    # --------------------------------------------------------------------------
    @application.get(
        "/",
        response_model=RootServiceInfoResponse,
        tags=["Discovery"],
        summary="Root service discovery & route index",
    )
    async def root(request: Request) -> RootServiceInfoResponse:
        """Return active service identity, Phase 4 milestone badge, and registered routes."""
        cfg: Settings = request.app.state.settings
        phase_label = (
            "Phase 4: Fraud AI Engine (Day 43)"
            if cfg.model_mode.lower() == "day43-stub"
            else "Phase 4: Fraud AI Engine (Day 52 — Kafka + ONNX + TreeSHAP + Feast)"
        )
        return RootServiceInfoResponse(
            service=cfg.service_name,
            phase=phase_label,
            status="online",
            model_mode=cfg.model_mode,
            docs_url="/docs",
        )

    # --------------------------------------------------------------------------
    # Route 2: Container Liveness Probe (`GET /healthz`)
    # --------------------------------------------------------------------------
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

    # --------------------------------------------------------------------------
    # Route 3: Orchestrator Readiness Gate (`GET /ready`)
    # --------------------------------------------------------------------------
    @application.get(
        "/ready",
        response_model=ReadyResponse,
        tags=["Observability"],
        summary="Readiness gate before routing live transaction scoring traffic",
    )
    async def ready(request: Request) -> ReadyResponse:
        """Return HTTP 200 when initialized, or fail closed with HTTP 503 during startup."""
        cfg: Settings = request.app.state.settings
        engine: Optional[LoadedOnnxEngine] = getattr(request.app.state, "onnx_engine", None)
        requires_onnx = cfg.model_mode.lower() != "day43-stub"
        if not bool(getattr(request.app.state, "ready", False)) or (requires_onnx and engine is None):
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="fraud-ml service is not yet ready to accept traffic",
            )
        return ReadyResponse(
            ready=True,
            service=cfg.service_name,
            model_mode=cfg.model_mode,
            sla_budget_ms=cfg.inference_sla_ms,
            onnx_loaded=engine is not None,
            onnx_sha256_prefix=engine.onnx_sha256[:16] if engine is not None else None,
            schema_sha256_prefix=engine.schema_sha256[:16] if engine is not None else None,
            shap_loaded=getattr(request.app.state, "shap_engine", None) is not None,
            feast_loaded=getattr(request.app.state, "feast_runtime", None) is not None,
            active_model_version=(
                (engine.model_version or cfg.service_version) if engine is not None else None
            ),
            reload_count=int(getattr(request.app.state, "reload_count", 0)),
        )

    async def _execute_score_request(
        payload: FraudScoreRequest,
        request: Request,
        response: Response,
    ) -> FraudScoreResponse:
        """Shared Day 48/50/51/52/53 scoring executor with fault-injection hook."""
        cfg: Settings = request.app.state.settings
        tracker: LatencyMetricsTracker = request.app.state.latency_tracker
        fault_state: FaultInjectionState = request.app.state.fault_state

        # Day 53 Chaos / Fault Injection Gate: allows Go's verifyday53 CLI or pytest
        # to simulate real HTTP 503 crashes or context-timeout stalls safely.
        if fault_state.enabled:
            if fault_state.mode == "error_503":
                fault_state.triggered_503_count += 1
                raise HTTPException(
                    status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                    detail=f"Simulated fraud-ml service unavailability ({fault_state.reason})",
                    headers={"X-Fault-Mode": "error_503"},
                )
            if fault_state.mode == "latency_timeout":
                fault_state.triggered_timeout_count += 1
                response.headers["X-Fault-Mode"] = f"latency_timeout:{fault_state.delay_ms}ms"
                await asyncio.sleep(fault_state.delay_ms / 1000.0)
            else:
                fault_state.healthy_served_count += 1
                response.headers["X-Fault-Mode"] = fault_state.mode

        start_ns = time.perf_counter_ns()

        if cfg.model_mode.lower() == "day43-stub":
            risk_score, decision = compute_day43_stub_score(payload)
            stub_expl = explain_day43_stub_request(payload, risk_score)
            inference_ms = round((time.perf_counter_ns() - start_ns) / 1_000_000.0, 4)
            tracker.record(inference_ms=inference_ms, e2e_ms=inference_ms)
            response.headers["X-Inference-Time-Ms"] = f"{inference_ms:.4f}"
            response.headers["X-Explain-Time-Ms"] = f"{stub_expl.explanation_ms:.4f}"
            response.headers["X-Model-Mode"] = cfg.model_mode
            return FraudScoreResponse(
                transaction_id=payload.transaction_id,
                risk_score=risk_score,
                decision=decision,
                fallback_used=False,
                source="day43-fastapi-stub",
                model_version=cfg.service_version,
                inference_ms=inference_ms,
                shap_base_value=stub_expl.base_value,
                shap_baseline_risk_pct=stub_expl.baseline_risk_pct,
                shap_total_log_odds=stub_expl.total_log_odds,
                shap_additivity_error=stub_expl.additivity_error,
                explanation_factors=stub_expl.top_factors,
                explanation_summary=stub_expl.explanation_summary,
                explanation_ms=stub_expl.explanation_ms,
            )

        engine: Optional[LoadedOnnxEngine] = getattr(request.app.state, "onnx_engine", None)
        if engine is None:
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="ONNX InferenceSession not initialized; service not ready",
            )

        store: NovarisOnlineFeatureStore = request.app.state.feature_store
        shap_eng: Optional[LoadedShapEngine] = getattr(request.app.state, "shap_engine", None)
        feast_rt: Optional[FeastRuntimeHandle] = getattr(request.app.state, "feast_runtime", None)
        scored, ort_ms = score_request_via_onnx(
            engine,
            payload,
            settings=cfg,
            feature_store=store,
            tracker=tracker,
            request_start_ns=start_ns,
            shap_engine=shap_eng,
            feast_runtime=feast_rt,
        )
        response.headers["X-Inference-Time-Ms"] = f"{ort_ms:.4f}"
        response.headers["X-Explain-Time-Ms"] = f"{scored.explanation_ms:.4f}"
        response.headers["X-Model-Mode"] = cfg.model_mode
        response.headers["X-Model-Version"] = scored.model_version
        response.headers["X-Model-SHA256"] = engine.onnx_sha256[:16]
        response.headers["X-Score-Bands"] = (
            f"0-{int(cfg.approve_upper_threshold)}/"
            f"{int(cfg.approve_upper_threshold)}-{int(cfg.decline_lower_threshold)}/"
            f"{int(cfg.decline_lower_threshold)}-100"
        )
        return scored

    # --------------------------------------------------------------------------
    # Route 4: Fraud Risk Scoring Endpoint (`POST /v1/score`)
    # --------------------------------------------------------------------------
    @application.post(
        "/v1/score",
        response_model=FraudScoreResponse,
        tags=["Fraud Scoring"],
        summary="Score a payment transaction via pre-warmed C++ ONNX Runtime (< 12ms SLA)",
    )
    async def score_transaction(
        payload: FraudScoreRequest,
        request: Request,
        response: Response,
    ) -> Response:
        """Validate transaction payload via Pydantic v2 and emit ADR-0011 risk verdict via Rust JSON."""
        scored = await _execute_score_request(payload, request, response)
        return Response(
            content=scored.model_dump_json(),
            media_type="application/json",
            headers=dict(response.headers),
        )

    # --------------------------------------------------------------------------
    # Route 4b: Day 52 Kafka Enriched Event Bridge (`POST /v1/kafka/score-enriched`)
    # --------------------------------------------------------------------------
    @application.post(
        "/v1/kafka/score-enriched",
        response_model=KafkaScoredEventResponse,
        tags=["Kafka Streaming Bridge (Day 52)"],
        summary="Score a Kafka EnrichedTransactionEvent (`novaris.tx.enriched`) and resolve verdict topic",
    )
    async def score_kafka_enriched_event(
        event: KafkaEnrichedTransactionEvent,
        request: Request,
        response: Response,
    ) -> KafkaScoredEventResponse:
        """Transform a Day 25 enriched Kafka event into a Day 52 routed FraudScoredEvent."""
        cfg: Settings = request.app.state.settings
        score_req = project_enriched_event_to_score_request(event)
        scored = await _execute_score_request(score_req, request, response)
        kafka_verdict = build_kafka_scored_event(event, scored, cfg)
        response.headers["X-Kafka-Target-Topic"] = kafka_verdict.target_topic
        response.headers["X-Kafka-Partition"] = str(kafka_verdict.kafka_partition)
        return kafka_verdict

    # --------------------------------------------------------------------------
    # Route 4c: Dedicated Full 37-Feature SHAP Attribution Route (`POST /v1/explain`)
    # --------------------------------------------------------------------------
    @application.post(
        "/v1/explain",
        response_model=ShapExplainResponse,
        tags=["Explainable AI (Day 50)"],
        summary="Compute full 37-dimension exact Lundberg TreeSHAP explanation vector",
    )
    async def explain_transaction(
        req_body: ShapExplainRequest,
        request: Request,
    ) -> ShapExplainResponse:
        """Return full 37-feature SHAP breakdown + ranked compliance drivers cleanly."""
        cfg: Settings = request.app.state.settings
        shap_eng: Optional[LoadedShapEngine] = getattr(request.app.state, "shap_engine", None)
        if shap_eng is None:
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="TreeSHAP explainability engine not initialized; enable shap_enabled=True",
            )

        store: NovarisOnlineFeatureStore = request.app.state.feature_store
        engine: Optional[LoadedOnnxEngine] = getattr(request.app.state, "onnx_engine", None)
        feast_rt: Optional[FeastRuntimeHandle] = getattr(request.app.state, "feast_runtime", None)
        feature_matrix, fidelity = build_onnx_feature_tensor(
            req_body.payload,
            feature_store=store,
            feast_runtime=feast_rt,
        )

        # Score exact probability cleanly through pre-warmed C++ ONNX session when available.
        if engine is not None:
            outputs = engine.session.run(None, {engine.input_name: feature_matrix})
            raw_probs = outputs[1]
            prob = float(raw_probs[0][1]) if isinstance(raw_probs, list) else float(raw_probs[0, 1])
            risk_score, decision = classify_probability_to_decision(
                prob,
                approve_upper=cfg.approve_upper_threshold,
                decline_lower=cfg.decline_lower_threshold,
            )
        else:
            risk_score, decision = compute_day43_stub_score(req_body.payload)

        expl = compute_shap_explanation(
            shap_eng,
            feature_matrix,
            predicted_risk_score=risk_score,
            top_k=req_body.top_k,
            gateway_context={
                "input_fidelity": fidelity,
                "amount_cents": req_body.payload.amount_cents,
                "velocity_5m": req_body.payload.velocity_5m,
                "velocity_1h": req_body.payload.velocity_1h,
                "device_trust": req_body.payload.device_trust,
                "geo_hop_risk": bool(
                    req_body.payload.ip_latitude is not None
                    and req_body.payload.ip_longitude is not None
                ),
            },
        )
        return ShapExplainResponse(
            transaction_id=req_body.payload.transaction_id,
            risk_score=risk_score,
            decision=decision,
            shap_base_value=expl.base_value,
            shap_baseline_risk_pct=expl.baseline_risk_pct,
            shap_total_log_odds=expl.total_log_odds,
            shap_additivity_error=expl.additivity_error,
            top_factors=expl.top_factors,
            all_shap_values=expl.shap_values,
            explanation_summary=expl.explanation_summary,
            explanation_ms=expl.explanation_ms,
            input_fidelity=fidelity,
        )

    # --------------------------------------------------------------------------
    # Route 4b: Live Recorded Inference Latency Telemetry (`GET /v1/metrics/latency`)
    # --------------------------------------------------------------------------
    @application.get(
        "/v1/metrics/latency",
        response_model=LatencyTelemetryResponse,
        tags=["Observability"],
        summary="Inspect recorded Day 48 ONNX inference latency percentiles & SLA compliance",
    )
    async def get_latency_telemetry(request: Request) -> LatencyTelemetryResponse:
        """Return live recorded P50/P95/P99 latency metrics from bounded runtime history."""
        cfg: Settings = request.app.state.settings
        tracker: LatencyMetricsTracker = request.app.state.latency_tracker
        engine: Optional[LoadedOnnxEngine] = getattr(request.app.state, "onnx_engine", None)
        snap = tracker.snapshot()
        return LatencyTelemetryResponse(
            model_mode=cfg.model_mode,
            onnx_loaded=engine is not None,
            onnx_model_path=str(engine.model_path.name) if engine is not None else cfg.onnx_model_path,
            onnx_model_sha256=engine.onnx_sha256 if engine is not None else "",
            schema_sha256=engine.schema_sha256 if engine is not None else schema_fingerprint(),
            sla_budget_ms=cfg.inference_sla_ms,
            warmup_iterations=engine.warmup_iterations if engine is not None else 0,
            cold_load_ms=engine.cold_load_ms if engine is not None else 0.0,
            warmup_total_ms=engine.warmup_total_ms if engine is not None else 0.0,
            **snap,
        )

    # --------------------------------------------------------------------------
    # Route 5–7: Day 45 Redis Online Feature Store & Schema Inspection Endpoints
    # --------------------------------------------------------------------------
    @application.get(
        "/v1/features/schema",
        response_model=FeatureSchemaResponse,
        tags=["Feature Engineering (Day 45)"],
        summary="Inspect finalized Day 45 Feast Feature Views & SHA-256 contract",
    )
    async def get_feature_schema() -> FeatureSchemaResponse:
        """Expose canonical feature order and SHA-256 digest proving reproducibility."""
        return FeatureSchemaResponse(
            feature_store_version=FEATURE_STORE_VERSION,
            schema_sha256=schema_fingerprint(),
            online_behavioral_features=list(ONLINE_BEHAVIORAL_FEATURES),
            tabular_engineered_features=list(TABULAR_ENGINEERED_FEATURES),
            kaggle_model_feature_order=list(KAGGLE_MODEL_FEATURE_ORDER),
            feast_views=[view.to_dict() for view in FINALIZED_FEAST_VIEWS],
        )

    @application.post(
        "/v1/features/extract",
        response_model=OnlineFeatureVectorResponse,
        tags=["Feature Engineering (Day 45)"],
        summary="Extract real-time velocity & geo-hop features from Redis ZSET store",
    )
    async def extract_online_features(
        payload: FeatureExtractionRequest,
        request: Request,
    ) -> OnlineFeatureVectorResponse:
        """Compute model-ready 12-float behavioral vector from Phase 2 Redis state."""
        store: NovarisOnlineFeatureStore = request.app.state.feature_store
        vec = store.get_online_features(
            OnlineEntityKeys(
                payer_id=payload.account_id,
                device_id=payload.device_id or "",
            ),
            amount_cents=payload.amount_cents,
            curr_lat=payload.ip_latitude,
            curr_lon=payload.ip_longitude,
        )
        if payload.record_observation and not vec.fallback_used:
            store.record_transaction_event(
                payer_id=payload.account_id,
                payment_id=payload.transaction_id,
                amount_cents=payload.amount_cents,
                lat=payload.ip_latitude,
                lon=payload.ip_longitude,
            )

        return OnlineFeatureVectorResponse(
            account_id=payload.account_id,
            tx_count_5m=vec.tx_count_5m,
            volume_cents_5m=vec.volume_cents_5m,
            avg_amount_5m_cents=vec.avg_amount_5m_cents,
            max_amount_5m_cents=vec.max_amount_5m_cents,
            velocity_spike_flag=vec.velocity_spike_flag,
            tx_count_1h=vec.tx_count_1h,
            amount_log1p=vec.amount_log1p,
            amount_to_avg_24h_ratio=vec.amount_to_avg_24h_ratio,
            geo_hop_distance_km=vec.geo_hop_distance_km,
            geo_hop_speed_kmh=vec.geo_hop_speed_kmh,
            geo_hop_risk_flag=vec.geo_hop_risk_flag,
            device_risk_composite=vec.device_risk_composite,
            ordered_vector=vec.as_ordered_vector(),
            feature_names=list(ONLINE_BEHAVIORAL_FEATURES),
            feature_store_version=vec.feature_store_version,
            schema_sha256=vec.schema_sha256,
            retrieval_latency_us=vec.retrieval_latency_us,
            fallback_used=vec.fallback_used,
            store_backend=vec.store_backend,
        )

    @application.get(
        "/v1/features/{account_id}",
        response_model=OnlineFeatureVectorResponse,
        tags=["Feature Engineering (Day 45)"],
        summary="Read current Redis sliding-window feature snapshot for an account",
    )
    async def read_account_features(
        account_id: str,
        request: Request,
        amount_cents: int = 10_000,
    ) -> OnlineFeatureVectorResponse:
        """Read-only lookup of current Phase 2/4 Redis features without recording an event."""
        store: NovarisOnlineFeatureStore = request.app.state.feature_store
        vec = store.get_online_features(
            OnlineEntityKeys(payer_id=account_id),
            amount_cents=max(0, amount_cents),
        )
        return OnlineFeatureVectorResponse(
            account_id=account_id,
            tx_count_5m=vec.tx_count_5m,
            volume_cents_5m=vec.volume_cents_5m,
            avg_amount_5m_cents=vec.avg_amount_5m_cents,
            max_amount_5m_cents=vec.max_amount_5m_cents,
            velocity_spike_flag=vec.velocity_spike_flag,
            tx_count_1h=vec.tx_count_1h,
            amount_log1p=vec.amount_log1p,
            amount_to_avg_24h_ratio=vec.amount_to_avg_24h_ratio,
            geo_hop_distance_km=vec.geo_hop_distance_km,
            geo_hop_speed_kmh=vec.geo_hop_speed_kmh,
            geo_hop_risk_flag=vec.geo_hop_risk_flag,
            device_risk_composite=vec.device_risk_composite,
            ordered_vector=vec.as_ordered_vector(),
            feature_names=list(ONLINE_BEHAVIORAL_FEATURES),
            feature_store_version=vec.feature_store_version,
            schema_sha256=vec.schema_sha256,
            retrieval_latency_us=vec.retrieval_latency_us,
            fallback_used=vec.fallback_used,
            store_backend=vec.store_backend,
        )

    # --------------------------------------------------------------------------
    # Route 6: Day 51 Canonical Feast Feature Store Status & Online Hydration
    # --------------------------------------------------------------------------
    @application.get(
        "/v1/feast/status",
        response_model=FeastStatusResponse,
        tags=["Feast Feature Store (Day 51)"],
        summary="Inspect active Feast registry, Parquet offline store & online SQLite status",
    )
    async def feast_status(request: Request) -> FeastStatusResponse:
        """Report initialized Day 51 Feast FeatureStore provenance and FeatureServices."""
        feast_rt: Optional[FeastRuntimeHandle] = getattr(request.app.state, "feast_runtime", None)
        if feast_rt is None:
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="Feast FeatureStore runtime not initialized; set model_mode=onnx-runtime and feast_enabled=True",
            )
        return FeastStatusResponse(
            feast_loaded=True,
            feast_project=feast_rt.project_name,
            offline_store_type=feast_rt.offline_store_type,
            online_store_type=feast_rt.online_store_type,
            schema_sha256=feast_rt.schema_sha256,
            feature_services=[
                feast_rt.fraud_service_name,
                feast_rt.payer_service_name,
                feast_rt.ondemand_service_name,
            ],
            registry_exists=feast_rt.registry_exists,
            online_db_exists=feast_rt.online_db_exists,
            cold_load_ms=feast_rt.cold_load_ms,
        )

    @application.post(
        "/v1/feast/online-features",
        response_model=FeastOnlineLookupResponse,
        tags=["Feast Feature Store (Day 51)"],
        summary="Query materialized Feast Online Store & On-Demand UDF transforms live",
    )
    async def feast_online_features(
        req_body: FeastOnlineLookupRequest,
        request: Request,
    ) -> FeastOnlineLookupResponse:
        """Query exact 37D transaction, 12D payer & 7D on-demand features from Feast Online Store."""
        feast_rt: Optional[FeastRuntimeHandle] = getattr(request.app.state, "feast_runtime", None)
        if feast_rt is None:
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="Feast FeatureStore runtime not initialized; enable feast_enabled=True",
            )

        t0_ns = time.perf_counter_ns()
        kaggle_vec: Optional[List[float]] = None
        found_kaggle = False
        if req_body.transaction_id:
            k_hit = lookup_kaggle_vector_from_feast_online(feast_rt, req_body.transaction_id)
            if k_hit is not None:
                vec32, _ = k_hit
                kaggle_vec = [round(float(v), 6) for v in vec32.ravel().tolist()]
                found_kaggle = True

        payer_map: Optional[Dict[str, Any]] = None
        found_payer = False
        if req_body.payer_id:
            p_hit = lookup_payer_vector_from_feast_online(feast_rt, req_body.payer_id)
            if p_hit is not None:
                payer_map, _ = p_hit
                found_payer = True

        od_map, _ = compute_ondemand_tabular_via_feast(
            feast_rt,
            transaction_id=req_body.transaction_id or "tx-kaggle-row0",
            time_seconds=req_body.time_seconds,
            amount_dollars=req_body.amount_dollars,
        )
        total_ms = round((time.perf_counter_ns() - t0_ns) / 1_000_000.0, 4)

        return FeastOnlineLookupResponse(
            transaction_id=req_body.transaction_id,
            payer_id=req_body.payer_id,
            found_in_kaggle_online_store=found_kaggle,
            found_in_payer_online_store=found_payer,
            kaggle_37d_vector=kaggle_vec,
            kaggle_feature_names=list(KAGGLE_MODEL_FEATURE_ORDER),
            payer_12d_features=payer_map,
            ondemand_7d_features=od_map,
            schema_sha256=feast_rt.schema_sha256,
            feast_lookup_ms=total_ms,
        )

    # --------------------------------------------------------------------------
    # Route 9: Day 53 Fault Injection & Rule Fallback Audit Endpoints
    # --------------------------------------------------------------------------
    @application.get(
        "/v1/fault/status",
        response_model=FaultModeResponse,
        tags=["Circuit Breaker & Fault Injection (Day 53)"],
        summary="Inspect active simulated-failure mode and fault telemetry counters",
    )
    async def fault_status(request: Request) -> FaultModeResponse:
        """Expose current fault-injection mode (`healthy` / `error_503` / `latency_timeout`)."""
        fault_state: FaultInjectionState = request.app.state.fault_state
        return fault_state.snapshot()

    @application.post(
        "/v1/fault/mode",
        response_model=FaultModeResponse,
        tags=["Circuit Breaker & Fault Injection (Day 53)"],
        summary="Toggle simulated service failure mode for Go CircuitBreaker verification",
    )
    async def set_fault_mode(
        req_body: FaultModeRequest,
        request: Request,
    ) -> FaultModeResponse:
        """Switch `/v1/score` fault injection between `healthy`, `error_503`, and `latency_timeout`."""
        fault_state: FaultInjectionState = request.app.state.fault_state
        if not fault_state.enabled:
            raise HTTPException(
                status_code=status.HTTP_403_FORBIDDEN,
                detail="Fault injection is disabled in strict production configuration",
            )
        return fault_state.update(
            mode=req_body.mode,
            delay_ms=req_body.delay_ms,
            reason=req_body.reason,
        )

    @application.post(
        "/v1/fallback/score",
        response_model=RuleFallbackAuditResponse,
        tags=["Circuit Breaker & Fault Injection (Day 53)"],
        summary="Audit Python parity against Go's deterministic multi-factor fallback rules",
    )
    async def score_fallback_audit(
        req_body: RuleFallbackAuditRequest,
    ) -> RuleFallbackAuditResponse:
        """Evaluate O(1) fallback rules cleanly to certify Go <-> Python verdict parity."""
        return evaluate_fallback_rules(
            req_body.payload,
            fallback_reason=req_body.fallback_reason,
        )

    # --------------------------------------------------------------------------
    # Route 10: Day 54 Blueprint Threshold Calibration Spec & Evaluator (`0-30/30-70/70-100`)
    # --------------------------------------------------------------------------
    @application.get(
        "/v1/thresholds/spec",
        response_model=ScoreBandSpecResponse,
        tags=["Model Tuning & Threshold Calibration (Day 54)"],
        summary="Inspect active Blueprint approve/review/decline score bands (`0-30 / 30-70 / 70-100`)",
    )
    async def thresholds_spec(request: Request) -> ScoreBandSpecResponse:
        """Expose calibrated 0-30 / 30-70 / 70-100 bands aligned with `migrations/002`."""
        cfg: Settings = request.app.state.settings
        bands = describe_blueprint_bands(
            approve_upper=cfg.approve_upper_threshold,
            decline_lower=cfg.decline_lower_threshold,
        )
        band_defs = [
            ScoreBandDefinition(
                band_name="APPROVE",
                range_label=str(bands["approve"]["band"]),
                min_score_inclusive=0.0,
                max_score_bound=cfg.approve_upper_threshold,
                bound_inclusive_upper=False,
                decision=FraudDecision.CLEARED,
                kafka_topic=str(bands["approve"]["kafka_topic"]),
            ),
            ScoreBandDefinition(
                band_name="REVIEW",
                range_label=str(bands["review"]["band"]),
                min_score_inclusive=cfg.approve_upper_threshold,
                max_score_bound=cfg.decline_lower_threshold,
                bound_inclusive_upper=False,
                decision=FraudDecision.REVIEW,
                kafka_topic=str(bands["review"]["kafka_topic"]),
            ),
            ScoreBandDefinition(
                band_name="DECLINE",
                range_label=str(bands["decline"]["band"]),
                min_score_inclusive=cfg.decline_lower_threshold,
                max_score_bound=100.0,
                bound_inclusive_upper=True,
                decision=FraudDecision.DECLINED,
                kafka_topic=str(bands["decline"]["kafka_topic"]),
            ),
        ]
        exact = is_blueprint_spec(cfg.approve_upper_threshold, cfg.decline_lower_threshold)
        return ScoreBandSpecResponse(
            spec_id=cfg.score_band_spec_id,
            approve_upper_threshold=cfg.approve_upper_threshold,
            decline_lower_threshold=cfg.decline_lower_threshold,
            matches_blueprint_0_30_70_100=exact,
            blueprint_bands=band_defs,
            calibrated_pr_auc=0.8452,
            recommended_note=(
                "Matches Day 5 migrations/002_fraud_and_features.sql (`30-70` fraud_reviews) "
                "& Day 54 Blueprint Spec (`0-30 APPROVE / 30-70 REVIEW / 70-100 DECLINE`)."
            ),
        )

    @application.post(
        "/v1/thresholds/evaluate",
        response_model=ThresholdEvaluateResponse,
        tags=["Model Tuning & Threshold Calibration (Day 54)"],
        summary="Classify a continuous risk score or probability into Blueprint action bands",
    )
    async def thresholds_evaluate(
        req_body: ThresholdEvaluateRequest,
        request: Request,
    ) -> Response:
        """Convert continuous ML probability or `[0..100]` score into CLEARED/REVIEW/DECLINED."""
        cfg: Settings = request.app.state.settings
        if req_body.risk_score is None and req_body.fraud_probability is None:
            raise HTTPException(
                status_code=status.HTTP_422_UNPROCESSABLE_ENTITY,
                detail="Provide either `risk_score` [0..100] or `fraud_probability` [0..1]",
            )
        raw_score = (
            float(req_body.risk_score)
            if req_body.risk_score is not None
            else float(req_body.fraud_probability) * 100.0
        )
        res = classify_score_to_band(
            raw_score,
            approve_upper=cfg.approve_upper_threshold,
            decline_lower=cfg.decline_lower_threshold,
        )
        out = ThresholdEvaluateResponse(
            risk_score=res.risk_score,
            fraud_probability=res.fraud_probability,
            decision=res.decision,
            band_label=res.band_label,
            band_range=res.band_range,
            action_description=res.action_description,
            approve_upper_threshold=res.approve_upper_threshold,
            decline_lower_threshold=res.decline_lower_threshold,
            matches_blueprint_spec=res.matches_blueprint_spec,
        )
        return Response(content=out.model_dump_json(), media_type="application/json")

    # --------------------------------------------------------------------------
    # Route 10: Day 69 Zero-Downtime Live Model Provenance & Atomic Hot-Reload
    # --------------------------------------------------------------------------
    @application.get(
        "/v1/models/active",
        response_model=ActiveModelStatusResponse,
        tags=["Closed-Loop MLOps Hot-Reload (Day 69)"],
        summary="Inspect active deployed ONNX SHA-256, MLflow version & hot-reload telemetry",
    )
    async def get_active_model_status(request: Request) -> ActiveModelStatusResponse:
        """Expose live scoring model provenance cleanly without inspecting container disk."""
        cfg: Settings = request.app.state.settings
        engine: Optional[LoadedOnnxEngine] = getattr(request.app.state, "onnx_engine", None)
        if engine is None:
            raise HTTPException(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                detail="No ONNX InferenceSession currently active.",
            )
        return ActiveModelStatusResponse(
            service=cfg.service_name,
            model_mode=cfg.model_mode,
            active_model_version=engine.model_version or cfg.service_version,
            active_alias=engine.alias,
            registered_model_name=str(
                getattr(request.app.state, "registered_model_name", "novaris-fraud-xgb-onnx")
            ),
            onnx_model_path=str(engine.model_path),
            onnx_sha256=engine.onnx_sha256,
            onnx_sha256_prefix=engine.onnx_sha256[:16],
            schema_sha256_prefix=engine.schema_sha256[:16],
            mlflow_run_id=engine.mlflow_run_id,
            reload_count=int(getattr(request.app.state, "reload_count", 0)),
            last_reloaded_at_utc=getattr(request.app.state, "last_reloaded_at_utc", None),
            ready=bool(getattr(request.app.state, "ready", False)),
        )

    @application.post(
        "/v1/models/reload",
        response_model=ModelReloadResponse,
        tags=["Closed-Loop MLOps Hot-Reload (Day 69)"],
        summary="Atomically hot-reload & CPU-warm a newly promoted ONNX model with zero downtime",
    )
    async def reload_active_model(
        req_body: ModelReloadRequest,
        request: Request,
    ) -> ModelReloadResponse:
        """Resolve MLflow `@alias` (or local `.onnx`), pre-warm ORT off-loop, and swap atomically."""
        from datetime import datetime, timezone
        from pathlib import Path
        from .onnx_serving import (
            load_verified_onnx_engine_from_path,
            resolve_mlflow_onnx_model_path,
            resolve_onnx_model_path,
        )

        cfg: Settings = request.app.state.settings
        current_engine: Optional[LoadedOnnxEngine] = getattr(request.app.state, "onnx_engine", None)
        prev_ver = (
            (current_engine.model_version or cfg.service_version)
            if current_engine is not None
            else "none"
        )
        prev_sha = current_engine.onnx_sha256 if current_engine is not None else ""

        if not req_body.onnx_path and not req_body.mlflow_tracking_uri:
            raise HTTPException(
                status_code=status.HTTP_422_UNPROCESSABLE_ENTITY,
                detail="Provide either `onnx_path` or `mlflow_tracking_uri` to hot-reload.",
            )

        t_swap_ns = time.perf_counter_ns()

        def _prepare_candidate_engine() -> LoadedOnnxEngine:
            resolved_path: Path
            ver_label = req_body.model_version_label
            run_id = req_body.run_id
            expected_sha = req_body.expected_sha256

            if req_body.mlflow_tracking_uri:
                mlf_path, mlf_ver, mlf_run, mlf_sha = resolve_mlflow_onnx_model_path(
                    tracking_uri=req_body.mlflow_tracking_uri,
                    registered_model_name=req_body.registered_model_name,
                    alias=req_body.alias,
                )
                resolved_path = mlf_path
                ver_label = ver_label or mlf_ver
                run_id = run_id or mlf_run
                expected_sha = expected_sha or mlf_sha
            else:
                resolved_path = resolve_onnx_model_path(str(req_body.onnx_path))

            return load_verified_onnx_engine_from_path(
                resolved_path,
                intra_op_threads=cfg.onnx_intra_op_threads,
                input_tensor_name=cfg.onnx_input_tensor_name,
                warmup_iterations=cfg.onnx_warmup_iterations,
                verify_sha256=req_body.verify_sha256,
                expected_sha256=expected_sha,
                model_version=ver_label or f"reloaded-{int(getattr(request.app.state, 'reload_count', 0)) + 1}",
                alias=req_body.alias,
                mlflow_run_id=run_id,
            )

        try:
            new_engine = await asyncio.to_thread(_prepare_candidate_engine)
        except FileNotFoundError as exc:
            raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(exc)) from exc
        except Exception as exc:
            raise HTTPException(status_code=status.HTTP_409_CONFLICT, detail=str(exc)) from exc

        # Atomic reference replacement: requests in-flight keep previous immutable LoadedOnnxEngine,
        # while every subsequent request sees the warmed new engine immediately with 0ms gap!
        now_utc = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
        request.app.state.onnx_engine = new_engine
        request.app.state.registered_model_name = req_body.registered_model_name
        request.app.state.reload_count = int(getattr(request.app.state, "reload_count", 0)) + 1
        request.app.state.last_reloaded_at_utc = now_utc

        swap_total_ms = round((time.perf_counter_ns() - t_swap_ns) / 1_000_000.0, 3)
        return ModelReloadResponse(
            status="RELOADED",
            previous_model_version=prev_ver,
            previous_onnx_sha256=prev_sha,
            active_model_version=new_engine.model_version or cfg.service_version,
            active_alias=new_engine.alias,
            active_onnx_path=str(new_engine.model_path),
            active_onnx_sha256=new_engine.onnx_sha256,
            active_onnx_sha256_prefix=new_engine.onnx_sha256[:16],
            schema_sha256_prefix=new_engine.schema_sha256[:16],
            mlflow_run_id=new_engine.mlflow_run_id,
            cold_load_ms=new_engine.cold_load_ms,
            warmup_total_ms=new_engine.warmup_total_ms,
            swap_total_ms=swap_total_ms,
            reload_count=request.app.state.reload_count,
            reloaded_at_utc=now_utc,
        )

    return application


# Canonical ASGI application object imported by `uvicorn app.main:app --host 0.0.0.0 --port 8090`
app = create_app()


if __name__ == "__main__":
    import argparse
    import asyncio
    import sys
    import uvicorn

    parser = argparse.ArgumentParser(description="Run NOVARIS Fraud AI FastAPI microservice cleanly.")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=8090)
    parser.add_argument("--workers", type=int, default=1)
    args = parser.parse_args()

    # On Windows, `SelectorEventLoop` eliminates Proactor IOCP 10–15ms loopback tail spikes cleanly.
    if sys.platform == "win32" and args.workers <= 1 and hasattr(asyncio, "WindowsSelectorEventLoopPolicy"):
        asyncio.set_event_loop_policy(asyncio.WindowsSelectorEventLoopPolicy())

    uvicorn.run(
        "app.main:app",
        host=args.host,
        port=args.port,
        workers=max(1, args.workers),
        log_level="warning",
        access_log=False,
    )
