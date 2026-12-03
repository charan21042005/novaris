// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 2, Day 24: Kafka-Driven Settlement)
// FILE: services/gateway/internal/settlement/worker.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & EVENT-DRIVEN SETTLEMENT ARCHITECTURE FOR BEGINNERS:
//
// 1. THE ARCHITECTURAL TRANSFORMATION (DAY 24 MILESTONE):
//    In traditional monoliths (and early Phase 1 of NOVARIS), the API Gateway
//    executed a "Direct-Call Settlement Path":
//      Client ──> HTTP POST /v1/payments ──> Gateway Handler ──> PostgreSQL ACID Write
//    Problem:
//      - Tight Coupling: The gateway thread is blocked waiting for database disk I/O.
//      - Resource Exhaustion: Under high-concurrency bursts (e.g. 5,000 TPS flash sale),
//        thousands of concurrent HTTP requests exhaust database connection pools.
//      - Cascading Failure: If the database slows down, the entire API Gateway times out!
//
// 2. THE KAFKA-DRIVEN EVENT-DRIVEN SETTLEMENT MODEL:
//    Day 24 completely eliminates and replaces the direct-call path:
//      [Client] ──> [API Gateway] ──> Enlist/Publish tx.initiated ──> [Apache Kafka]
//                                                                          │
//                                                                          ▼
//      [Postgres Ledger] <── [Redis Redlock] <── [Kafka Consumer Worker Group]
//
//    - The API Gateway becomes a lightweight, non-blocking ingestion gateway.
//      It validates auth, rate limits, and HMAC, emits `novaris.tx.initiated` to Kafka,
//      and immediately returns HTTP 202 Accepted.
//    - The Settlement Worker runs as an independent, decoupled Kafka consumer group
//      ("novaris-settlement-workers"). It pulls events at its own sustainable rate,
//      acquires distributed mutexes via Redis Redlock (Day 23), executes double-entry
//      bookkeeping in PostgreSQL, emits `novaris.tx.settled`, and commits offsets.
//
// 3. AT-LEAST-ONCE DELIVERY + REDLOCK + IDEMPOTENCY = EFFECTIVELY-ONCE:
//    Because network rebalances or worker crashes can cause Kafka to redeliver a message,
//    the worker verifies idempotency before mutating balances and guards the payer
//    account using Redlock (`account:{payer_id}:mutex`) to prevent concurrent race conditions!
// ==============================================================================

package settlement

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// Sentinel error definitions for the settlement worker engine.
var (
	ErrNilEvent           = errors.New("settlement: event payload cannot be nil")
	ErrInsufficientFunds  = errors.New("settlement: insufficient account balance for transfer")
	ErrAccountNotFound    = errors.New("settlement: account not found in ledger")
	ErrTransactionExists  = errors.New("settlement: transaction has already been settled (idempotent duplicate)")
	ErrWorkerTerminated   = errors.New("settlement: worker is terminated or context canceled")
	ErrInvalidAmount      = errors.New("settlement: transfer amount must be strictly positive")
	ErrSelfTransferDenied = errors.New("settlement: sender and recipient account IDs must be distinct")
	ErrStaleFencingToken  = errors.New("settlement: stale fencing token rejected by ledger (expired lock lease)")
)

// Canonical topic names matching the NOVARIS streaming topology.
const (
	TopicTxInitiated = streaming.TopicTxInitiated
	TopicTxSettled   = streaming.TopicTxSettled
	TopicTxFailed    = streaming.TopicTxFailed
	TopicTxDLQ       = streaming.TopicTxDLQ
)

// TransactionSettledEvent models the canonical event emitted once settlement commits to the ledger.
type TransactionSettledEvent struct {
	EventID        string    `json:"event_id"`
	EventType      string    `json:"event_type"`
	Version        string    `json:"version"`
	TransactionID  string    `json:"transaction_id"`
	PayerID        string    `json:"payer_id"`
	PayeeID        string    `json:"payee_id"`
	AmountCents    int64     `json:"amount_cents"`
	Currency       string    `json:"currency"`
	MerchantID     string    `json:"merchant_id,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	FencingToken   int64     `json:"fencing_token,omitempty"`
	AccountSeq     int64     `json:"account_seq,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
	Status         string    `json:"status"` // "SETTLED"
}

