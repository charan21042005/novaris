// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// CLI TESTS: Day 29 CAP Theorem & Concurrency Audit Verifier (`cmd/verifycap`)
// FILE: services/gateway/cmd/verifycap/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunDay29CAPAudit_All5StagesPass proves every Day 29 curriculum check
// (CAP/PACELC inventory, CP minority refusal, AP fallback, TOCTOU vs OCC CAS
// money conservation, and ADR-0012 presence) passes deterministically.
func TestRunDay29CAPAudit_All5StagesPass(t *testing.T) {
	// Bound the test with a generous timeout context so deadlocked synchronization immediately aborts.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Execute all 5 concrete CAP & Concurrency audits without requiring external Docker containers.
	report := RunDay29CAPAudit(ctx)

	// Guard 1: Verify all 5 canonical verification stages ran.
	if report.TotalStages != 5 {
		t.Fatalf("expected 5 Day 29 audit stages, got %d", report.TotalStages)
	}
	// Guard 2: Emit clear per-stage diagnostics if any filesystem link or CAP invariant fails.
	if report.FailedStages != 0 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("expected 0 failed stages, got %d", report.FailedStages)
	}
	// Guard 3: Verify exact machine-readable certification badge for CI pipelines.
	if report.Status != "DAY_29_CAP_THEORY_CERTIFIED" {
		t.Fatalf("unexpected Day 29 status: %s", report.Status)
	}
}
