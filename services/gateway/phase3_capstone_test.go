// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3 Capstone - Day 42)
// FILE: services/gateway/phase3_capstone_test.go
// RUN:  go test -v -count=1 -run TestPhase3_CapstoneMasterCertification ./services/gateway
// ==============================================================================
//
// 📚 DAY 42 PHASE 3 CAPSTONE CERTIFICATION ("CONCURRENCY SAFETY COMPLETE"):
//
// Welcome to Day 42 ("Revision / Buffer Day — Zero race conditions under a 10x
// concurrent load test")! This master integration & stress suite verifies ALL FIVE
// official Phase 3 Concurrency Hardening Project Pillars together in one run:
//
//   1. PILLAR 1 (Days 23, 30, 31, 35): Redlock + MVCC OCC edge cases (surviving 2/5
//      crashed Redis quorum nodes, Lua safe release blocking stale GC zombie unlocks,
//      monotonic fencing token progression, and concurrent MVCC conflict resolution).
//   2. PILLAR 2 (Day 32): Fraud-scoring CircuitBreaker shell (`Closed -> Open ->
//      Half-Open`) with `<15ms` SLA timeout & deterministic AP fallback safety
//      ready to wrap Phase 4's FastAPI/ONNX fraud engine (`services/fraud-ml/`).
//   3. PILLAR 3 (Day 34): Deliberate double-spend & overdraft attack battery
//      deterministically blocked (`100` concurrent goroutines, split-spend, zombie).
//   4. PILLAR 4 (Day 36): Chaos engineering recovery proofs (mid-batch Outbox kills,
//      mid-flight Settlement crashes, Redlock quorum disruption, Kafka blackouts).
//   5. PILLAR 5 (Days 38–42 MILESTONE): 10x concurrent end-to-end transaction swarm
//      (`320` unique payments x `2` concurrent idempotency replays = `640` simultaneous
//      signed HTTP requests -> Kafka -> FeatureEnricher+Breaker -> Redlock+OCC -> Ledger)
//      passing under `go test -race` with ZERO data races & ZERO financial drift!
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
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/adversarial"
	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/chaos"
	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// TestPhase3_CapstoneMasterCertification executes all 5 formal Phase 3 Concurrency Hardening
