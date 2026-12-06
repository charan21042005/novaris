// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 40: ADR Verifier CLI)
// FILE: services/gateway/cmd/verifyadr/main.go
// USAGE: go run ./services/gateway/cmd/verifyadr [-json]
// ==============================================================================
//
// 📚 DAY 40 DOCUMENTATION VERIFIER (`ADR-002` Published to `docs/`):
// Automates verification of every Day 40 Resource, Lab & Spaced Recall deliverable:
//   • Stage ADR-D40-01: `docs/ADR-002-concurrency-design-decisions.md` + `ADR-0015` Publication
//   • Stage ADR-D40-02: Decision Coverage (`D1`–`D8`) + Codebase File Cross-Links
//   • Stage ADR-D40-03: Runtime Spaced-Recall Parity (Days 29–32 CAP + Circuit Breaker FSM)
//   • Stage ADR-D40-04: Historical Concurrency ADR Vault Continuity (`0001..0015`)
//   • Stage ADR-D40-05: Cross-Platform ADR Verification Scripts (`scripts/docs/`)
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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

// StageReport captures execution timing, verdict, and diagnostic telemetry for one check.
// Every field serializes cleanly to JSON so automated CI pipelines can fail builds on regressions.
type StageReport struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyADRReport summarizes all 5 Day 40 Concurrency Documentation verification gates.
// OutcomeCertificate echoes the exact Day 40 curriculum deliverable ("ADR-002 published.").
type VerifyADRReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	CanonicalADRPath   string        `json:"canonical_adr_path"`
	ReferencedFiles    int           `json:"referenced_files"`
	CPSubsystems       int           `json:"cp_subsystems"`
	APSubsystems       int           `json:"ap_subsystems"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageReport `json:"stages"`
}

func main() {
	// Support `-json` mode so PowerShell/CI scripts parse structured telemetry cleanly without ANSI codes.
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON Day 40 ADR verification output")
	flag.Parse()

	report := RunDay40ADRAudit(context.Background())
	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	// Non-zero exit enforces Day 40 documentation parity as a hard pre-merge CI gate.
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunDay40ADRAudit executes all 5 Day 40 ADR publication and code-parity verification gates.
// Beginner CS Note: Treats architecture docs like tested code—every referenced `.go` path
// and runtime CAP/CircuitBreaker invariant is validated directly against live implementation!
func RunDay40ADRAudit(ctx context.Context) VerifyADRReport {
	report := VerifyADRReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "ADR-002 published.",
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

	wd, _ := os.Getwd()
	root := concurrency.FindRepoRootFromDir(wd)

	// Stage 1: Verify `docs/ADR-002-concurrency-design-decisions.md` + `docs/adr/0015` structure & index.
	s1 := time.Now()
	adrRes, adrErr := concurrency.ValidateADR002Publication(root)
	report.CanonicalADRPath = adrRes.CanonicalADRPath
	report.ReferencedFiles = adrRes.ReferencedFilesCount
	p1 := adrErr == nil && adrRes.RequiredSectionsOK
	d1 := fmt.Sprintf("canonical=%s | sections_ok=%v | missing_sections=%v",
		filepath.Base(adrRes.CanonicalADRPath), adrRes.RequiredSectionsOK, adrRes.MissingSections)
	if adrErr != nil {
		d1 = adrErr.Error()
	}
	addStage("ADR-D40-01", "Canonical ADR-002 & Vault ADR-0015 Structural Publication", p1, s1, d1)

	// Stage 2: Verify Decisions D1..D8 Coverage + 10/10 Real Codebase Cross-References.
	s2 := time.Now()
	p2 := adrErr == nil && adrRes.RequiredDecisionsOK && len(adrRes.MissingFiles) == 0
	d2 := fmt.Sprintf("decisions_ok=%v | referenced_files=%d | missing_files=%v",
		adrRes.RequiredDecisionsOK, adrRes.ReferencedFilesCount, adrRes.MissingFiles)
	addStage("ADR-D40-02", "Concurrency Decisions (D1..D8) & Codebase Cross-Links", p2, s2, d2)

	// Stage 3: Execute Live Spaced-Recall Parity (Days 29-32 CAP Tiering + Circuit Breaker FSM).
	s3 := time.Now()
	recallRes, recallErr := concurrency.VerifySpacedRecallAndArchitectureParity(ctx)
	report.CPSubsystems = recallRes.CPSubsystemsCount
	report.APSubsystems = recallRes.APSubsystemsCount
	p3 := recallErr == nil && recallRes.AllSpacedRecallVerified
	d3 := fmt.Sprintf("CP=%d AP=%d | cb_transitions=%v",
		recallRes.CPSubsystemsCount, recallRes.APSubsystemsCount, recallRes.CircuitTransitionsSeen)
	if recallErr != nil {
		d3 = recallErr.Error()
	}
	addStage("ADR-D40-03", "Spaced Recall Parity (CAP Partitioning + CircuitBreaker 3-State FSM)", p3, s3, d3)

	// Stage 4: Verify Historical Concurrency ADR Continuity (`docs/adr/0001..0015` intact).
	s4 := time.Now()
	p4, d4 := verifyADRVaultContinuity(root)
	addStage("ADR-D40-04", "Historical Architecture Decision Vault Continuity Audit", p4, s4, d4)

	// Stage 5: Verify Cross-Platform ADR Verification Automation Scripts (`scripts/docs/`).
	s5 := time.Now()
	p5, d5 := verifyADRAutomationScripts(root)
	addStage("ADR-D40-05", "Cross-Platform ADR Verification Harness Scripts Audit", p5, s5, d5)

	if report.FailedStages == 0 {
		report.Status = "DAY_40_ADR_CERTIFIED"
	} else {
		report.Status = "DAY_40_ADR_FAILED"
	}
	return report
}

// verifyADRVaultContinuity confirms key NOVARIS Phase 1–3 concurrency ADRs remain immutable on disk.
func verifyADRVaultContinuity(root string) (bool, string) {
	required := []string{
		filepath.Join(root, "docs", "adr", "0001-optimistic-concurrency-control-for-payment-settlement.md"),
		filepath.Join(root, "docs", "adr", "0012-cap-theorem-pacelc-and-concurrency-safety-model.md"),
		filepath.Join(root, "docs", "adr", "0013-week5-concurrency-safety-review-and-findings.md"),
		filepath.Join(root, "docs", "adr", "0014-pprof-cpu-memory-bottlenecks-and-findings.md"),
		filepath.Join(root, "docs", "adr", "0015-concurrency-design-decisions-adr002.md"),
		filepath.Join(root, "docs", "ADR-002-concurrency-design-decisions.md"),
	}
	// Require `> 200` bytes so empty stub/placeholder ADRs never accidentally pass continuity checks.
	present := 0
	for _, p := range required {
		if st, err := os.Stat(p); err == nil && st.Size() > 200 {
			present++
		}
	}
	return present == len(required), fmt.Sprintf("verified=%d/%d immutable concurrency ADRs present", present, len(required))
}

// verifyADRAutomationScripts ensures PowerShell & Bash ADR verification helpers exist on disk.
// Keeping both shells verified guarantees identical local Windows, macOS, and Linux CI runs.
func verifyADRAutomationScripts(root string) (bool, string) {
	scripts := []string{
		filepath.Join(root, "scripts", "docs", "verify_day40_adr.ps1"),
		filepath.Join(root, "scripts", "docs", "verify_day40_adr.sh"),
	}
	present := 0
	for _, s := range scripts {
		if st, err := os.Stat(s); err == nil && st.Size() > 50 {
			present++
		}
	}
	return present == len(scripts), fmt.Sprintf("verified=%d/%d ADR automation scripts", present, len(scripts))
}

// printReport formats an executive ANSI terminal scorecard summarizing Day 40 certification.
// Mirrors `verifypprof` / `verifytests` output styling for consistent daily engineering reports.
func printReport(r VerifyADRReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 40): CONCURRENCY ADR-002 PUBLICATION VERIFIER        %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: %-67s%s\n", ansiBold, ansiCyan, r.OutcomeCertificate, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC):       %s\n", r.TimestampUTC)
	fmt.Printf("  • Canonical ADR File:    %s\n", filepath.Base(r.CanonicalADRPath))
	fmt.Printf("  • Codebase Cross-Links:  %d verified paths | CAP Subsystems: %d CP / %d AP\n\n",
		r.ReferencedFiles, r.CPSubsystems, r.APSubsystems)

	// Render uniform [PASS]/[FAIL] status rows with measured microsecond stage timings.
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
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 41 Integrated Regression!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
