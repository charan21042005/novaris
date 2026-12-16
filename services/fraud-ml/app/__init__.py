"""NOVARIS Fraud Intelligence Service (`services/fraud-ml/app`).

Phase 4 — Fraud AI Engine (Days 43–54: FastAPI + EDA + Features + XGBoost + ONNX + TreeSHAP + Feast + Kafka + CircuitBreaker + Model Tuning).
Exposes the FastAPI ASGI service housing health probes, configuration,
Pydantic request/response contracts aligned with the Go API Gateway's
Circuit Breaker (`internal/resilience/fraud_scorer.go` + `fallback_rules.go`)
and Kafka pipeline (`internal/streaming/fraud_pipeline.go`), live C++ ONNX
Runtime inference under a `< 12ms` real-time SLA tuned to NOVARIS's Blueprint
`0-30 / 30-70 / 70-100` score bands, exact Lundberg TreeSHAP feature
attribution, Feast zero-skew online/offline serving, and controlled fault
injection (`healthy` / `error_503` / `latency_timeout`).
"""

__version__ = "0.2.8-day55"
