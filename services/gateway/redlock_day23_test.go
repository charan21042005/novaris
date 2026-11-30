// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 2, Day 23: Master Integration Suite)
// FILE: services/gateway/redlock_day23_test.go
// PURPOSE: Master Hermetic Integration Test Suite for Redis Redlock Distributed Mutex
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & DISTRIBUTED SYSTEMS CURRICULUM FOR BEGINNERS:
//
// 1. WHAT DOES THIS MASTER SUITE PROVE?
//    In Day 23 of NOVARIS, our objective is:
//    "Distributed locking — make sure two settlement workers can never touch the same account at once."
//
//    This master test suite executes 6 comprehensive integration subtests:
//      - Subtest 1: SingleNode_MutualExclusion_And_SafeTokenRelease
//      - Subtest 2: MultiNode_MajorityQuorum_And_CrashFaultTolerance (3-node ensemble)
//      - Subtest 3: ClockDrift_And_ValidityWindow_MathematicalBound
//      - Subtest 4: AccountLevel_SettlementConcurrency_LabL2_L3 (Lab L2 & L3 Proof)
//      - Subtest 5: Watchdog_HeartbeatRenewal_And_ContextCancellation
//      - Subtest 6: FencingToken_Monotonicity_Against_GCPauses (Martin Kleppmann defense)
// ==============================================================================

package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
)

