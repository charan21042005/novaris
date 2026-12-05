// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 2, Day 24: Kafka-Driven Settlement)
// FILE: services/gateway/internal/settlement/worker_test.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & TESTING METHODOLOGY:
//
// 1. HERMETIC UNIT TESTING FOR DISTRIBUTED SYSTEMS:
//    Distributed event consumers are notoriously difficult to test if they depend on
//    live brokers and network sockets. Flaky tests, network timeouts, and port collisions
//    ruin CI/CD pipelines.
//
//    To achieve 100% deterministic, sub-millisecond execution, this test suite leverages:
//      - MockLedgerRepository: An in-memory, thread-safe simulation of PostgreSQL double-entry bookkeeping.
//      - MockDLQRouter: An in-memory Day 22 Dead Letter Queue router.
//      - MockProducer: An in-memory Kafka event publisher.
//      - Real Redlock with MockRedisClient: Testing true distributed mutex mechanics in memory!
//
// 2. CORE INVARIANTS TESTED:
//    - TestNormalSettlement: End-to-end ingestion of tx.initiated -> double entry ledger -> tx.settled.
//    - TestIdempotentDuplicateDeduplication: Redelivered messages must NOT debit balances twice.
//    - TestPoisonPillIsolation: Malformed payloads must route to DLQ without crashing the consumer.
//    - TestRedlockMutualExclusion: Concurrent settlement requests for the same account execute safely.
//    - TestInsufficientFundsRejection: Transactions exceeding balance are marked failed cleanly.
// ==============================================================================

package settlement

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// ==============================================================================
// TEST 1: Normal Settlement Flow (tx.initiated -> Ledger -> tx.settled)
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & HERMETIC UNIT TESTING FOR BEGINNERS:
//
// A hermetic test isolates code from external infrastructure (live Kafka brokers,
// PostgreSQL databases, Redis clusters) by using deterministic in-memory substitutes.
//
// In this test, we verify the "Happy Path" of the Day 24 Kafka-driven settlement refactor:
//   1. Ingests raw `kafka.Message` containing a valid `TransactionInitiatedEvent`.
//   2. Deserializes JSON payload into a structured domain model.
//   3. Acquires an account-level Redlock mutex with fencing token.
//   4. Verifies idempotency (transaction not previously settled).
//   5. Debits payer account ($150) and credits payee account ($150).
//   6. Appends balanced double-entry journal rows.
//   7. Emits a `TransactionSettledEvent` to `novaris.tx.settled` with fencing token.
//   8. Releases Redlock mutex safely via defer.
//
// 📚 The Invariant:
// 1. Payer balance decreases by exactly the transaction amount ($500 - $150 = $350).
// 2. Payee balance increases by exactly the transaction amount ($100 + $150 = $250).
// 3. Exactly 1 downstream settled event is published.
func TestSettlementWorker_NormalSettlement(t *testing.T) {
	ctx := context.Background()

	// 1. Setup in-memory ledger with initial balances
	payerID := uuid.New().String()
	payeeID := uuid.New().String()
	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 50000, // $500.00
		payeeID: 10000, // $100.00
	})

	// 2. Setup mock producer and DLQ router
	producer := streaming.NewMockProducer()
	dlqRouter := streaming.NewMockDLQRouter()

	// 3. Setup mock Redlock mutex
	redisClient := redis.NewMockClient()
	// Day 38 `-race` hardening: 10 workers contending simultaneously on 1 account require
	// adequate retry headroom under ThreadSanitizer 3x-5x execution instrumentation.
	redlock, err := redis.NewRedlock([]redis.Engine{redisClient},
		redis.WithRedlockRetry(25, 8*time.Millisecond, 10*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}
	accountMutex := redis.NewAccountMutex(redlock)

	// 4. Construct SettlementWorker
	worker, err := NewSettlementWorker(SettlementWorkerConfig{
		Ledger:       ledger,
		AccountMutex: accountMutex,
		Producer:     producer,
		DLQRouter:    dlqRouter,
	})
	if err != nil {
		t.Fatalf("Failed to instantiate SettlementWorker: %v", err)
	}
	defer worker.Close()

	// 5. Construct valid tx.initiated Kafka event
	txID := uuid.New().String()
	initEvent := streaming.TransactionInitiatedEvent{
		EventID:        uuid.New().String(),
		EventType:      streaming.TopicTxInitiated,
		Version:        "1.0",
		TransactionID:  txID,
		PayerID:        payerID,
		PayeeID:        payeeID,
		AmountCents:    15000, // $150.00
		Currency:       "USD",
		Timestamp:      time.Now().UTC(),
		IdempotencyKey: "idem-" + txID,
	}

	payload, err := json.Marshal(initEvent)
	if err != nil {
		t.Fatalf("Failed to marshal event: %v", err)
	}

	msg := kafka.Message{
		Topic:     TopicTxInitiated,
		Partition: 1,
		Offset:    42,
		Key:       []byte(payerID),
		Value:     payload,
	}

	// 6. Handle the message
	if err := worker.HandleMessage(ctx, msg); err != nil {
		t.Fatalf("HandleMessage failed unexpectedly: %v", err)
	}

	// 7. Verify ledger balance mutations:
	// Payer: 50000 - 15000 = 35000
	// Payee: 10000 + 15000 = 25000
	payerBal, err := ledger.GetAccountBalance(ctx, payerID)
	if err != nil || payerBal != 35000 {
		t.Errorf("Expected payer balance 35000, got %d (err: %v)", payerBal, err)
	}

	payeeBal, err := ledger.GetAccountBalance(ctx, payeeID)
	if err != nil || payeeBal != 25000 {
		t.Errorf("Expected payee balance 25000, got %d (err: %v)", payeeBal, err)
	}

	// 8. Verify journal entries (1 DEBIT, 1 CREDIT)
	journals := ledger.JournalEntries()
	if len(journals) != 2 {
		t.Fatalf("Expected 2 journal entries, got %d", len(journals))
	}

	// 9. Verify downstream event published on novaris.tx.settled
	if len(producer.RawMessages) != 1 {
		t.Fatalf("Expected 1 published event, got %d", len(producer.RawMessages))
	}
	if producer.RawMessages[0].Topic != streaming.TopicTxSettled {
		t.Errorf("Expected published topic %s, got %s", streaming.TopicTxSettled, producer.RawMessages[0].Topic)
	}

	var settledEvt TransactionSettledEvent
	if err := json.Unmarshal(producer.RawMessages[0].Value, &settledEvt); err != nil {
		t.Fatalf("Failed to unmarshal settled event: %v", err)
	}
	if settledEvt.TransactionID != txID || settledEvt.Status != "SETTLED" {
		t.Errorf("Settled event mismatch: %+v", settledEvt)
	}

	// 10. Verify stats
	stats := worker.Stats()
	if stats.TotalProcessed != 1 || stats.TotalSettled != 1 || stats.TotalDuplicates != 0 {
		t.Errorf("Stats mismatch: %+v", stats)
	}
	if !stats.DirectCallBypassed {
		t.Errorf("Expected DirectCallBypassed to be true")
	}
}

