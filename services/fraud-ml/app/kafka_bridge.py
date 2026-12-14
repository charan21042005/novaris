# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 52: Event-Driven Kafka Serving Bridge)
# FILE: services/fraud-ml/app/kafka_bridge.py
# PURPOSE: Zero-Trainer-Import Bridge Translating Go `novaris.tx.enriched` Events
#          into Live ONNX + TreeSHAP + Feast `FraudScoreRequest` Payloads, Computing
#          Kafka Murmur2 Partition Affinity (`PayerID`), and Routing Verdicts onto
#          `novaris.tx.fraud_cleared`, `novaris.tx.fraud_reviews`, `novaris.tx.declined`
# ==============================================================================
#
# 📚 BEGINNER COMPUTER SCIENCE NOTE ("WHAT DOES THIS MODULE DO WITHOUT `kafka-python`?"):
#
# In NOVARIS, Apache Kafka protocol I/O in production is driven by Go's high-throughput
# `segmentio/kafka-go` consumer workers (`services/gateway/cmd/fraudconsumer`), NOT by slow
# single-threaded Python loops.
# However, both the Go Kafka worker AND Python's `POST /v1/kafka/score-enriched` debug/bridge
# endpoint must agree 100% on:
#   1. Feature Projection: How `EnrichedTransactionEvent` (`payer_tx_count_5m`, `geo_hop_risk`,
#      `device_trust_score`, `enriched_at`) maps to `FraudScoreRequest` -> ONNX Runtime.
#   2. Decision Topic Routing:
#        - `CLEARED`  (score < 70)    -> `novaris.tx.fraud_cleared`
#        - `REVIEW`   (70 <= score < 90) -> `novaris.tx.fraud_reviews`
#        - `DECLINED` (score >= 90)   -> `novaris.tx.declined`
#   3. Exact Murmur2 Partition Hashing: Both Go (`Murmur2Balancer`) and Python compute the
#      EXACT SAME 32-bit unsigned positive hash `(murmur2(PayerID) & 0x7fffffff) % partitions`!
# Notice this file uses ONLY stdlib (`datetime`, `uuid`, `typing`) + `app.schemas`/`app.config`
# so Day 49's zero-training AST audit (`W7-AUD-01`) passes unconditionally!
# ==============================================================================

from __future__ import annotations

from datetime import datetime, timezone
from typing import Tuple
import uuid

from app.config import Settings
from app.schemas import (
    FraudDecision,
    FraudScoreRequest,
    FraudScoreResponse,
    KafkaEnrichedTransactionEvent,
    KafkaScoredEventResponse,
)

# Byte-identical Apache Kafka Java / librdkafka / segmentio Murmur2 constants:
_KAFKA_MURMUR2_SEED = 0x9747B28C
_MURMUR2_M = 0x5BD1E995
_MURMUR2_R = 24


def compute_kafka_murmur2_partition(key: str, num_partitions: int = 3) -> int:
    """Compute Apache Kafka's canonical Murmur2 partition index matching Go `segmentio/kafka-go`.

    Algorithm: Kafka's `org.apache.kafka.common.utils.Utils.murmur2` processes 4-byte
    little-endian chunks with multiplier `0x5bd1e995` and seed `0x9747b28c`, then masks the
    sign bit (`h & 0x7fffffff`) before taking modulo `num_partitions` (`toPositive % n`).
    """
    if num_partitions <= 1 or not key:
        return 0

    data = key.encode("utf-8")
    length = len(data)
    h = (_KAFKA_MURMUR2_SEED ^ length) & 0xFFFFFFFF

    num_blocks = length // 4
    for i in range(num_blocks):
        i4 = i * 4
        k = (
            data[i4]
            | (data[i4 + 1] << 8)
            | (data[i4 + 2] << 16)
            | (data[i4 + 3] << 24)
        ) & 0xFFFFFFFF
        k = (k * _MURMUR2_M) & 0xFFFFFFFF
        k ^= (k >> _MURMUR2_R) & 0xFFFFFFFF
        k = (k * _MURMUR2_M) & 0xFFFFFFFF
        h = (h * _MURMUR2_M) & 0xFFFFFFFF
        h ^= k

    rem = length % 4
    base = length - rem
    if rem >= 3:
        h ^= (data[base + 2] & 0xFF) << 16
    if rem >= 2:
        h ^= (data[base + 1] & 0xFF) << 8
    if rem >= 1:
        h ^= data[base] & 0xFF
        h = (h * _MURMUR2_M) & 0xFFFFFFFF

    h ^= (h >> 13) & 0xFFFFFFFF
    h = (h * _MURMUR2_M) & 0xFFFFFFFF
    h ^= (h >> 15) & 0xFFFFFFFF

    return (h & 0x7FFFFFFF) % num_partitions


