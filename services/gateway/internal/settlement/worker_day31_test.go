// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 31: Settlement OCC Retries)
// FILE: services/gateway/internal/settlement/worker_day31_test.go
// ==============================================================================
//
// 📚 DAY 31 BEGINNER CS PROOF: TURNING REJECTED WRITES INTO SAFE RETRIES
//
// In Day 24 & Day 30, if `Ledger.ExecuteSettlement` returned a transient version
// collision (`occ.ErrOptimisticLockConflict` or PostgreSQL `SQLSTATE 40001`),
// `SettlementWorker.HandleMessage` failed the message immediately cleanly—causing
// avoidable retry storms or DLQ noise even though the account had sufficient balance!
//
// These Day 31 tests prove TWO critical production invariants:
//   1. TRANSIENT MVCC/OCC CONFLICTS SELF-HEAL AUTOMATICALLY: Injecting consecutive
//      `SQLSTATE 40001` and `ErrOptimisticLockConflict` rejections resolves cleanly on
//      the next backoff attempt (`TotalOCCRetries > 0`, `TotalFailed == 0`, exact debit!).
//   2. TERMINAL BUSINESS REJECTIONS STOP IMMEDIATELY: Injecting `ErrInsufficientFunds`
//      never enters exponential backoff loops (`SettleCalls == 1`, zero wasted retries).
// ==============================================================================

package settlement

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// TestDay31_SettlementWorker_AutoRetriesMVCCAndOCCConflicts proves Lab L2 & Lab L3:
// injecting 3 consecutive PostgreSQL MVCC 40001 serialization failures resolves safely
// without data loss, updating versions monotonically and recording TotalOCCRetries.
func TestDay31_SettlementWorker_AutoRetriesMVCCAndOCCConflicts(t *testing.T) {
	ctx := context.Background()
	const (
		payerID = "acc_day31_occ_payer"
		payeeID = "acc_day31_occ_payee"
	)

	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 50000, // $500.00
		payeeID: 10000, // $100.00
	})
	// Simulate 3 concurrent PostgreSQL MVCC `SQLSTATE 40001` conflicts right before commit!
	ledger.InjectTransientConflicts(3, errors.New("ERROR: could not serialize access due to concurrent update (SQLSTATE 40001)"))

	fastPolicy := occ.RetryPolicy{
		MaxAttempts: 6,
		BaseBackoff: 1 * time.Millisecond,
		MaxBackoff:  5 * time.Millisecond,
	}
	producer := streaming.NewMockProducer()

	worker, err := NewSettlementWorker(SettlementWorkerConfig{
		WorkerID:  "worker-day31-occ-01",
		Ledger:    ledger,
		Producer:  producer,
		OCCPolicy: &fastPolicy,
	})
	if err != nil {
		t.Fatalf("NewSettlementWorker failed: %v", err)
	}
	defer func() { _ = worker.Close() }()

	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		Version:       "1.0",
		TransactionID: uuid.New().String(),
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   12500, // $125.00
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	payload, _ := json.Marshal(evt)

	// HandleMessage MUST resolve all 3 conflicts automatically cleanly and commit on Attempt #4!
	if err := worker.HandleMessage(ctx, kafka.Message{Topic: TopicTxInitiated, Key: []byte(payerID), Value: payload}); err != nil {
		t.Fatalf("Expected HandleMessage to self-heal after 3 MVCC conflicts, got err=%v", err)
	}

	stats := worker.Stats()
	if stats.TotalSettled != 1 || stats.TotalOCCRetries != 3 || stats.TotalFailed != 0 {
		t.Fatalf("Unexpected worker stats: %+v", stats)
	}
	if calls := ledger.SettleCalls(); calls != 4 {
		t.Fatalf("Expected exactly 4 ExecuteSettlement attempts (3 conflicts + 1 win), got %d", calls)
	}

	payerBal, _ := ledger.GetAccountBalance(ctx, payerID)
	payeeBal, _ := ledger.GetAccountBalance(ctx, payeeID)
	if payerBal != 37500 || payeeBal != 22500 {
		t.Fatalf("Balance mismatch post-retry: payer=%d (want 37500) payee=%d (want 22500)", payerBal, payeeBal)
	}
	if ledger.AccountVersion(payerID) != 2 || ledger.AccountVersion(payeeID) != 2 {
		t.Fatalf("Expected MVCC versions incremented cleanly to 2, got payer=%d payee=%d",
			ledger.AccountVersion(payerID), ledger.AccountVersion(payeeID))
	}
}

// TestDay31_SettlementWorker_NoRetryOnInsufficientFunds confirms non-retryable terminal errors
// fail immediately cleanly on attempt 1 without triggering backoff retries.
func TestDay31_SettlementWorker_NoRetryOnInsufficientFunds(t *testing.T) {
	ctx := context.Background()
	ledger := NewMockLedgerRepository(map[string]int64{
		"low_bal":  1000, // $10.00
		"merchant": 0,
	})
	fastPolicy := occ.RetryPolicy{MaxAttempts: 5, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 5 * time.Millisecond}

	worker, err := NewSettlementWorker(SettlementWorkerConfig{
		WorkerID:  "worker-day31-noretry",
		Ledger:    ledger,
		OCCPolicy: &fastPolicy,
	})
	if err != nil {
		t.Fatalf("NewSettlementWorker failed: %v", err)
	}
	defer func() { _ = worker.Close() }()

	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		Version:       "1.0",
		TransactionID: uuid.New().String(),
		PayerID:       "low_bal",
		PayeeID:       "merchant",
		AmountCents:   5000, // $50.00 > $10.00 available
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	payload, _ := json.Marshal(evt)

	err = worker.HandleMessage(ctx, kafka.Message{Topic: TopicTxInitiated, Value: payload})
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("Expected ErrInsufficientFunds, got %v", err)
	}
	if calls := ledger.SettleCalls(); calls != 1 {
		t.Fatalf("Expected zero backoff retries on InsufficientFunds; got SettleCalls=%d", calls)
	}
	if stats := worker.Stats(); stats.TotalOCCRetries != 0 || stats.TotalFailed != 1 {
		t.Fatalf("Expected TotalOCCRetries=0 & TotalFailed=1, got %+v", stats)
	}
}
