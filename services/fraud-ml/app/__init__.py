"""NOVARIS Fraud Intelligence Service (`services/fraud-ml/app`).

Phase 4 — Fraud AI Engine (Days 43–48: FastAPI + EDA + Features + XGBoost + ONNX Serving).
Exposes the FastAPI ASGI service housing health probes, configuration,
Pydantic request/response contracts aligned with the Go API Gateway's
Circuit Breaker (`internal/resilience/fraud_scorer.go`), and live C++ ONNX
Runtime inference under a `< 12ms` real-time SLA.
"""

__version__ = "0.2.0-day48"