def route_decision_to_kafka_topic(
    decision: FraudDecision,
    settings: Settings,
) -> Tuple[str, str]:
    """Map an ADR-0011 FraudDecision verdict onto its canonical Kafka output topic & event type."""
    if decision == FraudDecision.CLEARED:
        return settings.kafka_cleared_topic, "novaris.tx.fraud_cleared"
    if decision == FraudDecision.REVIEW:
        return settings.kafka_reviews_topic, "novaris.tx.fraud_reviews"
    if decision == FraudDecision.DECLINED:
        return settings.kafka_declined_topic, "novaris.tx.declined"
    raise ValueError(f"Unsupported fraud decision verdict: {decision!r}")


def _extract_time_seconds(enriched_at: str | None) -> float:
    """Parse an ISO-8601 UTC timestamp string into seconds-since-midnight cleanly."""
    if not enriched_at:
        return 43200.0
    try:
        dt = datetime.fromisoformat(enriched_at.replace("Z", "+00:00"))
        return float(dt.hour * 3600 + dt.minute * 60 + dt.second)
    except ValueError:
        return 43200.0


def project_enriched_event_to_score_request(
    evt: KafkaEnrichedTransactionEvent,
) -> FraudScoreRequest:
    """Translate a Go `EnrichedTransactionEvent` Kafka record into `FraudScoreRequest`.

    Mirrors `services/gateway/internal/streaming/events_fraud.go::BuildFraudScoreRequest`
    1:1 so direct Python Kafka calls and Go Kafka workers produce identical inputs!
    """
    feat = evt.features
    velocity_1h = max(1, feat.payer_tx_count_5m, feat.payer_distinct_payees_1h * 2)

    if feat.device_trust_score < 0.35:
        device_trust = "untrusted"
    elif feat.device_trust_score < 0.70 or not feat.device_match:
        device_trust = "unknown"
    else:
        device_trust = "trusted"

    ip_lat: float | None = None
    ip_lon: float | None = None
    if feat.geo_hop_risk or feat.ip_distance_km >= 1000.0:
        ip_lat, ip_lon = 35.6762, 139.6503
    elif feat.ip_distance_km > 0.0:
        ip_lat, ip_lon = 40.7128, -74.0060

    return FraudScoreRequest(
        transaction_id=evt.transaction_id,
        account_id=evt.payer_id,
        amount_cents=evt.amount_cents,
        velocity_5m=feat.payer_tx_count_5m,
        velocity_1h=velocity_1h,
        device_trust=device_trust,
        ip_latitude=ip_lat,
        ip_longitude=ip_lon,
        time_seconds=_extract_time_seconds(feat.enriched_at),
        raw_tabular=evt.raw_tabular,
        use_feast_online=evt.use_feast_online,
    )


def build_kafka_scored_event(
    evt: KafkaEnrichedTransactionEvent,
    scored: FraudScoreResponse,
    settings: Settings,
) -> KafkaScoredEventResponse:
    """Assemble the immutable downstream Kafka verdict record keyed by `evt.payer_id`."""
    target_topic, event_type = route_decision_to_kafka_topic(scored.decision, settings)
    partition = compute_kafka_murmur2_partition(evt.payer_id, settings.kafka_default_partitions)

    return KafkaScoredEventResponse(
        event_id=str(uuid.uuid4()),
        event_type=event_type,
        version=evt.version or "1.0",
        transaction_id=evt.transaction_id,
        payer_id=evt.payer_id,
        payee_id=evt.payee_id,
        amount_cents=evt.amount_cents,
        currency=evt.currency,
        merchant_id=evt.merchant_id,
        account_seq=evt.account_seq,
        risk_score=scored.risk_score,
        decision=scored.decision,
        target_topic=target_topic,
        partition_key=evt.payer_id,
        kafka_partition=partition,
        source=scored.source,
        model_version=scored.model_version,
        fallback_used=scored.fallback_used,
        inference_ms=scored.inference_ms,
        explanation_ms=scored.explanation_ms,
        shap_base_value=scored.shap_base_value,
        explanation_summary=scored.explanation_summary,
        explanation_factors=scored.explanation_factors,
        feature_store_version=evt.features.feature_store_version,
        timestamp=datetime.now(timezone.utc).isoformat(),
    )
