"""NOVARIS Fraud Intelligence Service (`services/fraud-ml/app`).

Phase 4 — Fraud AI Engine (initiated Day 43: Python Service Setup).
Exposes the FastAPI ASGI service housing health probes, configuration,
Pydantic request/response contracts aligned with the Go API Gateway's
Circuit Breaker (`internal/resilience/fraud_scorer.go`), and future ONNX /
TreeSHAP real-time fraud scoring pipelines.
"""

__version__ = "0.1.0-day43"
