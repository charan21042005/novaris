// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core - Redis Redlock Mutex Unit Tests (Day 23)
// FILE: services/gateway/internal/redis/redlock_test.go
// ==============================================================================

package redis

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestRedlock_BasicAcquireAndRelease validates standard acquisition and safe release.
func TestRedlock_BasicAcquireAndRelease(t *testing.T) {
	mock := NewMockClient()
	r, err := NewRedlock([]Engine{mock}, WithRedlockTTL(2*time.Second))
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}

	ctx := context.Background()
	resource := "account:acc_test_001:mutex"

	lock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Expected successful lock acquisition, got: %v", err)
	}

	if lock.Resource() != resource {
		t.Errorf("Expected resource %s, got %s", resource, lock.Resource())
	}
	if lock.Token() == "" {
		t.Errorf("Expected non-empty cryptographic token")
	}
	if lock.FencingToken() <= 0 {
		t.Errorf("Expected positive monotonic fencing token, got %d", lock.FencingToken())
	}
	if lock.QuorumAchieved() != 1 {
		t.Errorf("Expected quorum achieved = 1, got %d", lock.QuorumAchieved())
	}

	// Verify key exists in underlying engine
	val, err := mock.Get(ctx, resource)
	if err != nil {
		t.Fatalf("Failed to get lock key from mock engine: %v", err)
	}
	if val != lock.Token() {
		t.Errorf("Expected stored value %s, got %s", lock.Token(), val)
	}

	// Release lock
	if err := lock.Release(ctx); err != nil {
		t.Fatalf("Failed to release lock: %v", err)
	}

	// Verify key is now gone
	_, err = mock.Get(ctx, resource)
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("Expected ErrCacheMiss after release, got: %v", err)
	}
}

// TestRedlock_MutualExclusion proves that a second worker cannot acquire an active lock.
func TestRedlock_MutualExclusion(t *testing.T) {
	mock := NewMockClient()
	r, err := NewRedlock([]Engine{mock},
		WithRedlockTTL(3*time.Second),
		WithRedlockRetry(0, 0, 0), // No retry to immediately test conflict
	)
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}

	ctx := context.Background()
	resource := "account:acc_vault_exclusive:mutex"

	// Worker 1 acquires lock
	lock1, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Worker 1 failed to acquire: %v", err)
	}
	defer func() { _ = lock1.Release(ctx) }()

	// Worker 2 attempts acquisition on the same resource
	_, err = r.Acquire(ctx, resource)
	if !errors.Is(err, ErrLockAcquisitionFailed) {
		t.Errorf("Expected ErrLockAcquisitionFailed for Worker 2, got: %v", err)
	}
}

// TestRedlock_MultiNodeQuorum_3Nodes validates consensus across 3 independent Redis nodes.
func TestRedlock_MultiNodeQuorum_3Nodes(t *testing.T) {
	node1 := NewMockClient()
	node2 := NewMockClient()
	node3 := NewMockClient()

	r, err := NewRedlock([]Engine{node1, node2, node3}, WithRedlockTTL(3*time.Second))
	if err != nil {
		t.Fatalf("Failed to initialize 3-node Redlock: %v", err)
	}

	if r.Nodes() != 3 {
		t.Errorf("Expected 3 nodes, got %d", r.Nodes())
	}
	if r.Quorum() != 2 {
		t.Errorf("Expected quorum = 2, got %d", r.Quorum())
	}

	ctx := context.Background()
	resource := "account:acc_multi_node:mutex"

	lock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Expected 3-node quorum acquisition to succeed, got: %v", err)
	}
	defer func() { _ = lock.Release(ctx) }()

	if lock.QuorumAchieved() != 3 {
		t.Errorf("Expected all 3 nodes to acquire, got %d", lock.QuorumAchieved())
	}

	// Verify all 3 nodes hold the exact same token
	for idx, node := range []Engine{node1, node2, node3} {
		val, err := node.Get(ctx, resource)
		if err != nil {
			t.Errorf("Node %d missing lock key: %v", idx+1, err)
		}
		if val != lock.Token() {
			t.Errorf("Node %d value %s != token %s", idx+1, val, lock.Token())
		}
	}
}

