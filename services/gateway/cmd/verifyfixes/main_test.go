// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 37: Bug Fix CLI Test)
// FILE: services/gateway/cmd/verifyfixes/main_test.go
// ==============================================================================
//
// 📚 DAY 37 CI BUG-FIX REGRESSION CHECK:
// Enforces all 5 Day 37 stages (`idempotency.go` trim+clone+TTL, `MockProducer`
// buffer isolation, `OutboxRelay` Start/Stop `doneChan` fix, Days 34+36 checks,
// and Delve debugger presence) continuously in CI pipelines.
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

func TestRunDay37BugFixAudit_All5StagesPass(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	report := RunDay37BugFixAudit(ctx)

	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 Day 37 verification stages, got %d", report.TotalStages)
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
	if report.Status != "DAY_37_BUG_FIXES_CERTIFIED" {
		t.Fatalf("Unexpected status: %s", report.Status)
	}
	if report.OutcomeCertificate != "All known races resolved." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
