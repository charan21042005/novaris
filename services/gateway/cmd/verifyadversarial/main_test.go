// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 34: CLI CI Test)
// FILE: services/gateway/cmd/verifyadversarial/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunDay34AdversarialAudit_All5StagesPass guarantees CI verification over all 5
// deliberate double-spend exploits, confirming attacks are blocked under load.
func TestRunDay34AdversarialAudit_All5StagesPass(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	report := RunDay34AdversarialAudit(ctx)

	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 adversarial audit stages, got %d", report.TotalStages)
	}
	if report.FailedStages != 0 || report.PassedStages != 5 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("Failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("Expected 5/5 stages passing, got status=%s passed=%d failed=%d",
			report.Status, report.PassedStages, report.FailedStages)
	}
	if report.Status != "DAY_34_ADVERSARIAL_CERTIFIED" {
		t.Fatalf("Unexpected status: %s", report.Status)
	}
	if report.OutcomeCertificate != "Double-spend impossible under load." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
