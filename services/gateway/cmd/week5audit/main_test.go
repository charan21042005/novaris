// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 35: Week 5 CLI Test)
// FILE: services/gateway/cmd/week5audit/main_test.go
// ==============================================================================
//
// 📚 DAY 35 CI REGRESSION GUARD:
// Ensures all 6 Week 5 review stages (`W5-D29` CAP/PACELC, `W5-D30` Redlock,
// `W5-D31` OCC vs Redlock, `W5-D32` CircuitBreaker, `W5-D33` Baselines, `W5-D34`
// Double-Spend & ADR-0013) continue passing atomically in CI pipelines.
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

func TestRunWeek5ConcurrencyAudit_All6StagesPass(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	report := RunWeek5ConcurrencyAudit(ctx)

	if report.TotalStages != 6 {
		t.Fatalf("Expected 6 Week 5 review stages, got %d", report.TotalStages)
	}
	if report.FailedStages != 0 || report.PassedStages != 6 {
		for _, st := range report.Stages {
			if !st.Passed {
				t.Errorf("Failed stage %s (%s): %s", st.StageID, st.Title, st.Details)
			}
		}
		t.Fatalf("Expected 6/6 stages passing, got status=%s passed=%d failed=%d",
			report.Status, report.PassedStages, report.FailedStages)
	}
	if report.Status != "WEEK_5_CONCURRENCY_CERTIFIED" {
		t.Fatalf("Unexpected Week 5 certification status: %s", report.Status)
	}
	if report.OutcomeCertificate != "Concurrency findings documented." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
