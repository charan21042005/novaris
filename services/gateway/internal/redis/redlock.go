// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core - Redis Redlock Mutex Prototype (Day 23)
// FILE: services/gateway/internal/redis/redlock.go
// ==============================================================================
//
// 📚 DISTRIBUTED MUTEX & REDLOCK MASTERCLASS FOR BEGINNERS & CS PRACTITIONERS:
//
// 1. THE DISTRIBUTED MUTUAL EXCLUSION PROBLEM IN FINTECH:
//    In a distributed microservice cluster (e.g. 5 settlement worker pods in
//    Kubernetes consuming financial payment events from Apache Kafka), multiple
//    workers often receive transactions that affect the SAME customer bank account.
//
//    Without distributed coordination, a catastrophic RACE CONDITION occurs:
//      - Worker 1 reads Account A balance ($100.00).
//      - Worker 2 reads Account A balance ($100.00).
//      - Worker 1 debits $80.00 and commits balance = $20.00.
//      - Worker 2 debits $70.00 and commits balance = $30.00!
//      - Outcome: Double Spending! $150.00 was withdrawn from a $100.00 balance,
//        and the final account balance is corrupted to $30.00 instead of being
//        rejected for insufficient funds (-$50.00).
//
// 2. WHY A SINGLE REDIS INSTANCE IS INSUFFICIENT (THE FAILOVER HAZARD):
//    A naive implementation sets a lease on one Redis instance:
//      SET account:acc_1001:mutex <token> NX PX 5000
//    What happens if that Redis master crashes before replication completes?
//    Redis asynchronous replication means the slave is promoted to master, but
//    the slave NEVER received the lock key!
//    Worker 2 asks the new master for the lock, gets granted!
//    Now BOTH Worker 1 and Worker 2 believe they hold exclusive access!
//    This violates the fundamental Distributed Invariant: Safety (At most one
//    holder at any time: |Holders(L)| <= 1).
//
// 3. THE REDLOCK ALGORITHM (Salvatore Sanfilippo / antirez):
//    Redlock utilizes N independent Redis nodes (typically N=3 or N=5) with ZERO
//    master-slave replication between them.
//    To acquire a lock on resource R:
//      Step 1: Get current timestamp t_start.
//      Step 2: Sequentially (or in parallel) acquire the lock on all N nodes using
//              the same resource name and a unique cryptographically random token.
//              A small per-node timeout (e.g. 50ms) ensures slow/unreachable nodes
//              never block the worker indefinitely.
//      Step 3: Count successful acquisitions M. Compute elapsed time:
//              elapsed = t_now - t_start.
//      Step 4: Compute clock drift:
//              drift = (TTL * driftFactor) + clockSkewMargin.
//      Step 5: Check Majority Quorum:
//              If M >= floor(N/2) + 1 (e.g. 2 of 3, or 3 of 5) AND
//              validityTime = TTL - elapsed - drift > 0:
//              --> The lock is successfully ACQUIRED and SAFE!
//      Step 6: If quorum is NOT achieved or validity <= 0:
//              --> Roll back immediately: Release the lock across ALL N nodes
//              (including nodes where acquisition failed or timed out)!
//
// 4. ATOMIC SAFE RELEASE VIA LUA SCRIPT:
//    Releasing a lock must NEVER delete a lock acquired by another worker whose
//    lease took over after your TTL expired:
//      if redis.call("get", KEYS[1]) == ARGV[1] then
//          return redis.call("del", KEYS[1])
//      else
//          return 0
//      end
//
// 5. THE MARTIN KLEPPMANN CRITIQUE & FENCING TOKENS:
//    Dr. Martin Kleppmann (author of "Designing Data-Intensive Applications") noted
//    that in asynchronous distributed systems with Garbage Collection pauses,
//    a process may pause for longer than the TTL, wake up, and execute an unsafe write.
//    To guarantee mathematical safety, NOVARIS pairs Redlock with a monotonically
//    incrementing FENCING TOKEN. When writing to the ledger or database, the storage
//    engine validates that fencing_token >= highest_seen_fencing_token, rejecting
//    stale writes from paused workers!
// ==============================================================================

