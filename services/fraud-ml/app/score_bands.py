# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 54: Blueprint Score-Band Classifier)
# FILE: services/fraud-ml/app/score_bands.py
# PURPOSE: Zero-Trainer Pure-Stdlib Blueprint Score Band Classifier (`0-30 /
#          30-70 / 70-100`) Shared Across Live ONNX HTTP Serving & Calibration CLI
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & FINTECH DECISION THRESHOLD PRIMER FOR BEGINNERS:
#
# 1. WHY CONVERT A CONTINUOUS SCORE `[0.0 .. 100.0]` INTO THREE BUSINESS BANDS?
#    Machine Learning models (XGBoost / ONNX) output a smooth number such as
#    `24.8` or `63.1`, NOT a business decision! Operations teams need concrete actions:
#      - **Band 1 (`0 <= score < 30`) -> `CLEARED` (`Approve`):**
#        Low-risk checkout clears automatically into settlement (`< 12 ms`).
#      - **Band 2 (`30 <= score < 70`) -> `REVIEW` (`Hold for Human Triage`):**
#        Ambiguous risk triggers asynchronous analyst inspection inside Day 5's
#        PostgreSQL `fraud_reviews` table (`migrations/002_fraud_and_features.sql`:
#        "When transactions fall into the ambiguous risk band (Risk Score 30 - 70)")!
#      - **Band 3 (`70 <= score <= 100`) -> `DECLINED` (`Automated Decline`):**
#        High-confidence fraud stops immediately before touching ledger balances!
#
# 2. WHY SEPARATE `score_bands.py` FROM OFFLINE `threshold_tuning.py`?
#    `threshold_tuning.py` imports `scikit-learn` (`precision_recall_curve`, `f1_score`)
#    to analyze holdout Kaggle datasets and prove optimality visually & numerically.
#    By keeping `score_bands.py` 100% stdlib + Pydantic (`W7-AUD-01` zero-trainer
#    AST isolation!), `app/main.py` and `app/onnx_serving.py` serve live traffic
#    using tuned Blueprint bands WITHOUT ever pulling `sklearn` into runtime RAM!
# ==============================================================================

from __future__ import annotations

from dataclasses import dataclass
from typing import Dict, Tuple

from app.schemas import FraudDecision


BLUEPRINT_APPROVE_UPPER = 30.0
BLUEPRINT_DECLINE_LOWER = 70.0
BLUEPRINT_SPEC_ID = "novaris-blueprint-0-30-70-100"


@dataclass(frozen=True)
class ScoreBandClassification:
    """Immutable result mapping one continuous `[0, 100]` score into Blueprint action bands."""

    risk_score: float
    fraud_probability: float
    decision: FraudDecision
    band_label: str
    band_range: str
    action_description: str
    approve_upper_threshold: float
    decline_lower_threshold: float
    matches_blueprint_spec: bool


def validate_band_bounds(approve_upper: float, decline_lower: float) -> Tuple[float, float]:
    """Ensure threshold ordering strictly satisfies `0.0 < approve_upper < decline_lower < 100.0`."""
    low = float(approve_upper)
    high = float(decline_lower)
    if not (0.0 < low < high < 100.0):
        raise ValueError(
            f"Invalid score bands: require 0 < approve_upper ({low}) < decline_lower ({high}) < 100"
        )
    return low, high


def is_blueprint_spec(approve_upper: float, decline_lower: float) -> bool:
    """Confirm exact Day 54 L3 match (`0-30 / 30-70 / 70-100`)."""
    return (
        abs(float(approve_upper) - BLUEPRINT_APPROVE_UPPER) < 1e-9
        and abs(float(decline_lower) - BLUEPRINT_DECLINE_LOWER) < 1e-9
    )


