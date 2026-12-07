# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/app/schemas.py
# PURPOSE: Pydantic v2 API Request/Response Contracts (Go Gateway Parity)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & FINTECH SCHEMA DESIGN PRIMER FOR BEGINNERS:
#
# 1. WHAT IS A DATA CONTRACT (AND WHY PYDANTIC v2 REPLACES AD-HOC DICTS)?
#    In Go (`services/gateway/internal/resilience/fraud_scorer.go`), JSON payloads
#    entering or leaving the service MUST pass through strongly-typed structs:
#       type FraudScoreRequest struct { ... }
#       type FraudScoreResponse struct { ... }
#    Classic Python tutorials often accept raw `dict` arguments (`data["amount"]`),
#    which creates catastrophic silent bugs in payment systems:
#      - Missing keys raise `KeyError` (`500 Internal Server Error`).
#      - A bug sending `"amount_cents": -100` (negative refund attack!) or `"100.50"`
#        quietly passes into NumPy/ONNX feature arrays and yields corrupted risk scores.
#    **Pydantic v2** runs compiled Rust kernels (`pydantic-core`) at the ASGI border
#    BEFORE our Python handler executes:
#      - Invalid types or violated business bounds (`gt=0`, `min_length=1`, `le=100.0`)
#        immediately abort with structured **`HTTP 422 Unprocessable Entity`**.
#      - Valid payloads convert cleanly into IDE-autocompleted attribute objects!
#      - FastAPI reads these exact docstrings, bounds, and `examples` to publish live
#        **OpenAPI 3.1 + Swagger UI (`/docs`)** automatically!
#
# 2. CONTRACT PARITY WITH PHASE 3 CIRCUIT BREAKER (`internal/resilience`):
#    Every JSON field name (`transaction_id`, `account_id`, `amount_cents`,
#    `velocity_5m`, `velocity_1h`, `device_trust`, `risk_score`, `decision`,
#    `fallback_used`, `source`) mirrors Go's `fraud_scorer.go` character-for-character
#    so Day 50's Go-to-Python HTTP client plugs straight in with zero translation!
# ==============================================================================

from enum import Enum
from typing import List, Optional
from pydantic import BaseModel, ConfigDict, Field, field_validator


class FraudDecision(str, Enum):
    """Canonical NOVARIS risk triage outcomes aligned with ADR-0011 & Go `FraudDecision`.

    Inheriting from BOTH `str` and `Enum` ensures:
      1. FastAPI serializes `FraudDecision.CLEARED` cleanly as `"CLEARED"` in JSON.
      2. Python comparisons like `decision == "CLEARED"` work seamlessly without `.value` noise.
      3. Only these three exact string constants can ever be emitted on the wire.
    """

    CLEARED = "CLEARED"    # Risk score < 70   -> allow payment into Kafka/Ledger settlement
    REVIEW = "REVIEW"      # Risk score 70..89 -> quarantine into `fraud_reviews` compliance queue
    DECLINED = "DECLINED"  # Risk score >= 90  -> block payment immediately (`tx.declined`)


class RootServiceInfoResponse(BaseModel):
    """Discovery payload returned by `GET /` confirming the FastAPI service is live."""

    service: str = Field(..., examples=["novaris-fraud-ml"])
    phase: str = Field(..., examples=["Phase 4: Fraud AI Engine (Day 43)"])
    status: str = Field(..., examples=["online"])
    model_mode: str = Field(..., examples=["day43-stub"])
    docs_url: str = Field(..., examples=["/docs"])
    routes: List[str] = Field(
        default_factory=lambda: ["/", "/healthz", "/ready", "/v1/score", "/docs"]
    )


class HealthResponse(BaseModel):
    """Liveness response (`GET /healthz`) proving the Python ASGI event loop responds.

    Docker HEALTHCHECK and Kubernetes `livenessProbe` poll this route periodically;
    if it hangs or stops answering HTTP 200, the orchestrator restarts the container.
    """

    status: str = Field(..., examples=["ok"])
    service: str = Field(..., examples=["novaris-fraud-ml"])
    version: str = Field(..., examples=["0.1.0-day43"])
    environment: str = Field(..., examples=["development"])
    uptime_seconds: float = Field(..., ge=0.0, examples=[12.34])