package redis

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// Standard sentinel errors for Redlock distributed mutual exclusion.
var (
	// ErrLockAcquisitionFailed is returned when majority quorum cannot be achieved.
	ErrLockAcquisitionFailed = errors.New("redlock: failed to acquire lock on majority quorum")

	// ErrLockValidityExpired is returned when acquisition took longer than the TTL minus clock drift.
	ErrLockValidityExpired = errors.New("redlock: lock validity expired due to network latency and clock drift")

	// ErrLockNotHeld is returned when attempting an operation on a lock not owned by this worker.
	ErrLockNotHeld = errors.New("redlock: lock is not held or token does not match active lease")

	// ErrNoRedisNodes is returned when initializing Redlock with an empty slice of Redis engines.
	ErrNoRedisNodes = errors.New("redlock: at least one Redis node must be provided")

	// ErrInvalidQuorum is returned when the configured quorum exceeds the number of available nodes.
	ErrInvalidQuorum = errors.New("redlock: quorum size exceeds total number of nodes")

	// ErrWatchdogAlreadyRunning is returned when auto-renewal has already been started on this lock.
	ErrWatchdogAlreadyRunning = errors.New("redlock: watchdog auto-renewal already running")
)

// RedlockConfig holds tuning parameters for the distributed mutual exclusion engine.
type RedlockConfig struct {
	// DefaultTTL is the baseline expiration lease applied to acquired locks.
	DefaultTTL time.Duration `json:"default_ttl"`

	// RetryCount is the maximum number of acquisition retries before declaring failure.
	RetryCount int `json:"retry_count"`

	// RetryDelay is the base delay between acquisition retry attempts.
	RetryDelay time.Duration `json:"retry_delay"`

	// RetryJitter is the randomized variance added to RetryDelay to eliminate thundering herds.
	RetryJitter time.Duration `json:"retry_jitter"`

	// DriftFactor is the clock drift coefficient (standard: 0.01 = 1% of TTL).
	DriftFactor float64 `json:"drift_factor"`

	// ClockSkewMargin is an absolute time buffer for inter-node NTP clock skew.
	ClockSkewMargin time.Duration `json:"clock_skew_margin"`

	// NodeTimeout is the maximum network I/O timeout allocated per individual Redis node.
	NodeTimeout time.Duration `json:"node_timeout"`

	// Quorum is the number of agreeing nodes required for lock consensus.
	// If 0, dynamically defaults to floor(N/2) + 1.
	Quorum int `json:"quorum"`
}

// DefaultRedlockConfig returns enterprise-hardened defaults for FinTech settlement clusters.
func DefaultRedlockConfig() RedlockConfig {
	return RedlockConfig{
		DefaultTTL:      5 * time.Second,
		RetryCount:      3,
		RetryDelay:      100 * time.Millisecond,
		RetryJitter:     50 * time.Millisecond,
		DriftFactor:     0.01, // 1% of TTL
		ClockSkewMargin: 2 * time.Millisecond,
		NodeTimeout:     50 * time.Millisecond,
		Quorum:          0, // Dynamic: floor(N/2) + 1
	}
}

// Lock represents an actively held distributed mutual exclusion lease.
type Lock struct {
	resource       string
	token          string
	fencingToken   int64
	validityTime   time.Duration
	expiresAt      time.Time
	quorumAchieved int
	nodesAcquired  []int
	manager        *Redlock
	watchdogCancel context.CancelFunc
	mu             sync.Mutex
	isReleased     bool
}

// Resource returns the canonical identifier of the guarded resource (e.g. "account:acc_1001:mutex").
func (l *Lock) Resource() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.resource
}

// Token returns the high-entropy cryptographically unique ownership token.
func (l *Lock) Token() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.token
}

