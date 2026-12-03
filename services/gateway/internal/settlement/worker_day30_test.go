// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 30: Worker Restart Recovery)
// FILE: services/gateway/internal/settlement/worker_day30_test.go
// ==============================================================================
//
// 📚 DAY 30 BEGINNER CS LAB L3: LOCK SURVIVES SETTLEMENT WORKER INSTANCE RESTARTS
//
// Curriculum Requirement (Lab L2 & Lab L3):
//   • Handle multi-instance lock edge cases (expired lock, crashed holder).
//   • Verify: confirm a lock survives a settlement worker instance restarting.
//   • Outcome: "Lock survives instance restarts."
//
// Why this matters in production Kafka + Redis + Postgres settlements:
//   When Kubernetes rolls or kills a `settlement-worker` pod mid-flight:
//     1. While Worker #1 holds an active Redlock lease in Redis, restarting a sibling
//        Worker #2 MUST respect that active lease in Redis (`InspectLease().IsQuorumHeld`)
//        rather than overwriting or ignoring locks created by another process!
//     2. If Worker #1 actually CRASHED mid-transaction before calling `Release()`,
//        its lease survives safely until Redis TTL expires (`0` premature split-brain),
//        then automatically unblocks restarted Worker #2 to settle the Kafka message
//        with a STRICTLY HIGHER fencing token (`F2 > F1`) and zero duplicate debit!
//     3. If zombie Worker #1 later wakes from an 8-second pause and tries to commit
//        with old fencing token `F1`, PostgreSQL / `MockLedgerRepository` blocks it
//        atomically via `ErrStaleFencingToken`!
// ==============================================================================

package settlement

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// buildDay30Cluster provisions 5 completely independent in-memory Redis nodes (`MockClient`)
// so each node tracks its own TTL map and virtual clock without false shared-memory coupling.
func buildDay30Cluster() ([]*redis.MockClient, []redis.Engine) {
	mocks := make([]*redis.MockClient, 5)
	engines := make([]redis.Engine, 5)
	for i := range 5 {
		mocks[i] = redis.NewMockClient()
		engines[i] = mocks[i]
	}
	return mocks, engines
}

// TestDay30_SettlementWorkerRestart_ActiveLockSurvivesSiblingRestart proves that when a
// settlement worker holds an active account lock and a sibling/restarted worker instance boots
// up against the shared 5-node Redis ensemble:
//   - The active lease survives intact across Redis quorum (`IsQuorumHeld == true`),
//   - The newly restarted worker cannot violate mutual exclusion while the holder works,
//   - Once the holder completes and releases, the restarted worker acquires seamlessly!
func TestDay30_SettlementWorkerRestart_ActiveLockSurvivesSiblingRestart(t *testing.T) {
	ctx := context.Background()
	_, engines := buildDay30Cluster()

	payerID := "acc_worker_restart_001"
	payeeID := "acc_merchant_001"

	// Worker Instance 1 initializes its Redlock manager and locks `payerID`:
	rl1, err := redis.NewRedlock(engines,
		redis.WithRedlockTTL(2*time.Second),
		redis.WithRedlockRetry(0, 0, 0),
	)
	if err != nil {
		t.Fatalf("Worker 1 Redlock init failed: %v", err)
	}
	acctMu1 := redis.NewAccountMutex(rl1)

	activeLock, err := acctMu1.LockAccount(ctx, payerID)
	if err != nil {
		t.Fatalf("Worker 1 LockAccount failed: %v", err)
	}
	released := false
	defer func() {
		if !released {
			_ = activeLock.Release(ctx)
		}
	}()

	// Now simulate Settlement Worker Instance #2 RESTARTING completely from scratch!
	// New `Redlock` + new `AccountMutex` + new `SettlementWorker` sharing zero Go memory with Worker 1:
	rl2, err := redis.NewRedlock(engines,
		redis.WithRedlockTTL(2*time.Second),
		redis.WithRedlockRetry(0, 0, 0),
	)
	if err != nil {
		t.Fatalf("Restarted Worker 2 Redlock init failed: %v", err)
	}
	acctMu2 := redis.NewAccountMutex(rl2)

	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 50000, // $500.00
		payeeID: 0,
	})
	worker2, err := NewSettlementWorker(SettlementWorkerConfig{
		WorkerID:     "settlement-worker-restarted-02",
		Ledger:       ledger,
		AccountMutex: acctMu2,
	})
	if err != nil {
		t.Fatalf("Restarted SettlementWorker init failed: %v", err)
	}
	defer func() { _ = worker2.Close() }()

	// Verify Redlock cluster inspection from restarted Worker 2 proves Worker 1's lock survived!
	insp := rl2.InspectLease(ctx, "account:"+payerID+":mutex")
	if !insp.IsQuorumHeld || insp.ActiveTokens[activeLock.Token()] != 5 {
		t.Fatalf("Expected Worker 1 lease intact after Worker 2 restart; got %+v", insp)
	}

	// Build a valid transaction message for `payerID`:
	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		Version:       "1.0",
		TransactionID: uuid.New().String(),
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   12500, // $125.00
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	raw, _ := json.Marshal(evt)
	msg := kafka.Message{Topic: TopicTxInitiated, Key: []byte(payerID), Value: raw}

	// While Worker 1 still holds the live lock, restarted Worker 2 MUST NOT settle concurrently!
	if err := worker2.HandleMessage(ctx, msg); !errors.Is(err, redis.ErrLockAcquisitionFailed) {
		t.Fatalf("Expected restarted Worker 2 blocked while Worker 1 holds lease; got err=%v", err)
	}

	// Worker 1 completes cleanly and releases its lease:
	if err := activeLock.Release(ctx); err != nil {
		t.Fatalf("Worker 1 lock release failed: %v", err)
	}
	released = true

	// Now restarted Worker 2 retries cleanly and settles with strictly higher fencing token!
	if err := worker2.HandleMessage(ctx, msg); err != nil {
		t.Fatalf("Expected restarted Worker 2 settlement success post-release, got: %v", err)
	}

	bal, _ := ledger.GetAccountBalance(ctx, payerID)
	if bal != 37500 {
		t.Fatalf("Expected exact payer balance 37500 ($375.00), got %d", bal)
	}
	if ledger.HighestFencingToken(payerID) <= activeLock.FencingToken() {
		t.Fatalf("Expected higher committed fencing token > %d, got %d",
			activeLock.FencingToken(), ledger.HighestFencingToken(payerID))
	}
}