// JournalEntryRecord represents a double-entry debit or credit journal row.
type JournalEntryRecord struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	AccountID     string    `json:"account_id"`
	EntryType     string    `json:"entry_type"` // "DEBIT" or "CREDIT"
	AmountCents   int64     `json:"amount_cents"`
	CreatedAt     time.Time `json:"created_at"`
}

// ==============================================================================
// LEDGER REPOSITORY CONTRACT & IMPLEMENTATIONS
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE THEORY: DOUBLE-ENTRY BOOKKEEPING & INTEGRITY INVARIANTS:
//
// 1. WHAT IS DOUBLE-ENTRY BOOKKEEPING?
//    Originating in 1494 by Venetian mathematician Luca Pacioli, double-entry
//    bookkeeping is the foundational mathematical rule of all banking systems:
//    "Every financial transaction must balance: Total Debits == Total Credits."
//
// 2. THE INVARIANT (ZERO-SUM CONSERVATION):
//    Money can neither be created nor destroyed out of thin air.
//    When Account A transfers $50 to Account B:
//      - Debit Account A by $50  (Balance drops by $50)
//      - Credit Account B by $50 (Balance rises by $50)
//      - Net System Balance Delta == $0.00!
//
// 3. FENCING TOKENS IN DISTRIBUTED SETTLEMENT:
//    Because distributed locks can expire during unexpected GC pauses, every
//    settlement write accepts a strictly increasing monotonic `fencingToken`
//    (Martin Kleppmann's Redlock defense). If an older delayed worker attempts
//    to write to the database after lease expiration, the ledger rejects it!
// ==============================================================================

// LedgerRepository defines the storage operations required for atomic double-entry settlement.
type LedgerRepository interface {
	// ExecuteSettlement executes an atomic double-entry transaction:
	// Debits payer, credits payee, inserts journal rows, and marks transaction SETTLED.
	ExecuteSettlement(ctx context.Context, txID, payerID, payeeID string, amountCents int64, fencingToken int64) error

	// GetAccountBalance returns current ledger balance for an account in cents.
	GetAccountBalance(ctx context.Context, accountID string) (int64, error)

	// GetTransactionStatus returns the state of a transaction ("INITIATED", "SETTLED", etc.).
	GetTransactionStatus(ctx context.Context, txID string) (string, error)

	// IsTransactionSettled returns true if the transaction is already marked SETTLED.
	IsTransactionSettled(ctx context.Context, txID string) (bool, error)
}

// MockLedgerRepository provides an in-memory, thread-safe implementation of LedgerRepository
// for 100% deterministic unit testing and offline verification.
type MockLedgerRepository struct {
	mu                  sync.RWMutex
	balances            map[string]int64
	versions            map[string]int64  // accountID -> MVCC monotonic row version (Day 31!)
	transactions        map[string]string // txID -> status ("INITIATED", "SETTLED", "REJECTED")
	highestFencing      map[string]int64  // payerID -> highest committed Redlock fencing token (Day 30!)
	journal             []JournalEntryRecord
	settleCalls         int64
	pendingConflicts    atomic.Int64
	injectedConflictErr error
}

// NewMockLedgerRepository instantiates an in-memory ledger repository with seed balances.
func NewMockLedgerRepository(initialBalances map[string]int64) *MockLedgerRepository {
	balances := make(map[string]int64, len(initialBalances))
	versions := make(map[string]int64, len(initialBalances))
	for k, v := range initialBalances {
		balances[k] = v
		versions[k] = 1
	}
	return &MockLedgerRepository{
		balances:       balances,
		versions:       versions,
		transactions:   make(map[string]string),
		highestFencing: make(map[string]int64),
		journal:        make([]JournalEntryRecord, 0),
	}
}