// ==============================================================================
// TEST 2: Idempotent Duplicate Deduplication
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & EXACTLY-ONCE SEMANTICS (EOS) THEORY:
//
// In distributed systems, networks drop packets. A worker may process a transaction
// successfully and commit the database row, but before its TCP ACK reaches Kafka
// to commit the partition offset, the network drops or the worker pod is rescheduled.
//
// Kafka's Consumer Group coordinator reassigns the partition, and a new worker reads
// the old uncommitted offset, redelivering the identical payment event.
//
// 🛡️ THE SETTLEMENT WORKER DEDUPLICATION PROTOCOL:
// 1. Before executing any balance mutations, the worker executes:
//        isSettled, err := w.cfg.Ledger.IsTransactionSettled(ctx, event.TransactionID)
// 2. If `isSettled == true`:
//    - Increments `TotalDuplicates` metric.
//    - Skips double-entry journal creation.
//    - Returns `nil` so the Kafka driver can commit the offset and advance.
//
// 📚 The Invariant:
// 1. Payer account MUST be debited exactly once, regardless of redelivery count.
// 2. Balance invariant: InitialBalance - AmountCents (never InitialBalance - 2*AmountCents).
func TestSettlementWorker_IdempotentDuplicateDeduplication(t *testing.T) {
	ctx := context.Background()

	payerID := uuid.New().String()
	payeeID := uuid.New().String()
	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 10000,
		payeeID: 5000,
	})

	producer := streaming.NewMockProducer()
	dlqRouter := streaming.NewMockDLQRouter()
	worker, _ := NewSettlementWorker(SettlementWorkerConfig{
		Ledger:    ledger,
		Producer:  producer,
		DLQRouter: dlqRouter,
	})
	defer worker.Close()

	txID := uuid.New().String()
	event := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		TransactionID: txID,
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   2000,
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	payload, _ := json.Marshal(event)
	msg := kafka.Message{Value: payload}

	// First execution -> settled
	if err := worker.HandleMessage(ctx, msg); err != nil {
		t.Fatalf("First delivery failed: %v", err)
	}

	// Second execution (Kafka redelivery due to network rebalance)
	if err := worker.HandleMessage(ctx, msg); err != nil {
		t.Fatalf("Second delivery failed: %v", err)
	}

	// Payer must ONLY be debited once (10000 - 2000 = 8000)
	bal, _ := ledger.GetAccountBalance(ctx, payerID)
	if bal != 8000 {
		t.Errorf("Expected payer balance 8000 (single debit), got %d", bal)
	}

	stats := worker.Stats()
	if stats.TotalProcessed != 2 || stats.TotalSettled != 1 || stats.TotalDuplicates != 1 {
		t.Errorf("Expected 2 processed, 1 settled, 1 duplicate; got %+v", stats)
	}
}

