// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 31: OCC Refinement)
// FILE: services/gateway/internal/occ/retry.go
// ==============================================================================
//
// 📚 OPTIMISTIC CONCURRENCY CONTROL (OCC) RETRY-ON-CONFLICT MASTERCLASS:
//
// 1. WHY DAY 31 REFINES DAY 09'S OCC PROTOTYPE:
//    Back on Day 09 (`services/gateway/occ.go`), we proved that:
//      UPDATE accounts SET balance_cents = balance_cents - $1, version = version + 1
//      WHERE id = $2 AND version = $3 AND balance_cents >= $1;
//    prevents Lost Updates and Double-Spending because PostgreSQL returns `0` rows
//    affected whenever another transaction incremented `version` first.
//
//    However, rejecting a conflicting write immediately returns an error to the caller.
//    If 32 legitimate customers or checkout retries touch a busy merchant account at
//    the exact same millisecond, rejecting writes turns harmless concurrency into failed
//    payments ("dead ends")!
//
// 2. POSTGRESQL MVCC & TWO REAL COLLISION MODES (RESOURCE R1):
//    Under PostgreSQL Multi-Version Concurrency Control (MVCC):
//      - Mode A (`READ COMMITTED` CAS): Two workers read `version = 5`. Worker A commits
//        first (`version -> 6`). Worker B's conditional `WHERE version = 5` matches 0 rows
//        -> returns `ErrOptimisticLockConflict`.
//      - Mode B (`REPEATABLE READ / SERIALIZABLE`): PostgreSQL throws driver error
//        SQLSTATE `40001` ("could not serialize access due to concurrent update") or `40P01`
//        ("deadlock detected"). Both are strictly TRANSIENT serialization conflicts!
//
// 3. THE SAFE AUTOMATIC RETRY LOOP ("TURN REJECTION INTO SAFE RESOLUTION"):
//    Unlike blind network retries, retrying an OCC/MVCC conflict MUST follow 4 rules:
//      a) Re-read FRESH database state + FRESH `version` on EVERY attempt (never retry stale version!).
//      b) Only retry strictly transient concurrency conflicts (`IsRetryableConflict(err)`).
//         Domain errors (`ErrInsufficientFunds`, `ErrAccountNotFound`, `ErrDuplicateTransaction`)
//         and `context.Canceled` abort immediately on attempt #1 without wasting budget!
//      c) Apply Exponential Backoff + Full Crypto-Random Jitter:
//            delay = rand(0, min(MaxBackoff, BaseBackoff * 2^(attempt-1)))
//         Why Full Jitter? If 20 workers collide at t=0ms and ALL sleep the exact same 10ms,
//         they smash into the database together again at t=10ms (thundering herd livelock)!
//         Full jitter scatters workers smoothly across [0, window] so all succeed rapidly.
//      d) Guard every balance ledger write with conservation invariants (`Sum(Debits) == Sum(Credits)`).
// ==============================================================================

package occ

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Domain sentinels shared cleanly across Gateway OCC SQL handlers, SettlementWorker, and verifiers.
var (
	// ErrOptimisticLockConflict indicates a Compare-And-Swap write matched 0 rows (stale `version`).
	ErrOptimisticLockConflict = errors.New("occ: optimistic lock conflict (row version changed concurrently)")

	// ErrSerializationFailure mirrors PostgreSQL MVCC SQLSTATE 40001 serialization conflict.
	ErrSerializationFailure = errors.New("occ: database MVCC serialization failure (SQLSTATE 40001)")

	// ErrDeadlockDetected mirrors PostgreSQL SQLSTATE 40P01 lock graph deadlock abort.
	ErrDeadlockDetected = errors.New("occ: database deadlock detected (SQLSTATE 40P01)")

	// ErrMaxRetriesExceeded indicates every configured backoff attempt collided before committing.
	ErrMaxRetriesExceeded = errors.New("occ: maximum retry attempts exceeded under contention")

	// ErrInsufficientFunds is a NON-RETRYABLE terminal business rejection (`balance < amount`).
	ErrInsufficientFunds = errors.New("occ: insufficient funds for debit")

	// ErrAccountNotFound is a NON-RETRYABLE terminal lookup failure.
	ErrAccountNotFound = errors.New("occ: account not found")

	// ErrInvalidAmount is a NON-RETRYABLE validation failure (`amount <= 0`).
	ErrInvalidAmount = errors.New("occ: transfer amount must be strictly positive")

	// ErrSelfTransferDenied prevents debits and credits against the identical account UUID.
	ErrSelfTransferDenied = errors.New("occ: sender and recipient account IDs must be distinct")

	// ErrDuplicateTransaction indicates idempotent deduplication (`txID` already settled).
	ErrDuplicateTransaction = errors.New("occ: transaction already settled (idempotent duplicate)")
)

