# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/app/schemas.py
# PURPOSE: Pydantic v2 API Request/Response Contracts (Go Gateway Parity)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & FINTECH SCHEMA DESIGN PRIMER FOR BEGINNERS:
#
# 1. WHAT IS PYDANTIC VALIDATION IN FASTAPI?
#    In Go (`services/gateway`), incoming JSON bytes are unmarshaled strictly into
#    typed structs (`FraudScoreRequest`). In plain Python without validation, a
#    caller could send `"amount_cents": "not-a-number"` or `-500` and crash deep
#    inside NumPy/ONNX feature arrays!
#    Pydantic v2 (`pydantic-core` written in Rust) enforces types, integer bounds,
#    non-empty string invariants, and enums BEFORE your route function even runs —
#    returning an automatic HTTP `422 Unprocessable Entity` diagnostic payload on
#    invalid inputs AND generating OpenAPI 3.1 Swagger docs at `/docs` for free!
#
# 2. CONTRACT PARITY WITH PHASE 3 CIRCUIT BREAKER (`internal/resilience`):
#    Notice every JSON key (`transaction_id`, `account_id`, `amount_cents`,
#    `velocity_5m`, `velocity_1h`, `device_trust`, `risk_score`, `decision`) matches
#    `services/gateway/internal/resilience/fraud_scorer.go` character-for-character
#    so Day 50's Go-to-Python HTTP bridge integrates with zero translation glue!
# ==============================================================================

from enum import Enum
from typing import List, Optional
from pydantic import BaseModel, ConfigDict, Field, field_validator


class FraudDecision(str, Enum):
    """Canonical NOVARIS risk triage outcomes aligned with ADR-0011 & Go `FraudDecision`."""

    CLEARED = "CLEARED"    # Risk score < 70  -> proceed through streaming/ledger
    REVIEW = "REVIEW"      # Risk score 70..89 -> quarantine in `fraud_reviews` for human compliance
    DECLINED = "DECLINED"  # Risk score >= 90 -> block transfer immediately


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
    """Liveness response (`GET /healthz`) proving the Python ASGI event loop responds."""

    status: str = Field(..., examples=["ok"])
    service: str = Field(..., examples=["novaris-fraud-ml"])
    version: str = Field(..., examples=["0.1.0-day43"])
    environment: str = Field(..., examples=["development"])
    uptime_seconds: float = Field(..., ge=0.0, examples=[12.34])


class ReadyResponse(BaseModel):
    """Readiness response (`GET /ready`) signaling orchestration load balancers."""

    ready: bool = Field(..., examples=[True])
    service: str = Field(..., examples=["novaris-fraud-ml"])
    model_mode: str = Field(..., examples=["day43-stub"])
    sla_budget_ms: float = Field(..., gt=0.0, examples=[12.0])


class FraudScoreRequest(BaseModel):
    """Incoming transaction + online velocity context submitted for fraud scoring."""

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
        gt=0,
        description="Monetary payment amount in integer cents (strictly positive; never float dollars).",
        examples=[15000],
    )
    velocity_5m: int = Field(
        default=0,
        ge=0,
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
        """Reject whitespace-only identifiers after stripping."""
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
