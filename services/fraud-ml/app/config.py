# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/app/config.py
# PURPOSE: Centralized Environment-Driven Configuration (`12-Factor App` Settings)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & DISTRIBUTED SYSTEMS PRIMER FOR BEGINNERS:
#
# 1. WHAT IS THE "12-FACTOR APP" CONFIGURATION RULE?
#    In production FinTech engineering, you NEVER hardcode ports, passwords, log
#    levels, or model paths directly inside business logic and re-edit source
#    files between your laptop, staging cluster, and Kubernetes production pods.
#    Instead, configuration flows INWARD from OS Environment Variables (`ENV`).
#
# 2. WHY USE PYDANTIC `BaseSettings` INSTEAD OF RAW `os.getenv(...)`?
#    Consider what goes wrong with raw `port = int(os.getenv("PORT", "8090"))`:
#      - Someone accidentally sets `PORT=fast` -> crashes with `ValueError` or
#        weird downstream bugs.
#      - Someone passes `PORT=999999` (TCP ports only go 1..65535!) -> cryptic OS
#        socket binding crash deep inside Uvicorn startup.
#      - Forgot `.env` parsing during local development.
#    Pydantic's `BaseSettings` parses, coerces (`"8090"` -> `int(8090)`), validates
#    numeric bounds (`1 <= port <= 65535`, `inference_sla_ms > 0.0`), and fails
#    loudly AT BOOT (`Fail-Fast Principle`) before a single payment hits the API!
#
# 3. WHY PREFIX EVERY ENV VARIABLE WITH `NOVARIS_FRAUD_ML_`?
#    A single monorepo workstation runs Go (`PORT=8080`), Postgres (`POSTGRES_PORT`),
#    Redis (`REDIS_PORT`), Kafka, and Python (`NOVARIS_FRAUD_ML_PORT=8090`) together.
#    Namespacing prevents cross-service variable collisions cleanly!
#
# 4. WHY `@lru_cache(maxsize=1)` AND `frozen=True`?
#    - `@lru_cache(maxsize=1)`: Constructs `Settings()` ONCE at startup and returns
#      the exact cached RAM pointer on every subsequent lookup (zero `.env` disk
#      re-reads on the hot scoring path!).
#    - `frozen=True`: Makes every attribute read-only after creation so async
#      handlers or tests can never accidentally mutate global config mid-flight!
# ==============================================================================

