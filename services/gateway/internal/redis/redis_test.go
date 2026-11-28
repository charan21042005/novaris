// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Redis Engine Unit Test Suite (Day 19)
// FILE: services/gateway/internal/redis/redis_test.go
// ==============================================================================
//
// 📚 TEST SUITE SPECIFICATION & COVERAGE OBJECTIVES:
//
// 1. Configuration Resilience:
//    Verifies environment variable parsing, default parameter fallbacks, and
//    boundary validation (e.g. invalid DB index or empty host).
//
// 2. Fundamental Key-Value CRUD:
//    Validates SET, GET, and DELETE with exact string and byte equality.
//
// 3. Sentinel Error Integrity:
//    Proves that non-existent keys return ErrCacheMiss, distinguishing genuine
//    cache misses from unexpected network failures.
//
// 4. Atomic SETNX Mutual Exclusion (Day 19 Core Lab):
//    Proves that when two concurrent workers contest for an identical key,
//    exactly ONE worker acquires the lease (returns true), while the second
//    worker is rejected (returns false).
//
// 5. Deterministic TTL Expiration (Day 19 Core Lab):
//    Utilizes virtual clock FastForward() to mathematically prove that a key
//    persists during its active TTL window and automatically evicts once its
//    deadline has elapsed.
//
// 6. High-Concurrency Race Condition Safety:
//    Launches 50 parallel goroutines performing atomic Increment operations
//    to verify zero data races and exact final counter values ($N = 50$).
// ==============================================================================

package redis

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// TestConfig_DefaultsAndValidation verifies default parameter integrity.
func TestConfig_DefaultsAndValidation(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Addr != "localhost:6379" {
		t.Errorf("expected default Addr 'localhost:6379', got '%s'", cfg.Addr)
	}
	if cfg.DB != 0 {
		t.Errorf("expected default DB 0, got %d", cfg.DB)
	}
	if cfg.PoolSize != 100 {
		t.Errorf("expected default PoolSize 100, got %d", cfg.PoolSize)
	}
	if cfg.KeyPrefix != "novaris:" {
		t.Errorf("expected default KeyPrefix 'novaris:', got '%s'", cfg.KeyPrefix)
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultConfig() should pass validation, got: %v", err)
	}

	// Test invalid cases
	badCfg := cfg
	badCfg.Addr = ""
	if err := badCfg.Validate(); err == nil {
		t.Error("expected error on empty Addr, got nil")
	}

	badCfg = cfg
	badCfg.DB = 16
	if err := badCfg.Validate(); err == nil {
		t.Error("expected error on DB > 15, got nil")
	}

	badCfg = cfg
	badCfg.PoolSize = 0
	if err := badCfg.Validate(); err == nil {
		t.Error("expected error on PoolSize <= 0, got nil")
	}
}

// TestMockClient_BasicCRUD verifies fundamental Set, Get, and Delete operations.
func TestMockClient_BasicCRUD(t *testing.T) {
	ctx := context.Background()
	client := NewMockClient()
	defer client.Close()

	// 1. Verify Ping
	rtt, err := client.Ping(ctx)
	if err != nil {
		t.Fatalf("Ping failed: %v", err)
	}
	if rtt <= 0 {
		t.Errorf("expected positive ping latency, got %v", rtt)
	}

	// 2. Set key
	err = client.Set(ctx, "account:user_123:balance", "50000", 10*time.Minute)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// 3. Get key
	val, err := client.Get(ctx, "account:user_123:balance")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "50000" {
		t.Errorf("expected value '50000', got '%s'", val)
	}

	// 4. GetBytes key
	bytes, err := client.GetBytes(ctx, "account:user_123:balance")
	if err != nil {
		t.Fatalf("GetBytes failed: %v", err)
	}
	if string(bytes) != "50000" {
		t.Errorf("expected bytes '50000', got '%s'", string(bytes))
	}

	// 5. Exists check
	count, err := client.Exists(ctx, "account:user_123:balance", "non_existent_key")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if count != 1 {
		t.Errorf("expected exists count 1, got %d", count)
	}

	// 6. Delete key
	delCount, err := client.Delete(ctx, "account:user_123:balance")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if delCount != 1 {
		t.Errorf("expected deleted count 1, got %d", delCount)
	}

	// 7. Verify Cache Miss after delete
	_, err = client.Get(ctx, "account:user_123:balance")
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("expected ErrCacheMiss, got: %v", err)
	}
}

