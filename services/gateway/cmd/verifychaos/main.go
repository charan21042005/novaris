// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 36: Chaos Verifier CLI)
// FILE: services/gateway/cmd/verifychaos/main.go
// USAGE: go run ./services/gateway/cmd/verifychaos [-json]
// ==============================================================================
//
// 📚 PRINCIPLES OF CHAOS ENGINEERING AUTOMATED VERIFIER (DAY 36):
// Executes 5 automated failure-injection experiments proving NOVARIS's Day 36 outcome:
//   "System recovers without data loss."
//   • Stage CHA-D36-01: Outbox Relay SIGKILL Mid-Batch (recovers 12/12 PENDING -> PUBLISHED)
//   • Stage CHA-D36-02: Settlement Worker Pod Kill + Kafka Redelivery (0 double-spends)
//   • Stage CHA-D36-03: 5-Node Redis Quorum Container Kills -> CP Freeze -> Restart Heal
//   • Stage CHA-D36-04: Kafka + Redis Feature Blackout & AP Fallback Survival
//   • Stage CHA-D36-05: Chaos Docker/Subprocess Kill Scripts (`scripts/chaos/`) Integrity Audit
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/chaos"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

// StageReport captures telemetry for one Day 36 chaos engineering experiment.
type StageReport struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyChaosReport captures the full 5-stage Day 36 chaos resilience certification output.
type VerifyChaosReport struct {
	TimestampUTC       string                        `json:"timestamp_utc"`
	OutcomeCertificate string                        `json:"outcome_certificate"`
	Status             string                        `json:"status"`
	TotalStages        int                           `json:"total_stages"`
	PassedStages       int                           `json:"passed_stages"`
	FailedStages       int                           `json:"failed_stages"`
	Experiments        []chaos.ChaosExperimentResult `json:"experiments,omitempty"`
	Stages             []StageResultAlias            `json:"stages"`
}

// StageResultAlias matches StageReport JSON serialization cleanly.
type StageResultAlias = StageReport

func main() {
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON Day 36 chaos certification output")
	flag.Parse()

	report := RunDay36ChaosAudit(context.Background())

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

// RunDay36ChaosAudit executes all 5 Day 36 mid-transaction failure-injection checks cleanly.
func RunDay36ChaosAudit(ctx context.Context) VerifyChaosReport {
	report := VerifyChaosReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "System recovers without data loss.",
		TotalStages:        5,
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

	// Stage 1: Mid-Batch Outbox Relay SIGKILL Recovery
	s1 := time.Now()
	e1 := chaos.ExperimentOutboxRelayMidBatchKill(ctx, 12, 6)
	report.Experiments = append(report.Experiments, e1)
	addStage("CHA-D36-01", "Outbox Relay SIGKILL Mid-Batch -> Zero Dropped Events", e1.ZeroDataLoss && e1.SteadyStateHeld, s1, e1.Summary)

	// Stage 2: Mid-Transaction Settlement Pod Kill + Kafka Redelivery
	s2 := time.Now()
	e2 := chaos.ExperimentSettlementPodKillMidTransaction(ctx, 10, 5)
	report.Experiments = append(report.Experiments, e2)
	addStage("CHA-D36-02", "Settlement Pod Kill + At-Least-Once Redelivery -> 0 Double-Debits", e2.ZeroDataLoss && e2.ZeroDoubleSpends, s2, e2.Summary)

	// Stage 3: Redis 5-Node Quorum Container Kill Cascade -> CP Freeze -> Restart Heal
	s3 := time.Now()
	e3 := chaos.ExperimentRedisQuorumNodeKillsAndRecovery(ctx)
	report.Experiments = append(report.Experiments, e3)
	addStage("CHA-D36-03", "5-Node Redis Quorum Container Kills -> CP Pause -> Restart Heal", e3.SteadyStateHeld && e3.ZeroDataLoss, s3, e3.Summary)

	// Stage 4: Kafka + Redis Feature Blackout & AP Graceful Drain
	s4 := time.Now()
	e4 := chaos.ExperimentKafkaAndFeatureContainerBlackout(ctx)
	report.Experiments = append(report.Experiments, e4)
	addStage("CHA-D36-04", "Kafka + Redis Feature Blackout -> Outbox Drain & AP Fallback", e4.SteadyStateHeld && e4.ZeroDataLoss, s4, e4.Summary)

	// Stage 5: Live Container Kill Scripts (`scripts/chaos/`) Presence & Safety Audit
	s5 := time.Now()
	p5, d5 := verifyChaosScriptsDeliverable()
	addStage("CHA-D36-05", "Container Kill & Recovery Scripts (scripts/chaos/) Integrity Audit", p5, s5, d5)

	if report.FailedStages == 0 {
		report.Status = "DAY_36_CHAOS_CERTIFIED"
	} else {
		report.Status = "DAY_36_CHAOS_FAILED"
	}
	return report
}

func findRepoRoot() string {
	wd, _ := os.Getwd()
	dir := wd
	for range 8 {
		if _, err := os.Stat(filepath.Join(dir, "scripts", "chaos", "chaos_kill_container.ps1")); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return wd
}

func verifyChaosScriptsDeliverable() (bool, string) {
	root := findRepoRoot()
	psPath := filepath.Join(root, "scripts", "chaos", "chaos_kill_container.ps1")
	shPath := filepath.Join(root, "scripts", "chaos", "chaos_kill_container.sh")

	rawPS, err1 := os.ReadFile(psPath)
	rawSH, err2 := os.ReadFile(shPath)
	ok := err1 == nil && err2 == nil &&
		strings.Contains(string(rawPS), "docker kill") &&
		strings.Contains(string(rawSH), "docker kill")

	return ok, fmt.Sprintf("ps1_script=%v sh_script=%v (supports both Docker container kill & live Gateway subprocess SIGKILL)", err1 == nil, err2 == nil)
}

func printReport(r VerifyChaosReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 36): CHAOS ENGINEERING & FAILURE RECOVERY VERIFIER    %s\n", ansiBold, ansiCyan, ansiReset)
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
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 37 Race Debugging & Bug Fixing Pass!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
