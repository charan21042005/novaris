// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 30: CLI Regression Test)
// FILE: services/gateway/cmd/verifyredlock_d30/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunDay30RedlockAudit_All5StagesPass guarantees CI/CD catches any regression
// across all 5 Redlock expiry, crashed-holder recovery, fencing, and restart checks.
func TestRunDay30RedlockAudit_All5StagesPass(t *testing.T) {
	// Strict 10s bound catches accidental blocking sleeps or deadlocked goroutines fast.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	report := RunDay30RedlockAudit(ctx)

	// Guard 1: Verify exact stage count so no audit stage can be silently dropped.
	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 audit stages, got %d", report.TotalStages)
	}
	// Guard 2: Fail verbosely with offending StageID/Details if any check breaks.
	if report.FailedStages != 0 || report.PassedStages != 5 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("Failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("Expected 5/5 stages passing, got status=%s passed=%d failed=%d",
			report.Status, report.PassedStages, report.FailedStages)
	}
	// Guard 3: Verify exact CLI certification status & Lab L3 Outcome stamp.
	if report.Status != "DAY_30_REDLOCK_REFINEMENT_CERTIFIED" {
		t.Fatalf("Unexpected status: %s", report.Status)
	}
	if report.OutcomeCertificate != "Lock survives instance restarts." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
