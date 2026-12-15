// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / DAY 53 TESTS: Deterministic Rule-Based Fallback Engine Verification
// FILE: services/gateway/internal/resilience/fallback_rules_test.go
// ==============================================================================

package resilience

import (
	"testing"
)

func TestEvaluateFallbackRules_AllADR0011TiersAndAuditTrail(t *testing.T) {
	policy := DefaultRuleFallbackPolicy()

	// 1. Safe routine low-dollar purchase -> CLEARED (12.0)
	clearEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-clear",
		AccountID:     "acct-1",
		AmountCents:   2450,
		Velocity5M:    1,
		Velocity1H:    3,
		DeviceTrust:   "trusted",
	}, policy)
	if clearEval.Decision != DecisionCleared || clearEval.RiskScore != 12.0 {
		t.Fatalf("expected CLEARED (12.0), got %+v", clearEval)
	}
	if len(clearEval.TriggeredRules) != 1 || clearEval.TriggeredRules[0] != "rule_baseline_low_risk_clear" {
		t.Fatalf("unexpected rule trace on clear: %v", clearEval.TriggeredRules)
	}

	// 2. High-dollar ($7,500) -> REVIEW (75.0) preserving Day 32 compatibility
	highEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-high",
		AccountID:     "acct-2",
		AmountCents:   750000,
		Velocity5M:    2,
	}, policy)
	if highEval.Decision != DecisionReview || highEval.RiskScore != 75.0 {
		t.Fatalf("expected REVIEW (75.0), got %+v", highEval)
	}

	// 3. Untrusted hardware over $1,000 + geo-hop -> REVIEW escalation (>= 82.0)
	lat, lon := 35.6762, 139.6503
	geoEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-geo",
		AccountID:     "acct-3",
		AmountCents:   150000, // $1,500
		Velocity5M:    3,
		DeviceTrust:   "untrusted",
		IPLatitude:    &lat,
		IPLongitude:   &lon,
	}, policy)
	if geoEval.Decision != DecisionReview || geoEval.RiskScore < 82.0 || len(geoEval.TriggeredRules) < 2 {
		t.Fatalf("expected multi-rule REVIEW escalation (>=82.0), got %+v", geoEval)
	}

	// 4. Critical $30,000 wire OR 30-tx/5m card-testing bot flood -> DECLINED!
	whaleEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-whale",
		AccountID:     "acct-4",
		AmountCents:   3000000,
		Velocity5M:    1,
	}, policy)
	if whaleEval.Decision != DecisionDeclined || whaleEval.RiskScore < 90.0 {
		t.Fatalf("expected whale DECLINED (>=90), got %+v", whaleEval)
	}

	floodEval := EvaluateFallbackRules(FraudScoreRequest{
		TransactionID: "tx-rule-flood",
		AccountID:     "acct-5",
		AmountCents:   500,
		Velocity5M:    30,
	}, policy)
	if floodEval.Decision != DecisionDeclined || floodEval.RiskScore < 90.0 {
		t.Fatalf("expected bot-flood DECLINED (>=90), got %+v", floodEval)
	}
}
