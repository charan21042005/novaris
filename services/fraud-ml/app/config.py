# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/app/config.py
# PURPOSE: Centralized Environment-Driven Configuration (`12-Factor App` Settings)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & DISTRIBUTED SYSTEMS PRIMER FOR BEGINNERS:
#
# 1. WHY USE PYDANTIC `BaseSettings` INSTEAD OF RAW `os.getenv(...)`?
#    Imagine accidentally setting `NOVARIS_FRAUD_ML_PORT=abc` in Kubernetes or a
#    Docker Compose file. Raw `os.getenv()` returns `"abc"` and crashes deep inside
#    socket binding with an ugly traceback later. `BaseSettings` parses, casts,
#    and validates EVERY configuration knob AT PROCESS STARTUP (`Fail-Fast`)!
#
# 2. WHY PREFIX VARIABLES WITH `NOVARIS_FRAUD_ML_`?
#    In shared developer shells or CI runners that host Go (`NOVARIS_PORT`),
#    PostgreSQL, Redis, and Kafka variables simultaneously, explicit env var
#    namespacing prevents subtle cross-service configuration collisions.
# ==============================================================================

from functools import lru_cache
from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Typed, immutable runtime settings for the NOVARIS Fraud AI FastAPI service."""

    # Human-readable service metadata displayed in `/`, `/healthz`, and OpenAPI `/docs`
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
        description="Deployment tier (`development`, `staging`, `production`).",
    )

    # HTTP listener host and port (`8090` avoids colliding with Go Gateway `8080`,
    # PostgreSQL `5432`, Redis `6379`, Kafka `9092`, and Next.js frontend `3000`)
    host: str = Field(
        default="0.0.0.0",
        description="Network bind address passed to Uvicorn ASGI worker.",
    )
    port: int = Field(
        default=8090,
        ge=1,
        le=65535,
        description="TCP port exposing FastAPI endpoints (`/`, `/healthz`, `/ready`, `/v1/score`).",
    )
    log_level: str = Field(
        default="info",
        description="Uvicorn & application log verbosity level.",
    )

    # Inference & SLA governance budgets aligning with ADR-0011 / ADR-0016
    model_mode: str = Field(
        default="day43-stub",
        description=(
            "Active inference backend identifier. Day 43 boots `day43-stub`; "
            "Day 48 switches cleanly to `onnx-runtime` without breaking HTTP routes."
        ),
    )
    inference_sla_ms: float = Field(
        default=12.0,
        gt=0.0,
        description="Target Day 56 Milestone per-prediction scoring budget in milliseconds (`<12ms`).",
    )

    # Automatically bind any environment variable prefixed with `NOVARIS_FRAUD_ML_`
    # (for example, `NOVARIS_FRAUD_ML_PORT=18090` overrides `settings.port`).
    model_config = SettingsConfigDict(
        env_prefix="NOVARIS_FRAUD_ML_",
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        frozen=True,
    )


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    """Return a cached Settings singleton so dependencies share zero-overhead config."""
    return Settings()