// TestRedlock_FaultTolerance_1NodeDown proves Redlock survives single-node crash (2 of 3 agree).
func TestRedlock_FaultTolerance_1NodeDown(t *testing.T) {
	node1 := NewMockClient()
	node2 := NewMockClient()
	node3 := NewMockClient()

	// Simulate node3 being offline/closed
	_ = node3.Close()

	r, err := NewRedlock([]Engine{node1, node2, node3},
		WithRedlockTTL(3*time.Second),
		WithRedlockNodeTimeout(20*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}

	ctx := context.Background()
	resource := "account:acc_resilience:mutex"

	// Should still succeed because node1 and node2 form majority quorum (2 >= 2)!
	lock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Expected majority acquisition to succeed with 1 node down, got: %v", err)
	}
	defer func() { _ = lock.Release(ctx) }()

	if lock.QuorumAchieved() < 2 {
		t.Errorf("Expected at least 2 nodes in quorum, got %d", lock.QuorumAchieved())
	}
}

// TestRedlock_QuorumFailure_2NodesDown proves Redlock rejects lock when 2 of 3 nodes are down.
func TestRedlock_QuorumFailure_2NodesDown(t *testing.T) {
	node1 := NewMockClient()
	node2 := NewMockClient()
	node3 := NewMockClient()

	// Simulate 2 nodes being offline (only 1 node alive: 1 < 2 quorum)
	_ = node2.Close()
	_ = node3.Close()

	r, err := NewRedlock([]Engine{node1, node2, node3},
		WithRedlockTTL(3*time.Second),
		WithRedlockRetry(0, 0, 0),
		WithRedlockNodeTimeout(20*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}

	ctx := context.Background()
	resource := "account:acc_quorum_fail:mutex"

	_, err = r.Acquire(ctx, resource)
	if !errors.Is(err, ErrLockAcquisitionFailed) {
		t.Errorf("Expected ErrLockAcquisitionFailed when quorum cannot be reached, got: %v", err)
	}

	// Verify Rollback Invariant: Node 1 must be clean (unlocked) even though it initially granted the lease!
	_, err = node1.Get(ctx, resource)
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("Expected node1 to be safely rolled back, but key was still present: %v", err)
	}
}

// TestRedlock_SafeReleaseTokenIsolation proves a worker cannot release another worker's lock.
func TestRedlock_SafeReleaseTokenIsolation(t *testing.T) {
	mock := NewMockClient()
	r, _ := NewRedlock([]Engine{mock})
	ctx := context.Background()
	resource := "account:acc_safe_release:mutex"

	// Legitimate lock owner
	lock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Acquisition failed: %v", err)
	}

	// Imposter tries to release using a bogus token
	imposterLock := &Lock{
		resource: resource,
		token:    "bogus-imposter-token-666",
		manager:  r,
	}
	_ = r.Release(ctx, imposterLock)

	// Legitimate lock must STILL exist and be held!
	val, err := mock.Get(ctx, resource)
	if err != nil {
		t.Fatalf("Expected key to still exist, got: %v", err)
	}
	if val != lock.Token() {
		t.Errorf("Stored token corrupted: expected %s, got %s", lock.Token(), val)
	}

	// Now legitimate owner releases
	if err := lock.Release(ctx); err != nil {
		t.Fatalf("Legitimate release failed: %v", err)
	}
	_, err = mock.Get(ctx, resource)
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("Expected key to be gone after legitimate release")
	}
}

