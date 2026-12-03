// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 31: Master OCC Suite)
// FILE: services/gateway/occ_day31_test.go
// ==============================================================================
//
// 📚 DAY 31 MASTER INTEGRATION SUITE ("Conflicts resolved without data loss."):
//
// Combines all three OCC layers across NOVARIS to prove Day 31 Labs L2 & L3 end-to-end:
//   - Subtest 1: `InMemoryOCCStore.UpdateBalanceWithRetry` under 24 competing goroutines
//   - Subtest 2: `occ.VersionedLedgerStore` 40-worker hot-account contention (`0` lost cents)
//   - Subtest 3: SQL `SettleWithOCCRetry` recovering automatically after sqlmock version conflict
//   - Subtest 4: Live `SettlementWorker` recovering seamlessly from injected MVCC `40001` aborts
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// TestDay31_OCCRefinementMasterSuite verifies automatic retry-on-conflict across in-memory stores,
// double-entry MVCC ledgers, SQL transactional queries, and live Kafka settlement workers.
func TestDay31_OCCRefinementMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Refined InMemoryOCCStore.UpdateBalanceWithRetry Under Contention
	// --------------------------------------------------------------------------
	t.Run("Subtest1_InMemoryOCCStore_AutoRetry_24Workers_ZeroLoss", func(t *testing.T) {
		store := NewInMemoryOCCStore()
		const accountID = "acc_day31_gateway_mem"
		store.CreateAccount(accountID, 100000) // $1,000.00

		const workers = 24
		const debitCents = int64(250) // $2.50 each -> $60.00 total debited
		policy := occ.RetryPolicy{MaxAttempts: 48, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 12 * time.Millisecond}

		var (
			wg        sync.WaitGroup
			startGate = make(chan struct{})
			succeeded atomic.Int64
			conflicts atomic.Int64
		)

		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-startGate
				_, stats, err := store.UpdateBalanceWithRetry(ctx, accountID, -debitCents, policy)
				if err != nil {
					t.Errorf("UpdateBalanceWithRetry failed unexpectedly: %v", err)
					return
				}
				succeeded.Add(1)
				conflicts.Add(int64(stats.ConflictsDetected))
			}()
		}

		close(startGate)
		wg.Wait()

		acc, _ := store.GetAccount(accountID)
		wantBal := int64(100000 - (workers * 250))
		if succeeded.Load() != workers || acc.BalanceCents != wantBal || acc.Version != workers {
			t.Fatalf("Conservation failed: succeeded=%d bal=%d (want %d) ver=%d (want %d)",
				succeeded.Load(), acc.BalanceCents, wantBal, acc.Version, workers)
		}
		t.Logf("✓ Subtest 1 PASS: 24/24 goroutines settled cleanly (bal=%dc, version=%d, retries=%d)",
			acc.BalanceCents, acc.Version, conflicts.Load())
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: 40-Worker Shared Hot-Account Double-Entry Contention (Lab L3 Proof)
	// --------------------------------------------------------------------------
	t.Run("Subtest2_VersionedLedgerStore_40Workers_ZeroDoubleEntryDrift", func(t *testing.T) {
		store := occ.NewVersionedLedgerStore(map[string]int64{
			"hot_escrow":   200000, // $2,000.00
			"hot_merchant": 0,
		})
		const workers = 40
		const amount = int64(500) // $5.00 each -> $200.00 settled total
		policy := occ.RetryPolicy{MaxAttempts: 80, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 12 * time.Millisecond}

		var (
			wg        sync.WaitGroup
			startGate = make(chan struct{})
			okCount   atomic.Int64
		)

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-startGate
				_, err := store.TransferWithAutoRetry(ctx, fmt.Sprintf("d31_s2_%02d", idx), "hot_escrow", "hot_merchant", amount, policy, func(_ int) {
					runtime.Gosched()
				})
				if err != nil {
					t.Errorf("Worker %d TransferWithAutoRetry failed: %v", idx, err)
					return
				}
				okCount.Add(1)
			}(i)
		}

		close(startGate)
		wg.Wait()

		debits, credits := store.AuditDoubleEntryConservation()
		escrow, _ := store.SnapshotAccount("hot_escrow")
		merch, _ := store.SnapshotAccount("hot_merchant")
		if okCount.Load() != workers || debits != credits || escrow.BalanceCents != 180000 || merch.BalanceCents != 20000 {
			t.Fatalf("Conservation failed: ok=%d debits=%d credits=%d escrow=%d merch=%d",
				okCount.Load(), debits, credits, escrow.BalanceCents, merch.BalanceCents)
		}
		t.Logf("✓ Subtest 2 PASS: 40/40 concurrent transfers resolved cleanly over %d real version collisions (Escrow=$1,800, Merchant=$200)",
			store.TotalConflictsObserved())
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Unified SQL `SettleWithOCCRetry` Recovers Automatically After 0-Row Conflict
	// --------------------------------------------------------------------------
	t.Run("Subtest3_SQL_SettleWithOCCRetry_ResolvesStaleVersionViaFreshFetch", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock init failed: %v", err)
		}
		defer func() { _ = db.Close() }()

		senderID := uuid.New().String()
		recipientID := uuid.New().String()
		const amount = int64(4500)

		// Attempt 1: Stale version (sender=1) matches 0 rows -> automatic rollback & retry!
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("UPDATE accounts")).WithArgs(amount, senderID, 1).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()

		// Attempt 2: Fresh fetch brings updated version (sender=2, recipient=4) -> commits cleanly!
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("UPDATE accounts")).WithArgs(amount, senderID, 2).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(regexp.QuoteMeta("UPDATE accounts")).WithArgs(amount, recipientID, 4).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO transactions")).WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), senderID, recipientID, amount).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO journal_entries")).WithArgs(sqlmock.AnyArg(), senderID, amount).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO journal_entries")).WithArgs(sqlmock.AnyArg(), recipientID, amount).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		fetchCall := 0
		fetcher := func(_ context.Context, _, _ string) (int, int, error) {
			fetchCall++
			if fetchCall == 1 {
				return 1, 4, nil
			}
			return 2, 4, nil
		}

		res, attempts, err := SettleWithOCCRetry(ctx, db, fetcher, senderID, recipientID, amount, 3, 1*time.Millisecond)
		if err != nil {
			t.Fatalf("SettleWithOCCRetry failed: %v", err)
		}
		if attempts != 2 || res.SenderNewVersion != 3 || res.RecipientNewVersion != 5 {
			t.Fatalf("Unexpected retry outcome attempts=%d res=%+v", attempts, res)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("Unfulfilled sqlmock expectations: %v", err)
		}
		t.Logf("✓ Subtest 3 PASS: SQL SettleWithOCCRetry auto-healed stale version 1->2 on attempt #%d", attempts)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Live SettlementWorker Recovers Automatically From MVCC 40001 Collisions
	// --------------------------------------------------------------------------
	t.Run("Subtest4_SettlementWorker_RecoversFromMVCC40001_NoDataLoss", func(t *testing.T) {
		const payerID = "acc_gw_d31_payer"
		const payeeID = "acc_gw_d31_payee"

		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			payerID: 75000, // $750.00
			payeeID: 0,
		})
		ledger.InjectTransientConflicts(2, fmt.Errorf("pq: could not serialize access due to concurrent update (SQLSTATE 40001)"))

		policy := occ.RetryPolicy{MaxAttempts: 5, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 5 * time.Millisecond}
		w, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:  "gw-occ-worker-d31",
			Ledger:    ledger,
			Producer:  streaming.NewMockProducer(),
			OCCPolicy: &policy,
		})
		if err != nil {
			t.Fatalf("SettlementWorker init failed: %v", err)
		}
		defer func() { _ = w.Close() }()

		evt := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.TopicTxInitiated,
			Version:       "1.0",
			TransactionID: uuid.New().String(),
			PayerID:       payerID,
			PayeeID:       payeeID,
			AmountCents:   25000, // $250.00
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}
		raw, _ := json.Marshal(evt)
		if err := w.HandleMessage(ctx, kafka.Message{Topic: settlement.TopicTxInitiated, Key: []byte(payerID), Value: raw}); err != nil {
			t.Fatalf("HandleMessage failed after injected MVCC conflicts: %v", err)
		}

		bal, _ := ledger.GetAccountBalance(ctx, payerID)
		stats := w.Stats()
		if bal != 50000 || stats.TotalOCCRetries != 2 || stats.TotalSettled != 1 {
			t.Fatalf("Unexpected post-recovery state: bal=%d stats=%+v", bal, stats)
		}
		t.Logf("✓ Subtest 4 PASS: Live SettlementWorker resolved 2 MVCC 40001 conflicts -> $750->$500 (%d retries, 0 loss)",
			stats.TotalOCCRetries)
	})
}