class ReadyResponse(BaseModel):
    """Readiness response (`GET /ready`) signaling orchestration load balancers.

    Unlike `/healthz` (always true while alive), `/ready` fails closed (`503`)
    during startup model loading (`_lifespan`) or shutdown drain — protecting callers
    from hitting an uninitialized `.onnx` inference session!
    """

    ready: bool = Field(..., examples=[True])
    service: str = Field(..., examples=["novaris-fraud-ml"])
    model_mode: str = Field(..., examples=["day43-stub"])
    sla_budget_ms: float = Field(..., gt=0.0, examples=[12.0])


class FraudScoreRequest(BaseModel):
    """Incoming transaction + online velocity context submitted for fraud scoring.

    FinTech Invariant Notice:
      - Monetary values ALWAYS arrive as integer cents (`amount_cents: int > 0`),
        never binary floating-point dollars (`float`), eliminating IEEE-754 drift.
      - `velocity_5m` and `velocity_1h` carry pre-hydrated counts from Phase 2's
        Redis Sorted Set (`ZSET`) tracker so ML scoring never queries SQL on the hot path!
    """

    # Automatically trim accidental leading/trailing whitespace on every string input
    model_config = ConfigDict(str_strip_whitespace=True)

    transaction_id: str = Field(
        ...,
        min_length=1,
        max_length=128,
        description="Unique NOVARIS transaction identifier (UUID or deterministic test ID).",
        examples=["tx-day43-0001"],
    )
    account_id: str = Field(
        ...,
        min_length=1,
        max_length=128,
        description="Payer account UUID partitioned consistently across Kafka & Redis.",
        examples=["c0000000-0000-0000-0000-000000000001"],
    )
    amount_cents: int = Field(
        ...,
        gt=0,  # Strictly > 0: rejects zero ($0.00) and negative transfer exploits (`HTTP 422`)
        description="Monetary payment amount in integer cents (strictly positive; never float dollars).",
        examples=[15000],
    )
    velocity_5m: int = Field(
        default=0,
        ge=0,  # Counts cannot be negative (`ge=0`)
        description="Sliding 5-minute transaction count hydrated from Phase 2 Redis ZSET counters.",
        examples=[2],
    )
    velocity_1h: int = Field(
        default=0,
        ge=0,
        description="Sliding 1-hour transaction count hydrated from Phase 2 Redis ZSET counters.",
        examples=[5],
    )
    device_trust: Optional[str] = Field(
        default="trusted",
        max_length=64,
        description="Optional perimeter device fingerprint trust classification.",
        examples=["trusted"],
    )

    @field_validator("transaction_id", "account_id")
    @classmethod
    def must_not_be_blank(cls, value: str) -> str:
        """Defense-in-depth guard rejecting whitespace-only identifiers after stripping."""
        if not value:
            raise ValueError("identifier must not be empty or blank whitespace")
        return value


class FraudScoreResponse(BaseModel):
    """Structured fraud verdict returned by `POST /v1/score` (`< 12ms` Day 56 target)."""

    transaction_id: str = Field(..., examples=["tx-day43-0001"])
    risk_score: float = Field(
        ...,
        ge=0.0,
        le=100.0,
        description="Normalized fraud probability score scaled 0.0 (safe) to 100.0 (certain fraud).",
        examples=[8.5],
    )
    decision: FraudDecision = Field(
        ...,
        description="Final triage action: `CLEARED` (<70), `REVIEW` (70..89), or `DECLINED` (>=90).",
        examples=[FraudDecision.CLEARED],
    )
    fallback_used: bool = Field(
        default=False,
        description="True when degraded heuristic rules answered instead of primary ML runtime.",
    )
    source: str = Field(
        ...,
        description="Scoring engine provenance (`day43-fastapi-stub` today -> `ml-onnx-model` Day 48+).",
        examples=["day43-fastapi-stub"],
    )
    model_version: str = Field(..., examples=["0.1.0-day43"])
    inference_ms: float = Field(
        ...,
        ge=0.0,
        description="Server-side scoring compute latency in milliseconds.",
        examples=[0.21],
    )
