// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: Circuit Breaker)
// FILE: services/gateway/internal/resilience/circuit_breaker.go
// ==============================================================================
//
// 📚 MARTIN FOWLER CIRCUIT BREAKER PATTERN MASTERCLASS FOR BEGINNERS:
//
// 1. THE CASCADING FAILURE PROBLEM IN MICROSERVICES:
//    Suppose NOVARIS calls a downstream dependency (e.g., Phase 4 Python ONNX Fraud
//    Scoring pods or an external bank card rail). Under healthy conditions, calls take
//    ~8 milliseconds. Now imagine the Fraud ML pod freezes due to GPU/GIL exhaustion:
//      - Without a Circuit Breaker: Every payment goroutine waits the full timeout
//        (say 2 seconds!) holding HTTP sockets, RAM, and DB connections open.
//        At 5,000 TPS, 10,000 goroutines pile up in 2 seconds -> API Gateway crashes!
//
// 2. HOW AN ELECTRICAL HOUSE CIRCUIT BREAKER SOLVES THIS IN SOFTWARE (RESOURCE R1):
//    Like a fuse box in your home protecting wiring from burning down during a short
//    circuit, a software Circuit Breaker wraps every risky call in a 3-state machine:
//
//      ┌─────────────────────────────────────────────────────────────────────────┐
//      │                            🟢 STATE: CLOSED                             │
//      │  Normal mode: requests flow straight through to the Fraud ML service.   │
//      │  Tracks consecutive failures AND sliding-window failure percentage.     │
//      └───────────────────────────────────┬─────────────────────────────────────┘
//                                          │ Failure threshold crossed!
//                                          ▼
//      ┌─────────────────────────────────────────────────────────────────────────┐
//      │                             🔴 STATE: OPEN                              │
//      │  Trip mode (FAIL-FAST): rejects requests in nanoseconds (ErrCircuitOpen)│
//      │  WITHOUT touching the broken downstream service! Lets Fraud pods heal!  │
//      └───────────────────────────────────┬─────────────────────────────────────┘
//                                          │ CooldownTimeout expires
//                                          ▼
//      ┌─────────────────────────────────────────────────────────────────────────┐
//      │                          🟡 STATE: HALF-OPEN                            │
//      │  Canary probe mode: allows strictly `HalfOpenMaxProbes` test requests. │
//      │  • Any probe fails?      --> Immediately re-trips back to 🔴 OPEN!      │
//      │  • N probes succeed?     --> Resets counters -> heals back to 🟢 CLOSED!│
//      └─────────────────────────────────────────────────────────────────────────┘
//
// 3. CRITICAL DESIGN RULES IMPLEMENTED HERE:
//    - Lock-free invocation: Mutex is held ONLY nanoseconds around state transitions,
//      NEVER across downstream network I/O (`fn(ctx)` runs in full concurrency!).
//    - Dual trip triggers: Supports consecutive failures AND sliding-window failure rate
//      plus slow-call SLA latency tracking (`SlowCallThreshold`).
//    - Half-open stampede guard: Tracks in-flight canary probe count strictly so 1,000
//      concurrent callers waking at cooldown expiry cannot overwhelm the recovering service!
//    - Deterministic virtual clock hook (`WithClock`): Allows instant 0ms chaos verification.
// ==============================================================================

package resilience

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Domain sentinel errors returned by CircuitBreaker.
var (
	// ErrCircuitOpen is returned immediately (fail-fast) while the breaker sits in OPEN state
	// without invoking the downstream dependency.
	ErrCircuitOpen = errors.New("resilience: circuit breaker is OPEN (fail-fast)")

	// ErrHalfOpenProbeLimitReached is returned when extra concurrent callers arrive while
	// Half-Open probe slots are already occupied testing dependency recovery.
	ErrHalfOpenProbeLimitReached = errors.New("resilience: circuit breaker HALF-OPEN probe limit reached")

	// ErrInvalidBreakerConfig signals invalid negative/zero policy bounds during initialization.
	ErrInvalidBreakerConfig = errors.New("resilience: invalid circuit breaker configuration")
)

// State represents the three canonical Martin Fowler CircuitBreaker lifecycle modes.
type State string

const (
	StateClosed   State = "CLOSED"
	StateOpen     State = "OPEN"
	StateHalfOpen State = "HALF_OPEN"
)