// RetryPolicy configures bounded exponential backoff with full cryptographic jitter for OCC conflicts.
type RetryPolicy struct {
	// MaxAttempts is the total number of executions (initial try + retries). Defaults to 8 if <= 0.
	MaxAttempts int `json:"max_attempts"`

	// BaseBackoff controls the initial random jitter ceiling after conflict #1. Defaults to 2ms if <= 0.
	BaseBackoff time.Duration `json:"base_backoff"`

	// MaxBackoff caps exponential growth so tail latency stays bounded under burst load. Defaults to 80ms.
	MaxBackoff time.Duration `json:"max_backoff"`
}

// DefaultRetryPolicy returns battle-tested production defaults balancing fast contention resolution
// against bounded HTTP/Kafka worker tail latency (~0-250ms total worst-case wait budget).
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 8,
		BaseBackoff: 2 * time.Millisecond,
		MaxBackoff:  80 * time.Millisecond,
	}
}

// normalized fills unset/non-positive policy fields safely so callers cannot hit div-by-zero or infinite loops.
func (p RetryPolicy) normalized() RetryPolicy {
	if p.MaxAttempts <= 0 {
		p.MaxAttempts = 8
	}
	if p.BaseBackoff <= 0 {
		p.BaseBackoff = 2 * time.Millisecond
	}
	if p.MaxBackoff < p.BaseBackoff {
		p.MaxBackoff = p.BaseBackoff * 16
	}
	return p
}

// RetryMetrics exposes transparent observability telemetry for every `ExecuteWithRetry` execution.
type RetryMetrics struct {
	Attempts          int           `json:"attempts"`
	ConflictsDetected int           `json:"conflicts_detected"`
	Succeeded         bool          `json:"succeeded"`
	Exhausted         bool          `json:"exhausted"`
	TotalBackoff      time.Duration `json:"total_backoff"`
}

// IsRetryableConflict reports whether `err` represents a transient OCC version collision or
// PostgreSQL MVCC serialization/deadlock error safe to retry with freshly loaded state.
//
// ⚙️ Beginner Education Note:
// Notice we return `false` for `ErrInsufficientFunds`, `ErrAccountNotFound`, `ErrDuplicateTransaction`,
// and context cancellation! Retrying a bounced check ("not enough money") 8 times wastes CPU and
// creates duplicate failure logs; ONLY transient concurrency collisions earn automatic retries.
func IsRetryableConflict(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrOptimisticLockConflict) ||
		errors.Is(err, ErrSerializationFailure) ||
		errors.Is(err, ErrDeadlockDetected) {
		return true
	}

	// Detect PostgreSQL driver error strings across pgx/lib/pq without coupling this utility to a DB driver.
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "sqlstate 40001") ||
		strings.Contains(msg, "(40001)") ||
		strings.Contains(msg, "could not serialize access") ||
		strings.Contains(msg, "sqlstate 40p01") ||
		strings.Contains(msg, "deadlock detected") ||
		strings.Contains(msg, "optimistic lock conflict")
}

