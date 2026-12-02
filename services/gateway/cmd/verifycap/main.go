// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// CLI UTILITY: Day 29 Distributed Systems Theory Verifier (`cmd/verifycap`)
// FILE: services/gateway/cmd/verifycap/main.go
// USAGE: go run ./services/gateway/cmd/verifycap [-json]
// ==============================================================================
//
// 📚 EDUCATIONAL PURPOSE (PHASE 3, DAY 29):
// "Write your own notes explaining CAP theorem in Novaris's context, and confirm
//  you can name concrete places in Novaris where a CAP trade-off was made."
//
// `verifycap` automates Day 29 verification across 5 concrete diagnostic stages:
//   Stage 1: Registry Completeness & Physical Source File Existence Audit
//   Stage 2: CP Subsystem Partition Proof (5-Node Redlock Quorum Minority Refusal)
//   Stage 3: AP Subsystem Partition Proof (FeatureEnricher Graceful Baseline Fallback)
//   Stage 4: Concurrency Race Model Proof (TOCTOU vs Mutex vs OCC Version CAS)
//   Stage 5: Written Mental Model Audit (`docs/adr/0012-...md` Presence Verification)
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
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

// StageResult captures telemetry for a single Day 29 CAP & concurrency audit check.
type StageResult struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Details  string `json:"details"`
	Duration string `json:"duration"`
}

// VerifyCAPReport represents the complete machine-readable Day 29 certification output.
type VerifyCAPReport struct {
	Platform          string                          `json:"platform"`
	Phase             string                          `json:"phase"`
	MilestoneDay      int                             `json:"milestone_day"`
	TimestampUTC      string                          `json:"timestamp_utc"`
	TotalStages       int                             `json:"total_stages"`
	PassedStages      int                             `json:"passed_stages"`
	FailedStages      int                             `json:"failed_stages"`
	Status            string                          `json:"status"`
	SubsystemRegistry []concurrency.SubsystemTradeoff `json:"subsystem_registry"`
	Stages            []StageResult                   `json:"stages"`
}

