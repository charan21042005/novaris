// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 31: OCC Unit Tests)
// FILE: services/gateway/internal/occ/retry_test.go
// ==============================================================================
//
// 📚 DAY 31 BEGINNER CS TESTS: VERIFYING MVCC CONFLICT RETRIES & ZERO DATA LOSS
//
// Each test isolates one guarantee required by Day 31 (`OCC Refinement`):
//   1. Transient version/MVCC conflicts (`40001`, `40P01`, `ErrOptimisticLockConflict`)
//      automatically retry using fresh snapshots + full-jitter backoff.
//   2. Non-retryable terminal errors (`ErrInsufficientFunds`, `ErrAccountNotFound`) fail
//      fast on Attempt #1 without wasting retry loops.
//   3. 32 concurrent workers hammering the EXACT same account resolve 100% of transfers
//      despite massive version contention, conserving double-entry balance to the cent!
// ==============================================================================

package occ

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestExecuteWithRetry_ResolvesTransientMVCCAndVersionConflicts proves table-driven
// automatic retry across both explicit CAS sentinels and wrapped Postgres SQLSTATE errors.
func TestExecuteWithRetry_ResolvesTransientMVCCAndVersionConflicts(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name        string
		injectedErr error
		failTimes   int
	}{
		{
			name:        "Explicit CAS Version Mismatch (ErrOptimisticLockConflict)",
			injectedErr: ErrOptimisticLockConflict,
			failTimes:   3,
		},
		{
			name:        "PostgreSQL MVCC Serialization Failure (SQLSTATE 40001)",
			injectedErr: errors.New("pq: could not serialize access due to concurrent update (SQLSTATE 40001)"),
			failTimes:   2,
		},
		{
			name:        "PostgreSQL Deadlock Detected (SQLSTATE 40P01)",
			injectedErr: errors.New("ERROR: deadlock detected (SQLSTATE 40P01)"),
			failTimes:   2,
		},
	}

	policy := RetryPolicy{
		MaxAttempts: 6,
		BaseBackoff: 1 * time.Millisecond,
		MaxBackoff:  5 * time.Millisecond,
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			val, metrics, err := ExecuteWithRetry(ctx, policy, nil, func(attempt int) (string, error) {
				n := int(calls.Add(1))
				if n <= tc.failTimes {
					return "", tc.injectedErr
				}
				return "SETTLED", nil
			})
			if err != nil {
				t.Fatalf("Expected conflict resolution, got err=%v", err)
			}
			if val != "SETTLED" {
				t.Fatalf("Unexpected result %q", val)
			}
			if metrics.ConflictsDetected != tc.failTimes || metrics.Attempts != tc.failTimes+1 || !metrics.Succeeded {
				t.Fatalf("Unexpected metrics: %+v", metrics)
			}
		})
	}
}

// TestExecuteWithRetry_DoesNotRetryNonRetryableDomainErrors verifies fail-fast semantics:
// terminal business errors never trigger pointless backoff loops.
func TestExecuteWithRetry_DoesNotRetryNonRetryableDomainErrors(t *testing.T) {
	ctx := context.Background()
	policy := DefaultRetryPolicy()

	terminalErrors := []error{
		ErrInsufficientFunds,
		ErrAccountNotFound,
		ErrInvalidAmount,
		ErrSelfTransferDenied,
		ErrDuplicateTransaction,
		errors.New("pgconn: unique violation on idempotency_key (SQLSTATE 23505)"),
	}

	for _, termErr := range terminalErrors {
		var attempts atomic.Int32
		_, metrics, err := ExecuteWithRetry(ctx, policy, nil, func(attempt int) (int, error) {
			attempts.Add(1)
			return 0, termErr
		})
		if !errors.Is(err, termErr) {
			t.Fatalf("Expected %v, got %v", termErr, err)
		}
		if attempts.Load() != 1 || metrics.ConflictsDetected != 0 {
			t.Fatalf("Expected fail-fast on attempt 1 with 0 conflicts for %v; got attempts=%d metrics=%+v",
				termErr, attempts.Load(), metrics)
		}
	}
}

// TestExecuteWithRetry_ExhaustedReturnsErrMaxRetriesExceeded checks clean budget termination.
func TestExecuteWithRetry_ExhaustedReturnsErrMaxRetriesExceeded(t *testing.T) {
	ctx := context.Background()
	policy := RetryPolicy{
		MaxAttempts: 4,
		BaseBackoff: 1 * time.Millisecond,
		MaxBackoff:  2 * time.Millisecond,
	}

	_, metrics, err := ExecuteWithRetry(ctx, policy, nil, func(attempt int) (int, error) {
		return 0, ErrOptimisticLockConflict
	})
	if !errors.Is(err, ErrMaxRetriesExceeded) {
		t.Fatalf("Expected ErrMaxRetriesExceeded, got %v", err)
	}
	if !metrics.Exhausted || metrics.Attempts != 4 || metrics.ConflictsDetected != 4 {
		t.Fatalf("Expected exhausted metrics after 4 conflicts, got %+v", metrics)
	}
}

