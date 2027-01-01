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
import math
from typing import Any, Dict, List, Literal, Optional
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
    model_mode: str = Field(..., examples=["onnx-runtime"])
    docs_url: str = Field(..., examples=["/docs"])
    routes: List[str] = Field(
        default_factory=lambda: [
            "/",
            "/healthz",
            "/ready",
            "/v1/score",
            "/v1/explain",
            "/v1/metrics/latency",
            "/v1/features/schema",
            "/v1/features/extract",
            "/v1/features/{account_id}",
            "/v1/feast/status",
            "/v1/feast/online-features",
            "/v1/models/active",
            "/v1/models/reload",
            "/docs",
        ]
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
    model_mode: str = Field(..., examples=["onnx-runtime"])
    sla_budget_ms: float = Field(..., gt=0.0, examples=[12.0])
    # Day 48 optional readiness provenance confirming `.onnx` weights loaded cleanly
    onnx_loaded: bool = Field(default=False, examples=[True])
    onnx_sha256_prefix: Optional[str] = Field(default=None, examples=["fde725299700db6f"])
    schema_sha256_prefix: Optional[str] = Field(default=None, examples=["e4daf4861c024f1d"])
    # Day 50 readiness flag confirming exact TreeSHAP engine compiled & warmed cleanly
    shap_loaded: bool = Field(default=False, examples=[True])
    # Day 51 readiness flag confirming Feast Registry & Online Store are wired cleanly
    feast_loaded: bool = Field(default=False, examples=[True])
    # Day 69 hot-reload provenance confirming active version + zero-downtime swap counter
    active_model_version: Optional[str] = Field(default=None, examples=["0.2.2-day50"])
    reload_count: int = Field(default=0, examples=[0])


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
    device_id: Optional[str] = Field(
        default=None,
        max_length=128,
        description="Optional client device identifier (`entity:device:<id>`) for Day 45 enrichment.",
    )
    ip_latitude: Optional[float] = Field(
        default=None,
        ge=-90.0,
        le=90.0,
        description="Optional WGS-84 latitude for Day 45 impossible-travel geo-hop calculation.",
    )
    ip_longitude: Optional[float] = Field(
        default=None,
        ge=-180.0,
        le=180.0,
        description="Optional WGS-84 longitude for Day 45 impossible-travel geo-hop calculation.",
    )
    time_seconds: float = Field(
        default=43200.0,
        ge=0.0,
        description="Transaction elapsed clock offset in seconds used for cyclical night/hour features.",
    )
    features: Optional[List[float]] = Field(
        default=None,
        min_length=37,
        max_length=37,
        description=(
            "Optional pre-assembled 37-float tensor matching `KAGGLE_MODEL_FEATURE_ORDER` "
            "(bypasses telemetry projection to score exact offline/online parity vectors)."
        ),
    )
    raw_tabular: Optional[Dict[str, float]] = Field(
        default=None,
        description=(
            "Optional raw Kaggle/Feast dictionary containing `Time`, `V1..V28`, and `Amount`; "
            "server executes Day 45 `engineer_tabular_feature_row()` cleanly before ONNX."
        ),
    )
    use_feast_online: bool = Field(
        default=False,
        description=(
            "When True and inline `features`/`raw_tabular` are omitted, hydrate the canonical 37D "
            "vector directly from Feast Online Store (`novaris_fraud_v1`) by `transaction_id`."
        ),
    )

    @field_validator("features")
    @classmethod
    def features_must_be_finite(cls, value: Optional[List[float]]) -> Optional[List[float]]:
        """Block NaN or Inf IEEE-754 floats at Pydantic validation before reaching C++ ORT."""
        if value is None:
            return None
        for idx, item in enumerate(value):
            if not math.isfinite(float(item)):
                raise ValueError(f"features[{idx}] must be a finite number (got {item})")
        return value

    @field_validator("transaction_id", "account_id")
    @classmethod
    def must_not_be_blank(cls, value: str) -> str:
        """Defense-in-depth guard rejecting whitespace-only identifiers after stripping."""
        if not value:
            raise ValueError("identifier must not be empty or blank whitespace")
        return value


class ShapFeatureFactor(BaseModel):
    """One explainable SHAP feature attribution attached to a prediction (`Day 50`).

    Satisfies NOVARIS regulatory & compliance defensibility: instead of an opaque
    scalar score like `87.0%`, analysts inspect ranked feature impacts cleanly!
    """

    feature: str = Field(..., examples=["V14"])
    human_label: str = Field(..., examples=["Behavioral Velocity Anomaly (V14 PCA)"])
    feature_value: float = Field(..., examples=[-6.5905])
    shap_log_odds: float = Field(
        ...,
        description="Exact additive TreeSHAP contribution (`phi_j`) in log-odds space.",
        examples=[3.4125],
    )
    probability_delta_pct: float = Field(
        ...,
        description="Calibrated probability-point contribution (`+pp` / `-pp`) summing to `risk_score - baseline`.",
        examples=[41.82],
    )
    abs_importance_share_pct: float = Field(
        ...,
        ge=0.0,
        le=100.0,
        description="Normalized magnitude share `|phi_j| / sum(|phi|) * 100` across all 37 features.",
        examples=[34.25],
    )
    direction: str = Field(
        ...,
        description="Qualitative risk nudge direction: `risk_increasing`, `risk_decreasing`, or `neutral`.",
        examples=["risk_increasing"],
    )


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
        description="Scoring engine provenance (`day43-fastapi-stub` -> `ml-onnx-model` -> `+shap`).",
        examples=["ml-onnx-model"],
    )
    model_version: str = Field(..., examples=["0.2.2-day50"])
    inference_ms: float = Field(
        ...,
        ge=0.0,
        description="Server-side ONNX scoring compute latency in milliseconds.",
        examples=[0.21],
    )
    # Day 50 Game-Theoretic TreeSHAP Explainability Payload ("Every score has explainable factors.")
    shap_base_value: float = Field(
        default=0.0,
        description="Expected baseline model log-odds margin (`phi_0`) over training population.",
        examples=[-7.85841],
    )
    shap_baseline_risk_pct: float = Field(
        default=0.0,
        ge=0.0,
        le=100.0,
        description="Baseline average risk probability `sigmoid(phi_0) * 100` before observing features.",
        examples=[0.0386],
    )
    shap_total_log_odds: float = Field(
        default=0.0,
        description="Verified sum `phi_0 + sum(phi_j)` equaling raw booster margin (`Efficiency Axiom`).",
        examples=[-10.017376],
    )
    shap_additivity_error: float = Field(
        default=0.0,
        ge=0.0,
        description="Absolute verification gap `|(phi_0 + sum(phi_j)) - raw_margin|` (`< 1e-5`).",
        examples=[0.0],
    )
    explanation_factors: List[ShapFeatureFactor] = Field(
        default_factory=list,
        description="Top-K ranked SHAP feature drivers explaining why this risk score was issued.",
    )
    explanation_summary: str = Field(
        default="",
        description="Human-readable compliance explanation naming top fraud drivers cleanly.",
        examples=["baseline=0.04%; top drivers: V14 (+42.10 pp), geo-hop/V12 (+28.40 pp)"],
    )
    explanation_ms: float = Field(
        default=0.0,
        ge=0.0,
        description="TreeSHAP attribution compute latency in milliseconds.",
        examples=[1.42],
    )


