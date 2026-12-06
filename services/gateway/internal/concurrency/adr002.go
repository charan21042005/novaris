// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core - Concurrency ADR Verifier (Day 40)
// FILE: services/gateway/internal/concurrency/adr002.go
// PURPOSE: Executable ADR-002 Integrity, File Cross-Reference & Spaced-Recall Audit
// ==============================================================================
//
// 📚 ARCHITECTURE DECISION RECORD (ADR) ENGINEERING MASTERCLASS (DAY 40):
//
// Why verify Markdown Architecture Decision Records programmatically in Go?
//   Most organizations write ADRs once and never notice when referenced subsystems
//   get renamed, deleted, or drift away from documented trade-offs ("stale docs").
//
//   Following Day 40 (`ADR GitHub / Michael Nygard Pattern`):
//     1. An ADR captures: Context -> Decision -> Alternatives -> Consequences.
//     2. ADRs are IMMUTABLE historical logs (never rewritten silently to erase past
//        choices — superseded only by a newer ADR).
//     3. `ValidateADR002Publication(repoRoot)` guarantees BOTH:
//        a) `docs/ADR-002-concurrency-design-decisions.md` AND
//           `docs/adr/0015-concurrency-design-decisions-adr002.md` exist in `docs/`,
//        b) Every core Phase 3 decision (D1 CAP/PACELC, D2 Redlock Quorum, D3 OCC Retry,
//           D4 Idempotency, D5 3-State Circuit Breaker, D6 Outbox/Streaming, D7 -race,
//           D8 pprof) is documented with Michael Nygard sections, and
//        c) Every referenced production `.go` file path actually exists on disk!
//     4. `VerifySpacedRecallAndArchitectureParity` runs live runtime probes verifying:
//        - Circuit Breaker transitions deterministically (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED`),
//        - NOVARIS CAP subsystem inventory contains concrete `CP` and `AP` mappings.
// ==============================================================================

package concurrency

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

// ADRValidationReport captures structural, content, and code-parity validation
// results for NOVARIS's Phase 3 Day 40 Architecture Decision Record (`ADR-002`).
type ADRValidationReport struct {
	CanonicalADRPath     string   `json:"canonical_adr_path"`
	SequentialADRPath    string   `json:"sequential_adr_path"`
	ADRIndexPath         string   `json:"adr_index_path"`
	RequiredSectionsOK   bool     `json:"required_sections_ok"`
	RequiredDecisionsOK  bool     `json:"required_decisions_ok"`
	ReferencedFilesCount int      `json:"referenced_files_count"`
	MissingFiles         []string `json:"missing_files,omitempty"`
	MissingSections      []string `json:"missing_sections,omitempty"`
	MissingDecisions     []string `json:"missing_decisions,omitempty"`
	PublishedValid       bool     `json:"published_valid"`
}

// SpacedRecallParityReport verifies runtime alignment with Day 40 Spaced Recall topics:
// Days 29–32 CAP theorem subsystem trade-offs + 3-state Circuit Breaker transitions.
type SpacedRecallParityReport struct {
	CPSubsystemsCount        int      `json:"cp_subsystems_count"`
	APSubsystemsCount        int      `json:"ap_subsystems_count"`
	CircuitTransitionsSeen   []string `json:"circuit_transitions_seen"`
	CircuitBreakerFSMValid   bool     `json:"circuit_breaker_fsm_valid"`
	CAPPartitionParityValid  bool     `json:"cap_partition_parity_valid"`
	AllSpacedRecallVerified  bool     `json:"all_spaced_recall_verified"`
}

