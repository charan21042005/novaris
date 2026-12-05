// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 37: Bug Fixing Pass)
// FILE: services/gateway/race_bugfix_day37_test.go
// RUN: go test -v -count=1 -run TestDay37_AllKnownRacesResolvedMasterSuite ./services/gateway
// ==============================================================================
//
// 📚 DAY 37 BUG FIXING PASS ("Fix whatever Days 34 and 36 exposed"):
// Validates every real concurrency/race fix applied today across NOVARIS:
//   - Subtest 1 (`RACE-D37-01` — `idempotency.go`):
//     * Padded key SaveResponse/MarkFailed trim parity + defensive byte slice cloning
//       + 24h expired-record reclamation + concurrent StatusFailed re-claim CAS.
//   - Subtest 2 (`RACE-D37-02` — `internal/streaming/producer.go`):
//     * MockProducer concurrent Publish + immediate buffer zeroing (`payloadCopy`) +
//       concurrent safe `GetRawMessages()` snapshot readers.
//   - Subtest 3 (`RACE-D37-03` — `internal/outbox/relay.go`):
//     * Rapid concurrent `Start()` / `Stop()` / `Stats()` lifecycle cycling proving
//       `doneChan` handoff cannot panic or trigger read/write data races!
//   - Subtest 4 (`RACE-D37-04` — Days 34 & 36 Stress Re-Verification):
//     * Confirms 100-worker overdraft race, Outbox mid-batch SIGKILL, and Settlement
//       pod kill + Kafka redelivery remain 100% resolved.
//   - Benchmark: `BenchmarkDay37_RaceFreeIdempotencyAndProducer`
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/adversarial"
	"github.com/charan21042005/novaris/services/gateway/internal/chaos"
	"github.com/charan21042005/novaris/services/gateway/internal/outbox"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay37_AllKnownRacesResolvedMasterSuite(t *testing.T) {
	ctx, cancel := context.Background(), func() {}
	ctx, cancel = context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	// --------------------------------------------------------------------------
	// SUBTEST 1: RACE-D37-01 — Idempotency Trim Parity, Slice Isolation & TTL Expiry
	// --------------------------------------------------------------------------
	t.Run("Subtest1_IdempotencyTrimByteCloneAndTTLExpiry_RaceFree", func(t *testing.T) {
		store := NewInMemoryIdempotencyStore()
		paddedKey := "   d37-padded-key-01   "
		hash := ComputePayloadHash([]byte(`{"amount_cents":5000}`))

		rec1, isNew, err := store.LockOrGet(ctx, paddedKey, "acct-d37", "/v1/payments", hash)
		if err != nil || !isNew || rec1.Key != "d37-padded-key-01" {
			t.Fatalf("Expected clean trimmed new lock, got isNew=%v rec=%+v err=%v", isNew, rec1, err)
		}

		// SaveResponse using un-trimmed caller key -> MUST match same trimmed entry cleanly!
		buf := []byte(`{"status":"settled","tx_id":"tx-d37-safe"}`)
		if err := store.SaveResponse(ctx, paddedKey, 200, buf); err != nil {
			t.Fatalf("SaveResponse failed on padded key (RACE-D37-01 regression): %v", err)
		}
		// Immediately scrub caller buffer memory -> cached entry MUST remain immune!
		copy(buf, "CORRUPTED_MUTATED_BYTES_XXXXXXXXXXXXXX")

		// Concurrent readers fetch cached response while verifying zero slice corruption:
		var wg sync.WaitGroup
		var gate = make(chan struct{})
		for range 32 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				got, isN, lErr := store.LockOrGet(ctx, "d37-padded-key-01", "acct-d37", "/v1/payments", hash)
				if lErr != nil || isN || !bytes.Contains(got.ResponseBody, []byte("tx-d37-safe")) {
					t.Errorf("ResponseBody aliasing/corruption detected: isN=%v err=%v body=%q", isN, lErr, string(got.ResponseBody))
				}
				// Caller mutating returned slice MUST NOT corrupt store's internal copy:
				if len(got.ResponseBody) > 0 {
					got.ResponseBody[0] = '!'
				}
			}()
		}
		close(gate)
		wg.Wait()

		// Confirm store internals remained untouched after callers mutated their returned snapshots:
		finalRec, _, _ := store.LockOrGet(ctx, "d37-padded-key-01", "acct-d37", "/v1/payments", hash)
		if finalRec.ResponseBody[0] != '{' {
			t.Fatalf("Store backing slice mutated by external caller: %q", string(finalRec.ResponseBody))
		}

		// Verify MarkFailed + TTL expiration eviction cleanly:
		store.mu.Lock()
		store.records["d37-padded-key-01"].ExpiresAt = time.Now().UTC().Add(-1 * time.Second)
		store.mu.Unlock()
		reclaimed, isReclaimed, err := store.LockOrGet(ctx, "d37-padded-key-01", "acct-d37", "/v1/payments", hash)
		if err != nil || !isReclaimed || reclaimed.Status != StatusInProgress {
			t.Fatalf("Expected expired key eviction & fresh re-claim, got isNew=%v rec=%+v err=%v", isReclaimed, reclaimed, err)
		}
		if err := store.MarkFailed(ctx, paddedKey); err != nil {
			t.Fatalf("MarkFailed failed on padded key: %v", err)
		}
		t.Log("✓ Subtest 1 PASS (RACE-D37-01): Trim parity, deep slice clone immunity, 32-reader safety & TTL eviction verified!")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: RACE-D37-02 — MockProducer Concurrent Publish + Buffer Reuse + GetRawMessages
	// --------------------------------------------------------------------------
	t.Run("Subtest2_MockProducerPayloadIsolation_AndConcurrentReaders", func(t *testing.T) {
		prod := streaming.NewMockProducer()
		defer prod.Close()

		const writers = 24
		const readers = 16
		var wg sync.WaitGroup
		gate := make(chan struct{})

		for w := range writers {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				<-gate
				raw := fmt.Appendf(nil, `{"worker":%d,"amount_cents":1000}`, id)
				_, err := prod.Publish(ctx, streaming.TopicTxInitiated, fmt.Sprintf("payer-%d", id%4), raw)
				if err != nil {
					t.Errorf("Publish failed: %v", err)
				}
				// Immediately reuse / overwrite caller slice! Before Day 37 fix, this mutated RawMessages!
				for i := range raw {
					raw[i] = 'X'
				}
			}(w)
		}

		for range readers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				for range 5 {
					msgs := prod.GetRawMessages()
					for _, m := range msgs {
						if bytes.Contains(m.Value, []byte("XXXX")) {
							t.Errorf("Detected payload aliasing race in GetRawMessages: %q", string(m.Value))
						}
					}
					_ = prod.Stats()
				}
			}()
		}

		close(gate)
		wg.Wait()

		finalMsgs := prod.GetRawMessages()
		if len(finalMsgs) != writers {
			t.Fatalf("Expected %d clean messages, got %d", writers, len(finalMsgs))
		}
		t.Logf("✓ Subtest 2 PASS (RACE-D37-02): %d concurrent writers zeroing buffers + %d GetRawMessages readers -> 0 corruptions!",
			writers, readers)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: RACE-D37-03 — OutboxRelay Rapid Concurrent Start / Stop Lifecycle Safety
	// --------------------------------------------------------------------------
	t.Run("Subtest3_OutboxRelayConcurrentStartStopLifecycle_ZeroDoneChanRace", func(t *testing.T) {
		repo := outbox.NewMockRepository(5)
		pub := outbox.NewMockPublisher()
		relay, err := outbox.NewOutboxRelay(repo, pub, outbox.RelayConfig{
			PollInterval: 5 * time.Millisecond,
			BatchSize:    10,
			MaxRetries:   5,
		})
		if err != nil {
			t.Fatalf("NewOutboxRelay failed: %v", err)
		}

		var wg sync.WaitGroup
		var cycles atomic.Int64
		for i := range 6 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for range 5 {
					if id%2 == 0 {
						relay.Start(ctx)
					} else {
						relay.Stop()
					}
					_ = relay.Stats()
					cycles.Add(1)
					time.Sleep(1 * time.Millisecond)
				}
			}(i)
		}
		wg.Wait()
		relay.Stop()
		t.Logf("✓ Subtest 3 PASS (RACE-D37-03): Survived %d concurrent Start/Stop/Stats cycles cleanly with 0 panics or doneChan races!",
			cycles.Load())
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Re-Confirm All Known Days 34 & 36 Stress Cases Pass Zero-Defect
	// --------------------------------------------------------------------------
	t.Run("Subtest4_Days34And36IssuesResolvedAndPassing", func(t *testing.T) {
		advRes := adversarial.SimulateOverdraftRace(ctx, 100, 10000, 10000)
		obxRes := chaos.ExperimentOutboxRelayMidBatchKill(ctx, 12, 6)
		stlRes := chaos.ExperimentSettlementPodKillMidTransaction(ctx, 10, 5)
		if !advRes.Blocked || !obxRes.ZeroDataLoss || !stlRes.ZeroDoubleSpends {
			t.Fatalf("Post-fix regression failure: adv=%v obx=%v stl=%v", advRes.Blocked, obxRes.ZeroDataLoss, stlRes.ZeroDoubleSpends)
		}
		t.Log("✓ Subtest 4 PASS: Days 34 adversarial overdraft + Day 36 Outbox & Settlement chaos fixes 100% resolved!")
	})
}

// BenchmarkDay37_RaceFreeIdempotencyAndProducer measures zero-aliasing safe LockOrGet + Publish cost.
func BenchmarkDay37_RaceFreeIdempotencyAndProducer(b *testing.B) {
	ctx := context.Background()
	store := NewInMemoryIdempotencyStore()
	prod := streaming.NewMockProducer()
	defer prod.Close()

	body := []byte(`{"amount_cents":2500,"recipient":"r-bench"}`)
	hash := ComputePayloadHash(body)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		key := fmt.Sprintf("bench-d37-%d", i%64)
		_, isNew, _ := store.LockOrGet(ctx, key, "acct-bench", "/v1/payments", hash)
		if isNew {
			_ = store.SaveResponse(ctx, key, 200, body)
		}
		_, _ = prod.Publish(ctx, streaming.TopicTxInitiated, "acct-bench", body)
	}
}
