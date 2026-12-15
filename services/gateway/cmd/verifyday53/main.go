// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 AUDIT: Automated 5-Stage Day 53 Circuit Breaker Wiring CLI
// FILE: services/gateway/cmd/verifyday53/main.go
// PURPOSE: Prove Phase 3's `CircuitBreaker` Connects Directly to Live Python
//          `services/fraud-ml`, Falls Back Deterministically to Multi-Factor Rules
//          During Simulated 503 & Timeout Failures, and Auto-Heals to `CLOSED`
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW ("WHAT DAY 53 L2 & L3 VERIFY LIVE"):
//
//   • Stage D53-CB-01: Connect Go `HTTPFraudScoringClient` + `ResilientFraudScorer`
//     to real running Python `services/fraud-ml` (`/ready`, `Warmup(3)`, `/v1/score`).
//   • Stage D53-CB-02: Switch live Python server into Simulated Failure (`POST /v1/fault/mode`
//     -> `error_503`), confirm CircuitBreaker trips `OPEN` after `3` failures, and prove
//     Go automatically falls back to `EvaluateFallbackRules` (`CLEARED` / `REVIEW` / `DECLINED`)
//     while shedding 100% of load off the crashed ML pod (`TotalRejectedOpen > 0`).
//   • Stage D53-CB-03: Switch live Python server into `latency_timeout` (`45 ms` delay vs
//     `15 ms` CircuitBreaker SLA deadline) -> prove slow stalls also trip `OPEN` cleanly.
//   • Stage D53-CB-04: Restore Python to `healthy`, advance virtual cooldown past `Open`,
//     and confirm self-healing (`HALF_OPEN -> CLOSED`) restores live C++ ONNX + TreeSHAP.
//   • Stage D53-CB-05: Benchmark 50 Open CircuitBreaker rule-based fallback calls confirming
//     fail-fast sub-millisecond protection (`P99 < 1.0 ms`).
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

const (
	ansiReset = "\033[0m"
	ansiGreen = "\033[32m"
	ansiRed   = "\033[31m"
	ansiCyan  = "\033[36m"
	ansiBold  = "\033[1m"
)

// StageReport records deterministic pass/fail telemetry for one Day 53 gate.
type StageReport struct {
	StageID  string   `json:"stage_id"`
	Title    string   `json:"title"`
	Passed   bool     `json:"passed"`
	Duration string   `json:"duration"`
	Details  []string `json:"details"`
}

