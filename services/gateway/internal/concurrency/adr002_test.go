// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core - Day 40 ADR Parity Unit Tests
// FILE: services/gateway/internal/concurrency/adr002_test.go
// ==============================================================================

package concurrency

import (
	"context"
	"os"
	"testing"
)

// TestDay40_ADR002PublicationAndArchitectureParity confirms BOTH:
//  1. `docs/ADR-002-concurrency-design-decisions.md` and its sequential twin `ADR-0015`
//     are published cleanly with zero broken file cross-references, and
//  2. Live runtime CAP classifications & 3-state Circuit Breaker transitions match ADR-002.
func TestDay40_ADR002PublicationAndArchitectureParity(t *testing.T) {
	// Mark parallel-safe so this documentation parity audit also passes `-race` alongside sibling tests.
	t.Parallel()

	wd, _ := os.Getwd()
	root := FindRepoRootFromDir(wd)

	// Gate 1: Verify Markdown structure (Context -> Decision -> Alternatives -> Consequences) + cross-links.
	adrReport, err := ValidateADR002Publication(root)
	if err != nil {
		t.Fatalf("ValidateADR002Publication returned error: %v", err)
	}
	if !adrReport.PublishedValid {
		t.Fatalf("ADR-002 validation failed: missingSections=%v missingDecisions=%v missingFiles=%v",
			adrReport.MissingSections, adrReport.MissingDecisions, adrReport.MissingFiles)
	}
	t.Logf("✓ ADR-002 published & cross-verified across %d repo files cleanly!", adrReport.ReferencedFilesCount)

	// Gate 2: Drive live virtual-clock Circuit Breaker & CAP registry parity checks (`Days 29–32 Spaced Recall`).
	recallReport, err := VerifySpacedRecallAndArchitectureParity(context.Background())
	if err != nil {
		t.Fatalf("VerifySpacedRecallAndArchitectureParity failed: %v", err)
	}
	if !recallReport.AllSpacedRecallVerified {
		t.Fatalf("spaced recall parity check failed: %+v", recallReport)
	}
	t.Logf("✓ Spaced Recall verified: CAP(CP=%d, AP=%d) + CircuitBreaker transitions=%v",
		recallReport.CPSubsystemsCount, recallReport.APSubsystemsCount, recallReport.CircuitTransitionsSeen)
}
