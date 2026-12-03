// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: Breaker Unit Tests)
// FILE: services/gateway/internal/resilience/circuit_breaker_test.go
// ==============================================================================
//
// 📚 DAY 32 BEGINNER CS TESTS: PROVING CLOSED -> OPEN -> HALF-OPEN -> CLOSED
//
// Using deterministic virtual time (`WithClock`), these tests execute full seconds of
// breaker cooldown transitions in `< 1ms` with zero `time.Sleep` CI flakiness!
// ==============================================================================

package resilience

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// TestCircuitBreaker_FullLifecycle_ClosedOpenHalfOpenClosed proves all 4 Martin Fowler
// FSM edges: Closed -> Open -> Half-Open (probe re-trip back Open) -> Half-Open -> Closed!
func TestCircuitBreaker_FullLifecycle_ClosedOpenHalfOpenClosed(t *testing.T) {
	ctx := context.Background()
	clk := newFakeClock()
	var transitions []string

	cb, err := NewCircuitBreaker(Config{
		Name:                  "test-fraud-service",
		FailureThreshold:      3,
		SlidingWindowSize:     0,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 2,
		Now:                   clk.Now,
		OnStateChange: func(from, to State, _ TelemetrySnapshot) {
			transitions = append(transitions, string(from)+"->"+string(to))
		},
	})
	if err != nil {
		t.Fatalf("NewCircuitBreaker failed: %v", err)
	}

	errBoom := errors.New("downstream 503")
	var downstreamHits atomic.Int32

	// 1. Trigger 3 consecutive failures -> MUST trip CLOSED -> OPEN cleanly!
	for i := range 3 {
		_, callErr := Execute(cb, ctx, func(context.Context) (string, error) {
			downstreamHits.Add(1)
			return "", errBoom
		})
		if !errors.Is(callErr, errBoom) {
			t.Fatalf("Failure #%d: expected errBoom, got %v", i+1, callErr)
		}
	}
	if cb.State() != StateOpen {
		t.Fatalf("Expected StateOpen after 3 failures, got %s", cb.State())
	}

	// 2. While OPEN, 5 calls arrive -> MUST fail fast with ErrCircuitOpen & 0 downstream hits!
	beforeOpenHits := downstreamHits.Load()
	for range 5 {
		_, openErr := Execute(cb, ctx, func(context.Context) (string, error) {
			downstreamHits.Add(1)
			return "SHOULD_NOT_RUN", nil
		})
		if !errors.Is(openErr, ErrCircuitOpen) {
			t.Fatalf("Expected ErrCircuitOpen while OPEN, got %v", openErr)
		}
	}
	if downstreamHits.Load() != beforeOpenHits {
		t.Fatalf("Breaker leaked downstream calls while OPEN: before=%d after=%d", beforeOpenHits, downstreamHits.Load())
	}

	// 3. Advance clock past 10s cooldown -> promotes OPEN -> HALF_OPEN cleanly!
	clk.Advance(11 * time.Second)
	if cb.State() != StateHalfOpen {
		t.Fatalf("Expected StateHalfOpen after cooldown, got %s", cb.State())
	}

	// 4. First probe FAILS -> immediately re-trips HALF_OPEN -> OPEN!
	_, _ = Execute(cb, ctx, func(context.Context) (string, error) {
		return "", errBoom
	})
	if cb.State() != StateOpen {
		t.Fatalf("Expected immediate re-trip back to OPEN on failed probe, got %s", cb.State())
	}

	// 5. Advance cooldown again & feed 2 healthy probes -> heals HALF_OPEN -> CLOSED!
	clk.Advance(11 * time.Second)
	for i := range 2 {
		val, okErr := Execute(cb, ctx, func(context.Context) (string, error) {
			return "OK", nil
		})
		if okErr != nil || val != "OK" {
			t.Fatalf("Healthy probe #%d failed: val=%q err=%v", i+1, val, okErr)
		}
	}
	if cb.State() != StateClosed {
		t.Fatalf("Expected StateClosed after 2 healthy probes, got %s", cb.State())
	}

	wantTransitions := []string{
		"CLOSED->OPEN",
		"OPEN->HALF_OPEN",
		"HALF_OPEN->OPEN",
		"OPEN->HALF_OPEN",
		"HALF_OPEN->CLOSED",
	}
	if len(transitions) != len(wantTransitions) {
		t.Fatalf("Transitions mismatch: got %v, want %v", transitions, wantTransitions)
	}
	for i := range wantTransitions {
		if transitions[i] != wantTransitions[i] {
			t.Fatalf("Transition[%d] = %s, want %s", i, transitions[i], wantTransitions[i])
		}
	}
}

// TestCircuitBreaker_SlidingWindowRateAndSlowCalls verifies failure percentage tripping AND
// slow-call SLA violation tripping cleanly.
func TestCircuitBreaker_SlidingWindowRateAndSlowCalls(t *testing.T) {
	ctx := context.Background()
	clk := newFakeClock()

	cb, err := NewCircuitBreaker(Config{
		Name:                  "sliding-window-breaker",
		FailureThreshold:      50, // High consecutive bar so sliding rate & slow-calls control tripping
		SlidingWindowSize:     6,
		MinimumWindowSamples:  6,
		FailureRateThreshold:  0.50, // 3/6 degraded calls = 50% -> trip!
		SlowCallThreshold:     12 * time.Millisecond,
		CooldownTimeout:       5 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
		Now:                   clk.Now,
	})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Alternate 3 healthy + 3 slow calls (0 explicit Go errors, yet all 3 slow calls exceed 12ms SLA!):
	for i := range 6 {
		_, callErr := Execute(cb, ctx, func(context.Context) (int, error) {
			if i%2 == 1 {
				clk.Advance(20 * time.Millisecond) // Violates 12ms SLA!
			}
			return 1, nil
		})
		if callErr != nil {
			t.Fatalf("Unexpected call error: %v", callErr)
		}
	}

	snap := cb.Snapshot()
	if snap.State != StateOpen || snap.TotalSlowCalls != 3 {
		t.Fatalf("Expected slow-call failure rate 3/6 (50%%) to trip OPEN; got state=%s slow=%d", snap.State, snap.TotalSlowCalls)
	}
}

