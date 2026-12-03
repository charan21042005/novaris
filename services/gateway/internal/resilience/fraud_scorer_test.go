// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: Fraud Breaker Tests)
// FILE: services/gateway/internal/resilience/fraud_scorer_test.go
// ==============================================================================

package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestResilientFraudScorer_TripsAndProtectsWithFallback proves Lab L2 & Lab L3:
//  1. Healthy ONNX fraud scoring classifies normal vs high-risk transactions cleanly.
//  2. Simulating 5 consecutive downstream ML 503 crashes trips the Circuit Breaker OPEN.
//  3. Once OPEN, the next 20 checkouts NEVER touch the failing ML pod (`Invocations()` stays 5!)
//     while `EvaluateWithFallback` emits safe rule-based verdicts (`CLEARED` vs `REVIEW` spikes).
//  4. Advancing virtual cooldown allows Half-Open probes to heal smoothly back to CLOSED!
func TestResilientFraudScorer_TripsAndProtectsWithFallback(t *testing.T) {
	ctx := context.Background()
	clk := newFakeClock()
	client := NewSimulatedFraudClient()

	breaker, err := NewCircuitBreaker(Config{
		Name:                  "fraud-ml-onnx",
		FailureThreshold:      5,
		SlidingWindowSize:     0,
		CooldownTimeout:       15 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 2,
		Now:                   clk.Now,
	})
	if err != nil {
		t.Fatalf("CircuitBreaker init failed: %v", err)
	}

	scorer, err := NewResilientFraudScorer(client, breaker, 15*time.Millisecond)
	if err != nil {
		t.Fatalf("NewResilientFraudScorer failed: %v", err)
	}

	// 1. Healthy baseline calls:
	lowResp := scorer.EvaluateWithFallback(ctx, FraudScoreRequest{TransactionID: "t1", AccountID: "a1", AmountCents: 2500, Velocity5M: 1})
	if lowResp.FallbackUsed || lowResp.Decision != DecisionCleared {
		t.Fatalf("Expected healthy CLEARED verdict, got %+v", lowResp)
	}
	highResp := scorer.EvaluateWithFallback(ctx, FraudScoreRequest{TransactionID: "t2", AccountID: "a2", AmountCents: 1500000, Velocity5M: 2})
	if highResp.FallbackUsed || highResp.Decision != DecisionDeclined {
		t.Fatalf("Expected healthy DECLINED verdict, got %+v", highResp)
	}

	hitsBeforeOutage := client.Invocations()

	// 2. Trigger simulated ML pod failure (`FaultDownstream503`):
	client.SetMode(FaultDownstream503, 0)

	// Send 25 requests during outage -> first 5 hit ML and trip breaker OPEN; next 20 short-circuit!
	for i := range 25 {
		amt := int64(3000)
		wantDecision := DecisionCleared
		if i%2 == 1 {
			amt = 750000 // $7,500 -> fallback guard holds in REVIEW!
			wantDecision = DecisionReview
		}
		resp := scorer.EvaluateWithFallback(ctx, FraudScoreRequest{
			TransactionID: "outage_tx",
			AccountID:     "a_out",
			AmountCents:   amt,
			Velocity5M:    2,
		})
		if !resp.FallbackUsed || resp.Decision != wantDecision {
			t.Fatalf("Iter %d: expected fallback decision %s, got %+v", i, wantDecision, resp)
		}
	}

	// Strict Proof: Downstream ML received ONLY exact 5 failure hits before OPEN blocked the other 20!
	if gotOutageHits := client.Invocations() - hitsBeforeOutage; gotOutageHits != 5 {
		t.Fatalf("Expected exact 5 downstream hits to trip OPEN (20 short-circuited), got %d", gotOutageHits)
	}
	if _, strictErr := scorer.ScoreStrict(ctx, FraudScoreRequest{TransactionID: "strict"}); !errors.Is(strictErr, ErrCircuitOpen) {
		t.Fatalf("Expected ScoreStrict to fail fast with ErrCircuitOpen, got %v", strictErr)
	}

	// 3. Heal Fraud ML pod and advance virtual cooldown -> 2 probes recover back to StateClosed!
	client.SetMode(FaultHealthy, 0)
	clk.Advance(16 * time.Second)

	for range 2 {
		resp := scorer.EvaluateWithFallback(ctx, FraudScoreRequest{TransactionID: "heal", AmountCents: 1500})
		if resp.FallbackUsed || resp.Decision != DecisionCleared {
			t.Fatalf("Expected recovered ML verdict, got %+v", resp)
		}
	}
	if breaker.State() != StateClosed {
		t.Fatalf("Expected breaker healed back to StateClosed, got %s", breaker.State())
	}
}
