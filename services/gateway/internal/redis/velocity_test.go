// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Velocity Tracker Unit Tests (Day 20)
// FILE: services/gateway/internal/redis/velocity_test.go
// ==============================================================================

package redis

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// TestVelocityTracker_RecordAndQuery verifies basic write-through recording and metric calculation.
func TestVelocityTracker_RecordAndQuery(t *testing.T) {
	ctx := context.Background()
	mock := NewMockClient()
	defer mock.Close()

	tracker := NewVelocityTracker(mock, 5*time.Minute)
	accountID := "acc_test_001"

	// 1. Initial velocity should be 0
	snap, err := tracker.GetVelocity(ctx, accountID, 5*time.Minute)
	if err != nil {
		t.Fatalf("GetVelocity failed: %v", err)
	}
	if snap.Count != 0 || snap.TotalAmountCents != 0 {
		t.Errorf("expected 0 count/total, got count=%d total=%d", snap.Count, snap.TotalAmountCents)
	}

	// 2. Record Transaction 1: $100.00 (10000 cents)
	snap1, err := tracker.RecordTransaction(ctx, accountID, "pay_001", 10000, 5*time.Minute)
	if err != nil {
		t.Fatalf("RecordTransaction 1 failed: %v", err)
	}
	if snap1.Count != 1 || snap1.TotalAmountCents != 10000 {
		t.Errorf("expected count=1 total=10000, got count=%d total=%d", snap1.Count, snap1.TotalAmountCents)
	}

	// 3. Record Transaction 2: $250.00 (25000 cents)
	snap2, err := tracker.RecordTransaction(ctx, accountID, "pay_002", 25000, 5*time.Minute)
	if err != nil {
		t.Fatalf("RecordTransaction 2 failed: %v", err)
	}
	if snap2.Count != 2 || snap2.TotalAmountCents != 35000 {
		t.Errorf("expected count=2 total=35000, got count=%d total=%d", snap2.Count, snap2.TotalAmountCents)
	}
	if snap2.AverageAmountCents != 17500 {
		t.Errorf("expected average=17500, got %d", snap2.AverageAmountCents)
	}
	if snap2.MaxAmountCents != 25000 {
		t.Errorf("expected max=25000, got %d", snap2.MaxAmountCents)
	}
}

// TestVelocityTracker_SlidingWindowEviction verifies that events older than 5 minutes
// are cleanly evicted from the rolling window using virtual clock fast-forwarding.
func TestVelocityTracker_SlidingWindowEviction(t *testing.T) {
	ctx := context.Background()
	mock := NewMockClient()
	defer mock.Close()

	tracker := NewVelocityTracker(mock, 5*time.Minute)
	accountID := "acc_test_eviction"

	// 1. Record 2 transactions at T=0
	_, err := tracker.RecordTransaction(ctx, accountID, "pay_old_1", 5000, 5*time.Minute)
	if err != nil {
		t.Fatalf("Record old 1 failed: %v", err)
	}
	_, err = tracker.RecordTransaction(ctx, accountID, "pay_old_2", 7000, 5*time.Minute)
	if err != nil {
		t.Fatalf("Record old 2 failed: %v", err)
	}

	// Verify count is 2
	snap, err := tracker.GetVelocity(ctx, accountID, 5*time.Minute)
	if err != nil {
		t.Fatalf("GetVelocity failed: %v", err)
	}
	if snap.Count != 2 || snap.TotalAmountCents != 12000 {
		t.Fatalf("expected count=2 total=12000 at T=0, got count=%d total=%d", snap.Count, snap.TotalAmountCents)
	}

	// 2. Advance the virtual clock by 6 minutes (past the 5-minute sliding boundary!)
	mock.FastForward(6 * time.Minute)

	// 3. Record a new transaction at T=+6m
	snapNew, err := tracker.RecordTransaction(ctx, accountID, "pay_new_3", 15000, 5*time.Minute)
	if err != nil {
		t.Fatalf("Record new 3 failed: %v", err)
	}

	// The two old transactions must have been pruned! Only the new transaction should remain!
	if snapNew.Count != 1 {
		t.Errorf("expected count=1 after eviction, got count=%d", snapNew.Count)
	}
	if snapNew.TotalAmountCents != 15000 {
		t.Errorf("expected total=15000 after eviction, got total=%d", snapNew.TotalAmountCents)
	}
}

