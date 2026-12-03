// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: Master Suite)
// FILE: services/gateway/circuitbreaker_day32_test.go
// ==============================================================================
//
// 📚 DAY 32 MASTER INTEGRATION SUITE ("Breaker trips on simulated failures."):
//
// Combines `internal/resilience` (`CircuitBreaker` + `ResilientFraudScorer`),
// `internal/enrichment` (velocity/feature context bridge), and simulated ML outages:
//   - Subtest 1: Full FSM Transition Trace (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED`)
//   - Subtest 2: Downstream ML 503 Outage Shielding & Rule-Based Fallback Protection
//   - Subtest 3: Latency SLA Timeout (`FaultLatencyTimeout` > `15ms`) Trips Breaker
//   - Subtest 4: Enriched Feature Bridge (`FeatureVector` -> `FraudScoreRequest`) Under Recovery
// ==============================================================================

package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// TestDay32_CircuitBreakerMasterSuite certifies Lab L2 & L3 end-to-end across simulated
// failures, timeout slowdowns, AP fallback protection, and feature vector integration.
func TestDay32_CircuitBreakerMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Full Finite State Machine Transitions & Short-Circuit Isolation
	// --------------------------------------------------------------------------
	t.Run("Subtest1_CircuitBreaker_FSM_TripAndRecovery", func(t *testing.T) {
		var mu sync.Mutex
		now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
		clk := func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return now
		}

		var seq []string
		cb, err := resilience.NewCircuitBreaker(resilience.Config{
			Name:                  "gw-fraud-fsm",
			FailureThreshold:      3,
			CooldownTimeout:       5 * time.Second,
			HalfOpenMaxProbes:     1,
			HalfOpenSuccessTarget: 1,
			Now:                   clk,
			OnStateChange: func(from, to resilience.State, _ resilience.TelemetrySnapshot) {
				seq = append(seq, string(from)+"->"+string(to))
			},
		})
		if err != nil {
			t.Fatalf("NewCircuitBreaker failed: %v", err)
		}

		// 3 failures -> CLOSED->OPEN:
		for range 3 {
			_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 0, errors.New("rpc fail") })
		}
		if cb.State() != resilience.StateOpen {
			t.Fatalf("Expected OPEN state, got %s", cb.State())
		}

		// Cooldown expires -> OPEN->HALF_OPEN -> probe passes -> HALF_OPEN->CLOSED:
		mu.Lock()
		now = now.Add(6 * time.Second)
		mu.Unlock()
		if _, err := resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 42, nil }); err != nil {
			t.Fatalf("Recovery probe failed: %v", err)
		}
		if cb.State() != resilience.StateClosed || len(seq) != 3 {
			t.Fatalf("Unexpected final state=%s seq=%v", cb.State(), seq)
		}
		t.Logf("✓ Subtest 1 PASS: Verified FSM trace %v cleanly", seq)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: FraudScorer Outage Trips Breaker & Activates Safe Fallback
	// --------------------------------------------------------------------------
	t.Run("Subtest2_ResilientFraudScorer_ShieldsMLOnOutage", func(t *testing.T) {
		sim := resilience.NewSimulatedFraudClient()
		sim.SetMode(resilience.FaultDownstream503, 0)

		cb, _ := resilience.NewCircuitBreaker(resilience.Config{
			Name:             "fraud-outage-guard",
			FailureThreshold: 4,
			CooldownTimeout:  30 * time.Second,
		})
		scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)

		for range 15 {
			resp := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
				TransactionID: "tx_out",
				AccountID:     "acc_out",
				AmountCents:   2000,
			})
			if !resp.FallbackUsed || resp.Decision != resilience.DecisionCleared {
				t.Fatalf("Expected safe fallback decision, got %+v", resp)
			}
		}

		snap := cb.Snapshot()
		if snap.State != resilience.StateOpen || sim.Invocations() != 4 || snap.TotalRejectedOpen != 11 {
			t.Fatalf("Breaker failed to shield downstream: state=%s hits=%d rejected=%d",
				snap.State, sim.Invocations(), snap.TotalRejectedOpen)
		}
		t.Logf("✓ Subtest 2 PASS: Stopped hitting dead ML after 4 errors; fast-rejected %d checkouts with AP fallback!",
			snap.TotalRejectedOpen)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Slow-Call SLA Timeout (`> 10ms`) Trips Breaker Automatically
	// --------------------------------------------------------------------------
	t.Run("Subtest3_SlowLatencyTimeout_TripsCircuitBreaker", func(t *testing.T) {
		sim := resilience.NewSimulatedFraudClient()
		// Inject 25ms stalls against a strict 8ms client timeout:
		sim.SetMode(resilience.FaultHealthy, 25*time.Millisecond)

		cb, _ := resilience.NewCircuitBreaker(resilience.Config{
			Name:             "fraud-timeout-guard",
			FailureThreshold: 2,
			CooldownTimeout:  30 * time.Second,
		})
		scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 8*time.Millisecond)

		for range 2 {
			_, err := scorer.ScoreStrict(ctx, resilience.FraudScoreRequest{TransactionID: "slow", AmountCents: 1000})
			if err == nil {
				t.Fatal("Expected timeout error")
			}
		}
		if cb.State() != resilience.StateOpen {
			t.Fatalf("Expected repeated timeouts to trip breaker OPEN; got %s", cb.State())
		}
		t.Log("✓ Subtest 3 PASS: Downstream SLA timeouts (>8ms) cleanly tripped breaker OPEN")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: End-to-End FeatureVector -> FraudScorer Fallback & Auto-Heal Bridge
	// --------------------------------------------------------------------------
	t.Run("Subtest4_EnrichmentFeatureBridge_FallbackAndRecovery", func(t *testing.T) {
		var mu sync.Mutex
		now := time.Now()
		sim := resilience.NewSimulatedFraudClient()
		cb, _ := resilience.NewCircuitBreaker(resilience.Config{
			Name:             "fraud-enrich-bridge",
			FailureThreshold: 2,
			CooldownTimeout:  5 * time.Second,
			Now: func() time.Time {
				mu.Lock()
				defer mu.Unlock()
				return now
			},
		})
		scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)

		fv := streaming.FeatureVector{
			PayerTxCount5m:     15, // High burst velocity anomaly!
			PayerVelocitySpike: true,
		}

		// Outage strikes -> breaker opens and fallback puts high-velocity event in REVIEW!
		sim.SetMode(resilience.FaultDownstream503, 0)
		for range 3 {
			resp := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
				TransactionID: "tx_vel_spike",
				AccountID:     "acc_vel",
				AmountCents:   12000,
				Velocity5M:    fv.PayerTxCount5m,
				Velocity1H:    40,
			})
			if !resp.FallbackUsed || resp.Decision != resilience.DecisionReview {
				t.Fatalf("Expected high-velocity anomaly quarantined in REVIEW during outage; got %+v", resp)
			}
		}

		// ML heals & cooldown passes -> Half-Open probe -> Closed!
		sim.SetMode(resilience.FaultHealthy, 0)
		mu.Lock()
		now = now.Add(6 * time.Second)
		mu.Unlock()

		recovered := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
			TransactionID: "tx_healed",
			AccountID:     "acc_vel",
			AmountCents:   12000,
			Velocity5M:    2,
		})
		if recovered.FallbackUsed || recovered.Decision != resilience.DecisionCleared || cb.State() != resilience.StateClosed {
			t.Fatalf("Expected full ML recovery back to CLOSED, got resp=%+v state=%s", recovered, cb.State())
		}
		t.Log("✓ Subtest 4 PASS: High-velocity checkout quarantined safely via fallback during outage, auto-healed to ML post-cooldown")
	})
}

// BenchmarkDay32_CircuitBreakerClosedVsOpen compares fast-path Closed execution vs nanosecond
// Open fail-fast rejection throughput using Go 1.26's b.Loop().
func BenchmarkDay32_CircuitBreakerClosedVsOpen(b *testing.B) {
	ctx := context.Background()

	// Sub-benchmark 1: Healthy CLOSED path measures raw mutex + circular window bookkeeping overhead (~100 ns, 0 allocs).
	b.Run("Closed_Healthy", func(b *testing.B) {
		cb, _ := resilience.NewCircuitBreaker(resilience.DefaultConfig("bench-closed"))
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 1, nil })
		}
	})

	// Sub-benchmark 2: Tripped OPEN path measures fail-fast rejection cost when downstream ML is offline.
	// Using `time.Hour` cooldown ensures the breaker stays cleanly OPEN across the entire benchmark run.
	b.Run("Open_FailFastShortCircuit", func(b *testing.B) {
		cb, _ := resilience.NewCircuitBreaker(resilience.Config{Name: "bench-open", FailureThreshold: 1, CooldownTimeout: time.Hour})
		_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 0, errors.New("trip") })
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 1, nil })
		}
	})
}
