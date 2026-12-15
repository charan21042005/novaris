# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 53: Rule Fallback & Circuit Breaker Parity)
# FILE: services/fraud-ml/app/rule_fallback.py
# PURPOSE: Pure-Stdlib Deterministic Multi-Factor Rule Engine & Fault Injection
#          Controller Mirroring Go `internal/resilience/{circuit_breaker,fallback_rules,fraud_scorer}.go`
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & DISTRIBUTED RESILIENCE PRIMER FOR BEGINNERS:
#
# 1. WHY DO PRODUCTION FRAUD ENGINES NEED A DETERMINISTIC RULE FALLBACK?
#    Suppose a payment gateway depends synchronously on an AI microservice
#    (`services/fraud-ml` running C++ ONNX + TreeSHAP). What happens if the ML pod
#    runs out of memory (`HTTP 503`), experiences a GC pause (`latency_timeout`),
#    or loses network connectivity?
#      - **Fail-Open (Blind Approval)**: Hackers notice your ML pod is slow and DDoS
#        it to get every $50,000 stolen-card charge auto-approved! Unacceptable!
#      - **Fail-Closed (Blind Block)**: Every coffee shop and grocery payment returns
#        HTTP 500 during an ML deploy — 100% revenue outage! Unacceptable!
#      - **Fail-Safe via Circuit Breaker + Multi-Factor Rule Fallback (Day 53)**:
#        1. Go's `CircuitBreaker` fails fast in `< 0.05 ms` once `FailureThreshold`
#           consecutive ML errors occur (`CLOSED -> OPEN`).
#        2. Go immediately evaluates deterministic O(1) risk heuristics (`fallback_rules.go`):
#             - Clear everyday low-risk charges (`CLEARED`, `12.0` risk)
#             - Flag medium-risk bursts / high dollar transfers / untrusted devices (`REVIEW`)
#             - Instantly block blatant automated attacks (`DECLINED`, `>= 25` tx/5m or
#               `>= $25,000` single transfer)
#        3. Every `CooldownTimeout`, `HALF_OPEN` lets one probe hit Python again; once
#           `SuccessThreshold` probes succeed, traffic smoothly returns to AI (`CLOSED`)!
#
# 2. WHY KEEP THIS MODULE 100% ZERO-TRAINER (`W7-AUD-01` AST COMPLIANCE)?
#    Because Day 49 (`week7_audit.py`) enforces that NO serving module under
#    `services/fraud-ml/app/` imports heavy training frameworks (`pandas`, `sklearn`,
#    `xgboost`, `scipy`, `shap`). This module uses ONLY Python standard library
#    (`dataclasses`, `datetime`, `time`, `typing`) and Pydantic schemas!
#
# 3. GO <-> PYTHON 1:1 RULE PARITY:
#    Every threshold, floor score, and rule tag (`rule_critical_amount_ge_25000_decline`,
#    `rule_high_amount_ge_5000_review`, `rule_velocity_5m_flood_ge_25_decline`,
#    `rule_velocity_5m_burst_ge_10_review`, `rule_velocity_1h_fanout_ge_20_review`,
#    `rule_untrusted_device_ge_1000_review`, `rule_cross_border_geo_hop_review`,
#    `rule_baseline_low_risk_clear`) matches `services/gateway/internal/resilience/fallback_rules.go`
#    character-for-character so Go & Python audits agree identically!
# ==============================================================================

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
import time
from typing import List, Optional

from app.schemas import (
    FaultInjectionMode,
    FaultModeResponse,
    FraudDecision,
    FraudScoreRequest,
    FraudScoreResponse,
    RuleFallbackAuditResponse,
    ShapFeatureFactor,
)


RULE_FALLBACK_SOURCE = "rule-fallback"


