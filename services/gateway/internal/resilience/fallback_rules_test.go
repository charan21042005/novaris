// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / DAY 53 TESTS: Deterministic Rule-Based Fallback Engine Verification
// FILE: services/gateway/internal/resilience/fallback_rules_test.go
// PURPOSE: Certify Every Tier (`CLEARED` / `REVIEW` / `DECLINED`) & Audit Trail
//          Produced by `EvaluateFallbackRules()` During CircuitBreaker Outages
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE ("WHAT THIS TEST SUITE PROVES"):
//   When `services/fraud-ml` is offline (`HTTP 503`) or stalled (`> 15ms`), Go's
//   `CircuitBreaker` trips OPEN and calls `EvaluateFallbackRules()` locally in CPU
//   memory. This suite checks all 5 boundary personas to prove NOVARIS threads
//   the safety needle properly:
//     1. Normal everyday commerce (`$24.50`, low velocity, trusted device) CLEARS
//        cleanly (`12.0` risk) so legitimate cardholders never suffer false blocks!
//     2. High-dollar wires (`$7,500`) escalate safely to manual `REVIEW` (`75.0`).
//     3. Untrusted hardware over `$1,000` combined with cross-border geo coordinates
//        accumulates BOTH rule triggers and escalates (`>= 82.0` `REVIEW`).
//     4. Critical `$30,000` unscreened transfers OR `30 tx/5m` automated card-testing
//        bot floods block IMMEDIATELY (`DECLINED`, `>= 90.0`) so attackers cannot
//        exploit ML maintenance windows!
//
// 🚀 HOW TO RUN:
//   go test -v -run TestEvaluateFallbackRules ./services/gateway/internal/resilience/...
// ==============================================================================

package resilience

import (
	"testing"
)

func TestEvaluateFallbackRules_AllADR0011TiersAndAuditTrail(t *testing.T) {
	// Load canonical enterprise thresholds ($5k REVIEW / $25k DECLINED / 10 & 25 vel/5m):
	policy := DefaultRuleFallbackPolicy()

	// --------------------------------------------------------------------------
	// Case 1: Safe Routine Everyday Purchase -> Must CLEAR (preserves commerce!)
	// --------------------------------------------------------------------------
	clearEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-clear",
		AccountID:     "acct-1",
		AmountCents:   2450, // $24.50 coffee shop charge
		Velocity5M:    1,
		Velocity1H:    3,
		DeviceTrust:   "trusted",
	}, policy)
	if clearEval.Decision != DecisionCleared || clearEval.RiskScore != 12.0 {
		t.Fatalf("expected CLEARED (12.0), got %+v", clearEval)
	}
	// Audit compliance: even baseline approvals carry an explicit rule trail string:
	if len(clearEval.TriggeredRules) != 1 || clearEval.TriggeredRules[0] != "rule_baseline_low_risk_clear" {
		t.Fatalf("unexpected rule trace on clear: %v", clearEval.TriggeredRules)
	}

	// --------------------------------------------------------------------------
	// Case 2: High-Dollar Principal ($7,500) -> Quarantined to Analyst REVIEW
	// --------------------------------------------------------------------------
	highEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-high",
		AccountID:     "acct-2",
		AmountCents:   750000, // $7,500.00 >= $5,000.00 review tier
		Velocity5M:    2,
	}, policy)
	if highEval.Decision != DecisionReview || highEval.RiskScore != 75.0 {
		t.Fatalf("expected REVIEW (75.0), got %+v", highEval)
	}

	// --------------------------------------------------------------------------
	// Case 3: Multi-Signal Compound Risk (Untrusted Device >= $1k + Geo-Hop)
	// --------------------------------------------------------------------------
	// Proves multiple triggered rules accumulate monotonically without overwriting higher floors:
	lat, lon := 35.6762, 139.6503 // Tokyo coordinates (cross-border lon > 100, lat > 20)
	geoEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-geo",
		AccountID:     "acct-3",
		AmountCents:   150000, // $1,500 >= $1,000 untrusted threshold
		Velocity5M:    3,
		DeviceTrust:   "untrusted",
		IPLatitude:    &lat,
		IPLongitude:   &lon,
	}, policy)
	if geoEval.Decision != DecisionReview || geoEval.RiskScore < 82.0 || len(geoEval.TriggeredRules) < 2 {
		t.Fatalf("expected multi-rule REVIEW escalation (>=82.0), got %+v", geoEval)
	}

	// --------------------------------------------------------------------------
	// Case 4A & 4B: Extreme Monetary Whale ($30k) OR Bot Flood (30 tx/5m) -> DECLINED!
	// --------------------------------------------------------------------------
	// Ensures attackers cannot bypass fraud defenses by timing heavy attacks during ML downtime:
	whaleEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-whale",
		AccountID:     "acct-4",
		AmountCents:   3000000, // $30,000.00 >= $25,000.00 critical ceiling
		Velocity5M:    1,
	}, policy)
	if whaleEval.Decision != DecisionDeclined || whaleEval.RiskScore < 90.0 {
		t.Fatalf("expected whale DECLINED (>=90), got %+v", whaleEval)
	}

	floodEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-flood",
		AccountID:     "acct-5",
		AmountCents:   500, // Even tiny $5 card-testing probes get stopped cleanly at 30 tx/5m!
		Velocity5M:    30,
	}, policy)
	if floodEval.Decision != DecisionDeclined || floodEval.RiskScore < 90.0 {
		t.Fatalf("expected bot-flood DECLINED (>=90), got %+v", floodEval)
	}
}