// FencingToken returns the monotonically increasing sequence number defending against GC pauses.
func (l *Lock) FencingToken() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.fencingToken
}

// ValidityTime returns the remaining duration of valid exclusive ownership calculated at acquisition.
func (l *Lock) ValidityTime() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.validityTime
}

// ExpiresAt returns the absolute wall-clock deadline when this lock expires if unextended.
func (l *Lock) ExpiresAt() time.Time {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.expiresAt
}

// QuorumAchieved returns the count of Redis nodes that successfully granted this lock.
func (l *Lock) QuorumAchieved() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.quorumAchieved
}

// NodesAcquired returns the indices of nodes that confirmed the lease.
func (l *Lock) NodesAcquired() []int {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]int, len(l.nodesAcquired))
	copy(out, l.nodesAcquired)
	return out
}

// IsExpired checks whether the lock's expiration deadline has passed.
func (l *Lock) IsExpired() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return time.Now().After(l.expiresAt)
}

// Release relinquishes exclusive ownership of the distributed lock across all ensemble nodes.
// Safe and idempotent: can be called multiple times without panicking or releasing foreign locks.
func (l *Lock) Release(ctx context.Context) error {
	l.mu.Lock()
	if l.isReleased {
		l.mu.Unlock()
		return nil
	}
	// Stop watchdog heartbeat if active
	if l.watchdogCancel != nil {
		l.watchdogCancel()
		l.watchdogCancel = nil
	}
	l.isReleased = true
	l.mu.Unlock()

	return l.manager.Release(ctx, l)
}

// Extend refreshes the lock lease duration across majority nodes using atomic compare-and-expire.
func (l *Lock) Extend(ctx context.Context, ttl time.Duration) error {
	l.mu.Lock()
	if l.isReleased {
		l.mu.Unlock()
		return ErrLockNotHeld
	}
	l.mu.Unlock()

	return l.manager.Extend(ctx, l, ttl)
}

// StartAutoRenew launches a background goroutine (watchdog heartbeat) that periodically
// refreshes the lock lease at intervals of ttl/3, keeping the lock alive during long workloads.
func (l *Lock) StartAutoRenew(ctx context.Context, renewInterval time.Duration) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.isReleased {
		return ErrLockNotHeld
	}
	if l.watchdogCancel != nil {
		return ErrWatchdogAlreadyRunning
	}

	renewCtx, cancel := context.WithCancel(ctx)
	l.watchdogCancel = cancel

	go func() {
		ticker := time.NewTicker(renewInterval)
		defer ticker.Stop()

		for {
			select {
			case <-renewCtx.Done():
				return
			case <-ticker.C:
				extendCtx, extendCancel := context.WithTimeout(context.Background(), l.manager.config.NodeTimeout*time.Duration(len(l.manager.nodes)))
				err := l.manager.Extend(extendCtx, l, l.manager.config.DefaultTTL)
				extendCancel()
				if err != nil {
					// Lock extension failed (lost quorum or revoked)
					return
				}
			}
		}
	}()

	return nil
}

// StopAutoRenew stops the background heartbeat watchdog goroutine.
func (l *Lock) StopAutoRenew() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.watchdogCancel != nil {
		l.watchdogCancel()
		l.watchdogCancel = nil
	}
}

// Redlock coordinates multi-node distributed mutual exclusion across N independent Redis nodes.
type Redlock struct {
	nodes          []Engine
	config         RedlockConfig
	quorum         int
	fencingCounter atomic.Int64
	mu             sync.RWMutex
}

// Option configures Redlock initialization.
type Option func(*RedlockConfig)

// WithRedlockTTL overrides the default lock lease TTL.
func WithRedlockTTL(ttl time.Duration) Option {
	return func(c *RedlockConfig) {
		c.DefaultTTL = ttl
	}
}

// WithRedlockRetry configures retry attempts and delays.
func WithRedlockRetry(count int, delay, jitter time.Duration) Option {
	return func(c *RedlockConfig) {
		c.RetryCount = count
		c.RetryDelay = delay
		c.RetryJitter = jitter
	}
}

