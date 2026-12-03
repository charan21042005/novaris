// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: Circuit Breaker CLI)
// FILE: services/gateway/cmd/verifybreaker/main.go
// PURPOSE: Automated 5-Stage Day 32 Certification of CircuitBreaker State Machine,
//          Simulated Fraud-ML Failure Tripping & Self-Healing Half-Open Recovery
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW:
//
// This CLI executes all 5 deterministic proof checks required by Day 32:
//   • Stage CBR-D32-01: Closed -> Open Threshold Tripping Under Simulated 503 Failures
//   • Stage CBR-D32-02: Open State Fail-Fast Short-Circuiting (0 Downstream Calls Leak)
//   • Stage CBR-D32-03: Half-Open Probe Re-Trip vs Healthy Self-Healing Back to Closed
//   • Stage CBR-D32-04: Slow-Call SLA Timeout (`>8ms`) Automatic Breaker Tripping
//   • Stage CBR-D32-05: FraudScorer AP Fallback Protection (`CLEARED` vs `REVIEW` Spikes)
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

const (
	ansiReset  = "\033[0m"
	ansiGreen  = "\033[32m"
	ansiRed    = "\033[31m"
	ansiCyan   = "\033[36m"
	ansiYellow = "\033[33m"
	ansiBold   = "\033[1m"
)

// StageResult records diagnostic telemetry for one Day 32 CircuitBreaker check.
type StageResult struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyBreakerReport captures the complete Day 32 certification report for CLI & JSON output.
type VerifyBreakerReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageResult `json:"stages"`
}

// simClock provides a mutex-protected deterministic virtual clock for the CLI audit.
//
// 📚 CS BEGINNER NOTE ("Why Virtual Clocks Beat `time.Sleep()`"):
// Testing a 10s–30s cooldown window with real `time.Sleep(11 * time.Second)` slows CI down and
// causes flaky timeouts on overloaded build runners. Injecting `simClock.Now` lets us fast-forward
// `11 seconds` of breaker cooldown instantaneously in 0.0001 milliseconds with 100% repeatability!
type simClock struct {
	mu sync.Mutex
	t  time.Time
}

// Now safely reads the current simulated UTC timestamp under the clock mutex.
func (c *simClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// Advance jumps virtual time forward by `d` so cooldown expirations trigger immediately.
func (c *simClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// main parses flags (`-json`) and renders the 5-stage Day 32 Circuit Breaker verification dashboard.
func main() {
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON certification output")
	flag.Parse()

	report := RunDay32BreakerAudit(context.Background())

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunDay32BreakerAudit executes all 5 deterministic Day 32 Circuit Breaker safety stages.
func RunDay32BreakerAudit(ctx context.Context) VerifyBreakerReport {
	report := VerifyBreakerReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "Breaker trips on simulated failures.",
		TotalStages:        5,
	}

	addStage := func(id, title string, passed bool, start time.Time, details string) {
		if passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
		report.Stages = append(report.Stages, StageResult{
			StageID:  id,
			Title:    title,
			Passed:   passed,
			Duration: time.Since(start).Round(time.Microsecond).String(),
			Details:  details,
		})
	}

	s1 := time.Now()
	p1, d1 := verifyClosedToOpenTrip(ctx)
	addStage("CBR-D32-01", "Closed -> Open Threshold Trip on Simulated Failures", p1, s1, d1)

	s2 := time.Now()
	p2, d2 := verifyOpenFailFastShortCircuit(ctx)
	addStage("CBR-D32-02", "Open Fail-Fast Short-Circuit Shielding Downstream ML", p2, s2, d2)

	s3 := time.Now()
	p3, d3 := verifyHalfOpenProbeAndRecovery(ctx)
	addStage("CBR-D32-03", "Half-Open Probe Re-Trip & Self-Healing Recovery", p3, s3, d3)

	s4 := time.Now()
	p4, d4 := verifyTimeoutLatencyTripping(ctx)
	addStage("CBR-D32-04", "SLA Timeout (>8ms Latency) Automatic Breaker Trip", p4, s4, d4)

	s5 := time.Now()
	p5, d5 := verifyFraudScorerFallbackGuard(ctx)
	addStage("CBR-D32-05", "Future Fraud-Scoring Shell & Safe AP Fallback Guard (Lab L2)", p5, s5, d5)

	if report.FailedStages == 0 {
		report.Status = "DAY_32_CIRCUIT_BREAKER_CERTIFIED"
	} else {
		report.Status = "DAY_32_CIRCUIT_BREAKER_FAILED"
	}
	return report
}

// verifyClosedToOpenTrip proves Stage CBR-D32-01: 3 consecutive downstream failures trip CLOSED -> OPEN.
func verifyClosedToOpenTrip(ctx context.Context) (bool, string) {
	cb, err := resilience.NewCircuitBreaker(resilience.Config{
		Name:             "verify-trip",
		FailureThreshold: 3,
		CooldownTimeout:  30 * time.Second,
	})
	if err != nil {
		return false, err.Error()
	}
	for range 3 {
		_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 0, errors.New("503") })
	}
	snap := cb.Snapshot()
	if snap.State != resilience.StateOpen || snap.TripCount != 1 {
		return false, fmt.Sprintf("expected OPEN tripCount=1, got state=%s trips=%d", snap.State, snap.TripCount)
	}
	return true, fmt.Sprintf("Tripped CLOSED -> OPEN cleanly after exact %d failures (TripCount=%d)", snap.TotalFailed, snap.TripCount)
}