// ==============================================================================
// TEST 3: Poison-Pill Isolation (Routing to DLQ Without Crashing)
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & DEFENSIVE CONSUMER ARCHITECTURE:
//
// In message-driven pipelines, a "Poison Pill" is an event that repeatedly fails
// deserialization or business rule validation (e.g. malformed JSON or negative amounts).
//
// If a consumer throws an unhandled error or crashes:
//   1. Kafka restarts the consumer container (CrashLoopBackOff in Kubernetes).
//   2. The new container reads the same uncommitted message offset.
//   3. It crashes again!
//   4. This creates a permanent outage for that entire Kafka partition, blocking all
//      subsequent healthy customer transactions (Head-of-Line Blocking).
//
// 🛡️ THE DLQ ISOLATION PROTOCOL:
// In this test, we feed two poison pills:
//   A. Raw garbage bytes (invalid JSON).
//   B. Malformed schema (negative amount_cents: -5000).
//
// The worker intercepts the deserialization/validation error, builds a Dead Letter Queue
// envelope with metadata (topic, partition, offset, timestamp, error string), routes it
// to `novaris.tx.dlq`, and returns `nil`.
//
// 📚 The Invariant:
// 1. Consumer returns `nil` so Kafka commits the offset and advances to the next message.
// 2. Both poison messages land in `novaris.tx.dlq` for operator investigation.
// 3. Worker metrics reflect `TotalDLQ == 2` with zero panic or process termination.
func TestSettlementWorker_PoisonPillIsolation(t *testing.T) {
	ctx := context.Background()

	ledger := NewMockLedgerRepository(nil)
	dlqRouter := streaming.NewMockDLQRouter()
	worker, _ := NewSettlementWorker(SettlementWorkerConfig{
		Ledger:    ledger,
		DLQRouter: dlqRouter,
	})
	defer worker.Close()

	// 1. Unparseable Garbage Payload:
	garbageMsg := kafka.Message{
		Topic: TopicTxInitiated,
		Value: []byte("THIS IS NOT JSON AT ALL {{{{{{ corrupted bytes"),
	}

	if err := worker.HandleMessage(ctx, garbageMsg); err != nil {
		t.Fatalf("HandleMessage should return nil for poison pill to commit offset, got: %v", err)
	}

	// 2. Semantic Poison Pill (Negative Amount):
	invalidEvent := streaming.TransactionInitiatedEvent{
		TransactionID: uuid.New().String(),
		PayerID:       uuid.New().String(),
		PayeeID:       uuid.New().String(),
		AmountCents:   -500, // Invalid negative transfer
	}
	invalidBytes, _ := json.Marshal(invalidEvent)
	badSemanticMsg := kafka.Message{Value: invalidBytes}

	if err := worker.HandleMessage(ctx, badSemanticMsg); err != nil {
		t.Fatalf("HandleMessage should return nil for invalid event, got: %v", err)
	}

	// Verify DLQ stats and isolated envelopes
	stats := worker.Stats()
	if stats.TotalDLQ != 2 {
		t.Errorf("Expected 2 messages routed to DLQ, got %d", stats.TotalDLQ)
	}

	envelopes := dlqRouter.GetDLQEnvelopes()
	if len(envelopes) != 2 {
		t.Errorf("Expected 2 envelopes in DLQ mock router, got %d", len(envelopes))
	}
}

