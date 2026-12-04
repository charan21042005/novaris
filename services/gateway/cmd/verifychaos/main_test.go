// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 36: Chaos CLI CI Test)
// FILE: services/gateway/cmd/verifychaos/main_test.go
// ==============================================================================
//
// 📚 DAY 36 CI CHAOS REGRESSION CHECK:
// Verifies all 5 chaos experiments (`Outbox` mid-batch SIGKILL, `Settlement` pod
// crash, `Redlock` 5-node container cascade kill, `Kafka+Feature` blackout drain,
// and `scripts/chaos/` integrity) pass cleanly within CI limits.
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"
)

func TestRunDay36ChaosAudit_All5StagesPass(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	report := RunDay36ChaosAudit(ctx)

	if report.TotalStages != 5 {
		t.Fatalf("Expected 5 Day 36 chaos stages, got %d", report.TotalStages)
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
	if report.Status != "DAY_36_CHAOS_CERTIFIED" {
		t.Fatalf("Unexpected status: %s", report.Status)
	}
	if report.OutcomeCertificate != "System recovers without data loss." {
		t.Fatalf("Unexpected outcome certificate: %q", report.OutcomeCertificate)
	}
}