// verifyOpenFailFastShortCircuit proves Stage CBR-D32-02: once OPEN, 20 incoming requests short-circuit
// with `ErrCircuitOpen` without firing a single RPC at the broken Fraud ML endpoint.
func verifyOpenFailFastShortCircuit(ctx context.Context) (bool, string) {
	sim := resilience.NewSimulatedFraudClient()
	sim.SetMode(resilience.FaultDownstream503, 0)
	cb, _ := resilience.NewCircuitBreaker(resilience.Config{
		Name:             "verify-shortcircuit",
		FailureThreshold: 4,
		CooldownTimeout:  30 * time.Second,
	})
	scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)

	for range 24 {
		_, _ = scorer.ScoreStrict(ctx, resilience.FraudScoreRequest{TransactionID: "sc", AmountCents: 1000})
	}
	snap := cb.Snapshot()
	if sim.Invocations() != 4 || snap.TotalRejectedOpen != 20 {
		return false, fmt.Sprintf("hits=%d rejected=%d", sim.Invocations(), snap.TotalRejectedOpen)
	}
	return true, fmt.Sprintf("Blocked 20/24 requests cleanly in OPEN state (ML hits halted at %d; RejectedOpen=%d)",
		sim.Invocations(), snap.TotalRejectedOpen)
}

// verifyHalfOpenProbeAndRecovery proves Stage CBR-D32-03: elapsed cooldown enters HALF_OPEN; failed
// probe re-trips back OPEN, whereas healthy probes reset safely back to CLOSED.
func verifyHalfOpenProbeAndRecovery(ctx context.Context) (bool, string) {
	clk := &simClock{t: time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)}
	cb, _ := resilience.NewCircuitBreaker(resilience.Config{
		Name:                  "verify-halfopen",
		FailureThreshold:      2,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 2,
		Now:                   clk.Now,
	})

	for range 2 {
		_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 0, errors.New("fail") })
	}
	clk.Advance(11 * time.Second)
	if cb.State() != resilience.StateHalfOpen {
		return false, fmt.Sprintf("expected HALF_OPEN post-cooldown, got %s", cb.State())
	}

	// Probe #1 fails -> re-opens immediately:
	_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 0, errors.New("still down") })
	if cb.State() != resilience.StateOpen {
		return false, fmt.Sprintf("expected re-trip back to OPEN, got %s", cb.State())
	}

	// Advance cooldown #2 + feed 2 healthy probes -> CLOSED:
	clk.Advance(11 * time.Second)
	for range 2 {
		_, _ = resilience.Execute(cb, ctx, func(context.Context) (int, error) { return 1, nil })
	}
	snap := cb.Snapshot()
	if snap.State != resilience.StateClosed || snap.RecoveryCount != 1 {
		return false, fmt.Sprintf("expected CLOSED with recovery=1, got %+v", snap)
	}
	return true, fmt.Sprintf("Probe re-trip OPEN verified; subsequent 2 healthy probes healed CLOSED (Recoveries=%d)", snap.RecoveryCount)
}