class ShapExplainRequest(BaseModel):
    """Dedicated Day 50 request for full 37-feature SHAP attribution breakdown (`POST /v1/explain`)."""

    model_config = ConfigDict(str_strip_whitespace=True)

    payload: FraudScoreRequest
    top_k: int = Field(default=10, ge=1, le=37)


class ShapExplainResponse(BaseModel):
    """Full 37-dimension TreeSHAP explanation audit response (`POST /v1/explain`)."""

    transaction_id: str
    risk_score: float = Field(..., ge=0.0, le=100.0)
    decision: FraudDecision
    shap_base_value: float
    shap_baseline_risk_pct: float
    shap_total_log_odds: float
    shap_additivity_error: float
    top_factors: List[ShapFeatureFactor]
    all_shap_values: Dict[str, float]
    explanation_summary: str
    explanation_ms: float
    input_fidelity: str


class FeatureExtractionRequest(BaseModel):
    """Day 45 request contract to hydrate and extract online Redis behavioral features."""

    model_config = ConfigDict(str_strip_whitespace=True)

    transaction_id: str = Field(..., min_length=1, max_length=128, examples=["tx-day45-0001"])
    account_id: str = Field(..., min_length=1, max_length=128, examples=["acct-alice-001"])
    amount_cents: int = Field(..., gt=0, examples=[15000])
    device_id: Optional[str] = Field(default=None, max_length=128)
    ip_latitude: Optional[float] = Field(default=None, ge=-90.0, le=90.0)
    ip_longitude: Optional[float] = Field(default=None, ge=-180.0, le=180.0)
    record_observation: bool = Field(
        default=True,
        description="Write payment into Redis velocity ZSET (`novaris:velocity:<account_id>`) after lookup.",
    )


