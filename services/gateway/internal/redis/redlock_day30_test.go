// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 30: Redlock Refinement)
// FILE: services/gateway/internal/redis/redlock_day30_test.go
// ==============================================================================
//
// 📚 DAY 30 BEGINNER CS LAB: MULTI-INSTANCE LOCK EDGE CASES
//
// In Day 23, we proved the "Happy Path" of distributed mutual exclusion.
// In Day 30 (Redlock Refinement — Lab L2 & Lab L3), we deliberately break things
// to verify what happens when reality goes wrong:
//
//   1. CRASHED HOLDER: Worker 1 acquires the mutex and gets SIGKILL'd before calling
//      Release(). Does the account deadlock forever? NO — once TTL expires across the
//      5 Redis masters, restarted Worker 2 takes over seamlessly!
//   2. ZOMBIE / EXPIRED LOCK RELEASE: Worker 1 wakes up from an 8-second JVM/Go GC
//      pause AFTER its lock expired and Worker 2 already holds the lock. When Worker 1
//      blindly calls `lock1.Release()`, Lua `CompareAndDelete` verifies token ownership
//      and refuses to delete Worker 2's active lease!
//   3. PROCESS RESTARTS & FENCING MONOTONICITY: When a settlement worker restarts
//      cleanly (creating a brand-new `Redlock` client instance with zero shared RAM),
//      `nextQuorumFencingToken` coordinates with Redis quorum (`redlock:fencing:global`)
//      so restarted Worker 2 ALWAYS receives `F2 > F1` even under clock skew!
//   4. WATCHDOG QUORUM LOSS REVOCATION: If Redis majority disappears mid-execution,
//      `WithLockAutoRenew` detects failed `Extend()` and cancels `opCtx` cleanly with
//      `ErrLockLeaseLost` before stale DB writes can commit!
//   5. LOCK SURVIVES REDIS MINORITY CRASH/RESTART: Even when 1 or 2 out of 5 Redis
//      nodes crash cleanly while a lock is held, `InspectLease()` confirms active
//      majority quorum remains intact (`>= 3/5`) across sibling restarts!
// ==============================================================================

package redis

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// shared5NodeCluster creates 5 independent MockClient engines plus a helper to advance
// every node's deterministic virtual clock identically—eliminating slow `time.Sleep` calls!
func shared5NodeCluster() []*MockClient {
	return []*MockClient{
		NewMockClient(),
		NewMockClient(),
		NewMockClient(),
		NewMockClient(),
		NewMockClient(),
	}
}

// toEngines widens concrete `*MockClient` slices into abstract `Engine` interface slices
// required by `NewRedlock()`, preserving mock virtual-clock handles (`mocks[i].FastForward`).
func toEngines(mocks []*MockClient) []Engine {
	out := make([]Engine, len(mocks))
	for i, m := range mocks {
		out[i] = m
	}
	return out
}

