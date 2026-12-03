// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 34: Adversarial Suite)
// FILE: services/gateway/adversarial_day34_test.go
// ==============================================================================
//
// 📚 DAY 34 MASTER SUITE: ADVERSARIAL DOUBLE-SPEND ATTACK SIMULATION ON GATEWAY
//
// Proves BOTH Lab L2 ("Simulate a deliberate double-spend attack against one account")
// AND Lab L3 ("Confirm the attack is blocked, not just slowed down"):
//   - Subtest 1: Live HTTP SetupServerMux Concurrent `Idempotency-Key` Stampede +
//                Failed-Key Re-Claim Concurrency Proof (validates idempotency.go fix!).
//   - Subtest 2: Mutated-Payload Idempotency Hijack (`HTTP 422` fingerprint block).
//   - Subtest 3: Stale Timestamp & Forged HMAC Replay Attack (`HTTP 401` block).
//   - Subtest 4: Coordinated Multi-Vector Ledger Double-Spend Proof (`0` negative balances).
//   - Benchmark: Measures concurrent double-spend blocking latency (`BenchmarkDay34_...`).
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/adversarial"
	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay34_AdversarialDoubleSpendMasterSuite(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Live HTTP Idempotency Stampede & StatusFailed Atomic Re-Claim
	// --------------------------------------------------------------------------
	t.Run("Subtest1_HTTPIdempotencyStampede_AndFailedReclaimBlocked", func(t *testing.T) {
		var backendExecutions atomic.Int64
		store := NewInMemoryIdempotencyStore()

		// Slow inner settlement handler (`5ms`) exposes exact concurrent IN_PROGRESS race window:
		slowSettlement := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			execNum := backendExecutions.Add(1)
			time.Sleep(5 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status":         "settled",
				"transaction_id": fmt.Sprintf("tx-day34-%d", execNum),
			})
		})

		idempChain := IdempotencyMiddleware(store)(slowSettlement)
		handler := auth.JWTMiddleware(
			ratelimit.RateLimitMiddleware(ratelimit.NewBucketStore(1000, 1000))(
				auth.HMACMiddleware(http.HandlerFunc(idempChain.ServeHTTP)),
			),
		)

		const attackers = 40
		attackerID := "c0000000-0000-0000-0034-000000000001"
		tok, _ := auth.GenerateToken(attackerID, "merchant_admin", time.Hour)
		hmacSecret := auth.GetHMACSecret()
		sharedKey := "atk-shared-idemp-key-001"
		rawBody := []byte(`{"amount_cents":10000,"recipient":"c0000000-0000-0000-0000-000000000002","currency":"USD"}`)

		var wg sync.WaitGroup
		var status200, status409, other atomic.Int64
		startGate := make(chan struct{})

		for range attackers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-startGate

				ts := time.Now().Unix()
				sig := auth.ComputeHMACSignature(rawBody, ts, hmacSecret)
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(rawBody))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+tok)
				req.Header.Set("Idempotency-Key", sharedKey)
				req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
				req.Header.Set("X-Novaris-Signature", sig)

				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				switch rec.Code {
				case http.StatusOK:
					status200.Add(1)
				case http.StatusConflict:
					status409.Add(1)
				default:
					other.Add(1)
				}
			}()
		}
		close(startGate)
		wg.Wait()

		if backendExecutions.Load() != 1 || other.Load() != 0 {
			t.Fatalf("DOUBLE-SPEND BREACH OR ERROR: backendExec=%d (want 1) status200=%d status409=%d other=%d",
				backendExecutions.Load(), status200.Load(), status409.Load(), other.Load())
		}

		// Beginner Note — Why `markFailed` Re-Claim Is Crucial Here:
		// Previously in `idempotency.go`, when a key transitioned to `StatusFailed`, concurrent retries
		// read `StatusFailed` and returned `(nil, true, nil)` WITHOUT atomically flipping status back
		// to `StatusInProgress` under `s.mu.Lock()`! If 25 retries arrived at once, ALL 25 saw
		// `StatusFailed` and double-executed the handler!
		// Part B below proves our Day 34 atomic `StatusFailed -> StatusInProgress` CAS fix blocks 24/25
		// concurrent retries cold (`409 Conflict`), allowing strictly `1` clean recovery execution!
		var failedRetryExecs atomic.Int64
		failKey := "atk-failed-reclaim-key-002"
		hash := ComputePayloadHash(rawBody)
		if _, isNew, err := store.LockOrGet(ctx, failKey, attackerID, "/v1/payments", hash); err != nil || !isNew {
			t.Fatalf("Failed to seed initial claim: isNew=%v err=%v", isNew, err)
		}
		if err := store.MarkFailed(ctx, failKey); err != nil {
			t.Fatalf("MarkFailed error: %v", err)
		}

		reclaimHandler := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			failedRetryExecs.Add(1)
			time.Sleep(5 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"recovered"}`))
		}))

		const retryAttackers = 25
		var wg2 sync.WaitGroup
		gate2 := make(chan struct{})
		for range retryAttackers {
			wg2.Add(1)
			go func() {
				defer wg2.Done()
				<-gate2
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(rawBody))
				req.Header.Set(HeaderIdempotencyKey, failKey)
				rec := httptest.NewRecorder()
				reclaimHandler.ServeHTTP(rec, req)
			}()
		}
		close(gate2)
		wg2.Wait()

		if failedRetryExecs.Load() != 1 {
			t.Fatalf("FAILED-KEY RACE DETECTED: expected strictly 1 re-claim execution, got %d", failedRetryExecs.Load())
		}
		t.Logf("✓ Subtest 1 PASS: 40-worker key stampede settled=1 (409 blocked=%d); 25-worker failed re-claim executed=1 cleanly!",
			status409.Load())
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Payload Mutation Tamper Attack Blocked With HTTP 422
	// --------------------------------------------------------------------------
	t.Run("Subtest2_PayloadMutationTamperingBlocked422", func(t *testing.T) {
		mockProd := streaming.NewMockProducer()
		mockRedis := redis.NewMockClient()
		SetEventProducer(mockProd)
		SetEventDrivenSettlement(true)
		SetRedisEngine(mockRedis)
		SetVelocityTracker(redis.NewVelocityTracker(mockRedis, 5*time.Minute))
		t.Cleanup(func() {
			SetEventDrivenSettlement(false)
			SetEventProducer(nil)
			_ = mockProd.Close()
			_ = mockRedis.Close()
		})

		mux := SetupServerMux(
			Config{Port: "8080", ServiceName: "gateway-day34", ServiceVersion: "3.4.0"},
			nil,
			ratelimit.NewBucketStore(500, 500),
			NewInMemoryIdempotencyStore(),
		)

		attackerID := "c0000000-0000-0000-0034-000000000002"
		tok, _ := auth.GenerateToken(attackerID, "merchant_admin", time.Hour)
		hmacSecret := auth.GetHMACSecret()
		key := "tamper-idemp-key-003"

		sendSigned := func(body []byte) *httptest.ResponseRecorder {
			ts := time.Now().Unix()
			sig := auth.ComputeHMACSignature(body, ts, hmacSecret)
			req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Idempotency-Key", key)
			req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
			req.Header.Set("X-Novaris-Signature", sig)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			return rec
		}

		// Legit request ($10.00):
		if r1 := sendSigned([]byte(`{"amount_cents":1000,"recipient":"c0000000-0000-0000-0000-000000000002"}`)); r1.Code != http.StatusOK {
			t.Fatalf("Initial request failed: %d (%s)", r1.Code, r1.Body.String())
		}
		// Send identical Idempotency-Key `"tamper-idemp-key-003"`, EXCEPT amount jumps 100x (`$10` -> `$99,999`)
		// and recipient changes to an attacker wallet. IdempotencyMiddleware hashes the raw JSON bytes with
		// SHA-256 and blocks the swap immediately with `HTTP 422 Unprocessable Entity` before settlement runs!
		// Malicious payload mutation ($99,999.00) reusing the exact same Idempotency-Key:
		if r2 := sendSigned([]byte(`{"amount_cents":9999900,"recipient":"c0000000-0000-0000-0000-000000000099"}`)); r2.Code != http.StatusUnprocessableEntity {
			t.Fatalf("Expected HTTP 422 on payload tampering, got %d (%s)", r2.Code, r2.Body.String())
		}
		t.Log("✓ Subtest 2 PASS: Mutated amount+recipient reuse blocked cleanly with HTTP 422 Unprocessable Entity")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Stale Timestamp & Forged HMAC Replay Attack Blocked With HTTP 401
	// --------------------------------------------------------------------------
	t.Run("Subtest3_StaleReplayAndForgedHMACBlocked401", func(t *testing.T) {
		mux := SetupServerMux(
			Config{Port: "8080", ServiceName: "gateway-day34", ServiceVersion: "3.4.0"},
			nil,
			ratelimit.NewBucketStore(500, 500),
			NewInMemoryIdempotencyStore(),
		)

		tok, _ := auth.GenerateToken("c0000000-0000-0000-0034-000000000003", "merchant_admin", time.Hour)
		body := []byte(`{"amount_cents":5000,"recipient":"c0000000-0000-0000-0000-000000000002"}`)
		staleTS := time.Now().Add(-10 * time.Minute).Unix() // Outside +/- 300s replay window!
		staleSig := auth.ComputeHMACSignature(body, staleTS, auth.GetHMACSecret())

		req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Idempotency-Key", "stale-replay-004")
		req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(staleTS, 10))
		req.Header.Set("X-Novaris-Signature", staleSig)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("Expected HTTP 401 on stale replay timestamp, got %d", rec.Code)
		}

		// Fresh timestamp with forged HMAC digest:
		freshTS := time.Now().Unix()
		req2 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		req2.Header.Set("Content-Type", "application/json")
		req2.Header.Set("Authorization", "Bearer "+tok)
		req2.Header.Set("Idempotency-Key", "forged-hmac-005")
		req2.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(freshTS, 10))
		req2.Header.Set("X-Novaris-Signature", "0000000000000000deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
		rec2 := httptest.NewRecorder()
		mux.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusUnauthorized {
			t.Fatalf("Expected HTTP 401 on forged HMAC signature, got %d", rec2.Code)
		}
		t.Log("✓ Subtest 3 PASS: Stale (-10m) replay & forged HMAC blocked cold with HTTP 401")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Coordinated Ledger Double-Spend Suite (`100` Overdraft + Split + Fencing + Negative)
	// --------------------------------------------------------------------------
	t.Run("Subtest4_AllLedgerDoubleSpendVectorsBlocked", func(t *testing.T) {
		v1 := adversarial.SimulateOverdraftRace(ctx, 100, 10000, 10000)
		v2 := adversarial.SimulateAsymmetricSplitSpend(ctx, 64, 10000)
		v3 := adversarial.SimulateZombieFencingDoubleSpend(ctx)
		v4 := adversarial.SimulateNegativeAndSelfTransferExploits(ctx)

		for _, res := range []adversarial.AttackResult{v1, v2, v3, v4} {
			if !res.Blocked || res.DoubleSpendFound {
				t.Fatalf("Adversarial defense failed for %s: %+v", res.VectorName, res)
			}
			t.Logf("✓ %s blocked cleanly: %s", res.VectorName, res.Summary)
		}
	})
}

// BenchmarkDay34_AdversarialDoubleSpendRejection measures how quickly OCC rejects repeated
// overdraft double-spend attempts against an already-drained account using Go 1.26's b.Loop().
func BenchmarkDay34_AdversarialDoubleSpendRejection(b *testing.B) {
	ctx := context.Background()
	store := occ.NewVersionedLedgerStore(map[string]int64{
		"acct-drained": 0, // Zero balance -> immediate terminal rejection!
		"acct-mule":    10000,
	})

	b.ReportAllocs()
	for b.Loop() {
		_, _ = store.TransferOnceOCC(ctx, "atk-bench-tx", "acct-drained", "acct-mule", 5000, 1, 1)
	}
}