// InjectTransientConflicts arms `count` upcoming `ExecuteSettlement` calls to fail immediately
// with `conflictErr` (default `occ.ErrOptimisticLockConflict`), proving Day 31 worker auto-retry recovery!
func (m *MockLedgerRepository) InjectTransientConflicts(count int64, conflictErr error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if conflictErr == nil {
		conflictErr = occ.ErrOptimisticLockConflict
	}
	m.injectedConflictErr = conflictErr
	m.pendingConflicts.Store(count)
}

// AccountVersion returns the monotonically increasing MVCC row version for `accountID`.
func (m *MockLedgerRepository) AccountVersion(accountID string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.versions[accountID]
}

// HighestFencingToken returns the highest Redlock fencing token committed for `accountID`.
func (m *MockLedgerRepository) HighestFencingToken(accountID string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.highestFencing[accountID]
}

// ExecuteSettlement performs an in-memory double-entry debit and credit while enforcing
// monotonic Redlock fencing tokens against zombie/expired lease holders.
func (m *MockLedgerRepository) ExecuteSettlement(ctx context.Context, txID, payerID, payeeID string, amountCents int64, fencingToken int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	atomic.AddInt64(&m.settleCalls, 1)

	if amountCents <= 0 {
		return ErrInvalidAmount
	}
	if payerID == payeeID {
		return ErrSelfTransferDenied
	}

	// Simulated transient MVCC/OCC serialization conflict injection (Day 31 testing hook):
	if m.pendingConflicts.Load() > 0 {
		m.pendingConflicts.Add(-1)
		err := m.injectedConflictErr
		if err == nil {
			err = occ.ErrOptimisticLockConflict
		}
		return err
	}

	// Idempotency guard:
	if status, exists := m.transactions[txID]; exists && status == "SETTLED" {
		return ErrTransactionExists
	}

	// Kleppmann Fencing Token Guard (Day 30):
	// Reject stale writes from a paused/crashed worker whose lease already passed to a newer token.
	if fencingToken > 0 {
		if prev, hasPrev := m.highestFencing[payerID]; hasPrev && fencingToken <= prev {
			return fmt.Errorf("%w: account=%s incoming=%d <= highest=%d",
				ErrStaleFencingToken, payerID, fencingToken, prev)
		}
	}

	payerBal, exists := m.balances[payerID]
	if !exists {
		return fmt.Errorf("%w: payer %s", ErrAccountNotFound, payerID)
	}

	if payerBal < amountCents {
		m.transactions[txID] = "REJECTED"
		return fmt.Errorf("%w: balance %d < required %d", ErrInsufficientFunds, payerBal, amountCents)
	}

	// Double-entry balance mutation + MVCC version bump:
	m.balances[payerID] -= amountCents
	m.balances[payeeID] += amountCents
	m.versions[payerID]++
	m.versions[payeeID]++
	if fencingToken > 0 {
		m.highestFencing[payerID] = fencingToken
	}

	now := time.Now().UTC()

	// Append journal entries:
	m.journal = append(m.journal,
		JournalEntryRecord{
			ID:            uuid.New().String(),
			TransactionID: txID,
			AccountID:     payerID,
			EntryType:     "DEBIT",
			AmountCents:   amountCents,
			CreatedAt:     now,
		},
		JournalEntryRecord{
			ID:            uuid.New().String(),
			TransactionID: txID,
			AccountID:     payeeID,
			EntryType:     "CREDIT",
			AmountCents:   amountCents,
			CreatedAt:     now,
		},
	)

	m.transactions[txID] = "SETTLED"
	return nil
}

// GetAccountBalance returns the balance in cents.
func (m *MockLedgerRepository) GetAccountBalance(ctx context.Context, accountID string) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bal, exists := m.balances[accountID]
	if !exists {
		return 0, ErrAccountNotFound
	}
	return bal, nil
}

// GetTransactionStatus returns the current transaction lifecycle state.
func (m *MockLedgerRepository) GetTransactionStatus(ctx context.Context, txID string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	status, exists := m.transactions[txID]
	if !exists {
		return "", sql.ErrNoRows
	}
	return status, nil
}