// main is the CLI entrypoint parsing flags and rendering ANSI or JSON Day 29 proofs.
//
// ⚙️ Beginner Education Note:
// Notice how zero external packages are required here—only Go's stdlib (`flag`, `encoding/json`,
// `os`, and `context`). By keeping the architectural verifier deterministic and zero-dependency,
// CI pipelines and developer laptops alike can verify CAP mental models in <20ms offline!
func main() {
	// Parse optional `--json` flag so operators can view pretty ANSI tables locally OR pipe
	// structured JSON reports into CI artifacts / dashboards (`go run ./services/gateway/cmd/verifycap --json`).
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON certification output")
	flag.Parse()

	// Execute all 5 verification stages sequentially using an unbounded root context.
	report := RunDay29CAPAudit(context.Background())

	if *jsonFlag {
		// Serialize the complete VerifyCAPReport (including all 8 NOVARIS subsystems) cleanly.
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		// Human-readable terminal dashboard highlighting [PASS]/[FAIL] per CAP theory stage.
		printReport(report)
	}

	// Non-zero exit code ensures GitHub Actions / shell scripts catch CAP invariant regressions.
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunDay29CAPAudit executes all five Day 29 distributed systems theory verification stages.
//
// 🎓 FOR BEGINNERS IN DISTRIBUTED SYSTEMS & CS:
// Each stage verifies a real invariant required by NOVARIS Day 29:
//   - CAP-D29-01: Confirms every registered subsystem (`pg-core-ledger`, `redis-redlock-quorum`,
//     `kafka-kraft-event-spine`, `redis-online-feature-store`, `gateway-token-bucket-limiter`)
//     points to an existing file inside this repository (eliminating stale architecture notes).
//   - CAP-D29-02 & 03: Simulates network partitions on CP vs. AP subsystems side-by-side.
//   - CAP-D29-04: Fires 16 competing goroutines proving Mutex + OCC CAS prevent TOCTOU double-spends.
//   - CAP-D29-05: Audits disk presence of ADR-0012 written mental model documentation.
func RunDay29CAPAudit(ctx context.Context) VerifyCAPReport {
	// Fetch sorted deterministic slice of registered NOVARIS subsystem CAP profiles.
	reg := concurrency.SubsystemTradeoffRegistry()
	report := VerifyCAPReport{
		Platform:          "NOVARIS Distributed Payment Settlement & Fraud Intelligence",
		Phase:             "Phase 3: Concurrency Safety (Days 29-42)",
		MilestoneDay:      29,
		TimestampUTC:      time.Now().UTC().Format(time.RFC3339),
		TotalStages:       5,
		SubsystemRegistry: reg,
	}

	// Locate `go.work` at the monorepo root so path checks work regardless of caller CWD.
	root := findWorkspaceRoot()

	// Stage 1: Verify concrete NOVARIS CAP/PACELC registry & physical source paths on disk.
	// Note: os.Stat ensures nobody renamed/deleted a subsystem file without updating theory docs!
	s1Start := time.Now()
	cpCount, apCount := 0, 0
	var missingFiles []string
	for _, entry := range reg {
		if entry.CAPClassification == concurrency.CAPConsistencyCP {
			cpCount++
		} else {
			apCount++
		}
		if root != "" {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(entry.SourcePath))); err != nil {
				missingFiles = append(missingFiles, entry.SourcePath)
			}
		}
	}
	// Require intentional mix of at least 2 CP (money/locks) and 2 AP (cache/edge limits) tiers.
	s1Pass := cpCount >= 2 && apCount >= 2 && root != "" && len(missingFiles) == 0
	s1Detail := fmt.Sprintf("Registered=%d subsystems (%d CP, %d AP); PhysicalFilesVerified=%t",
		len(reg), cpCount, apCount, len(missingFiles) == 0)
	if len(missingFiles) > 0 {
		s1Detail = fmt.Sprintf("Missing source files: %s", strings.Join(missingFiles, ", "))
	}
	report.Stages = append(report.Stages, StageResult{
		StageID: "CAP-D29-01", Title: "Concrete NOVARIS CAP & PACELC Subsystem Registry Audit",
		Passed: s1Pass, Details: s1Detail, Duration: time.Since(s1Start).Round(time.Microsecond).String(),
	})

	// Stage 2: Verify CP safety refusal during 2/5 minority network split on Redlock quorum.
	s2Start := time.Now()
	cpOut, cpErr := concurrency.SimulateNetworkPartition(ctx, "redis-redlock-quorum", 5, 2)
	s2Pass := errors.Is(cpErr, concurrency.ErrPartitionRefusedForConsistency) && !cpOut.WriteAccepted && cpOut.DivergenceRiskCents == 0
	report.Stages = append(report.Stages, StageResult{
		StageID: "CAP-D29-02", Title: "CP Partition Trade-Off Proof (5-Node Redlock Minority Refusal)",
		Passed:  s2Pass,
		Details: fmt.Sprintf("Reachable=%d/5 < Quorum=%d | WriteAccepted=%t | DivergenceRisk=%dc (%s)", cpOut.ReachableNodes, cpOut.RequiredQuorum, cpOut.WriteAccepted, cpOut.DivergenceRiskCents, cpOut.Explanation),
		Duration: time.Since(s2Start).Round(time.Microsecond).String(),
	})

	// Stage 3: Verify AP graceful degradation during Redis outage on FeatureEnricher.
	s3Start := time.Now()
	apOut, apErr := concurrency.SimulateNetworkPartition(ctx, "redis-online-feature-store", 3, 0)
	s3Pass := apErr == nil && apOut.WriteAccepted && apOut.FallbackServed
	report.Stages = append(report.Stages, StageResult{
		StageID: "CAP-D29-03", Title: "AP Partition Trade-Off Proof (Feature Store Baseline Fallback)",
		Passed:  s3Pass,
		Details: fmt.Sprintf("Reachable=%d/3 | WriteAccepted=%t | FallbackServed=%t (%s)", apOut.ReachableNodes, apOut.WriteAccepted, apOut.FallbackServed, apOut.Explanation),
		Duration: time.Since(s3Start).Round(time.Microsecond).String(),
	})

	// Stage 4: Verify Serialized Mutex & OCC CAS prevent Double-Spending vs TOCTOU races.
	s4Start := time.Now()
	mutexRes, mErr := concurrency.SimulateRaceVsSerialized(concurrency.StrategySerializedMutex, 16, 10000, 10000)
	occRes, oErr := concurrency.SimulateRaceVsSerialized(concurrency.StrategyOCCVersionCAS, 16, 10000, 10000)
	s4Pass := mErr == nil && oErr == nil && mutexRes.DriftCents == 0 && occRes.DriftCents == 0 &&
		mutexRes.SucceededDebits == 1 && occRes.SucceededDebits == 1
	report.Stages = append(report.Stages, StageResult{
		StageID: "CAP-D29-04", Title: "Data Race vs TOCTOU vs OCC CAS Conservation Proof (16 Workers)",
		Passed: s4Pass,
		Details: fmt.Sprintf("Mutex: %d win/%d reject (Drift=%dc) | OCC_CAS: %d win/%d collisions (Drift=%dc)",
			mutexRes.SucceededDebits, mutexRes.RejectedInsufficient, mutexRes.DriftCents,
			occRes.SucceededDebits, occRes.OCCCollisions, occRes.DriftCents),
		Duration: time.Since(s4Start).Round(time.Microsecond).String(),
	})

	// Stage 5: Verify ADR-0012 (written NOVARIS CAP notes) exists cleanly on disk.
	s5Start := time.Now()
	adrPath := filepath.Join(root, "docs", "adr", "0012-cap-theorem-pacelc-and-concurrency-safety-model.md")
	rawADR, adrErr := os.ReadFile(adrPath)
	s5Pass := root != "" && adrErr == nil && strings.Contains(string(rawADR), "pg-core-ledger") &&
		strings.Contains(string(rawADR), "redis-online-feature-store")
	s5Detail := "Verified docs/adr/0012-cap-theorem-pacelc-and-concurrency-safety-model.md contains CAP & PACELC trade-off documentation"
	if !s5Pass {
		s5Detail = fmt.Sprintf("Failed ADR-0012 check (root=%q err=%v)", root, adrErr)
	}
	report.Stages = append(report.Stages, StageResult{
		StageID: "CAP-D29-05", Title: "Lab L2 & L3 Written CAP Mental Model Verification (ADR-0012)",
		Passed: s5Pass, Details: s5Detail, Duration: time.Since(s5Start).Round(time.Microsecond).String(),
	})

	// Count passing vs failing verification stages to compute CI/CD exit status cleanly.
	for _, st := range report.Stages {
		if st.Passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
	}
	if report.FailedStages == 0 {
		report.Status = "DAY_29_CAP_THEORY_CERTIFIED"
	} else {
		report.Status = "DAY_29_VERIFICATION_FAILED"
	}
	return report
}

// findWorkspaceRoot walks parent directories cleanly until `go.work` is discovered, allowing
// `verifycap` to execute seamlessly from monorepo root or nested `services/gateway` paths.
func findWorkspaceRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// printReport formats the ANSI certification banner, concrete NOVARIS CAP table, and stage results.
func printReport(r VerifyCAPReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 29): DISTRIBUTED SYSTEMS THEORY & CAP VERIFIER        %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: CAP Theorem, PACELC Trade-Offs & Race Condition Mental Model Proven %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC):   %s\n", r.TimestampUTC)
	fmt.Printf("  • Concrete Trade-Offs Tracked: %d NOVARIS Subsystems\n\n", len(r.SubsystemRegistry))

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
		fmt.Printf("  %s📘 Mental Model Documented: Ready for Day 30 Redlock Edge-Case Hardening!%s\n", ansiYellow, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