class OnlineFeatureVectorResponse(BaseModel):
    """Finalized 12-signal model-ready Redis Feature Vector returned by `/v1/features/*`."""

    account_id: str
    tx_count_5m: int
    volume_cents_5m: int
    avg_amount_5m_cents: float
    max_amount_5m_cents: int
    velocity_spike_flag: float
    tx_count_1h: int
    amount_log1p: float
    amount_to_avg_24h_ratio: float
    geo_hop_distance_km: float
    geo_hop_speed_kmh: float
    geo_hop_risk_flag: float
    device_risk_composite: float
    ordered_vector: List[float]
    feature_names: List[str]
    feature_store_version: str
    schema_sha256: str
    retrieval_latency_us: int
    fallback_used: bool
    store_backend: str


class FeatureSchemaResponse(BaseModel):
    """Finalized Day 45 Feast-compatible schema contract & immutable SHA-256 fingerprint."""

    feature_store_version: str
    schema_sha256: str
    online_behavioral_features: List[str]
    tabular_engineered_features: List[str]
    kaggle_model_feature_order: List[str]
    feast_views: List[Dict[str, Any]]


class LatencyTelemetryResponse(BaseModel):
    """Live recorded Day 48 ONNX Runtime inference latency telemetry (`GET /v1/metrics/latency`)."""

    model_mode: str
    onnx_loaded: bool
    onnx_model_path: str
    onnx_model_sha256: str
    schema_sha256: str
    sla_budget_ms: float
    warmup_iterations: int
    cold_load_ms: float
    warmup_total_ms: float
    total_scored: int = Field(..., ge=0)
    within_sla_count: int = Field(..., ge=0)
    sla_compliance_rate: float = Field(..., ge=0.0, le=1.0)
    inference_mean_ms: float = Field(..., ge=0.0)
    inference_p50_ms: float = Field(..., ge=0.0)
    inference_p95_ms: float = Field(..., ge=0.0)
    inference_p99_ms: float = Field(..., ge=0.0)
    inference_max_ms: float = Field(..., ge=0.0)
    e2e_mean_ms: float = Field(..., ge=0.0)
    e2e_p99_ms: float = Field(..., ge=0.0)
    # Day 55 non-breaking percentile additions (backwards-compatible with Day 48 clients):
    e2e_p50_ms: float = Field(default=0.0, ge=0.0)
    e2e_p95_ms: float = Field(default=0.0, ge=0.0)
    e2e_max_ms: float = Field(default=0.0, ge=0.0)
    window_size: int = Field(default=2048, ge=1)
    recent_samples_ms: List[float]


class FeastStatusResponse(BaseModel):
    """Operational summary returned by `GET /v1/feast/status` (`Day 51`)."""

    feast_loaded: bool
    feast_project: str
    offline_store_type: str
    online_store_type: str
    schema_sha256: str
    feature_services: List[str]
    registry_exists: bool
    online_db_exists: bool
    cold_load_ms: float


