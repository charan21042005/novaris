# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 52: Kafka Integration Test Suite)
# FILE: services/fraud-ml/tests/test_day52_kafka.py
# PURPOSE: Automated Proof of Zero-Trainer AST Isolation in `kafka_bridge.py`,
#          Canonical Apache Kafka Murmur2 Hashing, Enriched Transaction Event
#          Projection -> Live C++ ONNX + TreeSHAP + Feast Scoring -> Decision Topic
#          Routing (`fraud_cleared` / `fraud_reviews` / `declined`), and SLA Compliance
# ==============================================================================
#
# 🚀 HOW TO RUN JUST THIS DAY 52 TEST SUITE:
#   cd services/fraud-ml
#   .\.venv\Scripts\python.exe -m pytest tests/test_day52_kafka.py -v
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path

from fastapi.testclient import TestClient

from app.cli_kafka import (
    run_day52_kafka_certification,
    write_day52_kafka_artifacts,
)
from app.config import Settings
from app.kafka_bridge import (
    compute_kafka_murmur2_partition,
    project_enriched_event_to_score_request,
    route_decision_to_kafka_topic,
)
from app.main import create_app
from app.schemas import FraudDecision, KafkaEnrichedTransactionEvent
from app.week7_audit import audit_serving_ast_excludes_training_imports


def _service_root() -> Path:
    return Path(__file__).resolve().parent.parent


def _day52_settings() -> Settings:
    root = _service_root()
    return Settings(
        environment="test",
        model_mode="onnx-runtime",
        onnx_model_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx"),
        onnx_meta_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"),
        shap_enabled=True,
        shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json"),
        shap_top_k_factors=5,
        shap_warmup_iterations=2,
        feast_enabled=True,
        feast_repo_path="feature_repo",
        feast_feature_service_name="novaris_fraud_v1",
        feast_materialize_rows=300,
    )


def test_day52_ast_excludes_training_imports_from_kafka_bridge() -> None:
    """Ensure `kafka_bridge.py` and HTTP runtime remain 100% free of trainer dependencies."""
    violations = audit_serving_ast_excludes_training_imports(
        _service_root() / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py", "kafka_bridge.py"),
    )
    assert violations == [], f"Unexpected trainer imports leaked: {violations}"


def test_day52_murmur2_determinism_and_decision_topic_mapping() -> None:
    """Verify Kafka Murmur2 key routing determinism and 3-tier decision topic contracts."""
    cfg = _day52_settings()
    p1 = compute_kafka_murmur2_partition("acct-alice-001", 3)
    assert 0 <= p1 < 3
    for _ in range(100):
        assert compute_kafka_murmur2_partition("acct-alice-001", 3) == p1

    assert route_decision_to_kafka_topic(FraudDecision.CLEARED, cfg)[0] == "novaris.tx.fraud_cleared"
    assert route_decision_to_kafka_topic(FraudDecision.REVIEW, cfg)[0] == "novaris.tx.fraud_reviews"
    assert route_decision_to_kafka_topic(FraudDecision.DECLINED, cfg)[0] == "novaris.tx.declined"


def test_day52_enriched_event_projection_matches_go_rules() -> None:
    """Verify Go `EnrichedTransactionEvent` JSON maps cleanly to `FraudScoreRequest`."""
    raw_event = {
        "transaction_id": "tx-d52-proj-01",
        "payer_id": "acct-bob-002",
        "payee_id": "acct-crypto-91",
        "amount_cents": 450000,
        "currency": "USD",
        "features": {
            "payer_tx_count_5m": 8,
            "payer_distinct_payees_1h": 5,
            "device_trust_score": 0.25,
            "device_match": False,
            "geo_hop_risk": True,
            "ip_distance_km": 9400.0,
            "enriched_at": "2026-12-14T02:30:00Z",
        },
    }
    evt = KafkaEnrichedTransactionEvent(**raw_event)
    req = project_enriched_event_to_score_request(evt)
    assert req.transaction_id == "tx-d52-proj-01"
    assert req.account_id == "acct-bob-002"
    assert req.device_trust == "untrusted"
    assert req.velocity_1h == 10  # max(8, 5*2)
    assert req.ip_latitude == 35.6762
    assert req.time_seconds == 2 * 3600 + 30 * 60


def test_day52_live_kafka_bridge_endpoint_scores_and_routes_onnx_verdicts() -> None:
    """Confirm `POST /v1/kafka/score-enriched` scores live events with C++ ONNX + TreeSHAP + Feast."""
    cfg = _day52_settings()
    with TestClient(create_app(cfg)) as client:
        # 1. Legit transaction hydrated from Feast Online Store -> CLEARED on novaris.tx.fraud_cleared
        legit_resp = client.post(
            "/v1/kafka/score-enriched",
            json={
                "transaction_id": "tx-kaggle-row0",
                "payer_id": "acct-alice-001",
                "payee_id": "acct-bakery-01",
                "amount_cents": 14962,
                "use_feast_online": True,
                "features": {"payer_tx_count_5m": 1, "device_trust_score": 0.95},
            },
        )
        assert legit_resp.status_code == 200
        legit_body = legit_resp.json()
        assert legit_body["fallback_used"] is False
        assert "onnx" in legit_body["source"]
        assert legit_body["decision"] == "CLEARED"
        assert legit_body["target_topic"] == "novaris.tx.fraud_cleared"
        assert len(legit_body["explanation_factors"]) > 0

        # 2. Known fraud transaction from Feast Online Store -> DECLINED on novaris.tx.declined + SAME partition
        fraud_resp = client.post(
            "/v1/kafka/score-enriched",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "payer_id": "acct-alice-001",
                "payee_id": "acct-mule-999",
                "amount_cents": 52900,
                "use_feast_online": True,
                "features": {"payer_tx_count_5m": 11, "device_trust_score": 0.15, "geo_hop_risk": True},
            },
        )
        assert fraud_resp.status_code == 200
        fraud_body = fraud_resp.json()
        assert fraud_body["decision"] == "DECLINED"
        assert fraud_body["target_topic"] == "novaris.tx.declined"
        assert fraud_body["risk_score"] >= 90.0
        assert fraud_body["kafka_partition"] == legit_body["kafka_partition"]

        # 3. Malformed payload (zero cents) -> rejected with HTTP 422 before hitting C++ ORT
        bad_resp = client.post(
            "/v1/kafka/score-enriched",
            json={"transaction_id": "tx-bad", "payer_id": "acct-1", "amount_cents": 0},
        )
        assert bad_resp.status_code == 422


def test_day52_cli_kafka_certifier_and_report_artifacts(tmp_path: Path) -> None:
    """Verify 4/4 Day 52 CLI certification gates and styled JSON/Markdown report persistence."""
    report = run_day52_kafka_certification(num_requests=25, settings=_day52_settings())
    assert report.all_passed is True
    assert len(report.stages) == 4
    assert all(st.passed for st in report.stages)
    assert report.latency_metrics["server_e2e_p99_ms"] < 12.0

    paths = write_day52_kafka_artifacts(report, tmp_path)
    assert paths["json_path"].exists() and paths["md_path"].exists()
    loaded = json.loads(paths["json_path"].read_text(encoding="utf-8"))
    assert loaded["all_passed"] is True
    md_text = paths["md_path"].read_text(encoding="utf-8")
    assert "../../../assets/banner.svg" in md_text
    assert "novaris.tx.fraud_cleared" in md_text
