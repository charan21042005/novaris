// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Unit Tests for verifyredis Diagnostic Tool (Day 19)
// FILE: services/gateway/cmd/verifyredis/main_test.go
// ==============================================================================

package main

import (
	"encoding/json"
	"testing"
	"time"
)

// TestVerificationReport_Serialization asserts JSON structure compliance for CI/CD gates.
func TestVerificationReport_Serialization(t *testing.T) {
	report := VerificationReport{
		Timestamp:      time.Now().UTC(),
		Mode:           "Hermetic In-Memory Simulation",
		TargetAddr:     "localhost:6379",
		TotalStages:    5,
		PassedStages:   5,
		AllPassed:      true,
		TotalDuration:  15 * time.Millisecond,
		TotalDurationS: "15ms",
		Stages: []StageReport{
			{
				Stage:       1,
				Name:        "PING / PONG Handshake",
				Passed:      true,
				Duration:    100 * time.Microsecond,
				DurationStr: "100µs",
				Details:     "PONG received successfully",
			},
			{
				Stage:       2,
				Name:        "Key-Value CRUD",
				Passed:      true,
				Duration:    500 * time.Microsecond,
				DurationStr: "500µs",
				Details:     "SET, GET, and DEL verified",
			},
			{
				Stage:       3,
				Name:        "Atomic SETNX",
				Passed:      true,
				Duration:    300 * time.Microsecond,
				DurationStr: "300µs",
				Details:     "SETNX mutual exclusion verified",
			},
			{
				Stage:       4,
				Name:        "TTL Expiration",
				Passed:      true,
				Duration:    200 * time.Microsecond,
				DurationStr: "200µs",
				Details:     "Key expired cleanly",
			},
			{
				Stage:       5,
				Name:        "Atomic Counters",
				Passed:      true,
				Duration:    150 * time.Microsecond,
				DurationStr: "150µs",
				Details:     "INCR verified",
			},
		},
	}

	bytes, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("Failed to serialize VerificationReport: %v", err)
	}

	var decoded VerificationReport
	if err := json.Unmarshal(bytes, &decoded); err != nil {
		t.Fatalf("Failed to deserialize VerificationReport: %v", err)
	}

	if !decoded.AllPassed {
		t.Error("expected AllPassed to be true")
	}
	if decoded.TotalStages != 5 || decoded.PassedStages != 5 {
		t.Errorf("expected 5/5 stages passed, got %d/%d", decoded.PassedStages, decoded.TotalStages)
	}
	if len(decoded.Stages) != 5 {
		t.Errorf("expected 5 stage reports, got %d", len(decoded.Stages))
	}
}