// cryptoJitterDuration picks an unbiased uniform duration in `[0, maxDelay)` using `crypto/rand`.
// Unlike global `math/rand`, `crypto/rand` avoids shared mutex contention across 100 goroutines.
func cryptoJitterDuration(maxDelay time.Duration) time.Duration {
	if maxDelay <= 1 {
		return 0
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return maxDelay / 2
	}
	val := binary.LittleEndian.Uint64(buf[:])
	return time.Duration(val % uint64(maxDelay))
}

// computeFullJitterDelay computes exponential cap `min(MaxBackoff, BaseBackoff * 2^(conflictIdx-1))`
// and draws uniformly within `[0, cap)` (AWS "Full Jitter" algorithm proven optimal against herd spikes).
//
// ⚙️ Beginner Formula Walkthrough:
//   - Suppose BaseBackoff = 2ms, MaxBackoff = 80ms:
//     * Conflict #1 (shift=0): cap = 2ms  -> sleeps random [0ms, 2ms)
//     * Conflict #2 (shift=1): cap = 4ms  -> sleeps random [0ms, 4ms)
//     * Conflict #3 (shift=2): cap = 8ms  -> sleeps random [0ms, 8ms)
//     * Conflict #6 (shift=5): cap = 64ms -> sleeps random [0ms, 64ms)
//     * Conflict #7+: capped cleanly at MaxBackoff = 80ms (and shift clamped <= 10 to prevent int64 wrap!).
func computeFullJitterDelay(policy RetryPolicy, conflictIdx int) time.Duration {
	if conflictIdx < 1 {
		conflictIdx = 1
	}
	shift := conflictIdx - 1
	if shift > 10 {
		shift = 10 // Prevent int64 duration bit-shift overflow cleanly
	}
	capDelay := policy.BaseBackoff * time.Duration(1<<uint(shift))
	if capDelay > policy.MaxBackoff || capDelay <= 0 {
		capDelay = policy.MaxBackoff
	}
	return cryptoJitterDuration(capDelay)
}

// ExecuteWithRetry runs `op(attempt)` up to `policy.MaxAttempts` times whenever `op` fails with a
// retryable OCC/MVCC conflict (`IsRetryableConflict`). Non-retryable domain errors abort immediately.
//
// Parameter `classifyErr` is optional: when non-nil, callers can inject custom wrapped sentinels
// (such as `package main`'s `ErrOptimisticLockConflict` alongside `internal/occ`'s sentinels).
func ExecuteWithRetry[T any](
	ctx context.Context,
	policy RetryPolicy,
	classifyErr func(error) bool,
	op func(attempt int) (T, error),
) (T, RetryMetrics, error) {
	var zero T
	p := policy.normalized()
	metrics := RetryMetrics{}

	for attempt := 1; attempt <= p.MaxAttempts; attempt++ {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, metrics, ctxErr
		}

		metrics.Attempts = attempt
		res, err := op(attempt)
		if err == nil {
			metrics.Succeeded = true
			return res, metrics, nil
		}

		retryable := IsRetryableConflict(err) || (classifyErr != nil && classifyErr(err))
		if !retryable {
			// Terminal domain/driver failure -> fail fast cleanly without pointless backoff!
			return zero, metrics, err
		}

		metrics.ConflictsDetected++
		if attempt == p.MaxAttempts {
			metrics.Exhausted = true
			return zero, metrics, fmt.Errorf("%w: exhausted %d attempts after %d conflicts: %v",
				ErrMaxRetriesExceeded, p.MaxAttempts, metrics.ConflictsDetected, err)
		}

		delay := computeFullJitterDelay(p, attempt)
		metrics.TotalBackoff += delay

		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return zero, metrics, ctx.Err()
			case <-timer.C:
			}
		}
	}

	metrics.Exhausted = true
	return zero, metrics, ErrMaxRetriesExceeded
}

// ==============================================================================
// MVCC + OCC IN-MEMORY DOUBLE-ENTRY LEDGER ENGINE (Zero-Dependency Lab Store)
// ==============================================================================