class FeastOnlineLookupRequest(BaseModel):
    """Live online Feast query checking transaction 37D, payer 12D, & on-demand transforms."""

    model_config = ConfigDict(str_strip_whitespace=True)

    transaction_id: Optional[str] = Field(default="tx-kaggle-row0", max_length=128)
    payer_id: Optional[str] = Field(default="acct-alice-001", max_length=128)
    time_seconds: float = Field(default=0.0, ge=0.0)
    amount_dollars: float = Field(default=149.62, ge=0.0)


class FeastOnlineLookupResponse(BaseModel):
    """Unified Day 51 online Feast vector response aligned 1:1 with offline training paths."""

    transaction_id: Optional[str] = None
    payer_id: Optional[str] = None
    found_in_kaggle_online_store: bool
    found_in_payer_online_store: bool
    kaggle_37d_vector: Optional[List[float]] = None
    kaggle_feature_names: List[str]
    payer_12d_features: Optional[Dict[str, Any]] = None
    ondemand_7d_features: Dict[str, float]
    schema_sha256: str
    feast_lookup_ms: float


# ------------------------------------------------------------------------------
# Day 52 Kafka Streaming Bridge Contracts (`novaris.tx.enriched -> fraud verdicts`)
# ------------------------------------------------------------------------------
class KafkaEnrichedFeatureVector(BaseModel):
    """Mirrors Go `streaming.FeatureVector` serialized onto `novaris.tx.enriched`."""

    model_config = ConfigDict(extra="ignore")

    payer_tx_count_5m: int = Field(default=1, ge=0)
    payer_volume_cents_5m: int = Field(default=0, ge=0)
    payer_velocity_spike: bool = False
    payer_avg_amount_24h_cents: int = Field(default=0, ge=0)
    payer_amount_to_avg_ratio: float = Field(default=1.0, ge=0.0)
    payer_distinct_payees_1h: int = Field(default=1, ge=0)
    device_trust_score: float = Field(default=0.9, ge=0.0, le=1.0)
    device_match: bool = True
    geo_hop_risk: bool = False
    ip_distance_km: float = Field(default=0.0, ge=0.0)
    account_age_days: int = Field(default=90, ge=0)
    kyc_tier: int = Field(default=2, ge=0, le=5)
    feature_store_version: str = Field(default="feast-novaris-v1.0")
    enriched_at: Optional[str] = None


class KafkaEnrichedTransactionEvent(BaseModel):
    """Mirrors Go `streaming.EnrichedTransactionEvent` read by Kafka fraud consumers."""

    model_config = ConfigDict(str_strip_whitespace=True, extra="ignore")

    event_id: Optional[str] = None
    event_type: str = Field(default="novaris.tx.enriched")
    version: str = Field(default="1.0")
    transaction_id: str = Field(..., min_length=1, max_length=128)
    payer_id: str = Field(..., min_length=1, max_length=128)
    payee_id: str = Field(default="acct-merchant-default", min_length=1, max_length=128)
    amount_cents: int = Field(..., gt=0)
    currency: str = Field(default="USD", min_length=3, max_length=8)
    merchant_id: str = Field(default="m-default", max_length=128)
    account_seq: int = Field(default=0, ge=0)
    features: KafkaEnrichedFeatureVector = Field(default_factory=KafkaEnrichedFeatureVector)
    use_feast_online: bool = False
    raw_tabular: Optional[Dict[str, float]] = None

    @field_validator("transaction_id", "payer_id")
    @classmethod
    def kafka_ids_must_not_be_blank(cls, value: str) -> str:
        """Reject whitespace-only Kafka keys cleanly at boundary validation."""
        if not value:
            raise ValueError("Kafka identifier must not be empty or whitespace")
        return value


