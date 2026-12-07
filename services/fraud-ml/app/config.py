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
from pydantic import Field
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
        default="0.1.0-day43",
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
        default="day43-stub",
        description=(
            "Active inference backend identifier. Day 43 boots `day43-stub`; "
            "Day 48 switches cleanly to `onnx-runtime` without breaking HTTP routes."
        ),
    )
    inference_sla_ms: float = Field(
        default=12.0,
        gt=0.0,     # Must be strictly positive milliseconds (`< 12ms` Day 56 target)
        description="Target Day 56 Milestone per-prediction scoring budget in milliseconds (`<12ms`).",
    )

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