// IsTransactionSettled returns true if already settled.
func (m *MockLedgerRepository) IsTransactionSettled(ctx context.Context, txID string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	status, exists := m.transactions[txID]
	return exists && status == "SETTLED", nil
}

// SettleCalls returns the count of settlement operations attempted.
func (m *MockLedgerRepository) SettleCalls() int64 {
	return atomic.LoadInt64(&m.settleCalls)
}

// JournalEntries returns a copy of all committed journal entries.
func (m *MockLedgerRepository) JournalEntries() []JournalEntryRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	copied := make([]JournalEntryRecord, len(m.journal))
	copy(copied, m.journal)
	return copied
}

// SetInitialBalance sets an account balance for testing.
func (m *MockLedgerRepository) SetInitialBalance(accountID string, cents int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.balances[accountID] = cents
}

// ==============================================================================
// SETTLEMENT WORKER ENGINE
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE THEORY: DISTRIBUTED WORKERS & CONSUMER GROUP SCALING:
//
// 1. WHY KAFKA CONSUMER GROUPS?
//    In a distributed microservice topology, transaction volume fluctuates wildly
//    (e.g., normal 200 TPS vs Black Friday 20,000 TPS).
//    Kafka Consumer Groups enable dynamic, partition-level horizontal scaling:
//      - Kafka divides topic `novaris.tx.initiated` into P partitions (e.g. P=12).
//      - If we run 3 settlement worker instances in Kubernetes under group "novaris-settlement-workers",
//        Kafka assigns 4 partitions to each worker instance.
//      - If load spikes, we scale to 12 workers, and each worker gets exactly 1 partition!
//      - Zero code changes required for 4x throughput scaling!
//
// 2. PARTITIONING BY PAYER ID GUARANTEES ORDERING:
//    Kafka guarantees strict FIFO ordering within each partition, but NOT across partitions.
//    By using `PayerID` as the Kafka partition key, all transactions initiated by the
//    same account land in the exact same partition, guaranteeing chronological ordering
//    per account!
//
// 3. EFFECTIVELY-ONCE GUARANTEE (AT-LEAST-ONCE + IDEMPOTENCY):
//    Kafka provides at-least-once message delivery over network rebalances.
//    By pairing:
//      a) At-Least-Once Kafka consumption
//      b) Redis Redlock distributed mutex
//      c) Idempotency duplicate check in PostgreSQL
//      d) Post-settlement offset commit
//    We achieve effectively-once execution: zero double-debiting, zero dropped payments!
// ==============================================================================

// SettlementWorkerConfig defines the dependencies and configuration for a settlement worker.
type SettlementWorkerConfig struct {
	// WorkerID identifies this worker instance in logs and telemetry:
	WorkerID string

	// Ledger is the database repository executing double-entry mutations:
	Ledger LedgerRepository

	// AccountMutex provides Redlock distributed locking across Redis nodes (Day 23):
	AccountMutex *redis.AccountMutex

	// DLQRouter routes poisoned or non-transient failures to the Dead Letter Queue (Day 22):
	DLQRouter streaming.DLQRouter

	// Producer emits `novaris.tx.settled` events for downstream services (Day 16):
	Producer streaming.EventProducer

	// Consumer is the Kafka consumer group feeding `novaris.tx.initiated` events (Day 17):
	Consumer streaming.EventConsumer

	// OCCPolicy configures automatic full-jitter retries when MVCC/OCC conflicts arise (Day 31):
	OCCPolicy *occ.RetryPolicy
}

// SettlementWorkerStats holds thread-safe runtime telemetry for operator observability.
type SettlementWorkerStats struct {
	TotalProcessed     int64     `json:"total_processed"`
	TotalSettled       int64     `json:"total_settled"`
	TotalDuplicates    int64     `json:"total_duplicates"`
	TotalFailed        int64     `json:"total_failed"`
	TotalDLQ           int64     `json:"total_dlq"`
	TotalOCCRetries    int64     `json:"total_occ_retries"`
	LastSettledTxID    string    `json:"last_settled_tx_id"`
	LastProcessedAt    time.Time `json:"last_processed_at"`
	DirectCallBypassed bool      `json:"direct_call_bypassed"`
}

