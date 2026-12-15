// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 RESILIENCE: Deterministic Rule-Based Fallback Engine (`Day 53`)
// FILE: services/gateway/internal/resilience/fallback_rules.go
// PURPOSE: Multi-Factor Deterministic Rule Scoring Executed Automatically When
//          Phase 3's `CircuitBreaker` Trips OPEN or Downstream `services/fraud-ml` Fails
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW ("WHY RULE-BASED FALLBACK BEATS FAILING CLOSED"):
//
// In Martin Fowler's classic CircuitBreaker blueprint (`Day 53 R1`), preventing cascading
// thread exhaustion is only half the battle — the caller STILL needs a degraded decision!
// Consider the two naive extremes when `services/fraud-ml` crashes (`HTTP 503`) or stalls:
//   1. Fail Closed (Reject 100% of Payments):
//      Every cardholder buying groceries or coffee gets declined cleanly with a network error!
//      Your bank loses 100% of checkout revenue during a 2-minute ML restart.
//   2. Fail Open Blindly (Approve 100% of Payments):
//      Fraudsters monitoring outage windows fire unlimited `$30,000` wires or 50 card-tests/sec
//      straight into PostgreSQL without ANY risk inspection!
//
// NOVARIS's **Multi-Factor RuleFallbackPolicy** threads the needle safely (`AP` Availability):
//   - Low-dollar, low-velocity payments from trusted devices clear (`CLEARED`, `12.0` risk)
//     preserving normal commerce seamlessly during ML restarts.
//   - Suspicious bursts (`>= 10` tx / 5m), large amounts (`>= $5,000`), high 1h fan-out
//     (`>= 20` tx), or untrusted hardware over `$1,000` route to **`REVIEW`** for compliance
//     analyst verification instead of blind settlement!
//   - Extreme whales (`>= $25,000`) or extreme bot floods (`>= 25` tx / 5m) block immediately
//     (`DECLINED`) so attackers cannot exploit a degraded ML window!
//   - Every verdict records exact `TriggeredRules` strings & `Summary` for regulatory audit!
// ==============================================================================

package resilience

import (
	"fmt"
	"strings"
)

// RuleFallbackPolicy configures deterministic degraded scoring thresholds when ML is unavailable.
type RuleFallbackPolicy struct {
	// ReviewAmountCents ($5,000 default) quarantines high-value transactions into `REVIEW`.
	ReviewAmountCents int64 `json:"review_amount_cents"`

	// DeclineAmountCents ($25,000 default) blocks extraordinary unscreened transfers immediately.
	DeclineAmountCents int64 `json:"decline_amount_cents"`

	// UntrustedReviewAmountCents ($1,000 default) lowers tolerance when `DeviceTrust == "untrusted"`.
	UntrustedReviewAmountCents int64 `json:"untrusted_review_amount_cents"`

	// ReviewVelocity5M (10 tx/5m default) flags rapid-fire velocity bursts into `REVIEW`.
	ReviewVelocity5M int64 `json:"review_velocity_5m"`

	// DeclineVelocity5M (25 tx/5m default) blocks automated card-testing bot floods immediately.
	DeclineVelocity5M int64 `json:"decline_velocity_5m"`

	// ReviewVelocity1H (20 tx/1h default) quarantines wide 1-hour account fan-out bursts.
	ReviewVelocity1H int64 `json:"review_velocity_1h"`
}

// DefaultRuleFallbackPolicy returns NOVARIS's enterprise ADR-0011 degraded fallback thresholds.
func DefaultRuleFallbackPolicy() RuleFallbackPolicy {
	return RuleFallbackPolicy{
		ReviewAmountCents:          500000,  // $5,000.00
		DeclineAmountCents:         2500000, // $25,000.00
		UntrustedReviewAmountCents: 100000,  // $1,000.00
		ReviewVelocity5M:           10,
		DeclineVelocity5M:          25,
		ReviewVelocity1H:           20,
	}
}

// RuleFallbackEvaluation captures the deterministic fallback score, ADR-0011 decision, and audit trail.
type RuleFallbackEvaluation struct {
	RiskScore      float64       `json:"risk_score"`
	Decision       FraudDecision `json:"decision"`
	TriggeredRules []string      `json:"triggered_rules"`
	Summary        string        `json:"summary"`
}