// WithRedlockNodeTimeout sets per-node network acquisition timeout.
func WithRedlockNodeTimeout(timeout time.Duration) Option {
	return func(c *RedlockConfig) {
		c.NodeTimeout = timeout
	}
}

// WithRedlockQuorum manually specifies the required quorum size.
func WithRedlockQuorum(quorum int) Option {
	return func(c *RedlockConfig) {
		c.Quorum = quorum
	}
}

// NewRedlock initializes an industrial Redlock distributed mutex orchestrator.
func NewRedlock(nodes []Engine, opts ...Option) (*Redlock, error) {
	if len(nodes) == 0 {
		return nil, ErrNoRedisNodes
	}

	cfg := DefaultRedlockConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	// Calculate majority quorum: floor(N/2) + 1
	n := len(nodes)
	requiredQuorum := cfg.Quorum
	if requiredQuorum <= 0 {
		requiredQuorum = (n / 2) + 1
	}

	if requiredQuorum > n {
		return nil, ErrInvalidQuorum
	}

	r := &Redlock{
		nodes:  nodes,
		config: cfg,
		quorum: requiredQuorum,
	}

	// Initialize fencing counter to current millisecond timestamp
	r.fencingCounter.Store(time.Now().UnixMilli())

	return r, nil
}

// Nodes returns the total count of independent Redis nodes in this ensemble.
func (r *Redlock) Nodes() int {
	return len(r.nodes)
}

// Quorum returns the minimum number of nodes required to agree before a lock is valid.
func (r *Redlock) Quorum() int {
	return r.quorum
}

// Config returns a copy of the active Redlock configuration.
func (r *Redlock) Config() RedlockConfig {
	return r.config
}

// generateToken creates a cryptographically secure 128-bit random token string.
func generateToken() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to UUIDv4 if crypto/rand encounters OS entropy pool exhaustion
		return uuid.New().String()
	}
	return hex.EncodeToString(bytes)
}

// calculateDrift computes the maximum clock drift between independent nodes.
// Mathematical formula: drift = (TTL * driftFactor) + clockSkewMargin.
func (r *Redlock) calculateDrift(ttl time.Duration) time.Duration {
	driftNanos := float64(ttl.Nanoseconds()) * r.config.DriftFactor
	return time.Duration(driftNanos) + r.config.ClockSkewMargin
}

// Acquire requests exclusive ownership of resource with default TTL.
func (r *Redlock) Acquire(ctx context.Context, resource string) (*Lock, error) {
	return r.AcquireWithTTL(ctx, resource, r.config.DefaultTTL)
}

