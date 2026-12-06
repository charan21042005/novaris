// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 40: ADR Verifier Tests)
// FILE: services/gateway/cmd/verifyadr/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
)

// TestRunDay40ADRAudit_All5StagesPass ensures ADR-002 publication, code parity,
// Spaced Recall checks, vault continuity, and scripts all pass cleanly.
func TestRunDay40ADRAudit_All5StagesPass(t *testing.T) {
	// Run full 5-gate documentation & runtime certification suite in unit CI.
	report := RunDay40ADRAudit(context.Background())
	if report.FailedStages != 0 {
		t.Fatalf("expected 0 failed Day 40 stages, got %d: %+v", report.FailedStages, report)
	}
	// Assert exact 5-stage pass count so silent check omissions fail immediately.
	if report.PassedStages != 5 {
		t.Fatalf("expected 5 passed Day 40 stages, got %d", report.PassedStages)
	}
	if report.Status != "DAY_40_ADR_CERTIFIED" {
		t.Fatalf("unexpected status: %s", report.Status)
	}
}