// TestCircuitBreaker_HalfOpenProbeConcurrencyLimit proves simultaneous callers arriving right
// as cooldown expires do NOT stampede the recovering service beyond HalfOpenMaxProbes!
func TestCircuitBreaker_HalfOpenProbeConcurrencyLimit(t *testing.T) {
	ctx := context.Background()
	clk := newFakeClock()

	cb, _ := NewCircuitBreaker(Config{
		Name:                  "probe-limit-breaker",
		FailureThreshold:      1,
		CooldownTimeout:       1 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
		Now:                   clk.Now,
	})

	_, _ = Execute(cb, ctx, func(context.Context) (int, error) { return 0, errors.New("trip") })
	clk.Advance(2 * time.Second)

	probeStarted := make(chan struct{})
	releaseProbe := make(chan struct{})
	var secondErr error
	var wg sync.WaitGroup

	// Probe #1 holds Half-Open slot in flight:
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = Execute(cb, ctx, func(context.Context) (int, error) {
			close(probeStarted)
			<-releaseProbe
			return 1, nil
		})
	}()

	<-probeStarted
	// Concurrent caller #2 arrives while Probe #1 is in flight -> MUST be throttled (`ErrHalfOpenProbeLimitReached`)!
	//
	// CS Beginner Note ("Channel Rendezvous Proof"):
	// Instead of guessing timings with `time.Sleep(5ms)`, waiting on `<-probeStarted` guarantees Probe #1
	// is mathematically INSIDE the protected callback BEFORE caller #2 calls `Execute`. Thus `HalfOpenMaxProbes=1`
	// MUST deterministically reject caller #2 with `ErrHalfOpenProbeLimitReached` every single run!
	_, secondErr = Execute(cb, ctx, func(context.Context) (int, error) { return 2, nil })
	close(releaseProbe)
	wg.Wait()

	if !errors.Is(secondErr, ErrHalfOpenProbeLimitReached) {
		t.Fatalf("Expected ErrHalfOpenProbeLimitReached for 2nd concurrent caller, got %v", secondErr)
	}
	if cb.State() != StateClosed {
		t.Fatalf("Expected StateClosed once Probe #1 succeeded, got %s", cb.State())
	}
}

// TestCircuitBreaker_CustomShouldTripIgnoresClientValidationErrors verifies domain validation
// failures never poison infrastructure breaker health.
//
// CS Beginner Note ("Client 4xx Faults vs. Server 5xx Crashes"):
// Suppose one buggy mobile client sends 10 malformed requests (`400 Invalid Currency`). The server
// itself is completely healthy! Supplying a `ShouldTrip` filter stops user validation errors from
// tripping the global breaker OPEN for innocent shoppers.
func TestCircuitBreaker_CustomShouldTripIgnoresClientValidationErrors(t *testing.T) {
	ctx := context.Background()
	errInvalidInput := errors.New("400 invalid currency")

	cb, _ := NewCircuitBreaker(Config{
		Name:             "filtered-breaker",
		FailureThreshold: 2,
		ShouldTrip: func(err error) bool {
			return !errors.Is(err, errInvalidInput)
		},
	})

	for range 10 {
		_, _ = Execute(cb, ctx, func(context.Context) (int, error) { return 0, errInvalidInput })
	}
	if cb.State() != StateClosed {
		t.Fatalf("Expected StateClosed because client 400 errors should not trip breaker; got %s", cb.State())
	}
}

// TestCircuitBreaker_Concurrent50GoroutineStampede ensures thread-safe state updates under high burst contention.
func TestCircuitBreaker_Concurrent50GoroutineStampede(t *testing.T) {
	ctx := context.Background()
	cb, _ := NewCircuitBreaker(Config{
		Name:             "stampede-breaker",
		FailureThreshold: 5,
		CooldownTimeout:  10 * time.Second,
	})

	var wg sync.WaitGroup
	var downstream atomic.Int64
	// Starting-pistol barrier: all 50 goroutines block at `<-gate` until `close(gate)` releases
	// them on the exact same microsecond, simulating a real Black Friday checkout burst!
	gate := make(chan struct{})

	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			_, _ = Execute(cb, ctx, func(context.Context) (int, error) {
				downstream.Add(1)
				return 0, errors.New("down")
			})
		}()
	}
	close(gate)
	wg.Wait()

	snap := cb.Snapshot()
	// Verify: (a) breaker ended OPEN, (b) excess traffic rejected cleanly (`TotalRejectedOpen > 0`),
	// and (c) downstream endpoint took strictly fewer than 50 hits (shielding proved!).
	if snap.State != StateOpen || snap.TotalRejectedOpen == 0 || downstream.Load() >= 50 {
		t.Fatalf("Expected breaker to shield downstream during 50-goroutine stampede; snap=%+v hits=%d",
			snap, downstream.Load())
	}
}