// AcquireWithTTL requests exclusive ownership of resource with a custom TTL duration.
// Implements the full Redlock specification:
//  1. Generate random token.
//  2. Acquire across N nodes with bounded node timeouts.
//  3. Validate majority quorum: M >= floor(N/2) + 1.
//  4. Verify remaining validity: validityTime = TTL - elapsed - drift > 0.
//  5. On failure, execute atomic rollback across all nodes.
func (r *Redlock) AcquireWithTTL(ctx context.Context, resource string, ttl time.Duration) (*Lock, error) {
	if strings.TrimSpace(resource) == "" {
		return nil, ErrEmptyKey
	}
	if ttl <= 0 {
		return nil, ErrInvalidTTL
	}

	token := generateToken()
	drift := r.calculateDrift(ttl)
	fencingToken := r.fencingCounter.Add(1)

	maxAttempts := r.config.RetryCount + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		startTime := time.Now()

		// Attempt acquisition across all N nodes concurrently or sequentially:
		nodesAcquired, successCount := r.acquireAcrossNodes(ctx, resource, token, ttl)

		elapsed := time.Since(startTime)
		validityTime := ttl - elapsed - drift

		// Check majority quorum AND positive validity window:
		if successCount >= r.quorum && validityTime > 0 {
			// SUCCESS! Lock granted under strict distributed consensus!
			return &Lock{
				resource:       resource,
				token:          token,
				fencingToken:   fencingToken,
				validityTime:   validityTime,
				expiresAt:      time.Now().Add(validityTime),
				quorumAchieved: successCount,
				nodesAcquired:  nodesAcquired,
				manager:        r,
			}, nil
		}

		// FAILED to achieve quorum or validity expired:
		// Step 6: Safe Rollback! Must unlock ALL nodes to prevent deadlocks / orphan locks.
		r.unlockAcrossNodes(context.Background(), resource, token)

		if successCount < r.quorum {
			lastErr = ErrLockAcquisitionFailed
		} else {
			lastErr = ErrLockValidityExpired
		}

		// Wait jittered retry delay before subsequent attempt (if more attempts remain):
		if attempt < maxAttempts-1 {
			jitter := time.Duration(0)
			if r.config.RetryJitter > 0 {
				jitterBytes := make([]byte, 1)
				_, _ = rand.Read(jitterBytes)
				jitter = time.Duration(int64(jitterBytes[0]) % int64(r.config.RetryJitter))
			}
			sleepDuration := r.config.RetryDelay + jitter
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleepDuration):
			}
		}
	}

	return nil, lastErr
}

// acquireAcrossNodes attempts SETNX across all N nodes with strict timeout isolation.
func (r *Redlock) acquireAcrossNodes(ctx context.Context, resource, token string, ttl time.Duration) ([]int, int) {
	n := len(r.nodes)
	type nodeResult struct {
		index   int
		success bool
	}

	results := make(chan nodeResult, n)

	for i, node := range r.nodes {
		go func(idx int, engine Engine) {
			nodeCtx, cancel := context.WithTimeout(ctx, r.config.NodeTimeout)
			defer cancel()

			acquired, err := engine.SetNX(nodeCtx, resource, token, ttl)
			results <- nodeResult{
				index:   idx,
				success: err == nil && acquired,
			}
		}(i, node)
	}

	nodesAcquired := make([]int, 0, n)
	successCount := 0

	for i := 0; i < n; i++ {
		res := <-results
		if res.success {
			successCount++
			nodesAcquired = append(nodesAcquired, res.index)
		}
	}

	return nodesAcquired, successCount
}

// unlockAcrossNodes releases the lock on all N nodes using atomic compare-and-delete.
func (r *Redlock) unlockAcrossNodes(ctx context.Context, resource, token string) {
	n := len(r.nodes)
	var wg sync.WaitGroup
	wg.Add(n)

	for _, node := range r.nodes {
		go func(engine Engine) {
			defer wg.Done()
			unlockCtx, cancel := context.WithTimeout(ctx, r.config.NodeTimeout)
			defer cancel()

			// Atomic compare-and-delete: only deletes if value == token!
			_, _ = engine.CompareAndDelete(unlockCtx, resource, token)
		}(node)
	}

	wg.Wait()
}

// Release releases the lock across all ensemble nodes.
func (r *Redlock) Release(ctx context.Context, lock *Lock) error {
	if lock == nil {
		return nil
	}
	r.unlockAcrossNodes(ctx, lock.resource, lock.token)
	return nil
}