// TestDay30_CrashedSettlementWorker_TTLExpiryRecoveryAndStaleFenceRejection verifies the
// hardest Day 30 scenario end-to-end:
//  1. Worker 1 acquires the Redlock lease (fencing token F1) for $100 transfer and CRASHES
//     without releasing OR committing.
//  2. Clock advances past TTL; Worker 2 restarts cleanly, obtains higher fencing token (F2 > F1),
//     commits the $100 transfer safely, and records `highestFencing[payerID] = F2`.
//  3. Zombie Worker 1 wakes up from freeze and tries calling `Ledger.ExecuteSettlement` directly
//     holding stale `F1`: Ledger rejects it with `ErrStaleFencingToken` (ZERO double-debit!).
func TestDay30_CrashedSettlementWorker_TTLExpiryRecoveryAndStaleFenceRejection(t *testing.T) {
	ctx := context.Background()
	mocks, engines := buildDay30Cluster()

	payerID := "acc_zombie_fencing_002"
	payeeID := "acc_merchant_002"
	tx1 := uuid.New().String()
	txDuplicateZombie := uuid.New().String()

	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 20000, // $200.00
		payeeID: 0,
	})
	producer := streaming.NewMockProducer()

	// Step 1: Worker 1 locks account with 1.5s TTL, gets F1, and crashes (no Release!).
	rl1, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(1500*time.Millisecond), redis.WithRedlockRetry(0, 0, 0))
	acctMu1 := redis.NewAccountMutex(rl1)
	zombieLock, err := acctMu1.LockAccount(ctx, payerID)
	if err != nil {
		t.Fatalf("Worker 1 LockAccount failed: %v", err)
	}
	fencingF1 := zombieLock.FencingToken()

	// Step 2: Advance Redis virtual clocks past 1.5s TTL (crashed lease auto-expires!).
	for _, m := range mocks {
		m.FastForward(2 * time.Second)
	}

	// Step 3: Restarted Worker 2 boots and settles `tx1` for $100.00 cleanly via Redlock (`F2 > F1`):
	rl2, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
	worker2, err := NewSettlementWorker(SettlementWorkerConfig{
		WorkerID:     "settlement-worker-recovered-02",
		Ledger:       ledger,
		AccountMutex: redis.NewAccountMutex(rl2),
		Producer:     producer,
	})
	if err != nil {
		t.Fatalf("Recovered Worker 2 init failed: %v", err)
	}
	defer func() { _ = worker2.Close() }()

	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		Version:       "1.0",
		TransactionID: tx1,
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   10000, // $100.00
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	payload, _ := json.Marshal(evt)
	if err := worker2.HandleMessage(ctx, kafka.Message{Topic: TopicTxInitiated, Key: []byte(payerID), Value: payload}); err != nil {
		t.Fatalf("Recovered Worker 2 HandleMessage failed: %v", err)
	}

	if committedFence := ledger.HighestFencingToken(payerID); committedFence <= fencingF1 {
		t.Fatalf("Expected recovered worker fencing token F2 > F1 (%d), got %d", fencingF1, committedFence)
	}

	// Step 4: Zombie Worker 1 wakes from freeze with stale `fencingF1` and attempts a late write!
	zombieErr := ledger.ExecuteSettlement(ctx, txDuplicateZombie, payerID, payeeID, 10000, fencingF1)
	if !errors.Is(zombieErr, ErrStaleFencingToken) {
		t.Fatalf("SECURITY FAILURE: Expected ErrStaleFencingToken rejecting zombie F1=%d, got err=%v", fencingF1, zombieErr)
	}

	// Final Invariant: Exactly ONE $100 debit happened ($200 -> $100). ZERO double-spending!
	finalPayerBal, _ := ledger.GetAccountBalance(ctx, payerID)
	finalPayeeBal, _ := ledger.GetAccountBalance(ctx, payeeID)
	if finalPayerBal != 10000 || finalPayeeBal != 10000 {
		t.Fatalf("Balance conservation broken! payer=%d (want 10000), payee=%d (want 10000)",
			finalPayerBal, finalPayeeBal)
	}
}
