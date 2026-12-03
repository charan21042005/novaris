// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 30: Master Suite)
// FILE: services/gateway/redlock_day30_test.go
// ==============================================================================
//
// 📚 DAY 30 MASTER INTEGRATION SUITE ("Lock survives instance restarts."):
//
// Combines `internal/redis` (5-node Redlock + quorum fencing + watchdog revocation)
// with `internal/settlement` (SettlementWorker + MockLedgerRepository fencing validation)
// to verify Day 30 Labs L2 & L3 end-to-end:
//   - Subtest 1: Multi-Instance Expired Lock & Zombie Release Protection (L2)
//   - Subtest 2: Crashed Lock Holder Recovery & Quorum Node Restart Survival (L2)
//   - Subtest 3: Watchdog Auto-Renewal + Quorum Loss Context Revocation (L2)
//   - Subtest 4: Live Settlement Worker Instance Restart Continuity & Fencing Block (L3)
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// build5NodeRedlockMocks constructs 5 isolated Redis mock masters (`quorum = floor(5/2)+1 = 3`)
// mirroring NOVARIS's production Redlock topology without external Docker sockets.
func build5NodeRedlockMocks() ([]*redis.MockClient, []redis.Engine) {
	mocks := make([]*redis.MockClient, 5)
	engines := make([]redis.Engine, 5)
	for i := range 5 {
		mocks[i] = redis.NewMockClient()
		engines[i] = mocks[i]
	}
	return mocks, engines
}