// TelemetrySnapshot provides a thread-safe point-in-time read of breaker health & counters
// (ready for Prometheus metrics & CLI audit dashboards).
type TelemetrySnapshot struct {
	Name                 string    `json:"name"`
	State                State     `json:"state"`
	ConsecutiveFailures  int       `json:"consecutive_failures"`
	ConsecutiveSuccesses int       `json:"consecutive_successes"`
	WindowFailures       int       `json:"window_failures"`
	WindowTotal          int       `json:"window_total"`
	TotalRequests        int64     `json:"total_requests"`
	TotalSucceeded       int64     `json:"total_succeeded"`
	TotalFailed          int64     `json:"total_failed"`
	TotalSlowCalls       int64     `json:"total_slow_calls"`
	TotalRejectedOpen    int64     `json:"total_rejected_open"`
	TripCount            int64     `json:"trip_count"`
	RecoveryCount        int64     `json:"recovery_count"`
	LastStateChange      time.Time `json:"last_state_change"`
	OpenUntil            time.Time `json:"open_until,omitempty"`
}

// Config tunes trip thresholds, sliding-window sample rules, cooldown, and Half-Open recovery.
type Config struct {
	// Name identifies the protected downstream dependency (e.g. "fraud-ml-scorer").
	Name string

	// FailureThreshold trips CLOSED -> OPEN after N consecutive errors/slow calls (default: 5).
	FailureThreshold int

	// SlidingWindowSize tracks the latest W outcomes for failure-rate tripping (`0` disables rate check).
	SlidingWindowSize int

	// FailureRateThreshold trips CLOSED -> OPEN when window reaches MinimumWindowSamples AND
	// (failures / samples) >= FailureRateThreshold (e.g. 0.50 = 50% error rate).
	FailureRateThreshold float64

	// MinimumWindowSamples prevents tripping on tiny traffic (e.g. 1 failure out of 1 call).
	MinimumWindowSamples int

	// CooldownTimeout specifies how long OPEN stays tripped before allowing a HALF-OPEN probe (default: 30s).
	CooldownTimeout time.Duration

	// HalfOpenMaxProbes limits simultaneous test calls permitted inside HALF-OPEN (default: 1).
	HalfOpenMaxProbes int

	// HalfOpenSuccessTarget specifies consecutive probe successes needed to transition HALF-OPEN -> CLOSED.
	HalfOpenSuccessTarget int

	// SlowCallThreshold counts responses slower than this SLA duration (when > 0) as degraded failures!
	SlowCallThreshold time.Duration

	// ShouldTrip lets callers filter out client validation errors (default: every non-nil error trips).
	ShouldTrip func(error) bool

	// OnStateChange fires cleanly outside the mutex lock on every state transition for observability.
	OnStateChange func(from, to State, snap TelemetrySnapshot)

	// Now provides a clock function (defaults to `time.Now`; overrideable for deterministic tests).
	Now func() time.Time
}

// DefaultConfig returns production-ready defaults tuned for NOVARIS downstream ML scoring SLAs.
func DefaultConfig(name string) Config {
	if name == "" {
		name = "downstream-dependency"
	}
	return Config{
		Name:                  name,
		FailureThreshold:      5,
		SlidingWindowSize:     10,
		FailureRateThreshold:  0.50,
		MinimumWindowSamples:  5,
		CooldownTimeout:       30 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 2,
		SlowCallThreshold:     0,
		Now:                   time.Now,
	}
}

// CircuitBreaker implements the thread-safe Martin Fowler Closed -> Open -> Half-Open state machine.
type CircuitBreaker struct {
	cfg Config
	mu  sync.Mutex

	state                State
	openedAt             time.Time
	lastStateChange      time.Time
	consecutiveFailures  int
	consecutiveSuccesses int
	halfOpenInFlight     int

	// Circular ring buffer recording latest SlidingWindowSize call outcomes (true = failed/slow).
	window    []bool
	windowPos int
	windowLen int

	totalRequests     int64
	totalSucceeded    int64
	totalFailed       int64
	totalSlowCalls    int64
	totalRejectedOpen int64
	tripCount         int64
	recoveryCount     int64
}

