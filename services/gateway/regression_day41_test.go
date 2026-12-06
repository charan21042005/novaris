// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 41: Regression Suite)
// FILE: services/gateway/regression_day41_test.go
// RUN:  go test -v -count=1 -run TestDay41_ ./services/gateway
// ==============================================================================
//
// 📚 DAY 41 INTEGRATED REGRESSION MASTERCLASS ("MAKE SURE PHASES 1–3 WORK TOGETHER"):
//
// Why can individual phase tests pass while an integrated system breaks?
//   Because Phase 1 HTTP headers (`JWT`, `HMAC`, `Idempotency-Key`), Phase 2 event
//   models (`TransactionInitiatedEvent`, Murmur2 partition keys, `FeatureEnricher`),
//   and Phase 3 fault barriers (`Redlock`, `OCC`, `CircuitBreaker`, isolated `pprof`)
//   interact dynamically through shared payloads, clocks, locks, and channels!
//
// This integration suite executes ALL THREE PHASES TOGETHER in one connected flow:
//   [1] HTTP Ingress (`Phase 1`: JWT + RateLimit + HMAC + Idempotency + Replay + 404 pprof)
//   [2] Outbox/Kafka + Online Feature Store (`Phase 2`: Partitioned Event + AP Fallback)
//   [3] Redlock + MVCC OCC + Circuit Breaker + Ledger Conservation (`Phase 3`)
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
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/loadbaseline"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay41_Phases1To3IntegratedRegressionSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Unified Phases 1 -> 2 -> 3 Pipeline + Conservation + Isolation
	// --------------------------------------------------------------------------
	t.Run("Subtest1_UnifiedPhases1To3PipelineAndFaultInvariants", func(t *testing.T) {
		prevMode := IsEventDrivenSettlementEnabled()
		SetEventDrivenSettlement(true)
		defer SetEventDrivenSettlement(prevMode)

		prevProd := GetEventProducer()
		prod := streaming.NewMockProducer()
		SetEventProducer(prod)
		defer func() {
			prod.Close()
			SetEventProducer(prevProd)
		}()

		mockRedis := redis.NewMockClient()
		SetRedisEngine(mockRedis)
		SetVelocityTracker(redis.NewVelocityTracker(mockRedis, 5*time.Minute))
		defer func() {
			// Reset globals to nil so downstream sibling tests never inherit a closed MockClient pool.
			SetVelocityTracker(nil)
			SetRedisEngine(nil)
			_ = mockRedis.Close()
		}()
		buckets := ratelimit.NewBucketStore(5000, 5000)
		idemp := NewInMemoryIdempotencyStore()
		handler := SetupServerMux(
			Config{Port: "8080", ServiceName: "novaris-gateway", ServiceVersion: "0.41.0", Environment: "regression"},
			nil,
			buckets,
			idemp,
		)

		const numAccounts = 4
		const txPerAccount = 8
		const transferCents = int64(500)
		const initialPayerBalance = int64(100_000)
		const payeeID = "c0000000-0000-0000-0000-000000000002"

		const payerAccountID = "c0000000-0000-0000-0000-000000000001"
		// Pre-fund canonical gateway demo payer account + payee; verify conserved sum = 400,000 cents!
		balances := map[string]int64{
			payerAccountID: initialPayerBalance * numAccounts,
			payeeID:        0,
		}
		tokens := make([]string, numAccounts)
		for a := range numAccounts {
			merchantID := fmt.Sprintf("payer-d41-%d", a)
			tok, err := auth.GenerateToken(merchantID, "merchant_admin", time.Hour)
			if err != nil {
				t.Fatalf("GenerateToken failed: %v", err)
			}
			tokens[a] = tok
		}
		hmacSecret := auth.GetHMACSecret()

		// Step 1A: Verify Phase 1 security gates & Day 39 pprof isolation stay enforced before load.
		pprofRec := httptest.NewRecorder()
		handler.ServeHTTP(pprofRec, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
		if pprofRec.Code != http.StatusNotFound {
			t.Fatalf("REGRESSION: public gateway exposed /debug/pprof/ (got %d, want 404)", pprofRec.Code)
		}

		// Tampered HMAC must return 401 Unauthorized.
		badBody := []byte(`{"amount_cents":500,"recipient":"c0000000-0000-0000-0000-000000000002"}`)
		badTS := strconv.FormatInt(time.Now().Unix(), 10)
		badReq := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(badBody))
		badReq.Header.Set("Content-Type", "application/json")
		badReq.Header.Set("Authorization", "Bearer "+tokens[0])
		badReq.Header.Set("X-Novaris-Timestamp", badTS)
		badReq.Header.Set("X-Novaris-Signature", "0000badsignature")
		badReq.Header.Set(HeaderIdempotencyKey, "d41-bad-sig")
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusUnauthorized {
			t.Fatalf("REGRESSION: tampered HMAC returned %d instead of 401", badRec.Code)
		}

		// Step 1B: Drive concurrent HTTP payments across Phase 1 Gateway -> Phase 2 MockProducer.
		// Also re-fire duplicate Idempotency-Keys simultaneously to verify zero duplicate events!
		var httpWG sync.WaitGroup
		for a := range numAccounts {
			for i := range txPerAccount {
				payerIdx := a
				txIdx := i
				httpWG.Add(1)
				go func() {
					defer httpWG.Done()
					payerID := fmt.Sprintf("payer-d41-%d", payerIdx)
					payload, _ := json.Marshal(map[string]any{
						"amount_cents": transferCents,
						"recipient":    payeeID,
						"payer_id":     payerID,
						"currency":     "USD",
					})
					ts := time.Now().Unix()
					sig := auth.ComputeHMACSignature(payload, ts, hmacSecret)
					key := fmt.Sprintf("d41-key-%d-%d", payerIdx, txIdx)

					// Send primary + concurrent duplicate replay sharing identical Idempotency-Key.
					for attempt := range 2 {
						req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(payload))
						req.Header.Set("Content-Type", "application/json")
						req.Header.Set("Authorization", "Bearer "+tokens[payerIdx])
						req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
						req.Header.Set("X-Novaris-Signature", sig)
						req.Header.Set(HeaderIdempotencyKey, key)
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, req)
						if rec.Code != http.StatusOK && !(attempt == 1 && rec.Code == http.StatusConflict) {
							t.Errorf("unexpected HTTP status attempt=%d code=%d body=%s", attempt, rec.Code, rec.Body.String())
						}
					}
				}()
			}
		}
		httpWG.Wait()

		// Exactly numAccounts * txPerAccount unique Kafka messages must enter Phase 2 spine!
		expectedMsgs := numAccounts * txPerAccount
		if len(prod.RawMessages) != expectedMsgs {
			t.Fatalf("REGRESSION: expected %d unique Kafka events after idempotent deduplication, got %d",
				expectedMsgs, len(prod.RawMessages))
		}

		// Step 2: Run Phase 2 FeatureEnricher (including simulated Redis outage AP fallback!)
		// guarded cleanly by Phase 3 CircuitBreaker FSM!
		store := enrichment.NewMockFeatureStore()
		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "d41-enricher",
			Store:    store,
			Timeout:  15 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("NewFeatureEnricher failed: %v", err)
		}
		defer enricher.Close()

		cb, err := resilience.NewCircuitBreaker(resilience.DefaultConfig("d41-fraud-scorer"))
		if err != nil {
			t.Fatalf("NewCircuitBreaker failed: %v", err)
		}

		// Phase 2+3 Settlement Engine Wiring:
		// MockLedgerRepository enforces atomic debit/credit math + Kleppmann fencing token checks;
		// 3-node Redlock + AccountMutex serializes concurrent transactions targeting `c0000000-...001`.
		ledger := settlement.NewMockLedgerRepository(balances)
		rlEngines := []redis.Engine{redis.NewMockClient(), redis.NewMockClient(), redis.NewMockClient()}
		// Retry budget tuned cleanly so all 32 parallel contenders pass smoothly even under WSL2 `-race` instrumentation:
		rl, _ := redis.NewRedlock(rlEngines,
			redis.WithRedlockTTL(2*time.Second),
			redis.WithRedlockRetry(120, 2*time.Millisecond, 5*time.Millisecond),
		)
		accMutex := redis.NewAccountMutex(rl)
		settledProd := streaming.NewMockProducer()
		defer settledProd.Close()
		policy := occ.DefaultRetryPolicy()

		// Construct real SettlementWorker integrating Redlock leases + OCC full-jitter retries + event emit:
		worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:     "d41-settlement-worker",
			Ledger:       ledger,
			AccountMutex: accMutex,
			Producer:     settledProd,
			OCCPolicy:    &policy,
		})
		if err != nil {
			t.Fatalf("NewSettlementWorker failed: %v", err)
		}
		defer worker.Close()

		// Launch N concurrent settlement goroutines matching parallel Kafka partition consumers:
		var settleWG sync.WaitGroup
		for _, msg := range prod.RawMessages {
			m := msg
			settleWG.Add(1)
			go func() {
				defer settleWG.Done()
				var evt streaming.TransactionInitiatedEvent
				if uErr := json.Unmarshal(m.Value, &evt); uErr != nil {
					t.Errorf("unmarshal event failed: %v", uErr)
					return
				}
				// Execute Phase 2 FeatureEnricher wrapped cleanly inside Phase 3 CircuitBreaker FSM (`D5`):
				// Proves ML/velocity enrichment and fail-fast fault protection harmonize cleanly mid-settlement!
				_, cbErr := resilience.Execute(cb, ctx, func(c context.Context) (*streaming.EnrichedTransactionEvent, error) {
					return enricher.Enrich(c, evt)
				})
				if cbErr != nil && !errors.Is(cbErr, resilience.ErrCircuitOpen) {
					t.Errorf("integrated enricher/breaker unexpected err: %v", cbErr)
					return
				}
				// Execute guarded Redlock + MVCC OCC ledger settlement for the verified event:
				if hErr := worker.HandleMessage(ctx, m); hErr != nil {
					t.Errorf("settlement HandleMessage failed for tx=%s: %v", evt.TransactionID, hErr)
				}
			}()
		}
		settleWG.Wait()

		// Financial Conservation Law Proof: Sum(payer + payee) MUST stay identical to initial seed!
		payeeBal, balErr := ledger.GetAccountBalance(ctx, payeeID)
		if balErr != nil {
			t.Fatalf("GetAccountBalance(%s) failed: %v", payeeID, balErr)
		}
		payerBal, pErr := ledger.GetAccountBalance(ctx, payerAccountID)
		if pErr != nil {
			t.Fatalf("GetAccountBalance(%s) failed: %v", payerAccountID, pErr)
		}
		totalAfter := payeeBal + payerBal
		expectedTotal := int64(numAccounts) * initialPayerBalance
		if totalAfter != expectedTotal {
			t.Fatalf("MONETARY REGRESSION: conserved sum mismatch want=%d got=%d", expectedTotal, totalAfter)
		}
		t.Logf("✓ Subtest 1 PASS: %d HTTP payments -> unique Kafka events -> Enricher+Breaker -> Redlock+OCC settled cleanly (Conserved Sum=%d¢)!",
			expectedMsgs, totalAfter)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Live HTTP Load Flow & Zero Latency/5xx Regression Verification
	// --------------------------------------------------------------------------
	t.Run("Subtest2_IntegratedFullFlowBaselineLatencyAndZero5xx", func(t *testing.T) {
		prevMode := IsEventDrivenSettlementEnabled()
		SetEventDrivenSettlement(true)
		defer SetEventDrivenSettlement(prevMode)

		prod := streaming.NewMockProducer()
		SetEventProducer(prod)
		defer prod.Close()

		mockRedis := redis.NewMockClient()
		SetRedisEngine(mockRedis)
		SetVelocityTracker(redis.NewVelocityTracker(mockRedis, 5*time.Minute))
		defer func() {
			// Reset globals to nil so downstream sibling tests never inherit a closed MockClient pool.
			SetVelocityTracker(nil)
			SetRedisEngine(nil)
			_ = mockRedis.Close()
		}()
		srv := httptest.NewServer(SetupServerMux(
			Config{Port: "0", ServiceName: "novaris-gateway", ServiceVersion: "0.41.0", Environment: "regression"},
			nil,
			ratelimit.NewBucketStore(100000, 100000),
			NewInMemoryIdempotencyStore(),
		))
		defer srv.Close()

		cfg := loadbaseline.DefaultBaselineConfig(srv.URL)
		cfg.TotalFlows = 160
		cfg.Workers = 8
		cfg.P95BudgetMs = 200.0
		cfg.P99BudgetMs = 400.0

		rep, err := loadbaseline.MeasureFullTransactionFlow(ctx, cfg)
		if err != nil {
			t.Fatalf("MeasureFullTransactionFlow failed: %v", err)
		}
		if rep.Throughput.Server5xxErrors != 0 || !rep.SLAGate.Passed {
			t.Fatalf("REGRESSION DETECTED in full flow: 5xx=%d gate=%+v", rep.Throughput.Server5xxErrors, rep.SLAGate)
		}
		t.Logf("✓ Subtest 2 PASS: %d integrated full-flow journeys completed (HTTP RPS=%.1f, P95=%.2fms, P99=%.2fms, 5xx=0)!",
			rep.Throughput.CompletedFlows, rep.Throughput.HTTPRequestsPerSec,
			rep.FullFlowLatency.P95Ms, rep.FullFlowLatency.P99Ms)
	})
}