// VersionedAccount represents a financial ledger row storing integer cents plus a monotonic `Version`.
type VersionedAccount struct {
	ID           string `json:"id"`
	BalanceCents int64  `json:"balance_cents"`
	Version      int64  `json:"version"`
}

// JournalEntry captures one immutable accounting leg (`DEBIT` or `CREDIT`).
type JournalEntry struct {
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	EntryType     string `json:"entry_type"`
	AmountCents   int64  `json:"amount_cents"`
}

// TransferOutcome summarizes an atomic double-entry settlement committed via OCC.
type TransferOutcome struct {
	TransactionID    string       `json:"transaction_id"`
	PayerID          string       `json:"payer_id"`
	PayeeID          string       `json:"payee_id"`
	AmountCents      int64        `json:"amount_cents"`
	PayerNewVersion  int64        `json:"payer_new_version"`
	PayeeNewVersion  int64        `json:"payee_new_version"`
	RetryStats       RetryMetrics `json:"retry_stats"`
}

// VersionedLedgerStore models PostgreSQL MVCC row versioning + double-entry OCC semantics
// hermetically in Go memory so Day 31 can prove contention resolution with zero external DB flakiness.
type VersionedLedgerStore struct {
	mu           sync.RWMutex
	accounts     map[string]*VersionedAccount
	transactions map[string]bool
	journal      []JournalEntry
	conflicts    atomic.Int64
	commits      atomic.Int64
}

// NewVersionedLedgerStore constructs an empty MVCC/OCC simulation ledger.
func NewVersionedLedgerStore(initialBalances map[string]int64) *VersionedLedgerStore {
	accts := make(map[string]*VersionedAccount, len(initialBalances))
	for id, bal := range initialBalances {
		accts[id] = &VersionedAccount{
			ID:           id,
			BalanceCents: bal,
			Version:      1,
		}
	}
	return &VersionedLedgerStore{
		accounts:     accts,
		transactions: make(map[string]bool),
		journal:      make([]JournalEntry, 0),
	}
}

// SnapshotAccount returns an immutable copy of `(BalanceCents, Version)` without holding locks
// across application compute—mirroring SQL MVCC `SELECT balance_cents, version FROM accounts`.
func (s *VersionedLedgerStore) SnapshotAccount(id string) (VersionedAccount, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	acc, exists := s.accounts[id]
	if !exists {
		return VersionedAccount{}, fmt.Errorf("%w: %s", ErrAccountNotFound, id)
	}
	return *acc, nil
}

// TotalConflictsObserved returns how many optimistic version mismatches occurred across this store.
func (s *VersionedLedgerStore) TotalConflictsObserved() int64 {
	return s.conflicts.Load()
}

// TotalCommitsSucceeded returns how many atomic double-entry settlements committed cleanly.
func (s *VersionedLedgerStore) TotalCommitsSucceeded() int64 {
	return s.commits.Load()
}

// AuditDoubleEntryConservation computes `TotalDebits - TotalCredits` across every journal row.
// Must ALWAYS equal `0` regardless of how many concurrent OCC retries ran!
func (s *VersionedLedgerStore) AuditDoubleEntryConservation() (debits, credits int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, je := range s.journal {
		if je.EntryType == "DEBIT" {
			debits += je.AmountCents
		} else if je.EntryType == "CREDIT" {
			credits += je.AmountCents
		}
	}
	return debits, credits
}