// TestMockClient_SetNX_MutualExclusion proves atomic distributed lock acquisition.
func TestMockClient_SetNX_MutualExclusion(t *testing.T) {
	ctx := context.Background()
	client := NewMockClient()
	defer client.Close()

	lockKey := "locks:payment:tx_9988"

	// Client 1 attempts to acquire lock: MUST SUCCEED (returns true)
	acquired1, err := client.SetNX(ctx, lockKey, "worker_pod_alpha", 5*time.Second)
	if err != nil {
		t.Fatalf("SetNX client 1 failed: %v", err)
	}
	if !acquired1 {
		t.Fatal("Client 1 expected to acquire lock, got false")
	}

	// Client 2 attempts to acquire the EXACT same key simultaneously: MUST FAIL (returns false)
	acquired2, err := client.SetNX(ctx, lockKey, "worker_pod_beta", 5*time.Second)
	if err != nil {
		t.Fatalf("SetNX client 2 failed: %v", err)
	}
	if acquired2 {
		t.Fatal("Client 2 unexpectedly acquired an already-held lock!")
	}

	// Verify the lock value still belongs to Client 1
	owner, err := client.Get(ctx, lockKey)
	if err != nil {
		t.Fatalf("Get lock owner failed: %v", err)
	}
	if owner != "worker_pod_alpha" {
		t.Errorf("expected lock owner 'worker_pod_alpha', got '%s'", owner)
	}

	// Release lock
	_, _ = client.Delete(ctx, lockKey)

	// Client 2 re-attempts after release: MUST NOW SUCCEED
	acquired3, err := client.SetNX(ctx, lockKey, "worker_pod_beta", 5*time.Second)
	if err != nil {
		t.Fatalf("SetNX client 2 retry failed: %v", err)
	}
	if !acquired3 {
		t.Fatal("Client 2 expected to acquire released lock, got false")
	}
}

// TestMockClient_TTL_Expiration proves key lifespan and automatic eviction via virtual clock.
func TestMockClient_TTL_Expiration(t *testing.T) {
	ctx := context.Background()
	client := NewMockClient()
	defer client.Close()

	key := "session:token:jwt_xyz"
	ttlDuration := 30 * time.Second

	// Set key with 30-second TTL
	err := client.Set(ctx, key, "active_session", ttlDuration)
	if err != nil {
		t.Fatalf("Set with TTL failed: %v", err)
	}

	// Verify TTL is reported accurately
	remaining, err := client.TTL(ctx, key)
	if err != nil {
		t.Fatalf("TTL failed: %v", err)
	}
	if remaining <= 0 || remaining > ttlDuration {
		t.Errorf("expected remaining TTL between 0 and 30s, got %v", remaining)
	}

	// Fast forward virtual clock by 15 seconds: key must still exist!
	client.FastForward(15 * time.Second)

	val, err := client.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get after 15s failed: %v", err)
	}
	if val != "active_session" {
		t.Errorf("expected 'active_session', got '%s'", val)
	}

	// Fast forward virtual clock by another 16 seconds (total 31s elapsed): key MUST EXPIRE!
	client.FastForward(16 * time.Second)

	_, err = client.Get(ctx, key)
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("expected key to have expired with ErrCacheMiss, got: %v", err)
	}

	// TTL query on expired key must return ErrCacheMiss
	_, err = client.TTL(ctx, key)
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("expected TTL on expired key to return ErrCacheMiss, got: %v", err)
	}
}

// TestMockClient_AtomicIncrement verifies thread-safe counters.
func TestMockClient_AtomicIncrement(t *testing.T) {
	ctx := context.Background()
	client := NewMockClient()
	defer client.Close()

	counterKey := "velocity:acc_alpha:tx_count"

	// 1. Initial increment on non-existent key: returns 1
	n1, err := client.Increment(ctx, counterKey)
	if err != nil {
		t.Fatalf("Increment failed: %v", err)
	}
	if n1 != 1 {
		t.Errorf("expected initial increment 1, got %d", n1)
	}

	// 2. Second increment: returns 2
	n2, err := client.Increment(ctx, counterKey)
	if err != nil {
		t.Fatalf("Increment 2 failed: %v", err)
	}
	if n2 != 2 {
		t.Errorf("expected second increment 2, got %d", n2)
	}

	// 3. IncrementBy 10: returns 12
	n3, err := client.IncrementBy(ctx, counterKey, 10)
	if err != nil {
		t.Fatalf("IncrementBy failed: %v", err)
	}
	if n3 != 12 {
		t.Errorf("expected IncrementBy result 12, got %d", n3)
	}
}

// TestMockClient_ConcurrencyRace50Goroutines stress-tests atomic locks across 50 goroutines.
func TestMockClient_ConcurrencyRace50Goroutines(t *testing.T) {
	ctx := context.Background()
	client := NewMockClient()
	defer client.Close()

	concurrency := 50
	counterKey := "concurrency:stress:counter"

	var wg sync.WaitGroup
	startBarrier := make(chan struct{})

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-startBarrier // Nanosecond start synchronization
			_, err := client.Increment(ctx, counterKey)
			if err != nil {
				t.Errorf("concurrent increment failed: %v", err)
			}
		}()
	}

	// Trigger all 50 goroutines simultaneously
	close(startBarrier)
	wg.Wait()

	// Verify exact final value equals 50 (Zero lost updates!)
	finalValStr, err := client.Get(ctx, counterKey)
	if err != nil {
		t.Fatalf("Get final value failed: %v", err)
	}
	if finalValStr != "50" {
		t.Fatalf("race condition detected: expected counter '50', got '%s'", finalValStr)
	}
}