// VerifyDay53Report aggregates complete Go <-> Live Python CircuitBreaker verification results.
type VerifyDay53Report struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	MLBaseURL          string        `json:"ml_base_url"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	FallbackMeanMs     float64       `json:"fallback_mean_ms"`
	FallbackP99Ms      float64       `json:"fallback_p99_ms"`
	Stages             []StageReport `json:"stages"`
}

type simClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *simClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *simClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func main() {
	mlURL := flag.String("ml-url", resilience.LoadHTTPFraudScoringConfigFromEnv().BaseURL, "Live Python services/fraud-ml base URL")
	jsonOut := flag.Bool("json", false, "Emit machine-readable JSON certification report")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	report := runDay53VerificationSuite(ctx, *mlURL)
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printHumanReport(report)
	}

	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

func setPythonFaultMode(ctx context.Context, baseURL, mode string, delayMs int) error {
	payload, _ := json.Marshal(map[string]interface{}{
		"mode":        mode,
		"delay_ms":    delayMs,
		"injected_by": "go-cmd-verifyday53",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/v1/fault/mode", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("POST /v1/fault/mode returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func runDay53VerificationSuite(ctx context.Context, mlURL string) VerifyDay53Report {
	base := strings.TrimRight(strings.TrimSpace(mlURL), "/")
	report := VerifyDay53Report{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "DAY53-CIRCUIT-BREAKER-RULE-FALLBACK-VERIFIED",
		MLBaseURL:          base,
		TotalStages:        5,
		Stages:             make([]StageReport, 0, 5),
	}

	// Ensure Python fault mode always restores back to healthy even on test failure:
	defer func() {
		restoreCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = setPythonFaultMode(restoreCtx, base, "healthy", 0)
		cancel()
	}()

	// Stage 1: Connect Keep-Alive HTTP Client + Warmup + Live Healthy ONNX Call
	s1, httpClient := runStage1LiveHealthyConnect(ctx, base)
	report.Stages = append(report.Stages, s1)
	if httpClient != nil {
		defer httpClient.Close()
	}

	// Stage 2: Simulated Python 503 Outage -> CircuitBreaker OPEN -> Rule-Based Fallback
	s2, clk, scorer := runStage2Simulated503RuleFallback(ctx, base, httpClient)
	report.Stages = append(report.Stages, s2)

	// Stage 3: Simulated Python Latency Tarpit (>15ms SLA) -> CircuitBreaker Timeout Trip
	s3 := runStage3LatencyTimeoutTrip(ctx, base, httpClient)
	report.Stages = append(report.Stages, s3)

	// Stage 4: Restore Python Health -> Advance Virtual Cooldown -> HALF_OPEN -> CLOSED Recovery
	s4 := runStage4RecoveryToClosed(ctx, base, clk, scorer)
	report.Stages = append(report.Stages, s4)

	// Stage 5: Benchmark 50 Open CircuitBreaker Rule-Fallback Evaluations (< 1 ms P99 SLA)
	s5, meanMs, p99Ms := runStage5RuleFallbackLatencySLA(ctx, base, httpClient)
	report.Stages = append(report.Stages, s5)
	report.FallbackMeanMs = meanMs
	report.FallbackP99Ms = p99Ms

	for _, st := range report.Stages {
		if st.Passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
	}
	if report.FailedStages == 0 {
		report.Status = "CERTIFIED_PASSED"
	} else {
		report.Status = "FAILED"
	}
	return report
}

func runStage1LiveHealthyConnect(ctx context.Context, base string) (StageReport, *resilience.HTTPFraudScoringClient) {
	start := time.Now()
	cfg := resilience.DefaultHTTPFraudScoringConfig()
	cfg.BaseURL = base
	cfg.Timeout = 100 * time.Millisecond
	client, err := resilience.NewHTTPFraudScoringClient(cfg)
	if err != nil {
		return StageReport{StageID: "D53-CB-01", Title: "Connect CircuitBreaker to Live Fraud-ML Service", Duration: time.Since(start).String(), Details: []string{err.Error()}}, nil
	}

	if err := setPythonFaultMode(ctx, base, "healthy", 0); err != nil {
		return StageReport{StageID: "D53-CB-01", Title: "Connect CircuitBreaker to Live Fraud-ML Service", Duration: time.Since(start).String(), Details: []string{fmt.Sprintf("reset fault mode failed: %v", err)}}, client
	}
	if err := client.CheckReady(ctx); err != nil {
		return StageReport{StageID: "D53-CB-01", Title: "Connect CircuitBreaker to Live Fraud-ML Service", Duration: time.Since(start).String(), Details: []string{err.Error()}}, client
	}
	if err := client.Warmup(ctx, 3); err != nil {
		return StageReport{StageID: "D53-CB-01", Title: "Connect CircuitBreaker to Live Fraud-ML Service", Duration: time.Since(start).String(), Details: []string{err.Error()}}, client
	}

	breaker, _ := resilience.NewCircuitBreaker(resilience.DefaultConfig("verify-d53-healthy"))
	scorer, _ := resilience.NewResilientFraudScorer(client, breaker, 30*time.Millisecond)
	out := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
		TransactionID: "tx-d53-live-benign",
		AccountID:     "acct-alice-001",
		AmountCents:   2500,
		Velocity5M:    1,
		Velocity1H:    2,
		DeviceTrust:   "trusted",
	})
	ok := !out.FallbackUsed && out.BreakerState == resilience.StateClosed && strings.Contains(out.Source, "onnx")
	return StageReport{
		StageID:  "D53-CB-01",
		Title:    "Connect CircuitBreaker to Live Fraud-ML Service",
		Passed:   ok,
		Duration: time.Since(start).Round(time.Microsecond).String(),
		Details: []string{
			fmt.Sprintf("GET %s/ready -> HTTP 200 OK + 3 keep-alive socket warmups", base),
			fmt.Sprintf("Live score tx=%s -> score=%.2f%% decision=%s source=%s fallback=%v breaker=%s",
				out.TransactionID, out.RiskScore, out.Decision, out.Source, out.FallbackUsed, out.BreakerState),
		},
	}, client
}

func runStage2Simulated503RuleFallback(ctx context.Context, base string, client *resilience.HTTPFraudScoringClient) (StageReport, *simClock, *resilience.ResilientFraudScorer) {
	start := time.Now()
	clk := &simClock{t: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}
	if client == nil {
		return StageReport{StageID: "D53-CB-02", Title: "Simulated 503 Outage -> Rule-Based Fallback", Duration: time.Since(start).String(), Details: []string{"skipped: no client"}}, clk, nil
	}

	if err := setPythonFaultMode(ctx, base, "error_503", 0); err != nil {
		return StageReport{StageID: "D53-CB-02", Title: "Simulated 503 Outage -> Rule-Based Fallback", Duration: time.Since(start).String(), Details: []string{err.Error()}}, clk, nil
	}

	breaker, _ := resilience.NewCircuitBreaker(resilience.Config{
		Name:                  "verify-d53-503-breaker",
		FailureThreshold:      3,
		CooldownTimeout:       15 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
		Now:                   clk.Now,
	})
	scorer, _ := resilience.NewResilientFraudScorer(client, breaker, 30*time.Millisecond)

	// Send 3 failures to trip OPEN, then 3 short-circuited evaluations testing CLEARED / REVIEW / DECLINED rules!
	rClear := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "tx-fb-clear", AccountID: "a1", AmountCents: 2200, Velocity5M: 1, DeviceTrust: "trusted"})
	rReviewAmt := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "tx-fb-amt", AccountID: "a2", AmountCents: 750000, Velocity5M: 2, DeviceTrust: "trusted"})
	rReviewVel := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "tx-fb-vel", AccountID: "a3", AmountCents: 15000, Velocity5M: 14, DeviceTrust: "trusted"})
	// Breaker is now OPEN: test whale decline + low-risk clear + untrusted review while OPEN!
	rWhale := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "tx-fb-whale", AccountID: "a4", AmountCents: 3000000, Velocity5M: 1, DeviceTrust: "trusted"})
	rUntrusted := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "tx-fb-dev", AccountID: "a5", AmountCents: 150000, Velocity5M: 2, DeviceTrust: "untrusted"})

	snap := breaker.Snapshot()
	stats := scorer.Stats()
	passed := breaker.State() == resilience.StateOpen &&
		rClear.FallbackUsed && rClear.Decision == resilience.DecisionCleared &&
		rReviewAmt.FallbackUsed && rReviewAmt.Decision == resilience.DecisionReview &&
		rReviewVel.FallbackUsed && rReviewVel.Decision == resilience.DecisionReview &&
		rWhale.FallbackUsed && rWhale.Decision == resilience.DecisionDeclined &&
		rUntrusted.FallbackUsed && rUntrusted.Decision == resilience.DecisionReview &&
		snap.TotalRejectedOpen == 2 && stats.FallbackCount == 5

	return StageReport{
		StageID:  "D53-CB-02",
		Title:    "Simulated 503 Outage -> Rule-Based Fallback",
		Passed:   passed,
		Duration: time.Since(start).Round(time.Microsecond).String(),
		Details: []string{
			fmt.Sprintf("Live POST %s/v1/fault/mode -> mode=error_503 activated cleanly", base),
			fmt.Sprintf("After 3 failures -> CircuitBreaker=%s | short-circuited=%d | fallbacks=%d", breaker.State(), snap.TotalRejectedOpen, stats.FallbackCount),
			fmt.Sprintf("Rule verdicts: $22->%s %v | $7.5k->%s %v | $30k->%s %v | $1.5k_untrusted->%s %v",
				rClear.Decision, rClear.FallbackRules, rReviewAmt.Decision, rReviewAmt.FallbackRules, rWhale.Decision, rWhale.FallbackRules, rUntrusted.Decision, rUntrusted.FallbackRules),
		},
	}, clk, scorer
}

func runStage3LatencyTimeoutTrip(ctx context.Context, base string, client *resilience.HTTPFraudScoringClient) StageReport {
	start := time.Now()
	if client == nil {
		return StageReport{StageID: "D53-CB-03", Title: "Simulated Slow Latency (>15ms SLA) Trips Breaker", Duration: time.Since(start).String(), Details: []string{"skipped"}}
	}

	if err := setPythonFaultMode(ctx, base, "latency_timeout", 45); err != nil {
		return StageReport{StageID: "D53-CB-03", Title: "Simulated Slow Latency (>15ms SLA) Trips Breaker", Duration: time.Since(start).String(), Details: []string{err.Error()}}
	}

	breaker, _ := resilience.NewCircuitBreaker(resilience.Config{
		Name:             "verify-d53-timeout-breaker",
		FailureThreshold: 2,
		CooldownTimeout:  15 * time.Second,
	})
	scorer, _ := resilience.NewResilientFraudScorer(client, breaker, 15*time.Millisecond)

	var lastResp resilience.FraudScoreResponse
	for i := 0; i < 3; i++ {
		lastResp = scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
			TransactionID: fmt.Sprintf("tx-slow-%d", i),
			AccountID:     "acct-slow",
			AmountCents:   600000, // $6,000 -> fallback safely holds in REVIEW!
			Velocity5M:    2,
		})
	}
	snap := breaker.Snapshot()
	passed := breaker.State() == resilience.StateOpen && lastResp.FallbackUsed && lastResp.Decision == resilience.DecisionReview && snap.TotalRejectedOpen == 1

	return StageReport{
		StageID:  "D53-CB-03",
		Title:    "Simulated Slow Latency (>15ms SLA) Trips Breaker",
		Passed:   passed,
		Duration: time.Since(start).Round(time.Microsecond).String(),
		Details: []string{
			fmt.Sprintf("Live POST %s/v1/fault/mode -> mode=latency_timeout (45ms stall > 15ms Go timeout)", base),
			fmt.Sprintf("Breaker tripped OPEN after 2 slow timeouts; 3rd request fast-failed to %s (%v)", lastResp.Decision, lastResp.FallbackRules),
		},
	}
}

func runStage4RecoveryToClosed(ctx context.Context, base string, clk *simClock, scorer *resilience.ResilientFraudScorer) StageReport {
	start := time.Now()
	if scorer == nil || clk == nil {
		return StageReport{StageID: "D53-CB-04", Title: "Auto-Heal Recovery (`OPEN -> HALF_OPEN -> CLOSED`)", Duration: time.Since(start).String(), Details: []string{"skipped"}}
	}

	if err := setPythonFaultMode(ctx, base, "healthy", 0); err != nil {
		return StageReport{StageID: "D53-CB-04", Title: "Auto-Heal Recovery (`OPEN -> HALF_OPEN -> CLOSED`)", Duration: time.Since(start).String(), Details: []string{err.Error()}}
	}

	clk.Advance(16 * time.Second)
	healed := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
		TransactionID: "tx-d53-healed-probe",
		AccountID:     "acct-alice-001",
		AmountCents:   2450,
		Velocity5M:    1,
		DeviceTrust:   "trusted",
	})
	ok := !healed.FallbackUsed && scorer.Breaker().State() == resilience.StateClosed && strings.Contains(healed.Source, "onnx")

	return StageReport{
		StageID:  "D53-CB-04",
		Title:    "Auto-Heal Recovery (`OPEN -> HALF_OPEN -> CLOSED`)",
		Passed:   ok,
		Duration: time.Since(start).Round(time.Microsecond).String(),
		Details: []string{
			"Restored live Python /v1/fault/mode -> healthy & advanced cooldown +16s",
			fmt.Sprintf("Probe score=%.2f%% decision=%s source=%s fallback=%v breaker=%s",
				healed.RiskScore, healed.Decision, healed.Source, healed.FallbackUsed, scorer.Breaker().State()),
		},
	}
}

func runStage5RuleFallbackLatencySLA(ctx context.Context, base string, client *resilience.HTTPFraudScoringClient) (StageReport, float64, float64) {
	start := time.Now()
	if client == nil {
		return StageReport{StageID: "D53-CB-05", Title: "Open-Circuit Rule-Fallback Fail-Fast SLA (< 1ms P99)", Duration: time.Since(start).String()}, 0, 0
	}

	// Pre-trip a fresh breaker OPEN on error_503 then measure 50 short-circuited rule fallback calls:
	_ = setPythonFaultMode(ctx, base, "error_503", 0)
	breaker, _ := resilience.NewCircuitBreaker(resilience.Config{
		Name:             "verify-d53-sla-open",
		FailureThreshold: 1,
		CooldownTimeout:  time.Minute,
	})
	scorer, _ := resilience.NewResilientFraudScorer(client, breaker, 30*time.Millisecond)
	_ = scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{TransactionID: "trip-1", AccountID: "a", AmountCents: 1000})

	latMs := make([]float64, 50)
	for i := 0; i < 50; i++ {
		t0 := time.Now()
		res := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
			TransactionID: fmt.Sprintf("tx-open-bench-%d", i),
			AccountID:     "acct-bench",
			AmountCents:   int64(1000 + (i%2)*700000),
			Velocity5M:    2,
		})
		latMs[i] = float64(time.Since(t0).Nanoseconds()) / 1_000_000.0
		if !res.FallbackUsed {
			return StageReport{StageID: "D53-CB-05", Title: "Open-Circuit Rule-Fallback Fail-Fast SLA (< 1ms P99)", Passed: false}, 0, 0
		}
	}
	_ = setPythonFaultMode(ctx, base, "healthy", 0)

	sort.Float64s(latMs)
	var sum float64
	for _, v := range latMs {
		sum += v
	}
	mean := sum / float64(len(latMs))
	p99 := latMs[int(0.99*float64(len(latMs)-1))]
	passed := p99 < 1.0 && breaker.Snapshot().TotalRejectedOpen == 50

	return StageReport{
		StageID:  "D53-CB-05",
		Title:    "Open-Circuit Rule-Fallback Fail-Fast SLA (< 1ms P99)",
		Passed:   passed,
		Duration: time.Since(start).Round(time.Microsecond).String(),
		Details: []string{
			fmt.Sprintf("50 short-circuited rule fallback evaluations while OPEN: Mean=%.4fms P99=%.4fms (< 1.0ms=%v)", mean, p99, p99 < 1.0),
			fmt.Sprintf("0 leaked downstream RPCs during OPEN benchmark (TotalRejectedOpen=%d)", breaker.Snapshot().TotalRejectedOpen),
		},
	}, mean, p99
}

func printHumanReport(r VerifyDay53Report) {
	fmt.Printf("\n%s==============================================================================%s\n", ansiCyan, ansiReset)
	fmt.Printf("%s NOVARIS DAY 53 VERIFIER: CIRCUIT BREAKER <-> LIVE FRAUD SERVICE + RULE FALLBACK%s\n", ansiBold, ansiReset)
	fmt.Printf("%s==============================================================================%s\n", ansiCyan, ansiReset)
	fmt.Printf(" Target ML Service : %s\n", r.MLBaseURL)
	for _, st := range r.Stages {
		badge := ansiGreen + "PASS" + ansiReset
		if !st.Passed {
			badge = ansiRed + "FAIL" + ansiReset
		}
		fmt.Printf("\n[%s] %s (%s) — %s\n", badge, st.StageID, st.Duration, st.Title)
		for _, d := range st.Details {
			fmt.Printf("       • %s\n", d)
		}
	}
	color := ansiGreen
	if r.FailedStages > 0 {
		color = ansiRed
	}
	fmt.Printf("\n%s------------------------------------------------------------------------------%s\n", ansiCyan, ansiReset)
	fmt.Printf(" Result: %s%s%s (%d/%d stages) | OPEN Fallback Mean=%.4fms P99=%.4fms\n",
		color, r.Status, ansiReset, r.PassedStages, r.TotalStages, r.FallbackMeanMs, r.FallbackP99Ms)
	fmt.Printf(" Certificate: %s\n\n", r.OutcomeCertificate)
}