@dataclass(frozen=True)
class RuleFallbackPolicy:
    """Exact mirror of Go `resilience.RuleFallbackPolicy` (`fallback_rules.go`)."""

    review_amount_cents: int = 500_000           # $5,000.00 -> analyst REVIEW floor
    decline_amount_cents: int = 2_500_000        # $25,000.00 -> instant fraud DECLINED
    untrusted_review_amount_cents: int = 100_000 # $1,000.00 -> untrusted hardware threshold
    review_velocity_5m: int = 10                 # >= 10 txns in 5m -> REVIEW burst
    decline_velocity_5m: int = 25                # >= 25 txns in 5m -> DECLINED card-testing bot
    review_velocity_1h: int = 20                 # >= 20 txns in 1h -> REVIEW elevated fan-out


@dataclass
class FaultInjectionState:
    """App-scoped mutable state controlling `GET /v1/fault/status` & `POST /v1/fault/mode`.

    Keeping fault state on `app.state.fault_state` (never a module global!) guarantees
    concurrent FastAPI `TestClient` suites never cross-contaminate one another.
    """

    enabled: bool = True
    mode: FaultInjectionMode = "healthy"
    delay_ms: int = 150
    reason: str = "healthy-startup"
    triggered_503_count: int = 0
    triggered_timeout_count: int = 0
    healthy_served_count: int = 0
    updated_at: str = field(
        default_factory=lambda: datetime.now(timezone.utc).isoformat()
    )

    def snapshot(self) -> FaultModeResponse:
        """Return an immutable Pydantic telemetry view of current fault state."""
        return FaultModeResponse(
            fault_injection_enabled=self.enabled,
            mode=self.mode,
            delay_ms=self.delay_ms,
            reason=self.reason,
            triggered_503_count=self.triggered_503_count,
            triggered_timeout_count=self.triggered_timeout_count,
            healthy_served_count=self.healthy_served_count,
            updated_at=self.updated_at,
        )

    def update(self, mode: FaultInjectionMode, delay_ms: int, reason: str) -> FaultModeResponse:
        """Transition into `healthy`, `error_503`, or `latency_timeout` cleanly."""
        self.mode = mode
        self.delay_ms = int(delay_ms)
        self.reason = reason or "operator-toggle"
        self.updated_at = datetime.now(timezone.utc).isoformat()
        return self.snapshot()


def evaluate_fallback_rules(
    payload: FraudScoreRequest,
    policy: Optional[RuleFallbackPolicy] = None,
    fallback_reason: str = "circuit_open_manual_audit",
) -> RuleFallbackAuditResponse:
    """Evaluate NOVARIS's deterministic multi-factor fallback rule engine in `< 0.1 ms`.

    Mirrors Go `resilience.EvaluateFallbackRules` character-for-character so Python
    audit scripts and live Go Gateway checkout fallbacks never diverge.
    """
    t0_ns = time.perf_counter_ns()
    cfg = policy or RuleFallbackPolicy()

    rules: List[str] = []
    score = 12.0
    decision = FraudDecision.CLEARED

    def elevate(target_decision: FraudDecision, floor_score: float, rule_name: str) -> None:
        nonlocal score, decision
        rules.append(rule_name)
        if floor_score > score:
            score = floor_score
        if target_decision == FraudDecision.DECLINED:
            decision = FraudDecision.DECLINED
        elif target_decision == FraudDecision.REVIEW and decision == FraudDecision.CLEARED:
            decision = FraudDecision.REVIEW

    # Rule 1 & 2: Transaction Principal Thresholds ($5,000 REVIEW / $25,000 DECLINED)
    if payload.amount_cents >= cfg.decline_amount_cents:
        elevate(FraudDecision.DECLINED, 92.0, "rule_critical_amount_ge_25000_decline")
    elif payload.amount_cents >= cfg.review_amount_cents:
        elevate(FraudDecision.REVIEW, 75.0, "rule_high_amount_ge_5000_review")

    # Rule 3 & 4: 5-Minute Velocity Flood Protection (>= 10 REVIEW / >= 25 DECLINED)
    if payload.velocity_5m >= cfg.decline_velocity_5m:
        elevate(FraudDecision.DECLINED, 94.0, "rule_velocity_5m_flood_ge_25_decline")
    elif payload.velocity_5m >= cfg.review_velocity_5m:
        elevate(FraudDecision.REVIEW, 75.0, "rule_velocity_5m_burst_ge_10_review")

    # Rule 5: 1-Hour Multi-Recipient Fan-Out Escalation
    if payload.velocity_1h >= cfg.review_velocity_1h:
        elevate(FraudDecision.REVIEW, 74.0, "rule_velocity_1h_fanout_ge_20_review")

    # Rule 6: Untrusted Hardware + Medium-Dollar Guard ($1,000+ on untrusted device)
    trust_norm = (payload.device_trust or "trusted").strip().lower()
    if trust_norm == "untrusted" and payload.amount_cents >= cfg.untrusted_review_amount_cents:
        elevate(FraudDecision.REVIEW, 78.0, "rule_untrusted_device_ge_1000_review")

    # Rule 7: Cross-Continental Coordinate Anomaly During Degraded Mode
    if (
        payload.ip_latitude is not None
        and payload.ip_longitude is not None
        and payload.ip_longitude > 100.0
        and payload.ip_latitude > 20.0
    ):
        if payload.amount_cents >= cfg.untrusted_review_amount_cents or trust_norm == "untrusted":
            elevate(FraudDecision.REVIEW, 82.0, "rule_cross_border_geo_hop_review")

    if not rules:
        rules.append("rule_baseline_low_risk_clear")

    summary = (
        f"circuit-fallback-guard verdict={decision.value} score={score:.1f}% "
        f"triggered=[{', '.join(rules)}]"
    )
    eval_ms = round((time.perf_counter_ns() - t0_ns) / 1_000_000.0, 4)
    return RuleFallbackAuditResponse(
        transaction_id=payload.transaction_id,
        risk_score=score,
        decision=decision,
        fallback_used=True,
        source=RULE_FALLBACK_SOURCE,
        fallback_reason=fallback_reason,
        triggered_rules=rules,
        explanation_summary=summary,
        evaluation_ms=eval_ms,
    )