class KafkaScoredEventResponse(BaseModel):
    """Canonical verdict envelope emitted onto Kafka decision topics (`fraud_cleared`/`fraud_reviews`/`declined`)."""

    event_id: str
    event_type: str
    version: str
    transaction_id: str
    payer_id: str
    payee_id: str
    amount_cents: int
    currency: str
    merchant_id: str
    account_seq: int
    risk_score: float
    decision: FraudDecision
    target_topic: str
    partition_key: str
    kafka_partition: int
    source: str
    model_version: str
    fallback_used: bool
    inference_ms: float
    explanation_ms: float
    shap_base_value: float
    explanation_summary: str
    explanation_factors: List[ShapFeatureFactor]
    feature_store_version: str
    timestamp: str


# ==============================================================================
# Day 53 Contracts: Fault Injection Control & Rule-Based Fallback Audit
# ==============================================================================
FaultInjectionMode = Literal["healthy", "error_503", "latency_timeout"]


class FaultModeRequest(BaseModel):
    """Control payload sent to `POST /v1/fault/mode` during Day 53 resilience tests.

    Mirrors Go's `resilience.FaultMode` (`healthy`, `error_503`, `latency_timeout`)
    so the Go API Gateway or `verifyday53` CLI can simulate real downstream outages
    against a live FastAPI Uvicorn server cleanly without killing the OS process.
    """

    model_config = ConfigDict(extra="ignore")

    mode: FaultInjectionMode = Field(
        default="healthy",
        description="Target simulated fault state (`healthy`, `error_503`, `latency_timeout`).",
    )
    delay_ms: int = Field(
        default=150,
        ge=0,
        le=30_000,
        description="Artificial asyncio sleep duration (ms) used in `latency_timeout` mode.",
    )
    reason: str = Field(
        default="day53-circuit-breaker-verification",
        max_length=256,
        description="Operator / CI reason recorded for audit traceability.",
    )
    injected_by: str = Field(
        default="operator",
        max_length=128,
        description="Caller service or test harness initiating the fault state transition.",
    )


class FaultModeResponse(BaseModel):
    """Current fault-injection telemetry surfaced by `GET /v1/fault/status` & `POST /v1/fault/mode`."""

    fault_injection_enabled: bool
    mode: FaultInjectionMode
    delay_ms: int
    reason: str
    triggered_503_count: int
    triggered_timeout_count: int
    healthy_served_count: int
    updated_at: str


class RuleFallbackAuditRequest(BaseModel):
    """Input wrapper sent to `POST /v1/fallback/score` to audit Go/Python rule parity."""

    model_config = ConfigDict(extra="forbid")

    payload: FraudScoreRequest
    fallback_reason: str = Field(
        default="circuit_open_manual_audit",
        max_length=256,
    )


class RuleFallbackAuditResponse(BaseModel):
    """Deterministic multi-factor rule fallback verdict matching Go `fallback_rules.go`."""

    transaction_id: str
    risk_score: float
    decision: FraudDecision
    fallback_used: bool
    source: str
    fallback_reason: str
    triggered_rules: List[str]
    explanation_summary: str
    evaluation_ms: float


# ==============================================================================
# Day 54 Contracts: Blueprint Threshold Calibration (`0-30 / 30-70 / 70-100`)
# ==============================================================================
class ScoreBandDefinition(BaseModel):
    """Single business-action score interval (`0-30`, `30-70`, or `70-100`)."""

    band_name: str
    range_label: str
    min_score_inclusive: float
    max_score_bound: float
    bound_inclusive_upper: bool
    decision: FraudDecision
    kafka_topic: str


class ScoreBandSpecResponse(BaseModel):
    """Live threshold specification reported by `GET /v1/thresholds/spec`."""

    spec_id: str
    approve_upper_threshold: float
    decline_lower_threshold: float
    matches_blueprint_0_30_70_100: bool
    blueprint_bands: List[ScoreBandDefinition]
    calibrated_pr_auc: Optional[float] = None
    recommended_note: str


class ThresholdEvaluateRequest(BaseModel):
    """Evaluate a raw continuous score `[0..100]` or probability `[0..1]` against Day 54 bands."""

    model_config = ConfigDict(extra="forbid")

    risk_score: Optional[float] = Field(
        default=None,
        ge=0.0,
        le=100.0,
        description="Continuous percentage fraud risk score in `[0.0, 100.0]`.",
    )
    fraud_probability: Optional[float] = Field(
        default=None,
        ge=0.0,
        le=1.0,
        description="Calibrated posterior probability `P(Fraud | x)` in `[0.0, 1.0]`.",
    )


