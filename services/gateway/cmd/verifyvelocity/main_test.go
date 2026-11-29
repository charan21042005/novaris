// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Day 20 Verification Diagnostic Tests
// FILE: services/gateway/cmd/verifyvelocity/main_test.go
// ==============================================================================

package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
)

// TestVerificationReport_Serialization verifies JSON schema conformance for CI/CD ingestion.
func TestVerificationReport_Serialization(t *testing.T) {
	evalTime := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	report := VerificationReport{
		Timestamp:      evalTime,
		Mode:           "Hermetic In-Memory Simulation (-offline)",
		TargetAddr:     "localhost:6379",
		AccountID:      "acc_test_ci",
		WindowStr:      "5m0s",
		TotalStages:    5,
		PassedStages:   5,
		AllPassed:      true,
		TotalDuration:  150 * time.Millisecond,
		TotalDurationS: "150ms",
		FinalSnapshot: &redis.VelocitySnapshot{
			AccountID:          "acc_test_ci",
			Window:             5 * time.Minute,
			WindowSeconds:      300,
			Count:              8,
			TotalAmountCents:   100000,
			AverageAmountCents: 12500,
			MaxAmountCents:     12500,
			IsVelocitySpike:    false,
			Threshold:          10,
			EvaluationTime:     evalTime,
		},
		Stages: []StageReport{
			{
				Stage:       1,
				Name:        "Reachability & Sorted Set Handshake",
				Passed:      true,
				Duration:    10 * time.Millisecond,
				DurationStr: "10ms",
				Details:     "PONG received",
			},
			{
				Stage:       2,
				Name:        "Live Write-Through Ingestion",
				Passed:      true,
				Duration:    20 * time.Millisecond,
				DurationStr: "20ms",
				Details:     "8 events recorded",
			},
		},
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("failed to marshal VerificationReport: %v", err)
	}

	var decoded VerificationReport
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal VerificationReport: %v", err)
	}

	if decoded.PassedStages != 5 || !decoded.AllPassed {
		t.Errorf("expected 5 passed stages and allPassed=true, got %d, %v", decoded.PassedStages, decoded.AllPassed)
	}
	if decoded.FinalSnapshot == nil || decoded.FinalSnapshot.Count != 8 {
		t.Errorf("expected final snapshot count=8, got %v", decoded.FinalSnapshot)
	}
}