// TestVelocityTracker_SpikeThreshold verifies that IsVelocitySpike activates when
// transaction volume reaches the configured security threshold.
func TestVelocityTracker_SpikeThreshold(t *testing.T) {
	ctx := context.Background()
	mock := NewMockClient()
	defer mock.Close()

	tracker := NewVelocityTracker(mock, 5*time.Minute)
	tracker.SetSpikeThreshold(5) // Low threshold for test
	accountID := "acc_test_spike"

	// Record 4 transactions (below threshold 5)
	for i := 1; i <= 4; i++ {
		snap, err := tracker.RecordTransaction(ctx, accountID, fmt.Sprintf("pay_%d", i), 1000, 5*time.Minute)
		if err != nil {
			t.Fatalf("Record %d failed: %v", i, err)
		}
		if snap.IsVelocitySpike {
			t.Errorf("transaction %d should not have triggered spike flag", i)
		}
	}

	// 5th transaction reaches threshold 5 -> IsVelocitySpike must be true
	snap5, err := tracker.RecordTransaction(ctx, accountID, "pay_5", 1000, 5*time.Minute)
	if err != nil {
		t.Fatalf("Record 5 failed: %v", err)
	}
	if !snap5.IsVelocitySpike {
		t.Errorf("expected IsVelocitySpike=true on 5th transaction")
	}
}

// TestVelocityTracker_MultiAccountIsolation proves strict tenant boundary separation.
func TestVelocityTracker_MultiAccountIsolation(t *testing.T) {
	ctx := context.Background()
	mock := NewMockClient()
	defer mock.Close()

	tracker := NewVelocityTracker(mock, 5*time.Minute)
	accountA := "acc_alpha"
	accountB := "acc_bravo"

	// Record 5 transactions for Account A
	for i := 1; i <= 5; i++ {
		_, err := tracker.RecordTransaction(ctx, accountA, fmt.Sprintf("pay_a_%d", i), 2000, 5*time.Minute)
		if err != nil {
			t.Fatalf("Record A %d failed: %v", i, err)
		}
	}

	// Record 2 transactions for Account B
	for i := 1; i <= 2; i++ {
		_, err := tracker.RecordTransaction(ctx, accountB, fmt.Sprintf("pay_b_%d", i), 5000, 5*time.Minute)
		if err != nil {
			t.Fatalf("Record B %d failed: %v", i, err)
		}
	}

	// Verify Account A
	snapA, err := tracker.GetVelocity(ctx, accountA, 5*time.Minute)
	if err != nil {
		t.Fatalf("GetVelocity A failed: %v", err)
	}
	if snapA.Count != 5 || snapA.TotalAmountCents != 10000 {
		t.Errorf("Account A expected count=5 total=10000, got count=%d total=%d", snapA.Count, snapA.TotalAmountCents)
	}

	// Verify Account B
	snapB, err := tracker.GetVelocity(ctx, accountB, 5*time.Minute)
	if err != nil {
		t.Fatalf("GetVelocity B failed: %v", err)
	}
	if snapB.Count != 2 || snapB.TotalAmountCents != 10000 {
		t.Errorf("Account B expected count=2 total=10000, got count=%d total=%d", snapB.Count, snapB.TotalAmountCents)
	}
}

// TestVelocityTracker_ConcurrentWrites50Goroutines stresses the Sorted Set engine
// with 50 concurrent goroutines simultaneously recording payments for the same account.
func TestVelocityTracker_ConcurrentWrites50Goroutines(t *testing.T) {
	ctx := context.Background()
	mock := NewMockClient()
	defer mock.Close()

	tracker := NewVelocityTracker(mock, 5*time.Minute)
	accountID := "acc_concurrent_stress"

	const numWorkers = 50
	var wg sync.WaitGroup
	errCh := make(chan error, numWorkers)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			paymentID := fmt.Sprintf("pay_conc_%d", workerID)
			_, err := tracker.RecordTransaction(ctx, accountID, paymentID, 100, 5*time.Minute)
			if err != nil {
				errCh <- fmt.Errorf("worker %d failed: %w", workerID, err)
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrency error: %v", err)
	}

	// Verify exact count of 50
	snap, err := tracker.GetVelocity(ctx, accountID, 5*time.Minute)
	if err != nil {
		t.Fatalf("GetVelocity failed: %v", err)
	}
	if snap.Count != numWorkers {
		t.Errorf("expected count=%d, got count=%d (lost updates detected!)", numWorkers, snap.Count)
	}
	if snap.TotalAmountCents != numWorkers*100 {
		t.Errorf("expected total=%d, got total=%d", numWorkers*100, snap.TotalAmountCents)
	}
}