// NewCircuitBreaker validates `cfg` and constructs a ready-to-use `StateClosed` breaker.
func NewCircuitBreaker(cfg Config) (*CircuitBreaker, error) {
	if cfg.Name == "" {
		cfg.Name = "downstream-dependency"
	}
	if cfg.FailureThreshold < 0 || cfg.SlidingWindowSize < 0 || cfg.CooldownTimeout < 0 ||
		cfg.HalfOpenMaxProbes < 0 || cfg.HalfOpenSuccessTarget < 0 {
		return nil, fmt.Errorf("%w: negative configuration thresholds disallowed", ErrInvalidBreakerConfig)
	}
	if cfg.FailureRateThreshold < 0 || cfg.FailureRateThreshold > 1 {
		return nil, fmt.Errorf("%w: failure rate must lie within [0.0, 1.0]", ErrInvalidBreakerConfig)
	}
	if cfg.FailureThreshold == 0 && cfg.SlidingWindowSize == 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.CooldownTimeout == 0 {
		cfg.CooldownTimeout = 30 * time.Second
	}
	if cfg.HalfOpenMaxProbes == 0 {
		cfg.HalfOpenMaxProbes = 1
	}
	if cfg.HalfOpenSuccessTarget == 0 {
		cfg.HalfOpenSuccessTarget = 1
	}
	if cfg.SlidingWindowSize > 0 && cfg.MinimumWindowSamples <= 0 {
		cfg.MinimumWindowSamples = cfg.SlidingWindowSize
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}

	now := cfg.Now()
	var ring []bool
	if cfg.SlidingWindowSize > 0 {
		ring = make([]bool, cfg.SlidingWindowSize)
	}

	return &CircuitBreaker{
		cfg:             cfg,
		state:           StateClosed,
		lastStateChange: now,
		window:          ring,
	}, nil
}

// State returns the effective live state (promoting OPEN -> HALF_OPEN cleanly if cooldown elapsed).
func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	promoted, snap, hook := cb.maybePromoteOpenToHalfOpenLocked(cb.cfg.Now())
	st := cb.state
	cb.mu.Unlock()

	if promoted && hook != nil {
		hook(StateOpen, StateHalfOpen, snap)
	}
	return st
}

// Snapshot captures a consistent point-in-time read of all breaker counters and sliding window state.
func (cb *CircuitBreaker) Snapshot() TelemetrySnapshot {
	cb.mu.Lock()
	promoted, promoSnap, hook := cb.maybePromoteOpenToHalfOpenLocked(cb.cfg.Now())
	snap := cb.snapshotLocked()
	cb.mu.Unlock()

	if promoted && hook != nil {
		hook(StateOpen, StateHalfOpen, promoSnap)
	}
	return snap
}

// Reset manually restores the breaker cleanly back to `StateClosed` clearing accumulated failures.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	from := cb.state
	cb.resetToClosedLocked(cb.cfg.Now(), false)
	snap := cb.snapshotLocked()
	hook := cb.cfg.OnStateChange
	cb.mu.Unlock()

	if from != StateClosed && hook != nil {
		hook(from, StateClosed, snap)
	}
}

// Execute runs `fn(ctx)` protected by the CircuitBreaker FSM.
//
// ⚙️ Execution Phases (Zero Lock Held During I/O):
//  1. Pre-Flight Admission (`beforeCall`): Check Closed vs Open (reject immediately!) vs Half-Open
//     (admit up to `HalfOpenMaxProbes` test requests; excess receive `ErrHalfOpenProbeLimitReached`).
//  2. Execute Downstream Call: Invoke `fn(ctx)` OUTSIDE `cb.mu` so healthy concurrent goroutines
//     run at full parallel CPU speed!
//  3. Post-Call Accounting (`afterCall`): Measure elapsed duration (`SlowCallThreshold` check),
//     update sliding window/counters, and transition FSM cleanly (`Closed->Open` or `Half-Open->Closed/Open`).
func Execute[T any](cb *CircuitBreaker, ctx context.Context, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	if cb == nil {
		return zero, fmt.Errorf("%w: nil CircuitBreaker passed to Execute", ErrInvalidBreakerConfig)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return zero, ctxErr
	}

	generation, err := cb.beforeCall()
	if err != nil {
		return zero, err
	}

	start := cb.cfg.Now()
	res, callErr := fn(ctx)
	dur := cb.cfg.Now().Sub(start)

	cb.afterCall(generation, callErr, dur)
	if callErr != nil {
		return res, callErr
	}
	return res, nil
}