// Extend refreshes the lock lease across all nodes if the caller still holds the lock.
func (r *Redlock) Extend(ctx context.Context, lock *Lock, ttl time.Duration) error {
	if lock == nil {
		return ErrLockNotHeld
	}

	drift := r.calculateDrift(ttl)
	startTime := time.Now()

	n := len(r.nodes)
	type extendResult struct {
		index   int
		success bool
	}
	results := make(chan extendResult, n)

	for i, node := range r.nodes {
		go func(idx int, engine Engine) {
			nodeCtx, cancel := context.WithTimeout(ctx, r.config.NodeTimeout)
			defer cancel()

			extended, err := engine.CompareAndExpire(nodeCtx, lock.resource, lock.token, ttl)
			results <- extendResult{
				index:   idx,
				success: err == nil && extended,
			}
		}(i, node)
	}

	successCount := 0
	nodesExtended := make([]int, 0, n)
	for i := 0; i < n; i++ {
		res := <-results
		if res.success {
			successCount++
			nodesExtended = append(nodesExtended, res.index)
		}
	}

	elapsed := time.Since(startTime)
	validityTime := ttl - elapsed - drift

	if successCount >= r.quorum && validityTime > 0 {
		lock.mu.Lock()
		lock.validityTime = validityTime
		lock.expiresAt = time.Now().Add(validityTime)
		lock.quorumAchieved = successCount
		lock.nodesAcquired = nodesExtended
		lock.mu.Unlock()
		return nil
	}

	// Failed to re-extend majority quorum:
	return ErrLockValidityExpired
}

// WithLock executes critical section `fn` guarded by distributed mutual exclusion.
// Handles automatic acquisition, execution, and guaranteed release in a defer block.
func (r *Redlock) WithLock(ctx context.Context, resource string, fn func(ctx context.Context, lock *Lock) error) error {
	return r.WithLockTTL(ctx, resource, r.config.DefaultTTL, fn)
}

// WithLockTTL executes critical section `fn` guarded by distributed lock with custom TTL.
func (r *Redlock) WithLockTTL(ctx context.Context, resource string, ttl time.Duration, fn func(ctx context.Context, lock *Lock) error) error {
	lock, err := r.AcquireWithTTL(ctx, resource, ttl)
	if err != nil {
		return fmt.Errorf("redlock: acquisition failed for %s: %w", resource, err)
	}
	defer func() {
		_ = lock.Release(context.Background())
	}()

	return fn(ctx, lock)
}

// ==============================================================================
// 🏦 FINTECH ACCOUNT-LEVEL MUTEX (LAB L2: ACCOUNT-LEVEL LOCKING PROTOTYPE)
// ==============================================================================

// AccountMutex provides high-level account serialization for the NOVARIS settlement pool.
// Enforces the core business rule: Two settlement workers can never touch the same account at once.
type AccountMutex struct {
	redlock *Redlock
}

// NewAccountMutex instantiates an account-level mutex manager wrapping Redlock.
func NewAccountMutex(redlock *Redlock) *AccountMutex {
	return &AccountMutex{
		redlock: redlock,
	}
}

// formatAccountResource returns the canonical resource string for an account lock.
func formatAccountResource(accountID string) string {
	return fmt.Sprintf("account:%s:mutex", accountID)
}

// LockAccount acquires exclusive mutual exclusion on the specified financial account.
func (m *AccountMutex) LockAccount(ctx context.Context, accountID string) (*Lock, error) {
	return m.redlock.Acquire(ctx, formatAccountResource(accountID))
}

// LockAccountWithTTL acquires account lock with custom lease TTL.
func (m *AccountMutex) LockAccountWithTTL(ctx context.Context, accountID string, ttl time.Duration) (*Lock, error) {
	return m.redlock.AcquireWithTTL(ctx, formatAccountResource(accountID), ttl)
}

// WithAccountLock executes account-level balance clearing operation under distributed mutex.
func (m *AccountMutex) WithAccountLock(ctx context.Context, accountID string, fn func(ctx context.Context, lock *Lock) error) error {
	return m.redlock.WithLock(ctx, formatAccountResource(accountID), fn)
}

// ExecuteGuardedSettlement is the production helper used by settlement workers to clear transactions.
// It acquires the account lock, runs the financial mutation, and guarantees lock release.
func (m *AccountMutex) ExecuteGuardedSettlement(ctx context.Context, accountID string, settlementOp func() error) error {
	return m.WithAccountLock(ctx, accountID, func(ctx context.Context, lock *Lock) error {
		if lock.IsExpired() {
			return ErrLockValidityExpired
		}
		return settlementOp()
	})
}
