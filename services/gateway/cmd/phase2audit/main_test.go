// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// PHASE 2 CAPSTONE AUDIT TESTS (Day 28)
// FILE: services/gateway/cmd/phase2audit/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunPhase2CapstoneAudit_All5CriteriaPass proves programmatically that every
// Phase 2 milestone criterion (Kafka ingress, Transactional Outbox crash safety,
// Redis velocity + Redlock serialization, DLQ poison-pill isolation, and >5,000 TPS
// streaming throughput) certifies with zero regressions.
func TestRunPhase2CapstoneAudit_All5CriteriaPass(t *testing.T) {
	// Bound the audit runtime with a strict 20-second deadline so deadlocked locks
	// or runaway retry loops fail immediately rather than hanging CI runners.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Exercise the full 5-criterion audit with a 10,000-message streaming stress burst.
	report := RunPhase2CapstoneAudit(ctx, 10000)

	// Guard 1: Verify all 5 official Phase 2 architectural criteria were executed.
	if report.TotalCriteria != 5 {
		t.Fatalf("expected 5 capstone criteria, got %d", report.TotalCriteria)
	}
	// Guard 2: Fail verbosely with per-criterion diagnostics if any single milestone breaks.
	if report.FailedCriteria != 0 {
		for _, c := range report.Criteria {
			if !c.Passed {
				t.Errorf("failed criterion %s (%s): %s", c.CriterionID, c.Title, c.Details)
			}
		}
		t.Fatalf("expected 0 failed criteria, got %d", report.FailedCriteria)
	}
	// Guard 3: Confirm the machine-readable certificate reflects 100% completion.
	if report.Status != "PHASE_2_CAPSTONE_COMPLETED" {
		t.Fatalf("unexpected capstone status: %s", report.Status)
	}
	// Guard 4: Enforce the Day 27/28 quantitative throughput milestone (>5,000 msgs/sec).
	if report.SustainedRateTPS < 5000.0 {
		t.Fatalf("expected sustained throughput >= 5000 msgs/sec, got %.2f", report.SustainedRateTPS)
	}
}