// beforeCall runs inside `cb.mu` to gate admission before executing downstream I/O.
func (cb *CircuitBreaker) beforeCall() (State, error) {
	cb.mu.Lock()
	now := cb.cfg.Now()
	cb.totalRequests++

	promoted, promoSnap, hook := cb.maybePromoteOpenToHalfOpenLocked(now)

	var (
		admitted State
		err      error
	)

	switch cb.state {
	case StateClosed:
		admitted = StateClosed

	case StateOpen:
		// FAIL-FAST PERIMETER: Reject without calling downstream service!
		cb.totalRejectedOpen++
		admitted = StateOpen
		err = fmt.Errorf("%w: %s cooldown until %s",
			ErrCircuitOpen, cb.cfg.Name, cb.openedAt.Add(cb.cfg.CooldownTimeout).Format(time.RFC3339))

	case StateHalfOpen:
		// Guard against thundering-herd probe stampede while testing recovery.
		if cb.halfOpenInFlight >= cb.cfg.HalfOpenMaxProbes {
			cb.totalRejectedOpen++
			admitted = StateHalfOpen
			err = fmt.Errorf("%w: %s active probes=%d/%d",
				ErrHalfOpenProbeLimitReached, cb.cfg.Name, cb.halfOpenInFlight, cb.cfg.HalfOpenMaxProbes)
		} else {
			cb.halfOpenInFlight++
			admitted = StateHalfOpen
		}
	default:
		admitted = cb.state
	}
	cb.mu.Unlock()

	if promoted && hook != nil {
		hook(StateOpen, StateHalfOpen, promoSnap)
	}
	return admitted, err
}

// afterCall records outcome metrics and fires any required FSM transitions cleanly outside `cb.mu`.
func (cb *CircuitBreaker) afterCall(admittedState State, callErr error, elapsed time.Duration) {
	var (
		transitioned bool
		fromState    State
		toState      State
		snap         TelemetrySnapshot
		hook         func(State, State, TelemetrySnapshot)
	)

	cb.mu.Lock()
	now := cb.cfg.Now()

	if admittedState == StateHalfOpen && cb.halfOpenInFlight > 0 {
		cb.halfOpenInFlight--
	}

	isSlow := cb.cfg.SlowCallThreshold > 0 && elapsed > cb.cfg.SlowCallThreshold
	if isSlow {
		cb.totalSlowCalls++
	}

	trippableErr := callErr != nil && (cb.cfg.ShouldTrip == nil || cb.cfg.ShouldTrip(callErr))
	isDegraded := trippableErr || isSlow

	if isDegraded {
		cb.totalFailed++
		cb.consecutiveFailures++
		cb.consecutiveSuccesses = 0
		cb.recordWindowLocked(true)

		switch cb.state {
		case StateClosed:
			if cb.shouldTripClosedLocked() {
				transitioned, fromState, toState = true, StateClosed, StateOpen
				cb.tripToOpenLocked(now)
			}
		case StateHalfOpen:
			// Even 1 failed canary probe immediately trips HALF_OPEN -> OPEN cleanly!
			transitioned, fromState, toState = true, StateHalfOpen, StateOpen
			cb.tripToOpenLocked(now)
		}
	} else {
		cb.totalSucceeded++
		cb.consecutiveSuccesses++
		cb.consecutiveFailures = 0
		cb.recordWindowLocked(false)

		if cb.state == StateHalfOpen && cb.consecutiveSuccesses >= cb.cfg.HalfOpenSuccessTarget {
			transitioned, fromState, toState = true, StateHalfOpen, StateClosed
			cb.resetToClosedLocked(now, true)
		}
	}

	if transitioned {
		snap = cb.snapshotLocked()
		hook = cb.cfg.OnStateChange
	}
	cb.mu.Unlock()

	if transitioned && hook != nil {
		hook(fromState, toState, snap)
	}
}

// maybePromoteOpenToHalfOpenLocked checks whether the CooldownTimeout has expired while in OPEN state.
//
// CS Beginner Note ("*Locked" naming convention):
// The `Locked` suffix tells every maintainer: "the caller MUST already hold `cb.mu.Lock()` before calling
// this method." When `now >= cb.openedAt + CooldownTimeout`, we atomically promote OPEN -> HALF-OPEN and
// reset probe counters so the next incoming calls can cautiously test downstream health.
func (cb *CircuitBreaker) maybePromoteOpenToHalfOpenLocked(now time.Time) (bool, TelemetrySnapshot, func(State, State, TelemetrySnapshot)) {
	if cb.state == StateOpen && !now.Before(cb.openedAt.Add(cb.cfg.CooldownTimeout)) {
		cb.state = StateHalfOpen
		cb.lastStateChange = now
		cb.consecutiveFailures = 0
		cb.consecutiveSuccesses = 0
		cb.halfOpenInFlight = 0
		return true, cb.snapshotLocked(), cb.cfg.OnStateChange
	}
	return false, TelemetrySnapshot{}, nil
}

