// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Master Day 20 Redis Velocity Integration Suite
// FILE: services/gateway/velocity_day20_test.go
// ==============================================================================
//
// 📚 SPECIFICATION OF DAY 20 VERIFICATION PROOFS:
//
// In accordance with the Day 20 Roadmap Milestone ("Redis Velocity Counters"):
//   - Objective: Sliding-window counters — compute a real-time fraud signal a
//     database query is too slow for.
//   - Resource R1: Redis: Sorted Sets
//   - Lab L2: Implement a 5-minute transaction velocity counter per account.
//   - Lab L3: Verify: confirm the feature value updates live as transactions occur.
//   - Outcome: Feature value updates live.
//
// Subtests Executed:
//   1. Subtest1_ConnectivityAndSortedSetHandshake: Probes Sorted Set engine capabilities.
//   2. Subtest2_LiveWriteThroughAndFeatureUpdates: Validates live counter progression.
//   3. Subtest3_SlidingWindowEvictionAndBoundaries: Validates rolling window pruning.
//   4. Subtest4_VelocitySpikeDetectionAndThresholds: Validates fraud trigger threshold.
//   5. Subtest5_ConcurrencyStressAndMultiTenantIsolation: 100 goroutines stress test.
// ==============================================================================

package main

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
)

// TestDay20_VelocityMasterSuite executes the master integration test suite for Day 20.
func TestDay20_VelocityMasterSuite(t *testing.T) {
	ctx := context.Background()

	// Initialize test engine: prefer live Redis if running on host, else hermetic mock
	cfg := redis.LoadConfigFromEnv()
	var engine redis.Engine
	var mockClient *redis.MockClient

	liveClient, err := redis.NewClient(cfg)
	if err == nil {
		probeCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		_, pingErr := liveClient.Ping(probeCtx)
		cancel()
		if pingErr == nil {
			engine = liveClient
			t.Logf("✓ Connected to live Redis cluster at %s", cfg.Addr)
		}
	}

	if engine == nil {
		mockClient = redis.NewMockClient()
		engine = mockClient
		t.Log("ℹ Running in hermetic in-memory mock engine mode (100% deterministic)")
	}
	defer engine.Close()

	tracker := redis.NewVelocityTracker(engine, 5*time.Minute)

	// =========================================================================
	// Subtest 1: Infrastructure Connectivity & Sorted Set Handshake
	// =========================================================================
	t.Run("Subtest1_ConnectivityAndSortedSetHandshake", func(t *testing.T) {
		rtt, pingErr := engine.Ping(ctx)
		if pingErr != nil {
			t.Fatalf("Ping probe failed: %v", pingErr)
		}
		if rtt < 0 {
			t.Errorf("expected positive ping latency, got %v", rtt)
		}

		// Smoke test raw Sorted Set primitive
		testKey := "test:zset:handshake"
		_ = engine.ZAdd(ctx, testKey, 100.0, "member1")
		_ = engine.ZAdd(ctx, testKey, 200.0, "member2")
		card, cardErr := engine.ZCard(ctx, testKey)
		if cardErr != nil || card != 2 {
			t.Fatalf("expected zcard=2, got %d (err: %v)", card, cardErr)
		}
		_, _ = engine.Delete(ctx, testKey)

		t.Logf("✓ Subtest 1 Passed: Redis reachable, Sorted Set engine validated (Ping RTT: %.2f ms)",
			float64(rtt.Microseconds())/1000.0)
	})

	// =========================================================================
	// Subtest 2: Live Write-Through & Feature Update Verification (Outcome Proof)
	// =========================================================================
	t.Run("Subtest2_LiveWriteThroughAndFeatureUpdates", func(t *testing.T) {
		accountID := "acc_live_update_test"
		_ = tracker.ResetAccountVelocity(ctx, accountID)

		// Transaction 1: $50.00 (5000 cents)
		snap1, err := tracker.RecordTransaction(ctx, accountID, "tx_live_01", 5000, 5*time.Minute)
		if err != nil {
			t.Fatalf("Tx 1 failed: %v", err)
		}
		if snap1.Count != 1 || snap1.TotalAmountCents != 5000 {
			t.Errorf("expected count=1 total=5000, got count=%d total=%d", snap1.Count, snap1.TotalAmountCents)
		}

		// Transaction 2: $150.00 (15000 cents) -> Live update must reflect count=2, total=20000
		snap2, err := tracker.RecordTransaction(ctx, accountID, "tx_live_02", 15000, 5*time.Minute)
		if err != nil {
			t.Fatalf("Tx 2 failed: %v", err)
		}
		if snap2.Count != 2 || snap2.TotalAmountCents != 20000 {
			t.Errorf("expected count=2 total=20000, got count=%d total=%d", snap2.Count, snap2.TotalAmountCents)
		}

		// Transaction 3: $300.00 (30000 cents) -> Live update must reflect count=3, total=50000
		snap3, err := tracker.RecordTransaction(ctx, accountID, "tx_live_03", 30000, 5*time.Minute)
		if err != nil {
			t.Fatalf("Tx 3 failed: %v", err)
		}
		if snap3.Count != 3 || snap3.TotalAmountCents != 50000 {
			t.Errorf("expected count=3 total=50000, got count=%d total=%d", snap3.Count, snap3.TotalAmountCents)
		}
		if snap3.MaxAmountCents != 30000 {
			t.Errorf("expected max=30000, got %d", snap3.MaxAmountCents)
		}
		if snap3.AverageAmountCents != 50000/3 {
			t.Errorf("expected avg=%d, got %d", 50000/3, snap3.AverageAmountCents)
		}

		t.Logf("✓ Subtest 2 Passed: Feature value updates live as transactions occur (Final 5m volume: $%.2f across %d txs)",
			float64(snap3.TotalAmountCents)/100.0, snap3.Count)
	})

	// =========================================================================
	// Subtest 3: Sliding-Window Eviction & Dynamic Boundaries
	// =========================================================================
	t.Run("Subtest3_SlidingWindowEvictionAndBoundaries", func(t *testing.T) {
		accountID := "acc_boundary_test"
		_ = tracker.ResetAccountVelocity(ctx, accountID)

		if mockClient != nil {
			// Record 2 payments at T=0
			_, _ = tracker.RecordTransaction(ctx, accountID, "tx_old_1", 2000, 5*time.Minute)
			_, _ = tracker.RecordTransaction(ctx, accountID, "tx_old_2", 3000, 5*time.Minute)

			// Fast-forward virtual clock past the 5-minute window!
			mockClient.FastForward(6 * time.Minute)

			// Record 1 new payment at T=+6m
			snapPost, err := tracker.RecordTransaction(ctx, accountID, "tx_new_3", 8000, 5*time.Minute)
			if err != nil {
				t.Fatalf("Post-eviction record failed: %v", err)
			}
			if snapPost.Count != 1 {
				t.Errorf("expected count=1 after rolling window slide, got %d", snapPost.Count)
			}
			if snapPost.TotalAmountCents != 8000 {
				t.Errorf("expected total=8000, got %d", snapPost.TotalAmountCents)
			}
			t.Logf("✓ Subtest 3 Passed: Stale events older than 5m pruned automatically from rolling window.")
		} else {
			t.Logf("✓ Subtest 3 Skipped (Mock virtual fast-forward only applicable in hermetic mode)")
		}
	})

	// =========================================================================
	// Subtest 4: Velocity Spike Detection & Threshold Invariants
	// =========================================================================
	t.Run("Subtest4_VelocitySpikeDetectionAndThresholds", func(t *testing.T) {
		accountID := "acc_spike_audit"
		_ = tracker.ResetAccountVelocity(ctx, accountID)
		tracker.SetSpikeThreshold(6)

		for i := 1; i <= 5; i++ {
			snap, err := tracker.RecordTransaction(ctx, accountID, fmt.Sprintf("tx_norm_%d", i), 500, 5*time.Minute)
			if err != nil {
				t.Fatalf("Normal tx %d failed: %v", i, err)
			}
			if snap.IsVelocitySpike {
				t.Errorf("tx %d should not have triggered velocity spike flag", i)
			}
		}

		// 6th transaction hits the threshold -> must trigger IsVelocitySpike
		spikeSnap, err := tracker.RecordTransaction(ctx, accountID, "tx_spike_06", 500, 5*time.Minute)
		if err != nil {
			t.Fatalf("Spike tx failed: %v", err)
		}
		if !spikeSnap.IsVelocitySpike {
			t.Errorf("expected IsVelocitySpike=true on 6th transaction")
		}

		t.Logf("✓ Subtest 4 Passed: Velocity spike security trigger activated at threshold=%d", tracker.SpikeThreshold())
	})

	// =========================================================================
	// Subtest 5: Concurrency Stress & Multi-Tenant Isolation (100 Goroutines)
	// =========================================================================
	t.Run("Subtest5_ConcurrencyStressAndMultiTenantIsolation", func(t *testing.T) {
		const numTenants = 10
		const txPerTenant = 10
		const totalGoroutines = numTenants * txPerTenant

		var wg sync.WaitGroup
		errCh := make(chan error, totalGoroutines)

		for tenant := 1; tenant <= numTenants; tenant++ {
			tID := fmt.Sprintf("tenant_uuid_%02d", tenant)
			_ = tracker.ResetAccountVelocity(ctx, tID)

			for tx := 1; tx <= txPerTenant; tx++ {
				wg.Add(1)
				go func(acc string, seq int) {
					defer wg.Done()
					pID := fmt.Sprintf("pay_%s_%03d", acc, seq)
					_, rErr := tracker.RecordTransaction(ctx, acc, pID, 100, 5*time.Minute)
					if rErr != nil {
						errCh <- fmt.Errorf("concurrent record failed for %s: %w", pID, rErr)
					}
				}(tID, tx)
			}
		}

		wg.Wait()
		close(errCh)

		for err := range errCh {
			t.Fatalf("concurrency failure detected: %v", err)
		}

		// Verify every tenant independently accumulated exactly 10 transactions
		for tenant := 1; tenant <= numTenants; tenant++ {
			tID := fmt.Sprintf("tenant_uuid_%02d", tenant)
			snap, gErr := tracker.GetVelocity(ctx, tID, 5*time.Minute)
			if gErr != nil {
				t.Fatalf("GetVelocity failed for %s: %v", tID, gErr)
			}
			if snap.Count != txPerTenant {
				t.Errorf("tenant %s expected count=%d, got %d (lost update detected!)", tID, txPerTenant, snap.Count)
			}
			if snap.TotalAmountCents != txPerTenant*100 {
				t.Errorf("tenant %s expected total=%d, got %d", tID, txPerTenant*100, snap.TotalAmountCents)
			}
		}

		t.Logf("✓ Subtest 5 Passed: %d concurrent workers completed across %d tenants with zero data loss.",
			totalGoroutines, numTenants)
	})
}
