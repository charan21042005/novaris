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
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	report := RunDay29CAPAudit(ctx)

	if report.TotalStages != 5 {
		t.Fatalf("expected 5 Day 29 audit stages, got %d", report.TotalStages)
	}
	if report.FailedStages != 0 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("expected 0 failed stages, got %d", report.FailedStages)
	}
	if report.Status != "DAY_29_CAP_THEORY_CERTIFIED" {
		t.Fatalf("unexpected Day 29 status: %s", report.Status)
	}
}