class ThresholdEvaluateResponse(BaseModel):
    """Exact business band & ADR verdict emitted by `POST /v1/thresholds/evaluate`."""

    risk_score: float
    fraud_probability: float
    decision: FraudDecision
    band_label: str
    band_range: str
    action_description: str
    approve_upper_threshold: float
    decline_lower_threshold: float
    matches_blueprint_spec: bool


# ==============================================================================
# DAY 69 — ZERO-DOWNTIME LIVE MODEL HOT-RELOAD & PROVENANCE CONTRACTS
# ==============================================================================


class ActiveModelStatusResponse(BaseModel):
    """Live deployed ONNX model provenance exposed by `GET /v1/models/active`.

    Allows Airflow integration DAGs, the Go Gateway, and CI smoke tests to
    prove mathematically (via SHA-256 + MLflow version/run_id) which model binary
    is currently serving `/v1/score` without restarting the container!
    """

    service: str
    model_mode: str
    active_model_version: str
    active_alias: Optional[str] = None
    registered_model_name: str
    onnx_model_path: str
    onnx_sha256: str
    onnx_sha256_prefix: str
    schema_sha256_prefix: str
    mlflow_run_id: Optional[str] = None
    reload_count: int = 0
    last_reloaded_at_utc: Optional[str] = None
    ready: bool = True


class ModelReloadRequest(BaseModel):
    """Request payload accepted by `POST /v1/models/reload` (`Day 69`).

    Supports two clean resolution modes:
      1. **Direct Artifact Mode (`onnx_path`):** Load and pre-warm a certified local
         `.onnx` artifact path directly.
      2. **MLflow Model Registry Mode (`mlflow_tracking_uri` + `alias`):** Query
         `models:/<registered_model_name>@<alias>` (default `@production`), verify
         the sealed `onnx_sha256` tag, download/locate the `.onnx` artifact, pre-warm
         both normal/fraud decision branches in C++ ORT, and atomically swap.
    """

    model_config = ConfigDict(str_strip_whitespace=True, extra="forbid")

    onnx_path: Optional[str] = Field(
        default=None,
        description="Explicit path to a verified .onnx binary on disk.",
    )
    mlflow_tracking_uri: Optional[str] = Field(
        default=None,
        description="MLflow Tracking URI used to resolve models:/<name>@<alias>.",
    )
    registered_model_name: str = Field(
        default="novaris-fraud-xgb-onnx",
        min_length=1,
        description="MLflow RegisteredModel container name.",
    )
    alias: str = Field(
        default="production",
        min_length=1,
        description="Target MLflow Model Registry alias to deploy (e.g. `production`).",
    )
    model_version_label: Optional[str] = Field(
        default=None,
        description="Optional explicit version string recorded on `/v1/score` responses.",
    )
    run_id: Optional[str] = Field(
        default=None,
        description="Optional MLflow Run ID recorded cleanly on active provenance.",
    )
    verify_sha256: bool = Field(
        default=True,
        description="Fail closed if sidecar `.onnx.meta.json` or MLflow `onnx_sha256` drifts.",
    )
    expected_sha256: Optional[str] = Field(
        default=None,
        description="Optional caller-supplied SHA-256 hex digest required before swap.",
    )


class ModelReloadResponse(BaseModel):
    """Atomic deployment receipt emitted by `POST /v1/models/reload` (`Day 69`)."""

    status: str = Field(..., examples=["RELOADED"])
    previous_model_version: str
    previous_onnx_sha256: str
    active_model_version: str
    active_alias: Optional[str] = None
    active_onnx_path: str
    active_onnx_sha256: str
    active_onnx_sha256_prefix: str
    schema_sha256_prefix: str
    mlflow_run_id: Optional[str] = None
    cold_load_ms: float
    warmup_total_ms: float
    swap_total_ms: float
    reload_count: int
    reloaded_at_utc: str