// ==============================================================================
// TEST 4: Redlock Mutual Exclusion (Concurrent Access to Same Account)
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & DISTRIBUTED MUTUAL EXCLUSION THEORY:
//
// When multiple settlement worker goroutines or separate server nodes process
// messages concurrently, two messages debited from the same account might be processed
// at the exact same physical millisecond.
//
// Without locking:
//   - Both goroutines read Balance = $1,000.
//   - Goroutine 1 subtracts $10 -> writes $990.
//   - Goroutine 2 subtracts $10 -> writes $990.
//   - Result: One $10 debit is completely lost (Lost Update Anomaly)!
//
// 🛡️ THE REDLOCK DISTRIBUTED MUTEX:
// The SettlementWorker acquires an account-scoped mutex on `account:{payer_id}:mutex`.
// Goroutines must queue up and serialize their mutations sequentially.
//
// 📚 The Invariant:
// 1. Initial Balance: $1,000.00 (100,000 cents).
// 2. 10 concurrent transfers of $10.00 (1,000 cents) each.
// 3. Final Balance MUST equal exactly: 100,000 - (10 * 1,000) = 90,000 cents. Zero lost updates!
func TestSettlementWorker_RedlockMutualExclusion(t *testing.T) {
	ctx := context.Background()

	payerID := uuid.New().String()
	payeeID := uuid.New().String()
	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 100000, // $1,000.00
		payeeID: 0,
	})

	redisClient := redis.NewMockClient()
	// Day 38 `-race` hardening: 10 workers contending simultaneously on 1 account require
	// adequate retry headroom under ThreadSanitizer 3x-5x execution instrumentation.
	redlock, err := redis.NewRedlock([]redis.Engine{redisClient},
		redis.WithRedlockRetry(25, 8*time.Millisecond, 10*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Failed to initialize Redlock: %v", err)
	}
	accountMutex := redis.NewAccountMutex(redlock)

	worker, _ := NewSettlementWorker(SettlementWorkerConfig{
		Ledger:       ledger,
		AccountMutex: accountMutex,
	})
	defer worker.Close()

	// Run 10 concurrent transfers of $10.00 each from the same payer
	const concurrentTxs = 10
	var wg sync.WaitGroup
	var successfulTxs int64

	for i := 0; i < concurrentTxs; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			evt := streaming.TransactionInitiatedEvent{
				EventID:       uuid.New().String(),
				EventType:     streaming.TopicTxInitiated,
				TransactionID: uuid.New().String(),
				PayerID:       payerID,
				PayeeID:       payeeID,
				AmountCents:   1000, // $10.00
				Currency:      "USD",
				Timestamp:     time.Now().UTC(),
			}
			data, _ := json.Marshal(evt)
			msg := kafka.Message{Value: data}

			if err := worker.HandleMessage(ctx, msg); err == nil {
				atomic.AddInt64(&successfulTxs, 1)
			}
		}(i)
	}

	wg.Wait()

	if successfulTxs != concurrentTxs {
		t.Errorf("Expected %d successful transactions, got %d", concurrentTxs, successfulTxs)
	}

	// Final payer balance: 100000 - (10 * 1000) = 90000
	payerBal, _ := ledger.GetAccountBalance(ctx, payerID)
	if payerBal != 90000 {
		t.Errorf("Expected payer balance 90000, got %d", payerBal)
	}

	payeeBal, _ := ledger.GetAccountBalance(ctx, payeeID)
	if payeeBal != 10000 {
		t.Errorf("Expected payee balance 10000, got %d", payeeBal)
	}
}

// ==============================================================================
// TEST 5: Insufficient Funds Rejection
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & FINANCIAL LEDGER INTEGRITY THEORY:
//
// In bank accounting and digital payment ledgers, accounts without approved overdraft
// protection must NEVER transition to a negative balance:
//     Balance(Account) >= 0  ∀ t
//
// In this test:
//   - Payer Account Balance: $10.00 (1,000 cents).
//   - Transfer Attempt: $50.00 (5,000 cents).
//
// The SettlementWorker checks the ledger balance within the lock lease window.
// Detecting that balance (1,000) < amount (5,000), it:
//   1. Aborts the ledger transaction immediately.
//   2. Returns typed `ErrInsufficientFunds`.
//   3. Leaves payer balance completely untouched ($10.00).
//   4. Increments `TotalFailed` metric.
//
// 📚 The Invariant:
// 1. Transaction returns `ErrInsufficientFunds`.
// 2. Payer balance remains exactly $10.00 (1,000 cents).
// 3. Payee receives zero credits.
func TestSettlementWorker_InsufficientFunds(t *testing.T) {
	ctx := context.Background()

	payerID := uuid.New().String()
	payeeID := uuid.New().String()
	ledger := NewMockLedgerRepository(map[string]int64{
		payerID: 1000, // $10.00 balance
		payeeID: 0,
	})

	worker, _ := NewSettlementWorker(SettlementWorkerConfig{
		Ledger: ledger,
	})
	defer worker.Close()

	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		TransactionID: uuid.New().String(),
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   5000, // $50.00 transfer (overdraft attempt)
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	data, _ := json.Marshal(evt)
	msg := kafka.Message{Value: data}

	err := worker.HandleMessage(ctx, msg)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("Expected ErrInsufficientFunds, got: %v", err)
	}

	// Balance must remain unchanged
	bal, _ := ledger.GetAccountBalance(ctx, payerID)
	if bal != 1000 {
		t.Errorf("Expected balance to remain 1000, got %d", bal)
	}

	stats := worker.Stats()
	if stats.TotalFailed != 1 {
		t.Errorf("Expected TotalFailed 1, got %d", stats.TotalFailed)
	}
}
