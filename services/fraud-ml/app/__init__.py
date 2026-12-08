"""NOVARIS Fraud Intelligence Service (`services/fraud-ml/app`).

Phase 4 — Fraud AI Engine (Days 43–49: FastAPI + EDA + Features + XGBoost + ONNX Serving + Week 7 Audit).
Exposes the FastAPI ASGI service housing health probes, configuration,
Pydantic request/response contracts aligned with the Go API Gateway's
Circuit Breaker (`internal/resilience/fraud_scorer.go`), live C++ ONNX
Runtime inference under a `< 12ms` real-time SLA, and automated Week 7 audits.
"""

__version__ = "0.2.1-day49"