// tripToOpenLocked seals the breaker OPEN and stamps `openedAt` so cooldown timing begins immediately.
func (cb *CircuitBreaker) tripToOpenLocked(now time.Time) {
	cb.state = StateOpen
	cb.openedAt = now
	cb.lastStateChange = now
	cb.halfOpenInFlight = 0
	cb.consecutiveSuccesses = 0
	cb.tripCount++
}

// resetToClosedLocked restores normal CLOSED traffic flow and zeroes out stale failure/window counters
// so a freshly recovered service starts with a clean slate rather than immediately re-tripping on old errors.
func (cb *CircuitBreaker) resetToClosedLocked(now time.Time, countRecovery bool) {
	cb.state = StateClosed
	cb.openedAt = time.Time{}
	cb.lastStateChange = now
	cb.consecutiveFailures = 0
	cb.consecutiveSuccesses = 0
	cb.halfOpenInFlight = 0
	cb.windowPos = 0
	cb.windowLen = 0
	for i := range cb.window {
		cb.window[i] = false
	}
	if countRecovery {
		cb.recoveryCount++
	}
}

// recordWindowLocked writes one call outcome (`true` = failure or slow call, `false` = fast success) into
// the fixed-size O(1) circular ring buffer without allocating heap slices per request.
func (cb *CircuitBreaker) recordWindowLocked(failed bool) {
	if len(cb.window) == 0 {
		return
	}
	cb.window[cb.windowPos] = failed
	cb.windowPos = (cb.windowPos + 1) % len(cb.window)
	if cb.windowLen < len(cb.window) {
		cb.windowLen++
	}
}

// shouldTripClosedLocked evaluates BOTH trip criteria while in CLOSED state:
//  1. Hard consecutive outage guard: `consecutiveFailures >= FailureThreshold`
//  2. Degraded percentage rate guard: once `windowLen >= MinimumWindowSamples`, check if
//     `failures / windowLen >= FailureRateThreshold` (catches intermittent brownouts / gray failures).
func (cb *CircuitBreaker) shouldTripClosedLocked() bool {
	if cb.cfg.FailureThreshold > 0 && cb.consecutiveFailures >= cb.cfg.FailureThreshold {
		return true
	}
	if len(cb.window) > 0 && cb.windowLen >= cb.cfg.MinimumWindowSamples && cb.cfg.FailureRateThreshold > 0 {
		fails := cb.countWindowFailuresLocked()
		rate := float64(fails) / float64(cb.windowLen)
		if rate >= cb.cfg.FailureRateThreshold {
			return true
		}
	}
	return false
}

// countWindowFailuresLocked counts how many slots in the populated portion of the circular buffer failed.
func (cb *CircuitBreaker) countWindowFailuresLocked() int {
	fails := 0
	for i := 0; i < cb.windowLen; i++ {
		if cb.window[i] {
			fails++
		}
	}
	return fails
}

// snapshotLocked constructs an immutable copy of all breaker counters while the mutex is held.
// Returning a value copy guarantees readers (logs, Prometheus metrics, OnStateChange hooks) never observe
// torn writes or trigger data races after the lock is released.
func (cb *CircuitBreaker) snapshotLocked() TelemetrySnapshot {
	snap := TelemetrySnapshot{
		Name:                 cb.cfg.Name,
		State:                cb.state,
		ConsecutiveFailures:  cb.consecutiveFailures,
		ConsecutiveSuccesses: cb.consecutiveSuccesses,
		WindowFailures:       cb.countWindowFailuresLocked(),
		WindowTotal:          cb.windowLen,
		TotalRequests:        cb.totalRequests,
		TotalSucceeded:       cb.totalSucceeded,
		TotalFailed:          cb.totalFailed,
		TotalSlowCalls:       cb.totalSlowCalls,
		TotalRejectedOpen:    cb.totalRejectedOpen,
		TripCount:            cb.tripCount,
		RecoveryCount:        cb.recoveryCount,
		LastStateChange:      cb.lastStateChange,
	}
	if cb.state == StateOpen {
		snap.OpenUntil = cb.openedAt.Add(cb.cfg.CooldownTimeout)
	}
	return snap
}