from functools import lru_cache
from typing import Literal
from pydantic import Field, model_validator
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Typed, immutable runtime settings for the NOVARIS Fraud AI FastAPI service.

    Every field here can be overridden dynamically via OS environment variables
    prefixed with `NOVARIS_FRAUD_ML_` (case-insensitive by default in Pydantic).
    Example: `NOVARIS_FRAUD_ML_PORT=18090` sets `settings.port = 18090`.
    """

    # --------------------------------------------------------------------------
    # Group A: Service Identity & Runtime Environment Metadata
    # --------------------------------------------------------------------------
    # Surfaced in `/`, `/healthz`, OpenAPI Swagger headers, and telemetry headers
    # (`X-NOVARIS-Service`) so operators know which pod answered an RPC.
    service_name: str = Field(
        default="novaris-fraud-ml",
        description="Canonical microservice identifier reported in health and telemetry payloads.",
    )
    service_version: str = Field(
        default="0.3.0-day56",
        description="Semantic build tag tracking current Phase 4 implementation milestone.",
    )
    environment: str = Field(
        default="development",
        description="Deployment tier (`development`, `test`, `staging`, `production`).",
    )

    # --------------------------------------------------------------------------
    # Group B: ASGI Network Listener Configuration (`host:port`)
    # --------------------------------------------------------------------------
    # Port Allocation Map across the NOVARIS monorepo:
    #   - 3000  -> Next.js Merchant Portal (Phase 5)
    #   - 5432  -> PostgreSQL 16 Double-Entry Vault (Phase 1)
    #   - 6379  -> Redis 7 Velocity & Redlock Cache (Phase 2)
    #   - 8080  -> Go API Gateway (Phases 1–3)
    #   - 8090  -> Python Fraud AI Engine (`services/fraud-ml`, TODAY!)
    #   - 9092  -> Apache Kafka KRaft Broker (Phase 2)
    #   - 18090 -> Ephemeral CI / Script Live Verification Port
    host: str = Field(
        default="0.0.0.0",
        description="Network bind address passed to Uvicorn ASGI worker.",
    )
    port: int = Field(
        default=8090,
        ge=1,       # Greater than or equal to port 1 (reject invalid negative/zero TCP ports)
        le=65535,   # Less than or equal to max 16-bit unsigned TCP port 65,535
        description="TCP port exposing FastAPI endpoints (`/`, `/healthz`, `/ready`, `/v1/score`).",
    )
    log_level: str = Field(
        default="info",
        description="Uvicorn & application log verbosity level (`debug`, `info`, `warning`, `error`).",
    )

    # --------------------------------------------------------------------------
    # Group C: Fraud Engine Mode & Phase 4 SLA Governance (`ADR-0011` / `ADR-0016`)
    # --------------------------------------------------------------------------
    # Keeping `model_mode` & `inference_sla_ms` typed here lets Day 48 flip cleanly
    # from `day43-stub` -> `onnx-runtime` via config without changing routes!
    model_mode: str = Field(
        default="onnx-runtime",
        description=(
            "Active inference backend identifier. Day 43 booted `day43-stub`; "
            "Day 48 runs pre-warmed C++ `onnx-runtime` directly in FastAPI."
        ),
    )
    inference_sla_ms: float = Field(
        default=12.0,
        gt=0.0,     # Must be strictly positive milliseconds (`< 12ms` Day 56 target)
        description="Target Day 56 Milestone per-prediction scoring budget in milliseconds (`<12ms`).",
    )

    # --------------------------------------------------------------------------
    # Group D: Phase 2 <-> Phase 4 Redis Online Feature Store (`Day 45` Feast Parity)
    # --------------------------------------------------------------------------
    # Mirrors `services/gateway/internal/redis/config.go` (`DefaultKeyPrefix = "novaris:"`)
    # and `services/enrichment/event.go` (`FeatureStoreVersion1 = "feast-novaris-v1.0"`).
    # Keeping `redis_socket_timeout_ms` tight protects the `< 12ms` SLA via graceful fallback.
    redis_url: str = Field(
        default="redis://localhost:6379/0",
        description="Redis endpoint shared with Go Gateway ZSET velocity & entity profiles.",
    )
    redis_key_prefix: str = Field(
        default="novaris:",
        description="Global keyspace prefix matching Go `DefaultKeyPrefix` (`novaris:`).",
    )
    redis_socket_timeout_ms: float = Field(
        default=10.0,
        gt=0.0,
        description="Strict Redis online read timeout in milliseconds before fallback activates.",
    )
    feature_store_version: str = Field(
        default="feast-novaris-v1.0",
        description="Canonical Feast-compatible feature contract tag matching Go enrichment.",
    )
    velocity_window_seconds: int = Field(
        default=300,
        ge=1,
        description="Rolling 5-minute window duration (`300s`) matching Go `DefaultVelocityWindow`.",
    )
    velocity_spike_threshold: int = Field(
        default=10,
        ge=1,
        description="Transaction burst threshold triggering `velocity_spike_flag` (matches Go `10`).",
    )
    geo_hop_min_distance_km: float = Field(
        default=100.0,
        ge=0.0,
        description="Minimum great-circle jump distance before impossible-travel speed checks fire.",
    )
    geo_hop_max_speed_kmh: float = Field(
        default=800.0,
        gt=0.0,
        description="Commercial jet travel speed cutoff (`km/h`); faster implies impossible geo-hop.",
    )

    # --------------------------------------------------------------------------
    # Group E: XGBoost Baseline Training & Evaluation Settings (`Day 46`)
    # --------------------------------------------------------------------------
    # Captures reproducible Day 46 baseline hyperparameters and serialized artifact
    # path consumed cleanly by Day 47 deterministic `.onnx` export!
    xgb_model_path: str = Field(
        default="models/xgb_fraud_baseline_v1.json",
        description="Relative path to serialized Day 46 baseline XGBoost tree weights.",
    )
    xgb_n_estimators: int = Field(
        default=100,
        ge=1,
        description="Number of sequential additive decision trees in the XGBoost baseline.",
    )
    xgb_max_depth: int = Field(
        default=5,
        ge=1,
        le=16,
        description="Maximum depth of each boosting tree capturing non-linear interactions.",
    )
    xgb_learning_rate: float = Field(
        default=0.1,
        gt=0.0,
        le=1.0,
        description="Shrinkage step-size (`eta`) scaling each residual tree's contribution.",
    )
    xgb_eval_threshold: float = Field(
        default=0.50,
        gt=0.0,
        lt=1.0,
        description="Default probability cutoff separating predicted legitimate vs. fraud.",
    )

    # --------------------------------------------------------------------------
    # Group F: Deterministic `.onnx` Export & Numerical Parity Settings (`Day 47`)
    # --------------------------------------------------------------------------
    # Seals the compiled TreeEnsemble ONNX binary graph path, opset version, and
    # strict numerical equality tolerance (`<= 1e-5`) before Day 48 HTTP serving!
    onnx_model_path: str = Field(
        default="models/xgb_fraud_baseline_v1.onnx",
        description="Relative path to compiled Day 47 `.onnx` fraud model artifact.",
    )
    onnx_target_opset: int = Field(
        default=15,
        ge=12,
        le=21,
        description="Target ONNX standard opset passed to `onnxmltools.convert_xgboost`.",
    )
    onnx_parity_atol: float = Field(
        default=1e-5,
        gt=0.0,
        le=1e-2,
        description="Maximum absolute fraud probability drift permitted vs original XGBoost.",
    )
    onnx_input_tensor_name: str = Field(
        default="float_input",
        min_length=1,
        description="Canonical ONNX input tensor binding matching `(None, 37)` float32 rows.",
    )

    # --------------------------------------------------------------------------
    # Group G: ONNX Runtime HTTP Serving & Latency Telemetry Settings (`Day 48`)
    # --------------------------------------------------------------------------
    # Controls startup pre-warming, SHA-256 tamper protection, and recorded
    # latency profiling inside FastAPI `_lifespan` & `/v1/metrics/latency`.
    onnx_intra_op_threads: int = Field(
        default=1,
        ge=1,
        le=32,
        description="Intra-op CPU threads inside C++ ORT (`1` eliminates OpenMP wake locks on 1-row HTTP calls).",
    )
    onnx_warmup_iterations: int = Field(
        default=5,
        ge=0,
        le=100,
        description="Dummy `float32[1, 37]` warm-up passes run before `/ready` returns HTTP 200.",
    )
    onnx_verify_sha256: bool = Field(
        default=True,
        description="Verify compiled `.onnx` SHA-256 & `schema_sha256` against `.onnx.meta.json` during boot.",
    )
    onnx_benchmark_requests: int = Field(
        default=500,
        ge=10,
        le=10_000,
        description="Default sample size used by Day 48 CLI HTTP latency benchmarker.",
    )

    # --------------------------------------------------------------------------
    # Group H: Exact Game-Theoretic TreeSHAP Attribution Settings (`Day 50`)
    # --------------------------------------------------------------------------
    # Enables fast zero-`xgboost`-import Lundberg TreePathDependent SHAP values
    # on every `/v1/score` & `/v1/explain` response (`Sum(phi_j) + base = margin`).
    shap_enabled: bool = Field(
        default=True,
        description="Compute and attach exact TreeSHAP feature attribution factors per prediction.",
    )
    shap_model_path: str = Field(
        default="models/xgb_fraud_baseline_v1.json",
        min_length=1,
        description="Tree structure JSON artifact parsed cleanly into flat NumPy SHAP arrays at boot.",
    )
    shap_top_k_factors: int = Field(
        default=5,
        ge=1,
        le=37,
        description="Maximum number of ranked top contributing SHAP factors attached to `/v1/score`.",
    )
    shap_warmup_iterations: int = Field(
        default=3,
        ge=0,
        le=50,
        description="Pre-warm JIT/cache TreeSHAP attribution passes executed before `/ready` turns 200.",
    )

    # --------------------------------------------------------------------------
    # Group I: Feast Offline <-> Online Feature Store Settings (`Day 51`)
    # --------------------------------------------------------------------------
    # Wires official Feast registry + Parquet offline store + SQLite online store
    # eliminating training/serving skew ("Same features used in train & serve").
    feast_enabled: bool = Field(
        default=True,
        description="Enable canonical Feast FeatureStore hydration at FastAPI lifespan boot.",
    )
    feast_repo_path: str = Field(
        default="feature_repo",
        min_length=1,
        description="Path to declarative Feast repository containing `feature_store.yaml`.",
    )
    feast_feature_service_name: str = Field(
        default="novaris_fraud_v1",
        min_length=1,
        description="Canonical Feast FeatureService version resolved identically by train & serve.",
    )
    feast_materialize_rows: int = Field(
        default=300,
        ge=50,
        le=50_000,
        description="Stratified Kaggle Parquet row count auto-materialized on fresh boot.",
    )

    # --------------------------------------------------------------------------
    # Group J: Event-Driven Kafka Pipeline Settings (`Day 52`)
    # --------------------------------------------------------------------------
    # Matches canonical topics & consumer group ID in `services/gateway/internal/streaming/`.
    kafka_bootstrap_servers: str = Field(
        default="localhost:9092",
        min_length=1,
        description="Comma-separated Apache Kafka KRaft bootstrap brokers.",
    )
    kafka_input_topic: str = Field(
        default="novaris.tx.enriched",
        min_length=1,
        description="Canonical upstream Kafka topic carrying Day 25 enriched events.",
    )
    kafka_consumer_group: str = Field(
        default="novaris-fraud-scoring-workers",
        min_length=1,
        description="Kafka Consumer Group reading enriched transactions for ML triage.",
    )
    kafka_cleared_topic: str = Field(
        default="novaris.tx.fraud_cleared",
        min_length=1,
        description="Downstream topic for CLEARED (<70) approvals.",
    )
    kafka_reviews_topic: str = Field(
        default="novaris.tx.fraud_reviews",
        min_length=1,
        description="Downstream topic for REVIEW (70..89 or degraded high-value) triage.",
    )
    kafka_declined_topic: str = Field(
        default="novaris.tx.declined",
        min_length=1,
        description="Downstream topic for DECLINED (>=90) instant fraud blocks.",
    )
    kafka_dlq_topic: str = Field(
        default="novaris.tx.dlq",
        min_length=1,
        description="Dead Letter Queue topic for malformed poison-pill events.",
    )
    kafka_default_partitions: int = Field(
        default=3,
        ge=1,
        le=256,
        description="Canonical Kafka topic partition count used for Murmur2 affinity verification.",
    )

    # --------------------------------------------------------------------------
    # Group K: Circuit Breaker & Controlled Fault Injection Settings (`Day 53`)
    # --------------------------------------------------------------------------
    # Supports live end-to-end Day 53 verification (`L3: Verify fallback to rules
    # on a simulated failure`) between Go's CircuitBreaker and FastAPI `/v1/score`.
    # NOTE: Disabled cleanly (`healthy`) by default so normal production scoring
    # never drops transactions unless an explicit chaos probe toggles `/v1/fault/mode`.
    fault_injection_enabled: bool = Field(
        default=True,
        description="Allow controlled `/v1/fault/mode` simulation hooks for Day 53 chaos probes.",
    )
    default_fault_mode: Literal["healthy", "error_503", "latency_timeout"] = Field(
        default="healthy",
        description="Initial simulated fault state at ASGI startup (`healthy` in normal operations).",
    )
    default_fault_delay_ms: int = Field(
        default=150,
        ge=10,
        le=30_000,
        description="Artificial async delay injected when `fault_mode == 'latency_timeout'`.",
    )
    breaker_sla_timeout_ms: float = Field(
        default=25.0,
        ge=5.0,
        le=5_000.0,
        description="Canonical Go CircuitBreaker HTTP call timeout mirrored for SLA checks.",
    )

    # --------------------------------------------------------------------------
    # Group L: Score-Band Threshold Calibration Settings (`Day 54 Blueprint`)
    # --------------------------------------------------------------------------
    # Aligns real-time ONNX scoring strictly to Day 5 `migrations/002_fraud_and_features.sql`
    # and Day 54 Curriculum L3 (`0-30 APPROVE / 30-70 REVIEW / 70-100 DECLINE`):
    #   - `[0, 30)`   -> CLEARED  (Auto-Approve into settlement)
    #   - `[30, 70)`  -> REVIEW   (Human analyst triage in `fraud_reviews`)
    #   - `[70, 100]` -> DECLINED (Pre-settlement block + `novaris.tx.declined`)
    score_band_spec_id: str = Field(
        default="novaris-blueprint-0-30-70-100",
        description="Canonical score-band specification enforced by Day 54 calibration.",
    )
    approve_upper_threshold: float = Field(
        default=30.0,
        gt=0.0,
        lt=95.0,
        description="Exclusive upper score bound `[0, 30)` for automated CLEARED approvals.",
    )
    decline_lower_threshold: float = Field(
        default=70.0,
        gt=5.0,
        lt=100.0,
        description="Inclusive lower score bound `[70, 100]` for automated DECLINED blocks.",
    )

    # --------------------------------------------------------------------------
    # Group M: Load & Latency Benchmarking Configuration (`Day 55 Grafana k6`)
    # --------------------------------------------------------------------------
    # Enforces NOVARIS's Day 55 & Phase 4 SLA gates (`Sub-12ms P99 achieved`)
    # across both realistic Grafana k6 arrival-rate profiles and Go / Python suites.
    load_bench_target_rps: int = Field(
        default=200,
        ge=10,
        le=50_000,
        description="Sustained realistic transaction volume target (req/s) for Day 55 load suites.",
    )
    load_bench_duration_seconds: int = Field(
        default=16,
        ge=1,
        le=3_600,
        description="Minimum sustained measurement window (seconds) under realistic k6 volume.",
    )
    load_bench_sla_p99_ms: float = Field(
        default=12.0,
        gt=0.5,
        le=1_000.0,
        description="Maximum permitted P99 latency (milliseconds) for Day 55 SLA certification.",
    )
    load_bench_k6_summary_path: str = Field(
        default="../../loadtests/baselines/k6_day55_fraud_ml_latest.json",
        description="Path to versioned Grafana k6 Day 55 JSON summary baseline relative to `services/fraud-ml`.",
    )

    @model_validator(mode="after")
    def validate_blueprint_threshold_ordering(self) -> "Settings":
        """Fail fast at startup if review band `[approve_upper, decline_lower)` is inverted or empty."""
        if self.approve_upper_threshold >= self.decline_lower_threshold:
            raise ValueError(
                f"approve_upper_threshold ({self.approve_upper_threshold}) must be strictly "
                f"less than decline_lower_threshold ({self.decline_lower_threshold})"
            )
        return self

    # Declarative Pydantic v2 Settings binder:
    # - `env_prefix`: maps `NOVARIS_FRAUD_ML_PORT` -> `port` automatically.
    # - `env_file`: loads optional local `.env` secrets/overrides cleanly if present.
    # - `extra="ignore"`: tolerates unrelated OS environment vars safely.
    # - `frozen=True`: enforces read-only immutability after construction.
    model_config = SettingsConfigDict(
        env_prefix="NOVARIS_FRAUD_ML_",
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        frozen=True,
    )


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    """Return a cached Settings singleton so route handlers share zero-overhead config."""
    return Settings()