// TransferOnceOCC executes a single Compare-And-Swap double-entry transfer matching exact
// `expectedPayerVer` and `expectedPayeeVer` against current storage versions.
// Mirrors PostgreSQL `UPDATE ... WHERE id = $id AND version = $expectedVersion` atomicity!
func (s *VersionedLedgerStore) TransferOnceOCC(
	ctx context.Context,
	txID, payerID, payeeID string,
	amountCents int64,
	expectedPayerVer, expectedPayeeVer int64,
) (TransferOutcome, error) {
	if err := ctx.Err(); err != nil {
		return TransferOutcome{}, err
	}
	if amountCents <= 0 {
		return TransferOutcome{}, ErrInvalidAmount
	}
	if payerID == payeeID {
		return TransferOutcome{}, ErrSelfTransferDenied
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.transactions[txID] {
		return TransferOutcome{}, ErrDuplicateTransaction
	}

	payer, ok := s.accounts[payerID]
	if !ok {
		return TransferOutcome{}, fmt.Errorf("%w: payer %s", ErrAccountNotFound, payerID)
	}
	payee, ok := s.accounts[payeeID]
	if !ok {
		return TransferOutcome{}, fmt.Errorf("%w: payee %s", ErrAccountNotFound, payeeID)
	}

	// OCC Version Verification (PostgreSQL `WHERE version = $expected` invariant):
	if payer.Version != expectedPayerVer {
		s.conflicts.Add(1)
		return TransferOutcome{}, fmt.Errorf("%w: payer=%s expected=%d actual=%d",
			ErrOptimisticLockConflict, payerID, expectedPayerVer, payer.Version)
	}
	if payee.Version != expectedPayeeVer {
		s.conflicts.Add(1)
		return TransferOutcome{}, fmt.Errorf("%w: payee=%s expected=%d actual=%d",
			ErrOptimisticLockConflict, payeeID, expectedPayeeVer, payee.Version)
	}

	// Non-retryable financial invariant (`balance >= amount`):
	if payer.BalanceCents < amountCents {
		return TransferOutcome{}, fmt.Errorf("%w: balance=%d < required=%d",
			ErrInsufficientFunds, payer.BalanceCents, amountCents)
	}

	// Atomic commit: mutate balances, bump BOTH versions monotonically, record balanced journal!
	payer.BalanceCents -= amountCents
	payer.Version++
	payee.BalanceCents += amountCents
	payee.Version++
	s.transactions[txID] = true
	s.journal = append(s.journal,
		JournalEntry{TransactionID: txID, AccountID: payerID, EntryType: "DEBIT", AmountCents: amountCents},
		JournalEntry{TransactionID: txID, AccountID: payeeID, EntryType: "CREDIT", AmountCents: amountCents},
	)
	s.commits.Add(1)

	return TransferOutcome{
		TransactionID:   txID,
		PayerID:         payerID,
		PayeeID:         payeeID,
		AmountCents:     amountCents,
		PayerNewVersion: payer.Version,
		PayeeNewVersion: payee.Version,
	}, nil
}

// TransferWithAutoRetry solves Lab L2 & Lab L3 directly: on every `ErrOptimisticLockConflict`,
// automatically re-snapshots fresh `(payerVer, payeeVer)` and retries with full jitter backoff
// until the conflict resolves cleanly without dropping any transfer or losing a single cent.
//
// Parameter `preCommitHook` (optional) lets tests yield or inject concurrent interference between
// snapshot read and conditional commit—exposing real OCC version collisions cleanly!
func (s *VersionedLedgerStore) TransferWithAutoRetry(
	ctx context.Context,
	txID, payerID, payeeID string,
	amountCents int64,
	policy RetryPolicy,
	preCommitHook func(attempt int),
) (TransferOutcome, error) {
	outcome, metrics, err := ExecuteWithRetry(ctx, policy, nil, func(attempt int) (TransferOutcome, error) {
		payerSnap, err := s.SnapshotAccount(payerID)
		if err != nil {
			return TransferOutcome{}, err
		}
		payeeSnap, err := s.SnapshotAccount(payeeID)
		if err != nil {
			return TransferOutcome{}, err
		}

		// Expose real MVCC read->compute->write window when verifying heavy concurrency!
		if preCommitHook != nil {
			preCommitHook(attempt)
		}

		return s.TransferOnceOCC(ctx, txID, payerID, payeeID, amountCents, payerSnap.Version, payeeSnap.Version)
	})
	outcome.RetryStats = metrics
	return outcome, err
}
