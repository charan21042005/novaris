// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: CLI Regression Test)
// FILE: services/gateway/cmd/verifybreaker/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

// TestRunDay32BreakerAudit_All5StagesPass certifies CI regression safety across all 5
// CircuitBreaker FSM, fail-fast shielding, Half-Open recovery, timeout & fallback stages.
func TestRunDay32BreakerAudit_All5StagesPass(t *testing.T) {
	// Bound the entire 5-stage live verification harness to 10 seconds so CI never hangs silently.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	report := RunDay32BreakerAudit(ctx)

	// Guard 0: Verify the harness actually registered all 5 expected verification stages.
	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 audit stages, got %d", report.TotalStages)
	}
	// Guard 1: Every individual stage (`CBR-D32-01`..`CBR-D32-05`) must pass with zero failures.
	if report.FailedStages != 0 || report.PassedStages != 5 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("Failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("Expected 5/5 stages passing, got status=%s passed=%d failed=%d",
			report.Status, report.PassedStages, report.FailedStages)
	}
	// Guard 2: Top-level report status must match the machine-readable CI certificate token.
	if report.Status != "DAY_32_CIRCUIT_BREAKER_CERTIFIED" {
		t.Fatalf("Unexpected status: %s", report.Status)
	}
	// Guard 3: Outcome string must match the official Phase 3 Day 32 milestone outcome verbatim.
	if report.OutcomeCertificate != "Breaker trips on simulated failures." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