// SettlementWorker is the Kafka consumer daemon that replaces the synchronous direct-call path.
type SettlementWorker struct {
	cfg     SettlementWorkerConfig
	mu      sync.RWMutex
	stats   SettlementWorkerStats
	closed  uint32
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewSettlementWorker initializes a production-grade Kafka-driven settlement consumer worker.
func NewSettlementWorker(cfg SettlementWorkerConfig) (*SettlementWorker, error) {
	if cfg.Ledger == nil {
		return nil, errors.New("settlement: ledger repository cannot be nil")
	}
	if cfg.WorkerID == "" {
		cfg.WorkerID = fmt.Sprintf("settlement-worker-%s", uuid.New().String()[:8])
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &SettlementWorker{
		cfg:    cfg,
		ctx:    ctx,
		cancel: cancel,
		stats: SettlementWorkerStats{
			DirectCallBypassed: true, // Core Day 24 Invariant!
		},
	}, nil
}

// HandleMessage processes a single Kafka message received on `novaris.tx.initiated`.
//
// ⚙️ Under the Hood Lifecycle:
//   1. Unmarshal & Validate: Deserializes the canonical event JSON.
//   2. Poison-Pill Defense: If corrupted, routes to DLQ via DLQRouter without blocking.
//   3. Idempotency Check: Verifies if txID is already SETTLED to prevent double debits.
//   4. Redlock Mutex: Acquires distributed lock on `account:{payer_id}:mutex`.
//   5. Double-Entry Mutation: Debits payer, credits payee, updates transaction status.
//   6. Event Emission: Publishes `novaris.tx.settled` to Kafka for downstream consumers.
//   7. Commit: Returns nil so the consumer group commits the partition offset!
func (w *SettlementWorker) HandleMessage(ctx context.Context, msg kafka.Message) error {
	w.recordProcessed()

	// --------------------------------------------------------------------------
	// STEP 1: Deserialization & Poison-Pill Triage (Day 22 DLQ Integration)
	// --------------------------------------------------------------------------
	var event streaming.TransactionInitiatedEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		w.recordDLQ()
		// Route directly to Dead Letter Queue to prevent Head-of-Line blocking!
		if w.cfg.DLQRouter != nil {
			_, _ = w.cfg.DLQRouter.Route(ctx, msg, err, 0)
		}
		// Return nil to allow Kafka consumer to commit offset and unblock partition!
		return nil
	}

	// --------------------------------------------------------------------------
	// STEP 2: Invariant Validation
	// --------------------------------------------------------------------------
	if err := event.Validate(); err != nil {
		w.recordDLQ()
		if w.cfg.DLQRouter != nil {
			_, _ = w.cfg.DLQRouter.Route(ctx, msg, err, 0)
		}
		return nil
	}

	// --------------------------------------------------------------------------
	// STEP 3: Idempotency Check (Effectively-Once Processing Guarantee)
	// --------------------------------------------------------------------------
	alreadySettled, err := w.cfg.Ledger.IsTransactionSettled(ctx, event.TransactionID)
	if err == nil && alreadySettled {
		w.recordDuplicate()
		// Safe skip: offset commits cleanly without re-executing ledger debit
		return nil
	}

	// --------------------------------------------------------------------------
	// STEP 4: Distributed Mutex Concurrency Guard (Day 23 + Day 30 Redlock Hardening)
	// --------------------------------------------------------------------------
	settleOperation := func(opCtx context.Context, lock *redis.Lock) error {
		if err := opCtx.Err(); err != nil {
			return err
		}

		// Re-check idempotency inside the lock to defend against race conditions:
		settled, checkErr := w.cfg.Ledger.IsTransactionSettled(opCtx, event.TransactionID)
		if checkErr == nil && settled {
			w.recordDuplicate()
			return nil
		}

		// Use authentic quorum-backed Redlock fencing token when locked; fall back safely in lockless tests.
		var fencingToken int64
		if lock != nil {
			if lock.Revoked() || lock.IsExpired() {
				return redis.ErrLockLeaseLost
			}
			fencingToken = lock.FencingToken()
		}

		// Resolve transient MVCC/OCC storage version collisions automatically with full jitter (Day 31).
		policy := occ.DefaultRetryPolicy()
		if w.cfg.OCCPolicy != nil {
			policy = *w.cfg.OCCPolicy
		}

		// Execute atomic double-entry balance mutation guarded by automatic conflict retry:
		_, retryStats, execErr := occ.ExecuteWithRetry(opCtx, policy, nil, func(_ int) (struct{}, error) {
			return struct{}{}, w.cfg.Ledger.ExecuteSettlement(
				opCtx,
				event.TransactionID,
				event.PayerID,
				event.PayeeID,
				event.AmountCents,
				fencingToken,
			)
		})
		if retryStats.ConflictsDetected > 0 {
			w.recordOCCRetries(retryStats.ConflictsDetected)
		}
		if execErr != nil {
			if errors.Is(execErr, ErrTransactionExists) {
				w.recordDuplicate()
				return nil
			}
			w.recordFailed()
			return execErr
		}

		w.recordSettled(event.TransactionID)

		// ----------------------------------------------------------------------
		// STEP 5: Emit Downstream `novaris.tx.settled` Event
		// ----------------------------------------------------------------------
		if w.cfg.Producer != nil {
			settledEvent := TransactionSettledEvent{
				EventID:        uuid.New().String(),
				EventType:      streaming.TopicTxSettled,
				Version:        "1.0",
				TransactionID:  event.TransactionID,
				PayerID:        event.PayerID,
				PayeeID:        event.PayeeID,
				AmountCents:    event.AmountCents,
				Currency:       event.Currency,
				MerchantID:     event.MerchantID,
				IdempotencyKey: event.IdempotencyKey,
				FencingToken:   fencingToken,
				AccountSeq:     event.AccountSeq,
				Timestamp:      time.Now().UTC(),
				Status:         "SETTLED",
			}
			payload, serErr := json.Marshal(settledEvent)
			if serErr == nil {
				_, _ = w.cfg.Producer.Publish(opCtx, streaming.TopicTxSettled, event.PayerID, payload)
			}
		}

		return nil
	}

	// Guard with Redlock + auto-renew watchdog + real fencing token if configured:
	if w.cfg.AccountMutex != nil {
		if lockErr := w.cfg.AccountMutex.ExecuteGuardedSettlementWithLock(ctx, event.PayerID, settleOperation); lockErr != nil {
			w.recordFailed()
			return fmt.Errorf("settlement: redlock guarded execution failed: %w", lockErr)
		}
	} else {
		// Fallback without Redlock (e.g. single-node local unit test):
		if err := settleOperation(ctx, nil); err != nil {
			return err
		}
	}

	return nil
}

// Start begins the consumer loop if a real Kafka consumer is attached.
func (w *SettlementWorker) Start(ctx context.Context) error {
	if w.cfg.Consumer == nil {
		return errors.New("settlement: cannot start worker: consumer is nil")
	}
	return w.cfg.Consumer.Start(ctx)
}

// Close terminates the worker.
func (w *SettlementWorker) Close() error {
	if !atomic.CompareAndSwapUint32(&w.closed, 0, 1) {
		return nil
	}
	w.cancel()
	if w.cfg.Consumer != nil {
		return w.cfg.Consumer.Close()
	}
	return nil
}

// Stats returns a thread-safe snapshot of worker telemetry.
func (w *SettlementWorker) Stats() SettlementWorkerStats {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.stats
}

func (w *SettlementWorker) recordProcessed() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.TotalProcessed++
	w.stats.LastProcessedAt = time.Now().UTC()
}

func (w *SettlementWorker) recordSettled(txID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.TotalSettled++
	w.stats.LastSettledTxID = txID
}

func (w *SettlementWorker) recordDuplicate() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.TotalDuplicates++
}

func (w *SettlementWorker) recordFailed() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.TotalFailed++
}

func (w *SettlementWorker) recordDLQ() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.TotalDLQ++
}

func (w *SettlementWorker) recordOCCRetries(count int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.TotalOCCRetries += int64(count)
}
