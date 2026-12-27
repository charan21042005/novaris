// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: WEEK 9 FRONTEND CORE REVIEW & AUDIT CLI TESTS (Phase 5, Day 62)
// FILE: services/gateway/cmd/week9audit/main_test.go
// PURPOSE: Hermetic Go Test Guaranteeing All 6 Week 9 Certification Stages Pass
// ==============================================================================

package main

import (
	"context"
	"testing"
)

// TestWeek9Audit_CertifiesAllSixStagesCleanly hooks `go test ./...` straight into Day 62's
// 6-stage Week 9 review gate (`W9-01`..`W9-06`) so future Phase 5 work (`Days 63–70`) can
// never silently regress React file contracts, RFC 6455 handshakes, quantiles, or SHAP invariants.
func TestWeek9Audit_CertifiesAllSixStagesCleanly(t *testing.T) {
	// Execute full 6-stage Week 9 review audit verifying Days 57-61 contracts & multi-tab WS fan-out:
	report := RunWeek9Audit(context.Background())

	// Guard against accidentally dropping or skipping any Week 9 certification stage:
	if report.TotalStages != 6 {
		t.Fatalf("expected 6 Week 9 audit stages, got %d", report.TotalStages)
	}
	// Every stage (`W9-01`..`W9-06`) must report zero failures cleanly:
	if report.FailedStages != 0 || report.Status != "PASSED" {
		t.Fatalf("expected zero Week 9 audit failures, got status=%s stages=%+v", report.Status, report.Stages)
	}
	// Verify exact Week 9 outcome stamp expected by downstream runbooks & CI checks:
	if report.OutcomeCertificate != "WEEK_9_FRONTEND_CORE_FUNCTIONAL" {
		t.Fatalf("unexpected outcome certificate %q", report.OutcomeCertificate)
	}
}
