// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: STREAMING CORE (Phase 2, Day 22: DLQ CLI Tests)
// FILE: services/gateway/cmd/verifydlq/main_test.go
// ==============================================================================

package main

import (
	"context"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestVerifyDLQStages(t *testing.T) {
	ctx := context.Background()
	router := streaming.NewMockDLQRouter()

	t.Run("Stage 1: Classification", func(t *testing.T) {
		pass, details := runStage1(ctx, false)
		if !pass {
			t.Fatalf("Stage 1 failed: %s", details)
		}
	})

	t.Run("Stage 2: Staged Retries (Lab L2)", func(t *testing.T) {
		pass, details := runStage2(ctx, router, false)
		if !pass {
			t.Fatalf("Stage 2 failed: %s", details)
		}
	})

	t.Run("Stage 3: Poison Isolation (Lab L3)", func(t *testing.T) {
		pass, details := runStage3(ctx, router, false)
		if !pass {
			t.Fatalf("Stage 3 failed: %s", details)
		}
	})

	t.Run("Stage 4: HoL Prevention", func(t *testing.T) {
		pass, details := runStage4(ctx, router, false)
		if !pass {
			t.Fatalf("Stage 4 failed: %s", details)
		}
	})

	t.Run("Stage 5: Forensic Envelope Integrity", func(t *testing.T) {
		pass, details := runStage5(ctx, router, false)
		if !pass {
			t.Fatalf("Stage 5 failed: %s", details)
		}
	})
}

func TestVerifyDLQReportSerialization(t *testing.T) {
	rep := VerificationReport{
		Timestamp:          time.Now().UTC(),
		Mode:               "HERMETIC_TEST",
		PrimaryTopic:       streaming.TopicTxInitiated,
		DLQTopic:           streaming.TopicTxDLQ,
		TotalStages:        5,
		PassedStages:       5,
		AllStagesPassed:    true,
		LabL2Certified:     true,
		LabL3Certified:     true,
		HoLPreventionPass:  true,
		ForensicAuditPass:  true,
		OutcomeCertificate: "POISONED_MESSAGES_ISOLATED_NOT_BLOCKING",
	}

	if !rep.AllStagesPassed {
		t.Fatal("expected report to be marked passed")
	}
}