// TestRedlock_Extend validates atomic lock renewal.
func TestRedlock_Extend(t *testing.T) {
	mock := NewMockClient()
	r, _ := NewRedlock([]Engine{mock})
	ctx := context.Background()
	resource := "account:acc_extend:mutex"

	lock, err := r.AcquireWithTTL(ctx, resource, 1*time.Second)
	if err != nil {
		t.Fatalf("Acquisition failed: %v", err)
	}
	defer func() { _ = lock.Release(ctx) }()

	// Extend TTL to 5 seconds
	if err := lock.Extend(ctx, 5*time.Second); err != nil {
		t.Fatalf("Expected successful extend, got: %v", err)
	}

	if lock.ValidityTime() <= 1*time.Second {
		t.Errorf("Expected extended validity time > 1s, got: %v", lock.ValidityTime())
	}
}

// TestAccountMutex_SettlementExclusion validates Lab L2/L3: 20 concurrent settlement workers
// contending for the same account ID; all operations execute in strict serial order with 0 race conditions.
func TestAccountMutex_SettlementExclusion(t *testing.T) {
	mock := NewMockClient()
	redlock, err := NewRedlock([]Engine{mock},
		WithRedlockTTL(3*time.Second),
		WithRedlockRetry(50, 10*time.Millisecond, 10*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}

	accountMutex := NewAccountMutex(redlock)
	ctx := context.Background()
	accountID := "acc_fintech_vault_9921"

	// Shared account balance state (simulating database ledger)
	var balance int64 = 1000 // $10.00 initial balance (in cents)
	var activeWriters int32 = 0
	var maxConcurrentWriters int32 = 0

	numWorkers := 10
	var wg sync.WaitGroup
	wg.Add(numWorkers)

	for i := 0; i < numWorkers; i++ {
		go func(workerID int) {
			defer wg.Done()

			err := accountMutex.ExecuteGuardedSettlement(ctx, accountID, func() error {
				// Atomically check concurrency invariant:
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

				// Simulate database settlement I/O
				time.Sleep(5 * time.Millisecond)

				// Debit 10 cents ($0.10)
				atomic.AddInt64(&balance, -10)

				atomic.AddInt32(&activeWriters, -1)
				return nil
			})

			if err != nil {
				t.Errorf("Worker %d settlement failed: %v", workerID, err)
			}
		}(i)
	}

	wg.Wait()

	// Invariant 1: Mutual Exclusion Guarantee (|ActiveWriters| <= 1 at all times!)
	if maxConcurrentWriters > 1 {
		t.Fatalf("RACE CONDITION DETECTED! Max concurrent writers was %d (must never exceed 1)", maxConcurrentWriters)
	}

	// Invariant 2: Mathematical Balance Conservation
	expectedBalance := int64(1000 - (numWorkers * 10))
	actualBalance := atomic.LoadInt64(&balance)
	if actualBalance != expectedBalance {
		t.Errorf("Balance corruption! Expected %d, got %d", expectedBalance, actualBalance)
	}
}

// TestRedlock_WatchdogAutoRenew proves heartbeat keeps long-running task safe.
func TestRedlock_WatchdogAutoRenew(t *testing.T) {
	mock := NewMockClient()
	r, _ := NewRedlock([]Engine{mock}, WithRedlockTTL(1*time.Second))
	ctx := context.Background()
	resource := "account:acc_watchdog:mutex"

	lock, err := r.AcquireWithTTL(ctx, resource, 800*time.Millisecond)
	if err != nil {
		t.Fatalf("Acquisition failed: %v", err)
	}
	defer func() { _ = lock.Release(ctx) }()

	// Start auto-renew watchdog ticking every 200ms
	if err := lock.StartAutoRenew(ctx, 200*time.Millisecond); err != nil {
		t.Fatalf("Failed to start watchdog: %v", err)
	}

	// Sleep 1.2 seconds (longer than original 800ms TTL!)
	time.Sleep(1200 * time.Millisecond)

	// Verify lock is STILL held in mock engine!
	val, err := mock.Get(ctx, resource)
	if err != nil {
		t.Fatalf("Expected lock to still be active via watchdog, but got: %v", err)
	}
	if val != lock.Token() {
		t.Errorf("Token mismatch after renewal")
	}

	lock.StopAutoRenew()
}