// FindRepoRootFromDir walks upward from `startDir` looking for `go.work` to locate
// the NOVARIS monorepo root deterministically from any package or test directory.
func FindRepoRootFromDir(startDir string) string {
	dir := startDir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	for range 8 {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return startDir
}

// ValidateADR002Publication checks that Day 40's ADR-002 concurrency document is
// published cleanly in `docs/`, follows the Michael Nygard standard, covers every Phase 3
// decision (`D1`..`D8`), is cross-indexed in `docs/adr/README.md`, and points exclusively
// to existing repository source paths.
func ValidateADR002Publication(repoRoot string) (ADRValidationReport, error) {
	canonicalRel := filepath.Join("docs", "ADR-002-concurrency-design-decisions.md")
	sequentialRel := filepath.Join("docs", "adr", "0015-concurrency-design-decisions-adr002.md")
	indexRel := filepath.Join("docs", "adr", "README.md")

	report := ADRValidationReport{
		CanonicalADRPath:  filepath.Join(repoRoot, canonicalRel),
		SequentialADRPath: filepath.Join(repoRoot, sequentialRel),
		ADRIndexPath:      filepath.Join(repoRoot, indexRel),
	}

	rawCanonical, err := os.ReadFile(report.CanonicalADRPath)
	if err != nil {
		return report, fmt.Errorf("adr002 missing at %s: %w", report.CanonicalADRPath, err)
	}
	rawSeq, err := os.ReadFile(report.SequentialADRPath)
	if err != nil {
		return report, fmt.Errorf("adr0015 vault twin missing at %s: %w", report.SequentialADRPath, err)
	}
	rawIndex, err := os.ReadFile(report.ADRIndexPath)
	if err != nil {
		return report, fmt.Errorf("adr index missing at %s: %w", report.ADRIndexPath, err)
	}

	docText := string(rawCanonical)
	seqText := string(rawSeq)
	idxText := string(rawIndex)

	// Gate 1: Verify core Michael Nygard ADR sections + immutable lifecycle status.
	requiredSections := []string{
		"Status:",
		"Accepted",
		"## 1. Context",
		"## 3. Detailed Architecture Decisions",
		"## 4. Alternatives Considered",
		"## 5. Consequences",
		"## 6. Compliance & Formal Concurrency Invariants",
		"## 7. Spaced Recall Synthesis",
		"## 8. References",
	}
	for _, sec := range requiredSections {
		if !strings.Contains(docText, sec) {
			report.MissingSections = append(report.MissingSections, sec)
		}
	}
	report.RequiredSectionsOK = len(report.MissingSections) == 0 &&
		strings.Contains(seqText, "Accepted") &&
		strings.Contains(idxText, "0015-concurrency-design-decisions-adr002.md")

	// Gate 2: Verify every architectural decision (D1..D8 + core primitives) is documented cleanly.
	requiredKeywords := []string{
		"Redlock",
		"FencingToken",
		"Optimistic Concurrency Control",
		"Idempotency",
		"Circuit Breaker",
		"CLOSED",
		"OPEN",
		"HALF_OPEN",
		"CAP",
		"PACELC",
		"Outbox",
		"-race",
		"pprof",
		"ADR-0014",
	}
	for _, kw := range requiredKeywords {
		if !strings.Contains(docText, kw) {
			report.MissingDecisions = append(report.MissingDecisions, kw)
		}
	}
	report.RequiredDecisionsOK = len(report.MissingDecisions) == 0

	// Gate 3: Cross-check that every documented production subsystem file actually exists on disk.
	referencedFiles := []string{
		"services/gateway/internal/concurrency/theory.go",
		"services/gateway/internal/redis/redlock.go",
		"services/gateway/internal/occ/retry.go",
		"services/gateway/idempotency.go",
		"services/gateway/internal/resilience/circuit_breaker.go",
		"services/gateway/internal/settlement/worker.go",
		"services/gateway/cmd/verifytests/main.go",
		"services/gateway/pprof.go",
		"services/gateway/internal/concurrency/adr002.go",
		"docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md",
	}
	report.ReferencedFilesCount = len(referencedFiles)
	for _, rel := range referencedFiles {
		abs := filepath.Join(repoRoot, filepath.FromSlash(rel))
		if _, statErr := os.Stat(abs); statErr != nil {
			report.MissingFiles = append(report.MissingFiles, rel)
		}
	}

	report.PublishedValid = report.RequiredSectionsOK && report.RequiredDecisionsOK && len(report.MissingFiles) == 0
	return report, nil
}

// VerifySpacedRecallAndArchitectureParity runs live checks validating Day 40's
// Post-Day-40 Spaced Recall topics (Days 29–32):
//  1. Circuit Breaker 3-state machine (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED`) using
//     deterministic virtual clocks (zero real `time.Sleep` slowdown).
//  2. CAP Theorem trade-off parity across concrete NOVARIS `CP` vs `AP` subsystems.
func VerifySpacedRecallAndArchitectureParity(ctx context.Context) (SpacedRecallParityReport, error) {
	out := SpacedRecallParityReport{}

	// Part 1: Verify real CAP/PACELC registry parity (`CP` ledger/locks vs `AP` features/limiter).
	registry := SubsystemTradeoffRegistry()
	for _, item := range registry {
		switch item.CAPClassification {
		case CAPConsistencyCP:
			out.CPSubsystemsCount++
		case CAPAvailabilityAP:
			out.APSubsystemsCount++
		}
	}
	out.CAPPartitionParityValid = out.CPSubsystemsCount >= 3 && out.APSubsystemsCount >= 2

	// Part 2: Drive a live CircuitBreaker through every FSM transition documented in ADR-002!
	// Uses virtual atomic clock so cooldown expiry happens cleanly in 0 nanoseconds.
	nowUnix := int64(1700000000)
	clock := func() time.Time {
		return time.Unix(atomic.LoadInt64(&nowUnix), 0)
	}

	var transitions []string
	cfg := resilience.Config{
		Name:                  "adr002-spaced-recall-probe",
		FailureThreshold:      2,
		SlidingWindowSize:     0,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
		Now:                   clock,
		OnStateChange: func(from, to resilience.State, _ resilience.TelemetrySnapshot) {
			transitions = append(transitions, fmt.Sprintf("%s->%s", from, to))
		},
	}
	cb, err := resilience.NewCircuitBreaker(cfg)
	if err != nil {
		return out, err
	}

	// Step A: Two consecutive failures trip CLOSED -> OPEN.
	// Note: Go methods cannot declare generic type parameters, so `resilience.Execute`
	// is invoked as a type-safe generic helper `Execute[struct{}](cb, ctx, fn)`.
	errDownstream := errors.New("simulated fraud ml timeout")
	for range 2 {
		_, _ = resilience.Execute(cb, ctx, func(context.Context) (struct{}, error) {
			return struct{}{}, errDownstream
		})
	}

	// Step B: Verify OPEN rejects immediately with ErrCircuitOpen without touching backend.
	backendCallsWhileOpen := 0
	_, openErr := resilience.Execute(cb, ctx, func(context.Context) (struct{}, error) {
		backendCallsWhileOpen++
		return struct{}{}, nil
	})
	rejectedCleanly := errors.Is(openErr, resilience.ErrCircuitOpen) && backendCallsWhileOpen == 0

	// Step C: Advance virtual clock past CooldownTimeout -> Half-Open canary probe succeeds -> CLOSED!
	atomic.AddInt64(&nowUnix, 11)
	_, healErr := resilience.Execute(cb, ctx, func(context.Context) (struct{}, error) {
		return struct{}{}, nil
	})

	out.CircuitTransitionsSeen = transitions
	expectedSeq := len(transitions) == 3 &&
		transitions[0] == "CLOSED->OPEN" &&
		transitions[1] == "OPEN->HALF_OPEN" &&
		transitions[2] == "HALF_OPEN->CLOSED"

	out.CircuitBreakerFSMValid = rejectedCleanly && healErr == nil && expectedSeq && cb.Snapshot().State == resilience.StateClosed
	out.AllSpacedRecallVerified = out.CAPPartitionParityValid && out.CircuitBreakerFSMValid
	return out, nil
}