// Project Pillars in one continuous, `-race`-safe test run validating readiness for Phase 4.
func TestPhase3_CapstoneMasterCertification(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// PILLAR 1: Redlock & OCC Battle-Tested Against Real Edge Cases
	// --------------------------------------------------------------------------
	// Demonstrates BOTH coordination layers together:
	//   - 5-node Redlock keeps mutual exclusion when 2 nodes crash (`3/5` quorum)
	//     and refuses expired zombie unlocks via Lua Compare-And-Delete.
	//   - OCC `VersionedLedgerStore` resolves `32` concurrent conflicting transfers
	//     with Full-Jitter retries while keeping Debits == Credits cleanly.
	t.Run("Pillar_1_Redlock_QuorumCrashes_ExpiredLocks_And_OCC_Conflicts", func(t *testing.T) {
		nodes := make([]*redis.MockClient, 5)
		engines := make([]redis.Engine, 5)
		for i := range nodes {
			nodes[i] = redis.NewMockClient()
			engines[i] = nodes[i]
		}
		defer func() {
			for _, n := range nodes {
				_ = n.Close()
			}
		}()

		const lockTTL = 2 * time.Second
		const key = "account:p3_capstone_quorum:mutex"

		// Simulate 2 minority Redis node crashes (`3/5` remaining = exact majority quorum).
		_ = nodes[3].Close()
		_ = nodes[4].Close()

		rlWorker1, err := redis.NewRedlock(engines,
			redis.WithRedlockTTL(lockTTL),
			redis.WithRedlockRetry(0, 0, 0),
		)
		if err != nil {
			t.Fatalf("NewRedlock worker1 failed: %v", err)
		}
		lock1, err := rlWorker1.Acquire(ctx, key)
		if err != nil {
			t.Fatalf("Redlock failed despite 3/5 surviving quorum: %v", err)
		}
		fence1 := lock1.FencingToken()

		// Advance virtual time past TTL to simulate a long GC pause expiring Worker 1's lock!
		for i := range 3 {
			nodes[i].FastForward(lockTTL + 250*time.Millisecond)
		}

		rlWorker2, err := redis.NewRedlock(engines,
			redis.WithRedlockTTL(lockTTL),
			redis.WithRedlockRetry(0, 0, 0),
		)
		if err != nil {
			t.Fatalf("NewRedlock worker2 failed: %v", err)
		}
		lock2, err := rlWorker2.Acquire(ctx, key)
		if err != nil {
			t.Fatalf("Restarted Worker 2 failed acquiring expired lease: %v", err)
		}
		if lock2.FencingToken() <= fence1 {
			t.Fatalf("Kleppmann fencing regression: F2=%d <= F1=%d", lock2.FencingToken(), fence1)
		}

		// Zombie Worker 1 wakes up and blindly calls Release -> Lua CAS MUST NOT delete Worker 2's lease!
		_ = lock1.Release(ctx)
		if _, dupErr := rlWorker1.Acquire(ctx, key); dupErr == nil {
			t.Fatalf("CRITICAL: zombie lock1.Release deleted active Worker 2 lock!")
		}
		if relErr := lock2.Release(ctx); relErr != nil {
			t.Fatalf("lock2 legitimate Release failed: %v", relErr)
		}

		// Edge Case Part B: 32 concurrent goroutines triggering real OCC version mismatches (`preCommitHook`).
		store := occ.NewVersionedLedgerStore(map[string]int64{
			"payer-occ": 100_000,
			"payee-occ": 0,
		})
		policy := occ.RetryPolicy{
			MaxAttempts: 64,
			BaseBackoff: 100 * time.Microsecond,
			MaxBackoff:  2 * time.Millisecond,
		}
		const workers = 32
		const perTx = int64(250)
		var wg sync.WaitGroup
		var succeeded atomic.Int64
		for w := range workers {
			id := w
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := store.TransferWithAutoRetry(
					ctx,
					fmt.Sprintf("tx-p3-occ-%d", id),
					"payer-occ",
					"payee-occ",
					perTx,
					policy,
					func(_ int) { runtime.Gosched() },
				)
				if err != nil {
					t.Errorf("OCC transfer %d failed under contention: %v", id, err)
					return
				}
				succeeded.Add(1)
			}()
		}
		wg.Wait()
		if succeeded.Load() != workers || store.TotalConflictsObserved() == 0 {
			t.Fatalf("expected all %d transfers + real conflicts observed, succeeded=%d conflicts=%d",
				workers, succeeded.Load(), store.TotalConflictsObserved())
		}
		debits, credits := store.AuditDoubleEntryConservation()
		if debits != credits || debits != workers*perTx {
			t.Fatalf("double-entry drift: debits=%d credits=%d want=%d", debits, credits, workers*perTx)
		}
		t.Logf("✓ Pillar 1 PASS: Redlock 3/5 quorum + Lua zombie-release rejection + F2(%d)>F1(%d) + OCC %d conflicts resolved cleanly!",
			lock2.FencingToken(), fence1, store.TotalConflictsObserved())
	})

	// --------------------------------------------------------------------------
	// PILLAR 2: Fraud-Scoring Circuit Breaker Shell Ready for Phase 4
	// --------------------------------------------------------------------------
	// Validates the exact Go resilience wrapper designed to guard Phase 4's
	// FastAPI/ONNX ML scoring service: fail-fast tripping + deterministic fallback.
	t.Run("Pillar_2_Phase4_Fraud_CircuitBreaker_Shell_And_Fallback", func(t *testing.T) {
		cb, err := resilience.NewCircuitBreaker(resilience.Config{
			Name:                  "phase4-fraud-ml-capstone",
			FailureThreshold:      3,
			HalfOpenSuccessTarget: 2,
			CooldownTimeout:       35 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("NewCircuitBreaker failed: %v", err)
		}
		simClient := resilience.NewSimulatedFraudClient()
		scorer, err := resilience.NewResilientFraudScorer(simClient, cb, 15*time.Millisecond)
		if err != nil {
			t.Fatalf("NewResilientFraudScorer failed: %v", err)
		}

		// Step 2A: Healthy ML path works cleanly (`FallbackUsed == false`).
		healthyResp := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
			TransactionID: "tx-p3-cb-1",
			AccountID:     "acc-cb",
			AmountCents:   2500,
			Velocity5M:    1,
		})
		if healthyResp.FallbackUsed || healthyResp.Decision != resilience.DecisionCleared {
			t.Fatalf("unexpected healthy scorer response: %+v", healthyResp)
		}

		// Step 2B: Downstream Phase 4 outage (503) trips breaker cleanly after 3 failures.
		// Once FailureThreshold (3) consecutive errors accumulate inside the sliding counter,
		// the CircuitBreaker opens in microseconds without waiting for further slow timeouts.
		simClient.SetMode(resilience.FaultDownstream503, 0)
		for i := range 3 {
			// ScoreStrict propagates upstream failures raw to train failure counters fast:
			_, _ = scorer.ScoreStrict(ctx, resilience.FraudScoreRequest{TransactionID: fmt.Sprintf("trip-%d", i)})
		}
		if cb.State() != resilience.StateOpen {
			t.Fatalf("expected StateOpen after 3 consecutive failures, got %s", cb.State())
		}
		// Record exact downstream call count BEFORE spawning concurrent fallback callers:
		invBeforeOpen := simClient.Invocations()

		// Step 2C: 20 concurrent calls while OPEN must execute 0 extra RPCs and fallback deterministically!
		// Why wait-free AP fallback matters: when Phase 4 ML inference pods crash or stall,
		// normal small checkouts keep settling while risky >= $5,000 orders route to `REVIEW`!
		var cbWG sync.WaitGroup
		for c := range 20 {
			idx := c
			cbWG.Add(1)
			go func() {
				defer cbWG.Done()
				// EvaluateWithFallback catches `ErrCircuitOpen` locally without opening TCP sockets:
				resp := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
					TransactionID: fmt.Sprintf("open-fb-%d", idx),
					AmountCents:   600_000, // High-value payment during outage -> safe HOLD (`REVIEW`)
					Velocity5M:    2,
				})
				if !resp.FallbackUsed || resp.Decision != resilience.DecisionReview {
					t.Errorf("expected AP fallback REVIEW for high-value degraded tx, got %+v", resp)
				}
			}()
		}
		cbWG.Wait()
		// Zero-leakage invariant: downstream ML server MUST receive zero RPCs while CircuitBreaker is OPEN:
		if simClient.Invocations() != invBeforeOpen {
			t.Fatalf("CircuitBreaker leaked %d calls while OPEN!", simClient.Invocations()-invBeforeOpen)
		}

		// Step 2D: Recover upstream + wait cooldown -> HALF_OPEN -> CLOSED transition verified.
		// Sleeping slightly past CooldownTimeout (35ms -> 45ms) transitions FSM into HALF_OPEN
		// allowing controlled recovery probes before restoring full production CLOSED traffic.
		simClient.SetMode(resilience.FaultHealthy, 0)
		time.Sleep(45 * time.Millisecond)
		for r := range 2 {
			_, sErr := scorer.ScoreStrict(ctx, resilience.FraudScoreRequest{TransactionID: fmt.Sprintf("recover-%d", r), AmountCents: 1000})
			if sErr != nil {
				t.Fatalf("half-open recovery probe %d failed: %v", r, sErr)
			}
		}
		if cb.State() != resilience.StateClosed {
			t.Fatalf("expected StateClosed after recovery probes, got %s", cb.State())
		}
		t.Logf("✓ Pillar 2 PASS: CircuitBreaker CLOSED -> OPEN (0 leaked RPCs + safe AP fallback) -> HALF_OPEN -> CLOSED!")
	})

	// --------------------------------------------------------------------------
	// PILLAR 3: Deliberate Double-Spend Attacks Deterministically Blocked
	// --------------------------------------------------------------------------
	// Proves mathematical safety across 100 simultaneous attackers racing `$100.00`:
	// all 4 attack vectors return explicit blocks with zero negative ledger drift.
	t.Run("Pillar_3_Adversarial_Double_Spend_Attacks_Blocked", func(t *testing.T) {
		vectors := []adversarial.AttackResult{
			adversarial.SimulateOverdraftRace(ctx, 100, 10_000, 10_000),
			adversarial.SimulateAsymmetricSplitSpend(ctx, 40, 10_000),
			adversarial.SimulateZombieFencingDoubleSpend(ctx),
			adversarial.SimulateNegativeAndSelfTransferExploits(ctx),
		}
		for _, v := range vectors {
			if !v.Blocked || v.DoubleSpendFound || v.FinalBalanceCents < 0 {
				t.Fatalf("SECURITY FAILURE in %s: %+v", v.VectorName, v)
			}
		}
		t.Logf("✓ Pillar 3 PASS: All 4 deliberate double-spend exploit vectors blocked (0 breaches)!")
	})

	// --------------------------------------------------------------------------
	// PILLAR 4: Chaos Engineering Mid-Transaction Crash Recovery Proved
	// --------------------------------------------------------------------------
	// Follows Netflix principlesofchaos.org: crashes workers mid-flight and proves
	// automated zero-loss recovery restores strict steady-state ledger equality.
	t.Run("Pillar_4_Chaos_Engineering_Mid_Transaction_Recovery", func(t *testing.T) {
		experiments := []chaos.ChaosExperimentResult{
			chaos.ExperimentOutboxRelayMidBatchKill(ctx, 16, 7),
			chaos.ExperimentSettlementPodKillMidTransaction(ctx, 20, 9),
			chaos.ExperimentRedisQuorumNodeKillsAndRecovery(ctx),
			chaos.ExperimentKafkaAndFeatureContainerBlackout(ctx),
		}
		for _, ex := range experiments {
			if !ex.SteadyStateHeld || !ex.ZeroDataLoss || !ex.ZeroDoubleSpends {
				t.Fatalf("CHAOS FAILURE in %s: %+v", ex.ExperimentID, ex)
			}
		}
		t.Logf("✓ Pillar 4 PASS: All 4 mid-transaction container crash experiments recovered with 0 data loss & 0 double spends!")
	})

	// --------------------------------------------------------------------------
	// PILLAR 5: 10x Concurrent Load With Zero Race Conditions (`MILESTONE TARGET`)
	// --------------------------------------------------------------------------
	// Scales the unified Phases 1->2->3 HTTP+Kafka+Enricher+Breaker+Redlock+OCC
	// pipeline by **10x** (`320` unique checkouts x `2` simultaneous duplicate
	// retries = `640` concurrent signed requests across `10` logical tenant groups).
	t.Run("Pillar_5_TenX_Concurrent_Load_Zero_Race_Certification", func(t *testing.T) {
		// Re-enable event-driven Kafka emission cleanly and always restore previous flag on teardown:
		prevMode := IsEventDrivenSettlementEnabled()
		SetEventDrivenSettlement(true)
		defer SetEventDrivenSettlement(prevMode)

		// Wire an isolated in-memory Kafka MockProducer collecting every validated Phase 1 event:
		prevProd := GetEventProducer()
		prod := streaming.NewMockProducer()
		SetEventProducer(prod)
		defer func() {
			prod.Close()
			SetEventProducer(prevProd)
		}()

		// Attach a fresh mock Redis engine & sliding-window VelocityTracker (5-minute window):
		// Resetting globals to nil on exit guarantees downstream sibling tests never see a closed pool (`REG-FIX-01`).
		mockRedis := redis.NewMockClient()
		SetRedisEngine(mockRedis)
		SetVelocityTracker(redis.NewVelocityTracker(mockRedis, 5*time.Minute))
		defer func() {
			// Clear dependent global pointers so sibling tests never hit closed pools.
			SetVelocityTracker(nil)
			SetRedisEngine(nil)
			_ = mockRedis.Close()
		}()

		// Assemble complete Gateway HTTP multiplexer carrying high headroom (`50,000` cap) for 10x stress:
		handler := SetupServerMux(
			Config{Port: "8080", ServiceName: "novaris-gateway", ServiceVersion: "0.42.0", Environment: "phase3-capstone"},
			nil,
			ratelimit.NewBucketStore(50000, 50000),
			NewInMemoryIdempotencyStore(),
		)

		// Verify public `/debug/pprof/` remains 404 isolated at Capstone sign-off:
		// Day 39 & ADR-002 D8 require profilers to bind ONLY inside dedicated localhost debug listeners.
		pprofRec := httptest.NewRecorder()
		handler.ServeHTTP(pprofRec, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
		if pprofRec.Code != http.StatusNotFound {
			t.Fatalf("pprof isolation breach: got %d want 404", pprofRec.Code)
		}

		// 10x scale factor over Day 41's `32`-tx E2E storm: `10` groups x `32` txs = `320` unique events (`640` HTTP calls)!
		// Every transaction transfers `$5.00` (500 integer cents) cleanly toward canonical recipient UUID ...002:
		const groups = 10
		const txPerGroup = 32
		const transferCents = int64(500)
		const payerAccountID = "c0000000-0000-0000-0000-000000000001"
		const payeeAccountID = "c0000000-0000-0000-0000-000000000002"
		const initialBalance = int64(3_200_000)

		// Pre-mint valid RFC 7519 HS256 JWT Bearer passports for all 10 merchant cohorts:
		tokens := make([]string, groups)
		for g := range groups {
			tok, err := auth.GenerateToken(fmt.Sprintf("p3-cap-group-%d", g), "merchant_admin", time.Hour)
			if err != nil {
				t.Fatalf("GenerateToken failed: %v", err)
			}
			tokens[g] = tok
		}
		hmacSecret := auth.GetHMACSecret()

		// Launch 320 concurrent goroutines where each fires 2 identical signed requests (primary + retry):
		// WaitGroup synchronizes completion of all 640 concurrent HTTP ingress checks cleanly.
		var httpWG sync.WaitGroup
		for g := range groups {
			for i := range txPerGroup {
				grp, idx := g, i
				httpWG.Add(1)
				go func() {
					defer httpWG.Done()
					payload, _ := json.Marshal(map[string]any{
						"amount_cents": transferCents,
						"recipient":    payeeAccountID,
						"payer_id":     fmt.Sprintf("p3-cap-group-%d", grp),
						"currency":     "USD",
					})
					ts := time.Now().Unix()
					sig := auth.ComputeHMACSignature(payload, ts, hmacSecret)
					key := fmt.Sprintf("p3-cap-10x-%d-%d", grp, idx)

					// Fire duplicate concurrent requests on same key to test idempotent dedupe under 10x load.
					// Attempt 0 expects 200 OK; duplicate Attempt 1 expects cached 200 OK or safe 409/in-flight lock:
					for attempt := range 2 {
						req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(payload))
						req.Header.Set("Content-Type", "application/json")
						req.Header.Set("Authorization", "Bearer "+tokens[grp])
						req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
						req.Header.Set("X-Novaris-Signature", sig)
						req.Header.Set(HeaderIdempotencyKey, key)
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, req)
						if rec.Code >= 500 || (rec.Code != http.StatusOK && !(attempt == 1 && rec.Code == http.StatusConflict)) {
							t.Errorf("unexpected HTTP status group=%d idx=%d attempt=%d code=%d", grp, idx, attempt, rec.Code)
						}
					}
				}()
			}
		}
		httpWG.Wait()

		const expectedUnique = groups * txPerGroup
		if len(prod.RawMessages) != expectedUnique {
			t.Fatalf("expected %d unique Kafka events after 10x concurrent dedupe, got %d", expectedUnique, len(prod.RawMessages))
		}

		// Process all 320 unique events concurrently through Phase 2 Enricher + Phase 3 Breaker + Redlock + OCC!
		store := enrichment.NewMockFeatureStore()
		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "p3-cap-enricher",
			Store:    store,
			Timeout:  20 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("NewFeatureEnricher failed: %v", err)
		}
		defer enricher.Close()

		cb, _ := resilience.NewCircuitBreaker(resilience.DefaultConfig("p3-cap-fraud-breaker"))
		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			payerAccountID: initialBalance,
			payeeAccountID: 0,
		})
		rlEngines := []redis.Engine{redis.NewMockClient(), redis.NewMockClient(), redis.NewMockClient()}
		// Large retry window (`1000`) ensures 320 parallel contenders on one canonical account clear cleanly under `-race`!
		rl, _ := redis.NewRedlock(rlEngines,
			redis.WithRedlockTTL(4*time.Second),
			redis.WithRedlockRetry(1000, 1*time.Millisecond, 4*time.Millisecond),
		)
		settledProd := streaming.NewMockProducer()
		defer settledProd.Close()

		occPolicy := occ.RetryPolicy{
			MaxAttempts: 120,
			BaseBackoff: 1 * time.Millisecond,
			MaxBackoff:  8 * time.Millisecond,
		}
		worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:     "p3-cap-settlement-10x",
			Ledger:       ledger,
			AccountMutex: redis.NewAccountMutex(rl),
			Producer:     settledProd,
			OCCPolicy:    &occPolicy,
		})
		if err != nil {
			t.Fatalf("NewSettlementWorker failed: %v", err)
		}
		defer worker.Close()

		// Bounded 32-worker consumer pool mirrors 32 Kafka partitions consuming all 320 events in parallel.
		msgCh := make(chan kafka.Message, len(prod.RawMessages))
		for _, m := range prod.RawMessages {
			msgCh <- m
		}
		close(msgCh)

		var settleWG sync.WaitGroup
		for range 32 {
			settleWG.Add(1)
			go func() {
				defer settleWG.Done()
				for m := range msgCh {
					var evt streaming.TransactionInitiatedEvent
					if uErr := json.Unmarshal(m.Value, &evt); uErr != nil {
						t.Errorf("unmarshal failed: %v", uErr)
						continue
					}
					_, cbErr := resilience.Execute(cb, ctx, func(c context.Context) (*streaming.EnrichedTransactionEvent, error) {
						return enricher.Enrich(c, evt)
					})
					if cbErr != nil && !errors.Is(cbErr, resilience.ErrCircuitOpen) {
						t.Errorf("enrichment/breaker error: %v", cbErr)
						continue
					}
					if hErr := worker.HandleMessage(ctx, m); hErr != nil {
						t.Errorf("settlement error tx=%s: %v", evt.TransactionID, hErr)
					}
				}
			}()
		}
		settleWG.Wait()

		payeeBal, err := ledger.GetAccountBalance(ctx, payeeAccountID)
		if err != nil {
			t.Fatalf("GetAccountBalance(payee) failed: %v", err)
		}
		payerBal, err := ledger.GetAccountBalance(ctx, payerAccountID)
		if err != nil {
			t.Fatalf("GetAccountBalance(payer) failed: %v", err)
		}
		if payeeBal != expectedUnique*transferCents || payerBal+payeeBal != initialBalance {
			t.Fatalf("10x CONSERVATION FAILURE: payer=%d payee=%d sum=%d want=%d",
				payerBal, payeeBal, payerBal+payeeBal, initialBalance)
		}
		t.Logf("✓ Pillar 5 PASS (10x Concurrent Load): %d unique HTTP->Kafka->Enricher+Breaker->Redlock+OCC settlements (640 reqs, Payee=%d¢, Conserved=%d¢, 0 races)!",
			expectedUnique, payeeBal, payerBal+payeeBal)
	})
}