// TestDay30_CrashedLockHolder_AutoExpiresAndUnblocksRestartedWorker verifies Lab L2:
// when a settlement worker crashes while holding a lock (never calling Release),
// the cluster preserves exclusivity during the TTL lease, then automatically unblocks
// once Redis TTL elapses without manual intervention.
func TestDay30_CrashedLockHolder_AutoExpiresAndUnblocksRestartedWorker(t *testing.T) {
	ctx := context.Background()
	nodes := shared5NodeCluster()
	engines := toEngines(nodes)

	const ttl = 2 * time.Second
	const resource = "account:acc_crash_recovery:mutex"

	// Worker Pod #1 boots up and acquires exclusive ownership across all 5 Redis masters.
	worker1Redlock, err := NewRedlock(engines,
		WithRedlockTTL(ttl),
		WithRedlockRetry(0, 0, 0), // Fail fast when contending so test stays deterministic
	)
	if err != nil {
		t.Fatalf("Worker 1 Redlock init failed: %v", err)
	}

	lock1, err := worker1Redlock.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Worker 1 Acquire failed: %v", err)
	}
	token1 := lock1.Token()
	fence1 := lock1.FencingToken()

	// SIMULATE SUDDEN PROCESS CRASH (SIGKILL):
	// Worker 1 vanishes from RAM without ever calling `lock1.Release(ctx)`!
	// Advance clock slightly (500ms < 2000ms TTL): Worker 2 restarts cleanly while lease is STILL ACTIVE.
	for _, n := range nodes {
		n.FastForward(500 * time.Millisecond)
	}

	worker2Redlock, err := NewRedlock(engines,
		WithRedlockTTL(ttl),
		WithRedlockRetry(0, 0, 0),
	)
	if err != nil {
		t.Fatalf("Worker 2 Redlock init failed: %v", err)
	}

	// Step A: Inspecting Redis confirms Worker 1's lock SURVIVED Worker 2 restarting!
	insp := worker2Redlock.InspectLease(ctx, resource)
	if !insp.IsQuorumHeld || insp.ActiveTokens[token1] != 5 {
		t.Fatalf("Expected Worker 1 lease intact across 5 nodes after crash; got %+v", insp)
	}

	// Step B: While TTL remains valid (<2s), restarted Worker 2 MUST be refused (safety!).
	if _, err := worker2Redlock.Acquire(ctx, resource); !errors.Is(err, ErrLockAcquisitionFailed) {
		t.Fatalf("Expected restarted Worker 2 blocked during active lease; got err=%v", err)
	}

	// Step C: Advance Redis virtual clocks past remaining TTL (+2s > 2s total TTL).
	// Redis auto-evicts the crashed holder's orphaned lease cleanly!
	for _, n := range nodes {
		n.FastForward(2 * time.Second)
	}

	lock2, err := worker2Redlock.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Expected restarted Worker 2 to recover expired crashed lock, got: %v", err)
	}
	defer func() { _ = lock2.Release(ctx) }()

	if lock2.Token() == token1 {
		t.Fatalf("New lock reused old owner token %q!", token1)
	}
	if lock2.FencingToken() <= fence1 {
		t.Fatalf("Expected monotonic fencing token F2 (%d) > crashed F1 (%d)", lock2.FencingToken(), fence1)
	}
}

// TestDay30_ExpiredLock_ZombieCompareAndDeleteNeverDeletesNewOwnersLease proves Lua
// `CompareAndDelete` safety when a frozen zombie worker resumes post-expiry and blindly calls Release().
func TestDay30_ExpiredLock_ZombieCompareAndDeleteNeverDeletesNewOwnersLease(t *testing.T) {
	ctx := context.Background()
	nodes := shared5NodeCluster()
	engines := toEngines(nodes)

	r, err := NewRedlock(engines,
		WithRedlockTTL(1*time.Second),
		WithRedlockRetry(0, 0, 0),
	)
	if err != nil {
		t.Fatalf("Redlock init failed: %v", err)
	}

	const resource = "account:acc_zombie_release:mutex"
	zombieLock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Zombie acquire failed: %v", err)
	}

	// Simulate Worker 1 stalling in a Stop-the-World GC pause longer than 1s TTL:
	for _, n := range nodes {
		n.FastForward(2 * time.Second)
	}

	// Worker 2 legally acquires the newly freed lock with a brand new cryptographic token.
	healthyLock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Healthy worker acquire failed post-expiry: %v", err)
	}
	defer func() { _ = healthyLock.Release(ctx) }()

	// Zombie Worker 1 wakes up from its GC pause and calls Release()!
	// Because each node checks `IF value == expectedToken THEN DEL`, Worker 2's lease MUST survive!
	_ = zombieLock.Release(ctx)

	insp := r.InspectLease(ctx, resource)
	if !insp.IsQuorumHeld || insp.ActiveTokens[healthyLock.Token()] != 5 {
		t.Fatalf("CRITICAL BUG: Zombie worker deleted healthy owner's lock! Inspection=%+v", insp)
	}
}

// TestDay30_QuorumFencingMonotonicityAcrossInstanceRestarts proves that even when settlement worker
// processes restart multiple times back-to-back inside the same millisecond, quorum-backed Redis
// fencing tokens stay strictly increasing (`F4 > F3 > F2 > F1`).
func TestDay30_QuorumFencingMonotonicityAcrossInstanceRestarts(t *testing.T) {
	ctx := context.Background()
	nodes := shared5NodeCluster()
	engines := toEngines(nodes)

	const resource = "account:acc_restart_fence:mutex"
	var prevToken int64

	// Simulate 4 complete worker process restarts creating fresh Redlock objects (zero shared RAM).
	for restart := 1; restart <= 4; restart++ {
		freshRedlock, err := NewRedlock(engines, WithRedlockTTL(2*time.Second))
		if err != nil {
			t.Fatalf("Restart %d Redlock init failed: %v", restart, err)
		}

		lock, err := freshRedlock.Acquire(ctx, resource)
		if err != nil {
			t.Fatalf("Restart %d Acquire failed: %v", restart, err)
		}
		currToken := lock.FencingToken()
		if currToken <= prevToken {
			t.Fatalf("Fencing regression across restart #%d: current=%d <= previous=%d", restart, currToken, prevToken)
		}
		prevToken = currToken
		_ = lock.Release(ctx)
	}
}

