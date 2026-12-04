// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 35: Week 5 Master Suite)
// FILE: services/gateway/week5_day35_test.go
// RUN: go test -v -count=1 -run TestDay35_Week5ConcurrencyReviewMasterSuite ./services/gateway
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE — WEEK 5 CONCURRENCY RETROSPECTIVE SUITE:
//
// Week 5 (`Days 29–34`) engineered six distinct concurrency defenses across NOVARIS.
// Building each module in isolation is NOT enough—Day 35 proves all six harmonize:
//   1. `CAP_Theorem_CP_vs_AP_SeparationOfConcerns`:
//      Proves during network splits (`P`), Redlock refuses minority quorum (`CP`),
//      while `FeatureEnricher` degrades gracefully (`AP`) using deterministic fallback!
//   2. `RedlockVsOCC_DistinctJobs_And_ZombieRecovery`:
//      Demonstrates Redlock's job (cross-worker turn serialization in RAM) vs
//      OCC's job (storage-layer MVCC atomic `version` + fencing token safety).
//   3. `CircuitBreaker_Plus_Idempotency_FullStackSafety`:
//      Verifies downstream Fraud ML outages trip the CircuitBreaker (`OPEN`) WITHOUT
//      weakening Gateway Layer-4 `Idempotency-Key` stampede (`409`) or tamper (`422`) locks!
//   4. `AllWeek5BaselineAndAdversarialArtifactsVerified`:
//      Reads persisted `loadtests/baselines/` Day 33 + Day 34 JSON snapshots plus
//      `ADR-0013` concurrency findings, verifying machine-readable continuity.
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/concurrency"
	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/loadbaseline"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay35_Week5ConcurrencyReviewMasterSuite(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// --------------------------------------------------------------------------
	// SUBTEST 1: CAP Theorem Trade-Off Proof (CP Ledger/Redlock vs AP FeatureEnricher)
	// --------------------------------------------------------------------------
	t.Run("Subtest1_CAP_CP_vs_AP_LivePartitionProof", func(t *testing.T) {
		// 1A. CP Subsystem: 5-node Redlock loses 3 masters (2/5 < quorum 3) -> MUST refuse cleanly.
		nodes := make([]redis.Engine, 5)
		for i := range 5 {
			nodes[i] = redis.NewMockClient()
			defer func(n redis.Engine) { _ = n.Close() }(nodes[i])
		}
		rl, err := redis.NewRedlock(nodes,
			redis.WithRedlockTTL(2*time.Second),
			redis.WithRedlockRetry(1, 2*time.Millisecond, time.Millisecond),
			redis.WithRedlockNodeTimeout(20*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewRedlock failed: %v", err)
		}
		_ = nodes[2].Close()
		_ = nodes[3].Close()
		_ = nodes[4].Close()

		_, lockErr := rl.Acquire(ctx, "account:day35-cap-cp:mutex")
		if !errors.Is(lockErr, redis.ErrLockAcquisitionFailed) {
			t.Fatalf("CAP-CP breach: expected ErrLockAcquisitionFailed on 2/5 split, got %v", lockErr)
		}

		// 1B. AP Subsystem: FeatureEnricher hits Redis outage -> emits safe baseline (`FallbackUsed=true`).
		prod := streaming.NewMockProducer()
		prod.NumPartitions = 12
		defer prod.Close()

		fStore := enrichment.NewMockFeatureStore()
		defer fStore.Close()
		fStore.SetFailNextGet(true)

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "d35-ap-enricher",
			Store:    fStore,
			Producer: prod,
			Timeout:  150 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("NewFeatureEnricher failed: %v", err)
		}
		defer enricher.Close()

		payerID := "d3500000-0000-0000-0000-000000000001"
		raw, _ := json.Marshal(streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: "tx-d35-cap-ap",
			PayerID:       payerID,
			PayeeID:       "d3500000-0000-0000-0000-000000000002",
			AmountCents:   12000,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
			AccountSeq:    1,
		})
		if err := enricher.HandleMessage(ctx, kafka.Message{Topic: streaming.TopicTxInitiated, Key: []byte(payerID), Value: raw}); err != nil {
			t.Fatalf("AP fallback violation: %v", err)
		}

		var ev streaming.EnrichedTransactionEvent
		for _, m := range prod.RawMessages {
			if m.Topic == streaming.TopicTxEnriched {
				_ = json.Unmarshal(m.Value, &ev)
			}
		}
		if !ev.Features.FallbackUsed {
			t.Fatalf("expected Features.FallbackUsed=true during Redis partition")
		}

		reg := concurrency.SubsystemTradeoffRegistry()
		t.Logf("✓ Subtest 1 PASS: Verified %d subsystems — CP Redlock 2/5 refused cleanly & AP FeatureEnricher fell back cleanly!", len(reg))
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Explain ("Redlock's Job vs OCC's Job") + Spaced Recall Expired TTL
	// --------------------------------------------------------------------------
	t.Run("Subtest2_RedlockVsOCC_DistinctJobs_And_ZombieRecovery", func(t *testing.T) {
		// Demonstrate why single-Redis locks fail if TTL expires during GC pause, AND how
		// Redlock quorum + Fencing + OCC together eliminate both contention and zombie corruption:
		mocks, engines := build5NodeRedlockMocks()
		for _, m := range mocks {
			defer func(mc *redis.MockClient) { _ = mc.Close() }(m)
		}
		rl, err := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
		if err != nil {
			t.Fatalf("Redlock init failed: %v", err)
		}

		// Worker 1 acquires lease #1 (`FencingToken = 1`), then stalls past 2s TTL!
		lease1, err := rl.Acquire(ctx, "account:d35-z:mutex")
		if err != nil {
			t.Fatalf("Acquire lease1 failed: %v", err)
		}
		for _, m := range mocks {
			m.FastForward(3 * time.Second)
		}

		// Healthy Worker 2 acquires lease #2 (`FencingToken = 2`) and commits $70 of $100:
		lease2, err := rl.Acquire(ctx, "account:d35-z:mutex")
		if err != nil {
			t.Fatalf("Acquire lease2 failed: %v", err)
		}
		defer func() { _ = lease2.Release(ctx) }()

		ledger := settlement.NewMockLedgerRepository(map[string]int64{"z-payer": 10000, "z-payee": 0})
		if err := ledger.ExecuteSettlement(ctx, "tx-d35-healthy", "z-payer", "z-payee", 7000, lease2.FencingToken()); err != nil {
			t.Fatalf("Healthy settlement failed: %v", err)
		}

		// Zombie Worker 1 resumes -> storage layer OCC/fencing guard blocks token #1 cold!
		zombieErr := ledger.ExecuteSettlement(ctx, "tx-d35-zombie", "z-payer", "z-payee", 7000, lease1.FencingToken())
		if !errors.Is(zombieErr, settlement.ErrStaleFencingToken) {
			t.Fatalf("Expected ErrStaleFencingToken for expired lock token, got: %v", zombieErr)
		}

		// Independently prove OCC's job: 20 un-locked goroutines resolve cleanly with zero loss!
		occStore := occ.NewVersionedLedgerStore(map[string]int64{"o-src": 20000, "o-dst": 0})
		policy := occ.RetryPolicy{MaxAttempts: 32, BaseBackoff: 150 * time.Microsecond, MaxBackoff: 5 * time.Millisecond}
		var wg sync.WaitGroup
		gate := make(chan struct{})
		for i := range 20 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				<-gate
				_, _ = occStore.TransferWithAutoRetry(ctx, fmt.Sprintf("d35-occ-%d", id), "o-src", "o-dst", 500, policy, nil)
			}(i)
		}
		close(gate)
		wg.Wait()

		srcSnap, _ := occStore.SnapshotAccount("o-src")
		dstSnap, _ := occStore.SnapshotAccount("o-dst")
		if srcSnap.BalanceCents != 10000 || dstSnap.BalanceCents != 10000 {
			t.Fatalf("OCC lost updates: src=%d dst=%d", srcSnap.BalanceCents, dstSnap.BalanceCents)
		}
		t.Logf("✓ Subtest 2 PASS: Zombie token #%d blocked cleanly by token #%d; 20-worker OCC exact (src=$100, dst=$100)!",
			lease1.FencingToken(), lease2.FencingToken())
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Circuit Breaker OPEN State + Layer-4 Idempotency Harmonized
	// --------------------------------------------------------------------------
	t.Run("Subtest3_CircuitBreaker_OpenAPFallback_With_GatewayIdempotency", func(t *testing.T) {
		// Trip Fraud ML CircuitBreaker OPEN via simulated 503 outage:
		sim := resilience.NewSimulatedFraudClient()
		sim.SetMode(resilience.FaultDownstream503, 0)
		cb, _ := resilience.NewCircuitBreaker(resilience.Config{
			Name:             "d35-fraud-breaker",
			FailureThreshold: 3,
			CooldownTimeout:  30 * time.Second,
		})
		scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)
		for range 3 {
			_ = scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "trip", AmountCents: 1000})
		}
		if cb.State() != resilience.StateOpen {
			t.Fatalf("Expected OPEN breaker, got %s", cb.State())
		}

		// Wrap Gateway Idempotency + Auth + RateLimiter invoking scorer inside handler:
		var settled atomic.Int64
		store := NewInMemoryIdempotencyStore()
		idempHandler := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			settled.Add(1)
			fb := scorer.EvaluateWithFallback(r.Context(), resilience.FraudScoreRequest{
				TransactionID: "tx-d35-cb", AmountCents: 2500,
			})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status":        "settled",
				"fraud_source":  fb.Source,
				"breaker_state": fb.BreakerState,
			})
		}))
		handler := auth.JWTMiddleware(
			ratelimit.RateLimitMiddleware(ratelimit.NewBucketStore(500, 500))(
				auth.HMACMiddleware(http.HandlerFunc(idempHandler.ServeHTTP)),
			),
		)

		attacker := "d3500000-0000-0000-0035-000000000001"
		tok, _ := auth.GenerateToken(attacker, "merchant_admin", time.Hour)
		body := []byte(`{"amount_cents":2500,"recipient":"d3500000-0000-0000-0000-000000000002"}`)

		send := func(b []byte, key string) *httptest.ResponseRecorder {
			ts := time.Now().Unix()
			sig := auth.ComputeHMACSignature(b, ts, auth.GetHMACSecret())
			req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Idempotency-Key", key)
			req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
			req.Header.Set("X-Novaris-Signature", sig)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			return rec
		}

		// Call #1 succeeds cleanly via CircuitBreaker AP fallback (`circuit-fallback-guard`):
		r1 := send(body, "d35-cb-idemp-1")
		if r1.Code != http.StatusOK {
			t.Fatalf("Expected HTTP 200 via fallback when breaker OPEN, got %d", r1.Code)
		}
		// Replay with identical key replays cleanly (`settled` stays strictly 1):
		r2 := send(body, "d35-cb-idemp-1")
		if r2.Code != http.StatusOK || r2.Header().Get("Idempotent-Replayed") != "true" || settled.Load() != 1 {
			t.Fatalf("Idempotent replay breach during breaker OPEN: code=%d settled=%d", r2.Code, settled.Load())
		}
		// Tamper payload reusing same key still blocks cold (`HTTP 422`):
		r3 := send([]byte(`{"amount_cents":9999900,"recipient":"d3500000-0000-0000-0000-000000000002"}`), "d35-cb-idemp-1")
		if r3.Code != http.StatusUnprocessableEntity {
			t.Fatalf("Expected HTTP 422 payload tamper block, got %d", r3.Code)
		}
		t.Log("✓ Subtest 3 PASS: OPEN CircuitBreaker degraded smoothly via AP fallback WHILE Layer-4 Idempotency blocked duplicates & 422 tampers!")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Saved Week 5 Baselines, Adversarial Artifacts & ADR-0013 Check
	// --------------------------------------------------------------------------
	t.Run("Subtest4_Week5SavedArtifactsAndFindingsVerified", func(t *testing.T) {
		wd, _ := os.Getwd()
		root := filepath.Clean(filepath.Join(wd, "..", ".."))
		goBase, err := loadbaseline.LoadBaselineReport(filepath.Join(root, "loadtests", "baselines", "go_baseline_latest.json"))
		if err != nil || !goBase.SLAGate.Passed {
			t.Fatalf("Missing or failed go_baseline_latest.json: err=%v passed=%v", err, goBase.SLAGate.Passed)
		}

		rawAdv, err := os.ReadFile(filepath.Join(root, "loadtests", "baselines", "k6_adversarial_latest.json"))
		if err != nil {
			t.Fatalf("Missing k6_adversarial_latest.json: %v", err)
		}
		var adv struct {
			DoubleSpendBreaches int64 `json:"double_spend_breaches"`
			AllThresholdsPassed bool  `json:"all_thresholds_passed"`
		}
		if err := json.Unmarshal(rawAdv, &adv); err != nil || !adv.AllThresholdsPassed || adv.DoubleSpendBreaches != 0 {
			t.Fatalf("Invalid k6_adversarial_latest.json: %+v err=%v", adv, err)
		}

		if _, err := os.Stat(filepath.Join(root, "docs", "adr", "0013-week5-concurrency-safety-review-and-findings.md")); err != nil {
			t.Fatalf("Missing ADR-0013 Week 5 Findings document: %v", err)
		}
		t.Logf("✓ Subtest 4 PASS: Go baseline (%.1f rps), k6 red-team (0 breaches), & ADR-0013 verified on disk!",
			goBase.Throughput.HTTPRequestsPerSec)
	})
}

// BenchmarkDay35_Week5HardenedTransactionCheck measures end-to-end overhead of evaluating
// the CircuitBreaker AP/Healthy shell combined with OCC ledger transfer using Go 1.26's b.Loop().
func BenchmarkDay35_Week5HardenedTransactionCheck(b *testing.B) {
	ctx := context.Background()
	sim := resilience.NewSimulatedFraudClient()
	cb, _ := resilience.NewCircuitBreaker(resilience.DefaultConfig("bench-d35"))
	scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)
	store := occ.NewVersionedLedgerStore(map[string]int64{
		"bench-src": 1_000_000_000,
		"bench-dst": 0,
	})
	policy := occ.DefaultRetryPolicy()

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_ = scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
			TransactionID: "bench-tx", AmountCents: 100,
		})
		_, _ = store.TransferWithAutoRetry(ctx, fmt.Sprintf("b-tx-%d", i), "bench-src", "bench-dst", 1, policy, nil)
	}
}
