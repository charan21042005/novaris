"""NOVARIS Fraud Intelligence Service (`services/fraud-ml/app`).

Phase 4 — Fraud AI Engine (Days 43–51: FastAPI + EDA + Features + XGBoost + ONNX + TreeSHAP + Feast).
Exposes the FastAPI ASGI service housing health probes, configuration,
Pydantic request/response contracts aligned with the Go API Gateway's
Circuit Breaker (`internal/resilience/fraud_scorer.go`), live C++ ONNX
Runtime inference under a `< 12ms` real-time SLA, exact Lundberg TreeSHAP
feature attribution, Feast zero-skew online/offline serving, and audits.
"""

__version__ = "0.2.3-day51"