// TestDay30_WatchdogContextRevocation_OnQuorumLoss proves that when a long settlement runs under
// `WithLockAutoRenew`, losing majority Redis nodes mid-flight immediately revokes `opCtx` (`ErrLockLeaseLost`)
// instead of allowing stale unsynchronized execution to finish blindly.
func TestDay30_WatchdogContextRevocation_OnQuorumLoss(t *testing.T) {
	ctx := context.Background()
	nodes := shared5NodeCluster()
	engines := toEngines(nodes)

	r, err := NewRedlock(engines,
		WithRedlockTTL(90*time.Millisecond), // Short TTL -> watchdog ticks every ~30ms
		WithRedlockNodeTimeout(15*time.Millisecond),
		WithRedlockRetry(0, 0, 0),
	)
	if err != nil {
		t.Fatalf("Redlock init failed: %v", err)
	}

	var abortedCleanly atomic.Bool
	err = r.WithLockAutoRenew(ctx, "account:acc_watchdog_revoke:mutex", 90*time.Millisecond, func(opCtx context.Context, lock *Lock) error {
		// Kill 3 of 5 Redis masters mid-work (only 2/5 survive < quorum 3):
		_ = nodes[2].Close()
		_ = nodes[3].Close()
		_ = nodes[4].Close()

		// Wait cleanly for watchdog heartbeat failure to cancel `opCtx`:
		select {
		case <-opCtx.Done():
			abortedCleanly.Store(true)
			return context.Cause(opCtx)
		case <-time.After(1 * time.Second):
			return errors.New("timed out waiting for watchdog revocation")
		}
	})

	if !abortedCleanly.Load() {
		t.Fatal("Expected settlement operation context to be canceled when Redlock quorum dropped")
	}
	if !errors.Is(err, ErrLockLeaseLost) {
		t.Fatalf("Expected ErrLockLeaseLost after quorum loss, got: %v", err)
	}
}

// TestDay30_LockSurvivesRedisNodeRestart_QuorumIntact proves that crashing up to `F = 2` Redis nodes
// out of `5` keeps an active account lock strictly intact (`3/5 >= quorum`), preserving both mutual
// exclusion and lease visibility for any restarted sibling worker!
func TestDay30_LockSurvivesRedisNodeRestart_QuorumIntact(t *testing.T) {
	ctx := context.Background()
	nodes := shared5NodeCluster()
	engines := toEngines(nodes)

	r, err := NewRedlock(engines, WithRedlockTTL(3*time.Second), WithRedlockRetry(0, 0, 0))
	if err != nil {
		t.Fatalf("Redlock init failed: %v", err)
	}

	const resource = "account:acc_node_survival:mutex"
	lock, err := r.Acquire(ctx, resource)
	if err != nil {
		t.Fatalf("Acquire failed: %v", err)
	}
	defer func() { _ = lock.Release(ctx) }()

	// Knock 2 of 5 Redis masters offline cleanly (simulating container restarts / pod evictions).
	_ = nodes[3].Close()
	_ = nodes[4].Close()

	// Fresh restarted Redlock observer queries remaining nodes: quorum 3/5 STILL holds the lock!
	restartedObserver, err := NewRedlock(engines, WithRedlockTTL(3*time.Second), WithRedlockRetry(0, 0, 0))
	if err != nil {
		t.Fatalf("Restarted observer init failed: %v", err)
	}
	insp := restartedObserver.InspectLease(ctx, resource)
	if !insp.IsQuorumHeld || insp.HealthyNodes != 3 {
		t.Fatalf("Expected 3/5 surviving quorum lease intact; got %+v", insp)
	}

	// Rival worker attempting acquisition against the remaining 3/5 nodes MUST be blocked!
	if _, err := restartedObserver.Acquire(ctx, resource); !errors.Is(err, ErrLockAcquisitionFailed) {
		t.Fatalf("Expected rival worker blocked while 3/5 quorum holds lease; got %v", err)
	}
}
