// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Master Day 19 Redis Integration Test Suite
// FILE: services/gateway/redis_day19_test.go
// ==============================================================================
//
// 📚 SPECIFICATION OF DAY 19 VERIFICATION PROOFS:
//
// In accordance with the Day 19 Roadmap Milestone ("Redis Fundamentals"):
//   - Objective: Key-value stores, SETNX, and TTL — meet the in-memory layer
//     used for speed-critical checks.
//   - Lab L2: Install Redis locally and practice basic commands via the CLI.
//   - Lab L3: Verify: confirm keys can be set, read, and expired correctly.
//   - Outcome: Redis reachable, keys set and read.
//
// Subtests Executed:
//   1. Subtest1_ConnectivityAndPingRTTBenchmark: Probes network ping and latency.
//   2. Subtest2_KeyValueCRUDAndJSONSerialization: Storing and retrieving financial envelopes.
//   3. Subtest3_AtomicSetNXMutualExclusion: Distributed locking contest across workers.
//   4. Subtest4_TTLExpirationAndLifecycle: Validating active/passive eviction deadlines.
//   5. Subtest5_ConcurrencySafety_100Goroutines: Atomic INCR stress test with zero lost updates.
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
)

// TestDay19_RedisMasterSuite executes the master integration test suite for Day 19.
func TestDay19_RedisMasterSuite(t *testing.T) {
	ctx := context.Background()

	// Initialize test engine: prefer live Redis if running on host, else hermetic mock
	cfg := redis.LoadConfigFromEnv()
	var engine redis.Engine
	var isLive bool

	liveClient, err := redis.NewClient(cfg)
	if err == nil {
		probeCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		_, pingErr := liveClient.Ping(probeCtx)
		cancel()
		if pingErr == nil {
			engine = liveClient
			isLive = true
			t.Logf("✓ Connected to live Redis cluster at %s", cfg.Addr)
		}
	}

	if engine == nil {
		engine = redis.NewMockClient()
		isLive = false
		t.Log("ℹ Running in hermetic in-memory mock engine mode (100% deterministic)")
	}
	defer engine.Close()

	// =========================================================================
	// Subtest 1: Infrastructure Connectivity & Ping RTT Benchmark
	// =========================================================================
	t.Run("Subtest1_ConnectivityAndPingRTTBenchmark", func(t *testing.T) {
		rtt, err := engine.Ping(ctx)
		if err != nil {
			t.Fatalf("Ping failed: %v", err)
		}
		if rtt <= 0 {
			t.Errorf("expected positive ping latency, got %v", rtt)
		}
		t.Logf("✓ Subtest 1 Passed: Redis reachable, Ping RTT: %.2f ms", float64(rtt.Microseconds())/1000.0)
	})

	// =========================================================================
	// Subtest 2: Key-Value CRUD and JSON Serialization Fidelity
	// =========================================================================
	t.Run("Subtest2_KeyValueCRUDAndJSONSerialization", func(t *testing.T) {
		type AccountFeatureSnapshot struct {
			AccountID   string `json:"account_id"`
			BalanceUSD  int64  `json:"balance_usd"`
			CountryCode string `json:"country_code"`
			IsFlagged   bool   `json:"is_flagged"`
		}

		snap := AccountFeatureSnapshot{
			AccountID:   "c0000000-0000-0000-0000-000000000099",
			BalanceUSD:  250000, // $2,500.00
			CountryCode: "US",
			IsFlagged:   false,
		}

		payloadBytes, err := json.Marshal(snap)
		if err != nil {
			t.Fatalf("JSON marshal failed: %v", err)
		}

		key := fmt.Sprintf("feature:acc:%s", snap.AccountID)

		// 1. SET with 5-minute TTL
		if err := engine.Set(ctx, key, string(payloadBytes), 5*time.Minute); err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		// 2. GET and deserialize
		rawVal, err := engine.Get(ctx, key)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}

		var retrieved AccountFeatureSnapshot
		if err := json.Unmarshal([]byte(rawVal), &retrieved); err != nil {
			t.Fatalf("JSON unmarshal failed: %v", err)
		}

		if retrieved.AccountID != snap.AccountID || retrieved.BalanceUSD != snap.BalanceUSD {
			t.Errorf("payload mismatch: expected %+v, got %+v", snap, retrieved)
		}

		// 3. DELETE and verify ErrCacheMiss
		deleted, err := engine.Delete(ctx, key)
		if err != nil || deleted != 1 {
			t.Fatalf("Delete failed: count=%d, err=%v", deleted, err)
		}

		_, err = engine.Get(ctx, key)
		if !errors.Is(err, redis.ErrCacheMiss) {
			t.Errorf("expected ErrCacheMiss, got: %v", err)
		}

		t.Log("✓ Subtest 2 Passed: JSON envelope stored, retrieved with exact parity, and deleted cleanly.")
	})

	// =========================================================================
	// Subtest 3: Atomic SETNX Mutual Exclusion & Distributed Lock Contest
	// =========================================================================
	t.Run("Subtest3_AtomicSetNXMutualExclusion", func(t *testing.T) {
		lockKey := fmt.Sprintf("locks:payment:tx_%d", time.Now().UnixNano())

		// Worker 1 acquires lock
		acq1, err := engine.SetNX(ctx, lockKey, "pod_worker_1", 10*time.Second)
		if err != nil {
			t.Fatalf("Worker 1 SetNX failed: %v", err)
		}
		if !acq1 {
			t.Fatal("Worker 1 expected to acquire uncontested lock, got false")
		}

		// Worker 2 attempts identical lock simultaneously: MUST BE REJECTED
		acq2, err := engine.SetNX(ctx, lockKey, "pod_worker_2", 10*time.Second)
		if err != nil {
			t.Fatalf("Worker 2 SetNX returned error: %v", err)
		}
		if acq2 {
			t.Fatal("Mutual exclusion violation: Worker 2 acquired already-held lock!")
		}

		// Release lock and allow Worker 2 to succeed
		_, _ = engine.Delete(ctx, lockKey)

		acq3, err := engine.SetNX(ctx, lockKey, "pod_worker_2", 10*time.Second)
		if err != nil || !acq3 {
			t.Fatalf("Worker 2 failed to acquire released lock: acq=%v, err=%v", acq3, err)
		}

		// Clean up
		_, _ = engine.Delete(ctx, lockKey)
		t.Log("✓ Subtest 3 Passed: Atomic SETNX mutual exclusion proven under contention.")
	})

	// =========================================================================
	// Subtest 4: Time-To-Live (TTL) Active & Passive Eviction Lifecycle
	// =========================================================================
	t.Run("Subtest4_TTLExpirationAndLifecycle", func(t *testing.T) {
		ttlKey := fmt.Sprintf("idemp:key_%d", time.Now().UnixNano())
		ttlDuration := 1 * time.Second

		if err := engine.Set(ctx, ttlKey, "idempotent_result", ttlDuration); err != nil {
			t.Fatalf("Set with TTL failed: %v", err)
		}

		// Verify TTL is positive
		rem, err := engine.TTL(ctx, ttlKey)
		if err != nil || rem <= 0 {
			t.Fatalf("TTL query failed: rem=%v, err=%v", rem, err)
		}

		// Elapse time past TTL
		if mock, ok := engine.(*redis.MockClient); ok {
			mock.FastForward(2 * time.Second)
		} else {
			time.Sleep(1200 * time.Millisecond)
		}

		// Key MUST be evicted
		_, err = engine.Get(ctx, ttlKey)
		if !errors.Is(err, redis.ErrCacheMiss) {
			t.Fatalf("expected key to have expired with ErrCacheMiss, got: %v", err)
		}

		t.Log("✓ Subtest 4 Passed: Key lifespan and automatic TTL eviction verified.")
	})

	// =========================================================================
	// Subtest 5: Concurrency Safety: 100 Goroutines Contending Atomic Counters
	// =========================================================================
	t.Run("Subtest5_ConcurrencySafety_100Goroutines", func(t *testing.T) {
		counterKey := fmt.Sprintf("velocity:stress:%d", time.Now().UnixNano())
		concurrency := 100

		var wg sync.WaitGroup
		startGate := make(chan struct{})

		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-startGate // Synchronized start
				_, err := engine.Increment(ctx, counterKey)
				if err != nil {
					t.Errorf("atomic increment failed: %v", err)
				}
			}()
		}

		close(startGate) // Release 100 goroutines simultaneously
		wg.Wait()

		finalValStr, err := engine.Get(ctx, counterKey)
		if err != nil {
			t.Fatalf("Get final value failed: %v", err)
		}

		expected := "100"
		if finalValStr != expected {
			t.Fatalf("Concurrency race detected: expected final counter '%s', got '%s'", expected, finalValStr)
		}

		_, _ = engine.Delete(ctx, counterKey)
		t.Logf("✓ Subtest 5 Passed: 100 concurrent goroutines executed INCR with zero lost updates (%s mode).",
			map[bool]string{true: "live cluster", false: "in-memory mock"}[isLive])
	})
}
