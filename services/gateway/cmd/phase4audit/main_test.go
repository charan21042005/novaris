// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 CAPSTONE TESTS: Phase 4 Cross-Process CLI Self-Verification
// FILE: services/gateway/cmd/phase4audit/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
)

// TestRunPhase4CapstoneAudit_StandaloneMock verifies all 5 Phase 4 Capstone
// gates pass cleanly using an in-process mock Fraud-ML HTTP target (`-race` safe).
func TestRunPhase4CapstoneAudit_StandaloneMock(t *testing.T) {
	srv := newLocalCapstoneMLMock()
	defer srv.Close()

	rep := RunPhase4CapstoneAudit(context.Background(), srv.URL, 4, 300, 120.0, 12.0)
	if rep.PassedGates != rep.TotalGates || rep.Status != "PHASE_4_CAPSTONE_COMPLETED" {
		for _, g := range rep.Gates {
			t.Logf("%s passed=%v (%s): %v", g.GateID, g.Passed, g.Duration, g.Details)
		}
		t.Fatalf("Phase 4 Capstone audit failed: passed=%d/%d status=%s",
			rep.PassedGates, rep.TotalGates, rep.Status)
	}
}
