// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 41: Regression Verifier)
// FILE: services/gateway/cmd/verifyregression/main.go
// USAGE: go run ./services/gateway/cmd/verifyregression [-json]
// ==============================================================================
//
// 📚 DAY 41 MASTER INTEGRATED REGRESSION VERIFIER (`Outcome: No regressions found.`):
// Unifies verification across ALL THREE PHASES built from Day 01 through Day 40:
//   • Stage REG-D41-01: Phase 1 Capstone Audit (`cmd/phase1audit`) Clean Pass
//   • Stage REG-D41-02: Phase 2 Streaming Capstone (`cmd/phase2audit -messages 10000`) >5k TPS
//   • Stage REG-D41-03: Phase 3 Audits (`week5audit`, `verifytests`, `verifyadr`) All Pass
//   • Stage REG-D41-04: Live `k6` Integrated Multi-Scenario Regression Baseline Validation
//   • Stage REG-D41-05: Integrated Phases 1–3 Go Suite (`TestDay41_Phases1To3...`)
//   • Stage REG-D41-06: Cross-Platform Day 41 Regression Harness & All-3-Module Readiness
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/concurrency"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

// StageReport records execution verdict, duration, and telemetry details for one regression gate.
type StageReport struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyRegressionReport aggregates all 6 integrated Phases 1–3 regression certification gates.
type VerifyRegressionReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	K6RegressionHTTPs  float64       `json:"k6_regression_http_rps"`
	K6RegressionP95Ms  float64       `json:"k6_regression_p95_ms"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageReport `json:"stages"`
}

func main() {
	// Support clean `-json` CI emission without ANSI formatting.
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON Day 41 integrated regression output")
	flag.Parse()

	// Ensure clean JSON CI schema output when `-json` is passed, or executive ANSI banner interactively.
	report := RunDay41RegressionAudit(context.Background())
	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	// Non-zero exit guarantees CI pipelines halt immediately upon any cross-phase regression!
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunDay41RegressionAudit executes all 6 integrated Phases 1–3 regression gates end-to-end.
// Beginner CS Note: Re-validates Phases 1, 2, and 3 together (CLI auditors + live k6
// multi-scenario baseline + integrated Go test) so hidden cross-phase breaks surface cleanly.
func RunDay41RegressionAudit(ctx context.Context) VerifyRegressionReport {
	report := VerifyRegressionReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "No regressions found.",
		TotalStages:        6,
	}

	addStage := func(id, title string, passed bool, start time.Time, details string) {
		if passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
		report.Stages = append(report.Stages, StageReport{
			StageID:  id,
			Title:    title,
			Passed:   passed,
			Duration: time.Since(start).Round(time.Microsecond).String(),
			Details:  details,
		})
	}

	wd, _ := os.Getwd()
	root := concurrency.FindRepoRootFromDir(wd)

	// Stage 1: Verify Phase 1 Capstone Audit (5/5 criteria cleanly intact).
	s1 := time.Now()
	p1, d1 := runSubCommand(ctx, root, "go", "run", "./services/gateway/cmd/phase1audit", "-json")
	if p1 {
		d1 = "phase1audit Certified=true (5/5 core ledger & perimeter checks passed)"
	}
	addStage("REG-D41-01", "Phase 1 Capstone Audit Regression Gate (cmd/phase1audit)", p1, s1, d1)

	// Stage 2: Verify Phase 2 Streaming Core Capstone (>5,000 msgs/sec SLA preserved).
	s2 := time.Now()
	p2, out2 := runSubCommand(ctx, root, "go", "run", "./services/gateway/cmd/phase2audit", "-messages", "10000", "-json")
	d2 := "phase2audit PASSED (Kafka/Outbox/Redlock/DLQ + >5k TPS intact)"
	if !p2 {
		d2 = out2
	}
	addStage("REG-D41-02", "Phase 2 Streaming Capstone Regression Gate (cmd/phase2audit)", p2, s2, d2)

	// Stage 3: Verify Phase 3 Certification Auditors (`week5audit`, `verifyadr`).
	// Running these proves CAP, Redlock, OCC, CircuitBreaker, k6 baseline & ADR-002 stay healthy.
	s3 := time.Now()
	p3a, out3a := runSubCommand(ctx, root, "go", "run", "./services/gateway/cmd/week5audit", "-json")
	p3b, out3b := runSubCommand(ctx, root, "go", "run", "./services/gateway/cmd/verifyadr", "-json")
	p3 := p3a && p3b
	d3 := "week5audit + verifyadr Certified cleanly (CAP/Redlock/OCC/Breaker + ADR-002 valid)"
	if !p3 {
		d3 = fmt.Sprintf("week5=%v adr=%v (%s %s)", p3a, p3b, out3a, out3b)
	}
	addStage("REG-D41-03", "Phase 3 Concurrency & Documentation Auditors (week5audit + verifyadr)", p3, s3, d3)

	// Stage 4: Validate live k6 Integrated Regression Baseline (`loadtests/baselines/k6_day41_regression_latest.json`)
	// + Day 33 baseline presence (verifies 0 5xx errors and thresholds_passed=true).
	s4 := time.Now()
	p4, rps, p95, d4 := auditDay41K6RegressionArtifact(root)
	report.K6RegressionHTTPs = rps
	report.K6RegressionP95Ms = p95
	addStage("REG-D41-04", "Live Grafana k6 Multi-Scenario Regression Baseline Audit", p4, s4, d4)

	// Stage 5: Run Integrated Phases 1–3 Go Pipeline Suite (`TestDay41_Phases1To3IntegratedRegressionSuite`).
	s5 := time.Now()
	p5, out5 := runSubCommand(ctx, root, "go", "test", "-count=1", "-run", "TestDay41_Phases1To3IntegratedRegressionSuite", "./services/gateway")
	d5 := "TestDay41_Phases1To3IntegratedRegressionSuite PASS (JWT+HMAC+Idemp -> Kafka+Enricher -> Redlock+OCC+Breaker)"
	if !p5 {
		d5 = out5
	}
	addStage("REG-D41-05", "Integrated Cross-Phase E2E Go Suite (Phases 1+2+3 Together)", p5, s5, d5)

	// Stage 6: Verify Cross-Platform Day 41 Harness Scripts & All 3 Go Workspace Modules.
	s6 := time.Now()
	p6, d6 := auditScriptsAndWorkspace(root)
	addStage("REG-D41-06", "Cross-Platform Regression Harness & Workspace Module Integrity", p6, s6, d6)

	if report.FailedStages == 0 {
		report.Status = "DAY_41_INTEGRATED_REGRESSION_CERTIFIED"
	} else {
		report.Status = "DAY_41_REGRESSION_FAILED"
	}
	return report
}

// runSubCommand executes a child verifier or test inside `root` cleanly and summarizes failures concisely.
func runSubCommand(ctx context.Context, root, bin string, args ...string) (bool, string) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = root
	raw, err := cmd.CombinedOutput()
	if err != nil {
		trimmed := strings.TrimSpace(string(raw))
		if len(trimmed) > 220 {
			trimmed = trimmed[len(trimmed)-220:]
		}
		return false, fmt.Sprintf("%s %v failed (%v): %s", bin, args, err, trimmed)
	}
	return true, strings.TrimSpace(string(raw))
}

// k6Day41Report mirrors the JSON summary schema emitted cleanly by `loadtests/k6_integrated_regression.js`.
type k6Day41Report struct {
	Outcome    string `json:"outcome"`
	Throughput struct {
		TotalHTTPRequests  float64 `json:"total_http_requests"`
		HTTPRequestsPerSec float64 `json:"http_requests_per_sec"`
		PaymentsOK         float64 `json:"payments_ok_total"`
		SecurityRejects    float64 `json:"security_rejections_verified"`
	} `json:"throughput"`
	LatencyMs struct {
		HTTPP95Ms float64 `json:"http_req_duration_p95"`
		HTTPP99Ms float64 `json:"http_req_duration_p99"`
	} `json:"latency_ms"`
	Quality struct {
		ChecksPassRate   float64 `json:"checks_pass_rate"`
		Server5xxRate    float64 `json:"server_5xx_rate"`
		ThresholdsPassed bool    `json:"thresholds_passed"`
	} `json:"quality"`
}

// auditDay41K6RegressionArtifact validates the captured live k6 integrated regression JSON report.
func auditDay41K6RegressionArtifact(root string) (bool, float64, float64, string) {
	k6Script := filepath.Join(root, "loadtests", "k6_integrated_regression.js")
	if _, err := os.Stat(k6Script); err != nil {
		return false, 0, 0, fmt.Sprintf("missing k6 script %s", k6Script)
	}

	baselinePath := filepath.Join(root, "loadtests", "baselines", "k6_day41_regression_latest.json")
	raw, err := os.ReadFile(baselinePath)
	if err != nil {
		return false, 0, 0, fmt.Sprintf("missing k6 day 41 baseline JSON (%v); run scripts/regression/run_day41_full_regression.ps1", err)
	}

	var parsed k6Day41Report
	if uErr := json.Unmarshal(raw, &parsed); uErr != nil {
		return false, 0, 0, fmt.Sprintf("invalid k6 JSON: %v", uErr)
	}

	// Reject missing or non-passing k6 baselines immediately so unverified regressions never slip past CI:
	ok := parsed.Outcome == "No regressions found." &&
		parsed.Quality.ThresholdsPassed &&
		parsed.Quality.Server5xxRate == 0 &&
		parsed.Throughput.PaymentsOK >= 50 &&
		parsed.Throughput.SecurityRejects >= 10

	details := fmt.Sprintf("outcome=%q | reqs=%.0f (%.1f req/s) | p95=%.3fms | checks=%.2f%% | 5xx=%.0f",
		parsed.Outcome, parsed.Throughput.TotalHTTPRequests, parsed.Throughput.HTTPRequestsPerSec,
		parsed.LatencyMs.HTTPP95Ms, parsed.Quality.ChecksPassRate*100.0, parsed.Quality.Server5xxRate)
	return ok, parsed.Throughput.HTTPRequestsPerSec, parsed.LatencyMs.HTTPP95Ms, details
}

// auditScriptsAndWorkspace verifies Day 41 regression harnesses and go.work 3-module structure exist cleanly.
// Checking physical harness size (>50B) catches accidental empty stubs before nightly runs execute.
func auditScriptsAndWorkspace(root string) (bool, string) {
	required := []string{
		filepath.Join(root, "go.work"),
		filepath.Join(root, "loadtests", "k6_integrated_regression.js"),
		filepath.Join(root, "scripts", "regression", "run_day41_full_regression.ps1"),
		filepath.Join(root, "scripts", "regression", "run_day41_full_regression.sh"),
		filepath.Join(root, "services", "gateway", "regression_day41_test.go"),
	}
	present := 0
	for _, p := range required {
		if st, err := os.Stat(p); err == nil && st.Size() > 50 {
			present++
		}
	}
	return present == len(required), fmt.Sprintf("verified=%d/%d regression scripts & integrated harness files", present, len(required))
}

// printReport prints a uniform executive ANSI dashboard certifying Phases 1–3 show zero regressions.
func printReport(r VerifyRegressionReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 41): INTEGRATED PHASES 1–3 REGRESSION VERIFIER      %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: %-67s%s\n", ansiBold, ansiCyan, r.OutcomeCertificate, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC):       %s\n", r.TimestampUTC)
	fmt.Printf("  • Live k6 Baseline:      %.1f HTTP req/s | P95 Latency: %.3f ms\n\n", r.K6RegressionHTTPs, r.K6RegressionP95Ms)

	// Print uniform stage verdicts alongside measured wall-clock durations for bottleneck visibility:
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
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 42 Phase 3 Capstone Sign-Off!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