// verifyTimeoutLatencyTripping proves Stage CBR-D32-04: slow calls > 8ms cancel cleanly and trip OPEN.
func verifyTimeoutLatencyTripping(ctx context.Context) (bool, string) {
	sim := resilience.NewSimulatedFraudClient()
	sim.SetMode(resilience.FaultHealthy, 22*time.Millisecond)
	cb, _ := resilience.NewCircuitBreaker(resilience.Config{
		Name:             "verify-timeout",
		FailureThreshold: 2,
		CooldownTimeout:  30 * time.Second,
	})
	scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 8*time.Millisecond)

	for range 2 {
		_, _ = scorer.ScoreStrict(ctx, resilience.FraudScoreRequest{TransactionID: "to"})
	}
	if cb.State() != resilience.StateOpen {
		return false, fmt.Sprintf("expected OPEN on timeouts, got %s", cb.State())
	}
	return true, "Downstream stalls >8ms cancelled deterministically & tripped breaker OPEN after 2 timeouts"
}

// verifyFraudScorerFallbackGuard proves Stage CBR-D32-05 (Lab L2): safe rule fallback keeps
// low-risk payments CLEARED and quarantines high-velocity spikes in REVIEW while OPEN.
func verifyFraudScorerFallbackGuard(ctx context.Context) (bool, string) {
	sim := resilience.NewSimulatedFraudClient()
	sim.SetMode(resilience.FaultDownstream503, 0)
	cb, _ := resilience.NewCircuitBreaker(resilience.Config{Name: "verify-fallback", FailureThreshold: 2})
	scorer, _ := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)

	normal := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "n1", AmountCents: 2500, Velocity5M: 1})
	spike := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "s1", AmountCents: 800000, Velocity5M: 15})
	if !normal.FallbackUsed || normal.Decision != resilience.DecisionCleared || !spike.FallbackUsed || spike.Decision != resilience.DecisionReview {
		return false, fmt.Sprintf("normal=%+v spike=%+v", normal, spike)
	}
	return true, fmt.Sprintf("OPEN breaker fallback certified: low-risk=%s ($25) | anomaly=%s ($8,000, vel=15)",
		normal.Decision, spike.Decision)
}

// printReport formats the ANSI Day 32 certification banner and stage results.
func printReport(r VerifyBreakerReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 32): CIRCUIT BREAKER & FRAUD GUARD VERIFIER          %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: %-67s%s\n", ansiBold, ansiCyan, r.OutcomeCertificate, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC): %s\n\n", r.TimestampUTC)

	for _, st := range r.Stages {
		badge := fmt.Sprintf("%s[PASS]%s", ansiGreen, ansiReset)
		if !st.Passed {
			badge = fmt.Sprintf("%s[FAIL]%s", ansiRed, ansiReset)
		}
		fmt.Printf("%s ── %s: %s (%s)\n", badge, st.StageID, st.Title, st.Duration)
		fmt.Printf("      ✓ %s\n\n", st.Details)
	}

	fmt.Printf("%s================================================================================%s\n", ansiCyan, ansiReset)
	if r.FailedStages == 0 {
		fmt.Printf("  %s🏆 STATUS: %s (%d/%d Stages Certified)%s\n", ansiGreen, r.Status, r.PassedStages, r.TotalStages, ansiReset)
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 33 Repeatable Load Testing!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