// EvaluateFallbackRules deterministically scores a `FraudScoreRequest` using ordered financial heuristics
// whenever `ResilientFraudScorer` isolates downstream `services/fraud-ml` failures.
func EvaluateFallbackRules(req FraudScoreRequest, policy RuleFallbackPolicy) RuleFallbackEvaluation {
	// Populate safe defaults if caller passes zero-initialized policy fields:
	def := DefaultRuleFallbackPolicy()
	if policy.ReviewAmountCents <= 0 {
		policy.ReviewAmountCents = def.ReviewAmountCents
	}
	if policy.DeclineAmountCents <= 0 {
		policy.DeclineAmountCents = def.DeclineAmountCents
	}
	if policy.UntrustedReviewAmountCents <= 0 {
		policy.UntrustedReviewAmountCents = def.UntrustedReviewAmountCents
	}
	if policy.ReviewVelocity5M <= 0 {
		policy.ReviewVelocity5M = def.ReviewVelocity5M
	}
	if policy.DeclineVelocity5M <= 0 {
		policy.DeclineVelocity5M = def.DeclineVelocity5M
	}
	if policy.ReviewVelocity1H <= 0 {
		policy.ReviewVelocity1H = def.ReviewVelocity1H
	}

	rules := make([]string, 0, 4)
	score := 12.0
	decision := DecisionCleared

	elevate := func(targetDecision FraudDecision, floorScore float64, ruleName string) {
		rules = append(rules, ruleName)
		if floorScore > score {
			score = floorScore
		}
		if targetDecision == DecisionDeclined {
			decision = DecisionDeclined
		} else if targetDecision == DecisionReview && decision == DecisionCleared {
			decision = DecisionReview
		}
	}

	// Rule 1 & 2: Transaction Principal Thresholds ($5,000 REVIEW / $25,000 DECLINED):
	if req.AmountCents >= policy.DeclineAmountCents {
		elevate(DecisionDeclined, 92.0, "rule_critical_amount_ge_25000_decline")
	} else if req.AmountCents >= policy.ReviewAmountCents {
		elevate(DecisionReview, 75.0, "rule_high_amount_ge_5000_review")
	}

	// Rule 3 & 4: 5-Minute Velocity Flood Protection (>= 10 REVIEW / >= 25 DECLINED):
	if req.Velocity5M >= policy.DeclineVelocity5M {
		elevate(DecisionDeclined, 94.0, "rule_velocity_5m_flood_ge_25_decline")
	} else if req.Velocity5M >= policy.ReviewVelocity5M {
		elevate(DecisionReview, 75.0, "rule_velocity_5m_burst_ge_10_review")
	}

	// Rule 5: 1-Hour Multi-Recipient Fan-Out Escalation:
	if req.Velocity1H >= policy.ReviewVelocity1H {
		elevate(DecisionReview, 74.0, "rule_velocity_1h_fanout_ge_20_review")
	}

	// Rule 6: Untrusted Hardware + Medium-Dollar Guard ($1,000+ on untrusted device):
	if strings.EqualFold(strings.TrimSpace(req.DeviceTrust), "untrusted") && req.AmountCents >= policy.UntrustedReviewAmountCents {
		elevate(DecisionReview, 78.0, "rule_untrusted_device_ge_1000_review")
	}

	// Rule 7: Cross-Continental Coordinate Anomaly During Degraded Mode:
	if req.IPLatitude != nil && req.IPLongitude != nil && (*req.IPLongitude > 100.0 && *req.IPLatitude > 20.0) {
		if req.AmountCents >= policy.UntrustedReviewAmountCents || strings.EqualFold(req.DeviceTrust, "untrusted") {
			elevate(DecisionReview, 82.0, "rule_cross_border_geo_hop_review")
		}
	}

	// Default clear reason when no high-risk guard triggers:
	if len(rules) == 0 {
		rules = append(rules, "rule_baseline_low_risk_clear")
	}

	summary := fmt.Sprintf("circuit-fallback-guard verdict=%s score=%.1f%% triggered=[%s]",
		decision, score, strings.Join(rules, ", "))

	return RuleFallbackEvaluation{
		RiskScore:      score,
		Decision:       decision,
		TriggeredRules: rules,
		Summary:        summary,
	}
}