// BenchmarkDay31_OCCRetryUnderContention measures MVCC/OCC snapshot + compare-and-swap + retry
// throughput on sequential hot-account transfers using Go 1.26's b.Loop().
//
// ⚙️ Beginner Benchmark Explanation:
// `b.Loop()` auto-tunes sample iterations cleanly, excludes one-time map setup overhead, and
// verifies both ns/op latency and heap allocation pressure (`-benchmem`) on hot account updates.
func BenchmarkDay31_OCCRetryUnderContention(b *testing.B) {
	store := occ.NewVersionedLedgerStore(map[string]int64{
		"bench_payer": 1_000_000_000,
		"bench_payee": 0,
	})
	ctx := context.Background()
	policy := occ.RetryPolicy{MaxAttempts: 16, BaseBackoff: 100 * time.Microsecond, MaxBackoff: 2 * time.Millisecond}

	b.ReportAllocs()
	b.ResetTimer()

	var txCounter int
	for b.Loop() {
		txCounter++
		txID := fmt.Sprintf("bench_occ_%d", txCounter)
		if _, err := store.TransferWithAutoRetry(ctx, txID, "bench_payer", "bench_payee", 10, policy, nil); err != nil {
			b.Fatalf("TransferWithAutoRetry failed: %v", err)
		}
	}
}
