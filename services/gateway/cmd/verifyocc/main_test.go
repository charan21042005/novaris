// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 31: CLI Regression Test)
// FILE: services/gateway/cmd/verifyocc/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunDay31OCCAudit_All5StagesPass ensures all 5 Day 31 OCC conflict-retry and
// MVCC zero-loss conservation checks execute deterministically cleanly in CI.
func TestRunDay31OCCAudit_All5StagesPass(t *testing.T) {
	// Guard 0: 10s deadline ensures any broken jitter sleep or livelock fails fast instead of hanging CI.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	report := RunDay31OCCAudit(ctx)

	// Guard 1: Verify exact 5-stage audit coverage (`OCC-D31-01`..`OCC-D31-05`).
	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 audit stages, got %d", report.TotalStages)
	}
	// Guard 2: Zero failed stages allowed; dump verbose offending stage telemetry on error.
	if report.FailedStages != 0 || report.PassedStages != 5 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("Failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("Expected 5/5 stages passing, got status=%s passed=%d failed=%d",
			report.Status, report.PassedStages, report.FailedStages)
	}
	// Guard 3: Verify exact CLI certification status & Lab L3 Outcome certificate.
	if report.Status != "DAY_31_OCC_REFINEMENT_CERTIFIED" {
		t.Fatalf("Unexpected status: %s", report.Status)
	}
	if report.OutcomeCertificate != "Conflicts resolved without data loss." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