// TestVersionedLedgerStore_ConcurrentContention32WorkersZeroDataLoss proves Lab L2 & Lab L3:
// 32 goroutines simultaneously transfer $10.00 between the same two hot accounts while deliberately
// yielding between snapshot read and CAS commit (`preCommitHook`) to force heavy MVCC collisions.
// Every single transfer MUST resolve cleanly via automatic OCC retries with ZERO data loss!
func TestVersionedLedgerStore_ConcurrentContention32WorkersZeroDataLoss(t *testing.T) {
	ctx := context.Background()
	const (
		workers       = 32
		initialPayer  = int64(100000) // $1,000.00
		transferCents = int64(1000)   // $10.00 each -> total $320.00 transferred
	)

	store := NewVersionedLedgerStore(map[string]int64{
		"hot_payer": 100000,
		"hot_payee": 5000,
	})

	// High-contention policy: allow generous retries with sub-ms randomized jitter so all 32 resolve fast.
	policy := RetryPolicy{
		MaxAttempts: 64,
		BaseBackoff: 1 * time.Millisecond,
		MaxBackoff:  15 * time.Millisecond,
	}

	var (
		wg        sync.WaitGroup
		startGate = make(chan struct{})
		succeeded atomic.Int64
		failures  atomic.Int64
	)

	// Spawn all 32 worker goroutines at the identical microsecond barrier (`<-startGate`).
	// Each goroutine invokes `TransferWithAutoRetry` with a `preCommitHook` yielding CPU via `runtime.Gosched()`
	// directly between `SnapshotAccount()` and `TransferOnceOCC()`—guaranteeing heavy version collisions!
	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startGate // Unleash all 32 workers at the same microsecond!

			txID := fmt.Sprintf("tx_occ_32w_%02d", idx)
			_, err := store.TransferWithAutoRetry(ctx, txID, "hot_payer", "hot_payee", transferCents, policy, func(attempt int) {
				// Yield CPU after SnapshotAccount to widen contention collision probability deliberately!
				runtime.Gosched()
			})
			if err != nil {
				failures.Add(1)
				t.Errorf("Worker %d failed unexpectedly: %v", idx, err)
				return
			}
			succeeded.Add(1)
		}(i)
	}

	// Open the starting gate so all 32 workers race simultaneously, then await completion.
	close(startGate)
	wg.Wait()

	if failures.Load() != 0 || succeeded.Load() != workers {
		t.Fatalf("Expected 32/32 transfers resolved without loss; succeeded=%d failures=%d",
			succeeded.Load(), failures.Load())
	}

	payerSnap, _ := store.SnapshotAccount("hot_payer")
	payeeSnap, _ := store.SnapshotAccount("hot_payee")

	wantPayer := initialPayer - int64(workers)*transferCents // 100000 - 32000 = 68000
	wantPayee := int64(5000) + int64(workers)*transferCents  // 5000 + 32000 = 37000
	if payerSnap.BalanceCents != wantPayer || payeeSnap.BalanceCents != wantPayee {
		t.Fatalf("DATA LOSS DETECTED! payer=%d (want %d), payee=%d (want %d)",
			payerSnap.BalanceCents, wantPayer, payeeSnap.BalanceCents, wantPayee)
	}
	if payerSnap.Version != 1+workers || payeeSnap.Version != 1+workers {
		t.Fatalf("Expected version %d on both accounts, got payer=%d payee=%d",
			1+workers, payerSnap.Version, payeeSnap.Version)
	}

	debits, credits := store.AuditDoubleEntryConservation()
	if debits != credits || debits != int64(workers)*transferCents {
		t.Fatalf("Double-entry imbalance: debits=%d credits=%d want=%d", debits, credits, int64(workers)*transferCents)
	}
	t.Logf("✓ Resolved 32/32 transfers cleanly across %d real OCC version collisions (debits==credits==%dc)",
		store.TotalConflictsObserved(), debits)
}

// TestVersionedLedgerStore_InsufficientFundsConservationUnderContention probes an overdraft race:
// 20 concurrent workers each withdraw $25 from a $100 wallet; exact 4 win ($0 left) and 16 reject!
func TestVersionedLedgerStore_InsufficientFundsConservationUnderContention(t *testing.T) {
	ctx := context.Background()
	store := NewVersionedLedgerStore(map[string]int64{
		"wallet_100": 10000, // $100.00
		"merchant":   0,
	})
	policy := RetryPolicy{MaxAttempts: 32, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 10 * time.Millisecond}

	var (
		wg          sync.WaitGroup
		startGate   = make(chan struct{})
		wins        atomic.Int64
		insufficient atomic.Int64
		unexpected  atomic.Int64
	)

	for i := range 20 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startGate
			_, err := store.TransferWithAutoRetry(ctx, fmt.Sprintf("od_%d", idx), "wallet_100", "merchant", 2500, policy, func(_ int) {
				runtime.Gosched()
			})
			switch {
			case err == nil:
				wins.Add(1)
			case errors.Is(err, ErrInsufficientFunds):
				insufficient.Add(1)
			default:
				unexpected.Add(1)
			}
		}(i)
	}

	close(startGate)
	wg.Wait()

	if wins.Load() != 4 || insufficient.Load() != 16 || unexpected.Load() != 0 {
		t.Fatalf("Conservation breach: wins=%d insufficient=%d unexpected=%d",
			wins.Load(), insufficient.Load(), unexpected.Load())
	}
	w, _ := store.SnapshotAccount("wallet_100")
	m, _ := store.SnapshotAccount("merchant")
	if w.BalanceCents != 0 || m.BalanceCents != 10000 {
		t.Fatalf("Unexpected balances: wallet=%d merchant=%d", w.BalanceCents, m.BalanceCents)
	}
}