def classify_score_to_band(
    risk_score: float,
    *,
    approve_upper: float = BLUEPRINT_APPROVE_UPPER,
    decline_lower: float = BLUEPRINT_DECLINE_LOWER,
) -> ScoreBandClassification:
    """Map `[0, 100]` risk score cleanly onto NOVARIS's Blueprint `0-30 / 30-70 / 70-100` tiers.

    Boundary Intervals (Right-Half-Open Partition Covers `[0, 100]` With Zero Gaps):
      - `[0, approve_upper)`                -> `CLEARED`  (`0-30 APPROVE`)
      - `[approve_upper, decline_lower)`    -> `REVIEW`   (`30-70 REVIEW`)
      - `[decline_lower, 100]`              -> `DECLINED` (`70-100 DECLINE`)
    """
    # Step 1: Validate ordered bounds (`0 < approve_upper < decline_lower < 100`) before scoring so
    # an inverted config (`approve=70, decline=30`) fails loudly rather than silently dropping `REVIEW`!
    low, high = validate_band_bounds(approve_upper, decline_lower)
    # Clamp continuous risk into strict percentage domain `[0.0, 100.0]` (`4` decimal precision):
    score = round(min(max(float(risk_score), 0.0), 100.0), 4)
    prob = round(score / 100.0, 6)
    blueprint_exact = is_blueprint_spec(low, high)

    # IMPORTANT EVALUATION ORDER: Test `>= high` (`70.0`) BEFORE `>= low` (`30.0`) so exact integers
    # partition cleanly with zero gaps or overlaps: `[0, 30) | [30, 70) | [70, 100]`.
    if score >= high:
        return ScoreBandClassification(
            risk_score=score,
            fraud_probability=prob,
            decision=FraudDecision.DECLINED,
            band_label="DECLINE",
            band_range=f"{int(high)}-100",
            action_description="Automated pre-settlement fraud block (`novaris.tx.declined` / HTTP 403)",
            approve_upper_threshold=low,
            decline_lower_threshold=high,
            matches_blueprint_spec=blueprint_exact,
        )

    if score >= low:
        return ScoreBandClassification(
            risk_score=score,
            fraud_probability=prob,
            decision=FraudDecision.REVIEW,
            band_label="REVIEW",
            band_range=f"{int(low)}-{int(high)}",
            action_description="Hold for compliance analyst verification (`fraud_reviews` SQL + `novaris.tx.fraud_reviews`)",
            approve_upper_threshold=low,
            decline_lower_threshold=high,
            matches_blueprint_spec=blueprint_exact,
        )

    return ScoreBandClassification(
        risk_score=score,
        fraud_probability=prob,
        decision=FraudDecision.CLEARED,
        band_label="APPROVE",
        band_range=f"0-{int(low)}",
        action_description="Auto-approve straight into settlement (`novaris.tx.fraud_cleared`)",
        approve_upper_threshold=low,
        decline_lower_threshold=high,
        matches_blueprint_spec=blueprint_exact,
    )


def describe_blueprint_bands(
    approve_upper: float = BLUEPRINT_APPROVE_UPPER,
    decline_lower: float = BLUEPRINT_DECLINE_LOWER,
) -> Dict[str, Dict[str, object]]:
    """Build structured Blueprint threshold manifest verifying `0-30 / 30-70 / 70-100` invariants."""
    low, high = validate_band_bounds(approve_upper, decline_lower)
    return {
        "approve": {
            "band": f"0-{int(low)}",
            "min_inclusive": 0.0,
            "max_exclusive": low,
            "decision": FraudDecision.CLEARED.value,
            "kafka_topic": "novaris.tx.fraud_cleared",
        },
        "review": {
            "band": f"{int(low)}-{int(high)}",
            "min_inclusive": low,
            "max_exclusive": high,
            "decision": FraudDecision.REVIEW.value,
            "kafka_topic": "novaris.tx.fraud_reviews",
        },
        "decline": {
            "band": f"{int(high)}-100",
            "min_inclusive": high,
            "max_inclusive": 100.0,
            "decision": FraudDecision.DECLINED.value,
            "kafka_topic": "novaris.tx.declined",
        },
    }