// TestDay30_RedlockRefinementMasterSuite runs all Day 30 multi-instance Redlock edge cases
// and worker instance restart continuity proofs cleanly end-to-end.
func TestDay30_RedlockRefinementMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Expired Lock Protection & Zombie Release Safety (Lab L2)
	// --------------------------------------------------------------------------
	t.Run("Subtest1_ExpiredLock_ZombieReleaseNeverDeletesNewLease", func(t *testing.T) {
		mocks, engines := build5NodeRedlockMocks()
		rl, err := redis.NewRedlock(engines, redis.WithRedlockTTL(1*time.Second), redis.WithRedlockRetry(0, 0, 0))
		if err != nil {
			t.Fatalf("Redlock init failed: %v", err)
		}

		const resource = "account:day30_sub1:mutex"
		staleLock, err := rl.Acquire(ctx, resource)
		if err != nil {
			t.Fatalf("Stale lock acquire failed: %v", err)
		}

		// Simulate Worker 1 freeze beyond 1s TTL:
		for _, m := range mocks {
			m.FastForward(2 * time.Second)
		}

		freshLock, err := rl.Acquire(ctx, resource)
		if err != nil {
			t.Fatalf("Fresh owner acquire failed: %v", err)
		}
		defer func() { _ = freshLock.Release(ctx) }()

		// Zombie attempts Release() using expired lock token -> Lua CompareAndDelete rejects!
		_ = staleLock.Release(ctx)

		insp := rl.InspectLease(ctx, resource)
		if !insp.IsQuorumHeld || insp.ActiveTokens[freshLock.Token()] != 5 {
			t.Fatalf("Zombie release damaged fresh owner lock: %+v", insp)
		}
		t.Logf("✓ Subtest 1 PASS: Zombie Release() blocked; fresh lease preserved across %d/5 nodes", insp.HealthyNodes)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Crashed Lock Holder Recovery & Redis Minority Restart Survival (L2)
	// --------------------------------------------------------------------------
	t.Run("Subtest2_CrashedHolder_AutoExpiresAndSurvivesRedisNodeDrops", func(t *testing.T) {
		mocks, engines := build5NodeRedlockMocks()
		const resource = "account:day30_sub2:mutex"

		w1, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
		w2, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))

		l1, err := w1.Acquire(ctx, resource)
		if err != nil {
			t.Fatalf("Worker 1 acquire failed: %v", err)
		}

		// Knock 2 of 5 Redis masters down -> 3/5 quorum MUST remain intact!
		_ = mocks[3].Close()
		_ = mocks[4].Close()

		insp := w2.InspectLease(ctx, resource)
		if !insp.IsQuorumHeld || insp.HealthyNodes != 3 {
			t.Fatalf("Expected 3/5 quorum lease preserved despite 2 dead masters; got %+v", insp)
		}

		// Pre-TTL, Worker 2 stays safely blocked:
		if _, err := w2.Acquire(ctx, resource); !errors.Is(err, redis.ErrLockAcquisitionFailed) {
			t.Fatalf("Expected Worker 2 blocked pre-TTL, got %v", err)
		}

		// Advance clock past TTL on surviving 3 nodes -> crashed lock expires & Worker 2 recovers!
		for i := range 3 {
			mocks[i].FastForward(3 * time.Second)
		}
		l2, err := w2.Acquire(ctx, resource)
		if err != nil {
			t.Fatalf("Worker 2 recovery post-TTL failed: %v", err)
		}
		defer func() { _ = l2.Release(ctx) }()

		if l2.FencingToken() <= l1.FencingToken() {
			t.Fatalf("Expected strictly monotonic fencing F2=%d > F1=%d", l2.FencingToken(), l1.FencingToken())
		}
		t.Logf("✓ Subtest 2 PASS: Surviving 3/5 quorum protected lease pre-TTL, auto-recovered post-TTL (F1=%d -> F2=%d)",
			l1.FencingToken(), l2.FencingToken())
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Watchdog Auto-Renewal & Quorum-Loss Context Revocation
	// --------------------------------------------------------------------------
	t.Run("Subtest3_Watchdog_RevokesExecutionContextOnQuorumLoss", func(t *testing.T) {
		mocks, engines := build5NodeRedlockMocks()
		rl, _ := redis.NewRedlock(engines,
			redis.WithRedlockTTL(90*time.Millisecond),
			redis.WithRedlockNodeTimeout(15*time.Millisecond),
			redis.WithRedlockRetry(0, 0, 0),
		)

		var revoked atomic.Bool
		err := rl.WithLockAutoRenew(ctx, "account:day30_sub3:mutex", 90*time.Millisecond, func(opCtx context.Context, _ *redis.Lock) error {
			// Drop 3 of 5 nodes (quorum 2 < 3) while settlement is mid-flight:
			_ = mocks[2].Close()
			_ = mocks[3].Close()
			_ = mocks[4].Close()

			select {
			case <-opCtx.Done():
				revoked.Store(true)
				return context.Cause(opCtx)
			case <-time.After(1 * time.Second):
				return errors.New("timed out waiting for revocation")
			}
		})

		if !revoked.Load() || !errors.Is(err, redis.ErrLockLeaseLost) {
			t.Fatalf("Expected ErrLockLeaseLost revocation, got revoked=%v err=%v", revoked.Load(), err)
		}
		t.Log("✓ Subtest 3 PASS: Watchdog detected 2/5 quorum drop and revoked opCtx with ErrLockLeaseLost")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Lock Survives Settlement Worker Instance Restarting (Lab L3 Proof)
	// --------------------------------------------------------------------------
	t.Run("Subtest4_LockSurvivesSettlementWorkerInstanceRestart", func(t *testing.T) {
		mocks, engines := build5NodeRedlockMocks()
		payerID := "acc_gw_restart_d30"
		payeeID := "acc_gw_merchant_d30"

		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			payerID: 50000, // $500.00
			payeeID: 0,
		})

		// 1. Worker Instance #1 locks account (`F1`) then suffers crash/restart before commit:
		rl1, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(1500*time.Millisecond), redis.WithRedlockRetry(0, 0, 0))
		lock1, err := redis.NewAccountMutex(rl1).LockAccount(ctx, payerID)
		if err != nil {
			t.Fatalf("Worker 1 LockAccount failed: %v", err)
		}

		// 2. Brand-new restarted Worker Instance #2 boots (`rl2`, zero shared RAM with Worker 1):
		rl2, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
		insp := rl2.InspectLease(ctx, "account:"+payerID+":mutex")
		if !insp.IsQuorumHeld {
			t.Fatalf("Lock failed to survive worker instance restart! %+v", insp)
		}

		// 3. Expire crashed Worker 1's TTL cleanly and let restarted Worker 2 settle Kafka message:
		for _, m := range mocks {
			m.FastForward(2 * time.Second)
		}

		worker2, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:     "gw-settlement-restarted-02",
			Ledger:       ledger,
			AccountMutex: redis.NewAccountMutex(rl2),
			Producer:     streaming.NewMockProducer(),
		})
		if err != nil {
			t.Fatalf("Restarted SettlementWorker failed init: %v", err)
		}
		defer func() { _ = worker2.Close() }()

		txID := uuid.New().String()
		evt := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.TopicTxInitiated,
			Version:       "1.0",
			TransactionID: txID,
			PayerID:       payerID,
			PayeeID:       payeeID,
			AmountCents:   20000, // $200.00
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}
		raw, _ := json.Marshal(evt)
		if err := worker2.HandleMessage(ctx, kafka.Message{Topic: settlement.TopicTxInitiated, Key: []byte(payerID), Value: raw}); err != nil {
			t.Fatalf("Worker 2 HandleMessage failed: %v", err)
		}

		// 4. Zombie Worker 1 resumes late and attempts debit using stale `lock1.FencingToken()` -> BLOCKED!
		staleErr := ledger.ExecuteSettlement(ctx, uuid.New().String(), payerID, payeeID, 20000, lock1.FencingToken())
		if !errors.Is(staleErr, settlement.ErrStaleFencingToken) {
			t.Fatalf("Expected ErrStaleFencingToken blocking zombie commit, got: %v", staleErr)
		}

		bal, _ := ledger.GetAccountBalance(ctx, payerID)
		if bal != 30000 {
			t.Fatalf("Expected exact remaining balance 30000 ($300.00), got %d", bal)
		}
		t.Logf("✓ Subtest 4 PASS: Lock survived worker restart; restarted worker committed (F2=%d > F1=%d) & blocked zombie commit ($500->$300)",
			ledger.HighestFencingToken(payerID), lock1.FencingToken())
	})
}

// BenchmarkDay30_RedlockRestartRecovery measures 5-node Redlock acquisition, inspection,
// fencing token minting, and release throughput across restarts using Go 1.26 b.Loop().
//
// ⚙️ Beginner Benchmark Guide:
// `b.Loop()` automatically calibrates exact iteration count (`b.N`), excludes setup overhead,
// and reports ns/op + heap allocations (`-benchmem`) across 5 parallel goroutine Redis ops!
func BenchmarkDay30_RedlockRestartRecovery(b *testing.B) {
	_, engines := build5NodeRedlockMocks()
	rl, err := redis.NewRedlock(engines, redis.WithRedlockTTL(5*time.Second))
	if err != nil {
		b.Fatalf("Redlock init failed: %v", err)
	}
	ctx := context.Background()
	const resource = "account:day30_bench:mutex"

	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		lk, err := rl.Acquire(ctx, resource)
		if err != nil {
			b.Fatalf("Acquire failed: %v", err)
		}
		_ = rl.InspectLease(ctx, resource)
		if err := lk.Release(ctx); err != nil {
			b.Fatalf("Release failed: %v", err)
		}
	}
}