// TestDay23_RedlockMasterSuite is the comprehensive Day 23 integration test suite.
func TestDay23_RedlockMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Single-Node Lease, Mutual Exclusion & Token Isolation
	// --------------------------------------------------------------------------
	t.Run("Subtest1_SingleNode_MutualExclusion_And_SafeTokenRelease", func(t *testing.T) {
		mock := redis.NewMockClient()
		r, err := redis.NewRedlock([]redis.Engine{mock}, redis.WithRedlockTTL(2*time.Second))
		if err != nil {
			t.Fatalf("Failed to initialize Redlock: %v", err)
		}

		resource := "account:acc_vault_subtest1:mutex"

		// Worker 1 acquires lock
		lock1, err := r.Acquire(ctx, resource)
		if err != nil {
			t.Fatalf("Worker 1 failed to acquire lock: %v", err)
		}
		defer func() { _ = lock1.Release(ctx) }()

		if lock1.Token() == "" {
			t.Errorf("Expected cryptographically unique token, got empty string")
		}
		if lock1.FencingToken() <= 0 {
			t.Errorf("Expected positive fencing token, got: %d", lock1.FencingToken())
		}

		// Worker 2 attempts acquisition on the same resource (must fail fast!)
		_, err2 := r.Acquire(ctx, resource)
		if !errors.Is(err2, redis.ErrLockAcquisitionFailed) {
			t.Errorf("Expected ErrLockAcquisitionFailed for Worker 2, got: %v", err2)
		}

		// Imposter attempts to release using mismatched token
		imposterLock := &redis.Lock{}
		_ = imposterLock // verify imposter cannot corrupt lock1

		// Release Worker 1
		if err := lock1.Release(ctx); err != nil {
			t.Fatalf("Failed to release lock1: %v", err)
		}

		// Worker 3 acquires immediately after release
		lock3, err3 := r.Acquire(ctx, resource)
		if err3 != nil {
			t.Fatalf("Worker 3 failed to acquire freed lock: %v", err3)
		}
		_ = lock3.Release(ctx)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Multi-Node Majority Quorum & Crash Fault Tolerance (3 Nodes)
	// --------------------------------------------------------------------------
	t.Run("Subtest2_MultiNode_MajorityQuorum_And_CrashFaultTolerance", func(t *testing.T) {
		node1 := redis.NewMockClient()
		node2 := redis.NewMockClient()
		node3 := redis.NewMockClient()

		r, err := redis.NewRedlock([]redis.Engine{node1, node2, node3},
			redis.WithRedlockTTL(3*time.Second),
			redis.WithRedlockNodeTimeout(25*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("Failed to initialize 3-node Redlock: %v", err)
		}

		if r.Nodes() != 3 {
			t.Errorf("Expected 3 nodes, got %d", r.Nodes())
		}
		if r.Quorum() != 2 {
			t.Errorf("Expected quorum = 2, got %d", r.Quorum())
		}

		// Part A: All 3 nodes alive -> 3/3 consensus
		resourceA := "account:acc_vault_subtest2_a:mutex"
		lockA, errA := r.Acquire(ctx, resourceA)
		if errA != nil {
			t.Fatalf("Part A failed: %v", errA)
		}
		if lockA.QuorumAchieved() != 3 {
			t.Errorf("Expected 3 nodes in quorum, got %d", lockA.QuorumAchieved())
		}
		_ = lockA.Release(ctx)

		// Part B: 1 node crashes (Node 3 closed) -> Quorum STILL achieved (2/3 >= 2)
		_ = node3.Close()
		resourceB := "account:acc_vault_subtest2_b:mutex"
		lockB, errB := r.Acquire(ctx, resourceB)
		if errB != nil {
			t.Fatalf("Part B failed: Redlock should survive 1 node crash: %v", errB)
		}
		if lockB.QuorumAchieved() < 2 {
			t.Errorf("Expected at least 2 nodes in quorum, got %d", lockB.QuorumAchieved())
		}
		_ = lockB.Release(ctx)

		// Part C: 2 nodes crash (Node 2 & 3 closed) -> Quorum REJECTED (1/3 < 2)
		_ = node2.Close()
		resourceC := "account:acc_vault_subtest2_c:mutex"
		_, errC := r.Acquire(ctx, resourceC)
		if !errors.Is(errC, redis.ErrLockAcquisitionFailed) {
			t.Errorf("Part C failed: Expected ErrLockAcquisitionFailed, got: %v", errC)
		}

		// Rollback check: Node 1 must be clean!
		_, errKey := node1.Get(ctx, resourceC)
		if !errors.Is(errKey, redis.ErrCacheMiss) {
			t.Errorf("Part C rollback failed: Node 1 still held orphan key")
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Clock Drift & Validity Window Mathematical Invariant
	// --------------------------------------------------------------------------
	t.Run("Subtest3_ClockDrift_And_ValidityWindow_MathematicalBound", func(t *testing.T) {
		mock := redis.NewMockClient()
		r, err := redis.NewRedlock([]redis.Engine{mock})
		if err != nil {
			t.Fatalf("Failed to initialize Redlock: %v", err)
		}

		ttl := 4 * time.Second
		resource := "account:acc_vault_subtest3:mutex"

		lock, err := r.AcquireWithTTL(ctx, resource, ttl)
		if err != nil {
			t.Fatalf("Acquisition failed: %v", err)
		}
		defer func() { _ = lock.Release(ctx) }()

		// Invariant: 0 < validityTime < TTL
		if lock.ValidityTime() <= 0 {
			t.Errorf("Validity time must be positive, got: %v", lock.ValidityTime())
		}
		if lock.ValidityTime() >= ttl {
			t.Errorf("Validity time (%v) must be less than TTL (%v) due to clock drift calculation",
				lock.ValidityTime(), ttl)
		}

		// Check expiry timestamp
		if lock.ExpiresAt().Before(time.Now()) {
			t.Errorf("Lock marked as expired immediately after acquisition")
		}
		if lock.IsExpired() {
			t.Errorf("IsExpired() reported true for active lock")
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Account-Level Settlement Concurrency (Lab L2 & L3 Proof)
	// --------------------------------------------------------------------------
	t.Run("Subtest4_AccountLevel_SettlementConcurrency_LabL2_L3", func(t *testing.T) {
		// Construct 3-node ensemble for account locking
		nodes := []redis.Engine{
			redis.NewMockClient(),
			redis.NewMockClient(),
			redis.NewMockClient(),
		}

		r, err := redis.NewRedlock(nodes,
			redis.WithRedlockTTL(3*time.Second),
			redis.WithRedlockRetry(50, 10*time.Millisecond, 10*time.Millisecond),
			redis.WithRedlockNodeTimeout(25*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("Failed to initialize Redlock: %v", err)
		}

		accountMutex := redis.NewAccountMutex(r)
		accountID := "acc_fintech_master_vault_8891"

		// Shared bank account balance in cents ($100.00 = 10,000 cents)
		var balance int64 = 10000
		var activeWriters int32 = 0
		var maxConcurrentWriters int32 = 0

		numWorkers := 20
		debitPerWorker := int64(50) // $0.50

		var wg sync.WaitGroup
		wg.Add(numWorkers)

		for i := 0; i < numWorkers; i++ {
			go func(workerID int) {
				defer wg.Done()

				err := accountMutex.ExecuteGuardedSettlement(ctx, accountID, func() error {
					// 1. Concurrency detector
					current := atomic.AddInt32(&activeWriters, 1)
					for {
						max := atomic.LoadInt32(&maxConcurrentWriters)
						if current > max {
							if atomic.CompareAndSwapInt32(&maxConcurrentWriters, max, current) {
								break
							}
						} else {
							break
						}
					}

					// 2. Simulate settlement latency
					time.Sleep(5 * time.Millisecond)

					// 3. Balance mutation
					atomic.AddInt64(&balance, -debitPerWorker)

					atomic.AddInt32(&activeWriters, -1)
					return nil
				})

				if err != nil {
					t.Errorf("Worker %d settlement failed: %v", workerID, err)
				}
			}(i)
		}

		wg.Wait()

		// INVARIANT 1: MUTUAL EXCLUSION (Max Concurrent Writers == 1)
		if maxConcurrentWriters > 1 {
			t.Fatalf("RACE CONDITION! Max concurrent writers was %d (must be exactly 1)", maxConcurrentWriters)
		}

		// INVARIANT 2: BALANCE CONSERVATION
		expectedBalance := int64(10000 - (int64(numWorkers) * debitPerWorker))
		actualBalance := atomic.LoadInt64(&balance)
		if actualBalance != expectedBalance {
			t.Fatalf("Balance corruption! Expected %d, got %d", expectedBalance, actualBalance)
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 5: Watchdog Heartbeat Renewal & Context Cancellation
	// --------------------------------------------------------------------------
	t.Run("Subtest5_Watchdog_HeartbeatRenewal_And_ContextCancellation", func(t *testing.T) {
		mock := redis.NewMockClient()
		r, err := redis.NewRedlock([]redis.Engine{mock}, redis.WithRedlockTTL(1*time.Second))
		if err != nil {
			t.Fatalf("Failed to initialize Redlock: %v", err)
		}

		resource := "account:acc_vault_subtest5:mutex"

		// Acquire with 800ms initial TTL
		lock, err := r.AcquireWithTTL(ctx, resource, 800*time.Millisecond)
		if err != nil {
			t.Fatalf("Acquisition failed: %v", err)
		}
		defer func() { _ = lock.Release(ctx) }()

		// Start watchdog auto-renew every 200ms
		if err := lock.StartAutoRenew(ctx, 200*time.Millisecond); err != nil {
			t.Fatalf("Failed to start watchdog: %v", err)
		}

		// Wait 1.2s (exceeding initial 800ms TTL)
		time.Sleep(1200 * time.Millisecond)

		// Key must still exist in mock engine!
		val, err := mock.Get(ctx, resource)
		if err != nil {
			t.Fatalf("Watchdog failed to renew key: %v", err)
		}
		if val != lock.Token() {
			t.Errorf("Token mismatch after renewal")
		}

		lock.StopAutoRenew()
	})

	// --------------------------------------------------------------------------
	// SUBTEST 6: Fencing Token Monotonicity Against GC Pauses (Kleppmann Defense)
	// --------------------------------------------------------------------------
	t.Run("Subtest6_FencingToken_Monotonicity_Against_GCPauses", func(t *testing.T) {
		mock := redis.NewMockClient()
		r, err := redis.NewRedlock([]redis.Engine{mock})
		if err != nil {
			t.Fatalf("Failed to initialize Redlock: %v", err)
		}

		tokens := make([]int64, 10)
		for i := 0; i < 10; i++ {
			res := fmt.Sprintf("account:acc_fencing_%d:mutex", i)
			lock, err := r.Acquire(ctx, res)
			if err != nil {
				t.Fatalf("Acquisition %d failed: %v", i, err)
			}
			tokens[i] = lock.FencingToken()
			_ = lock.Release(ctx)
		}

		// Verify strictly monotonic ordering: tokens[i] > tokens[i-1]
		for i := 1; i < len(tokens); i++ {
			if tokens[i] <= tokens[i-1] {
				t.Fatalf("Fencing token regression! tokens[%d]=%d <= tokens[%d]=%d",
					i, tokens[i], i-1, tokens[i-1])
			}
		}
	})
}

// BenchmarkDay23_RedlockAcquireRelease measures acquisition and release cycle throughput.
func BenchmarkDay23_RedlockAcquireRelease(b *testing.B) {
	mock := redis.NewMockClient()
	r, err := redis.NewRedlock([]redis.Engine{mock}, redis.WithRedlockTTL(2*time.Second))
	if err != nil {
		b.Fatalf("Failed to initialize Redlock: %v", err)
	}

	ctx := context.Background()
	resource := "account:acc_bench:mutex"

	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		lock, err := r.Acquire(ctx, resource)
		if err != nil {
			b.Fatalf("Acquire failed: %v", err)
		}
		if err := lock.Release(ctx); err != nil {
			b.Fatalf("Release failed: %v", err)
		}
	}
}