def build_rule_fallback_score_response(
    payload: FraudScoreRequest,
    fallback_reason: str = "circuit_open",
) -> FraudScoreResponse:
    """Convert rule evaluation into full `FraudScoreResponse` contract for parity audits."""
    audit = evaluate_fallback_rules(payload, fallback_reason=fallback_reason)
    trust_val = 0.0 if (payload.device_trust or "trusted").strip().lower() == "untrusted" else 1.0
    factors = [
        ShapFeatureFactor(
            feature="amount_cents",
            human_label="Transaction Amount (USD cents)",
            feature_value=float(payload.amount_cents),
            shap_log_odds=round((audit.risk_score - 12.0) * 0.03, 4),
            probability_delta_pct=round((audit.risk_score - 12.0) * 0.45, 2),
            abs_importance_share_pct=50.0,
            direction="increases_risk" if payload.amount_cents >= 500_000 else "decreases_risk",
        ),
        ShapFeatureFactor(
            feature="velocity_5m",
            human_label="5-Minute Velocity Burst",
            feature_value=float(payload.velocity_5m),
            shap_log_odds=round(float(payload.velocity_5m) * 0.05, 4),
            probability_delta_pct=round(float(payload.velocity_5m) * 1.2, 2),
            abs_importance_share_pct=30.0,
            direction="increases_risk" if payload.velocity_5m >= 10 else "decreases_risk",
        ),
        ShapFeatureFactor(
            feature="device_trust",
            human_label="Device Hardware Trust Status",
            feature_value=trust_val,
            shap_log_odds=0.0 if trust_val > 0.5 else 0.45,
            probability_delta_pct=0.0 if trust_val > 0.5 else 15.0,
            abs_importance_share_pct=20.0,
            direction="decreases_risk" if trust_val > 0.5 else "increases_risk",
        ),
    ]
    return FraudScoreResponse(
        transaction_id=audit.transaction_id,
        risk_score=audit.risk_score,
        decision=audit.decision,
        fallback_used=True,
        source=RULE_FALLBACK_SOURCE,
        model_version="rule-fallback-v1",
        inference_ms=audit.evaluation_ms,
        explanation_factors=factors,
        explanation_summary=audit.explanation_summary,
        explanation_ms=audit.evaluation_ms,
    )
