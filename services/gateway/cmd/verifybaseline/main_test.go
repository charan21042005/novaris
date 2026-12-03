// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 33: Baseline CLI Test)
// FILE: services/gateway/cmd/verifybaseline/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunDay33BaselineAudit_All5StagesPass guarantees CI verification over Day 33's
// k6 script deliverables, repeatable baseline capture, persistence, and drift gates.
func TestRunDay33BaselineAudit_All5StagesPass(t *testing.T) {
	// Enforce a strict 15-second upper ceiling so CI never hangs silently.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	report := RunDay33BaselineAudit(ctx, t.TempDir())

	// Guard 0: All 5 stages registered cleanly.
	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 Day 33 audit stages, got %d", report.TotalStages)
	}
	// Guard 1: Zero failures across LBT-D33-01..LBT-D33-05.
	if report.FailedStages != 0 || report.PassedStages != 5 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("Failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("Expected 5/5 stages passing, got status=%s passed=%d failed=%d",
			report.Status, report.PassedStages, report.FailedStages)
	}
	// Guard 2: Top-level status certificate matches Day 33 contract.
	if report.Status != "DAY_33_LOAD_TESTING_CERTIFIED" {
		t.Fatalf("Unexpected Day 33 status: %s", report.Status)
	}
	// Guard 3: Outcome certificate matches curriculum deliverable verbatim.
	if report.OutcomeCertificate != "Baseline latency/throughput captured." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
