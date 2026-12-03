// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 33: Baseline Unit Tests)
// FILE: services/gateway/internal/loadbaseline/baseline_test.go
// ==============================================================================
//
// 📚 DAY 33 BEGINNER UNIT TESTS: TAIL PERCENTILES, PERSISTENCE & REGRESSION DRIFT
//
// These unit tests mathematically prove:
//   1. `ComputeLatencyPercentiles` accurately isolates tail latency (`P95`, `P99`) even when
//      95% of requests look blazingly fast (catching hidden tail spikes!).
//   2. `SaveBaselineArtifacts` + `LoadBaselineReport` round-trip JSON & Markdown snapshots
//      deterministically onto disk without field loss.
//   3. `CompareBaselines` passes stable builds (`+5%` variance) while rejecting simulated
//      latency regressions (`+60%` P95 degradation) cleanly.
//   4. `MeasureFullTransactionFlow` completes a mock HTTP server end-to-end journey
//      (`healthz` -> `POST /v1/payments` -> `Idempotent-Replayed` -> `GET /v1/features/velocity`).
// ==============================================================================

package loadbaseline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestComputeLatencyPercentiles_IsolatesTailLatency verifies quantile math cleanly on empty,
// single-element, and skewed tail-latency distributions.
func TestComputeLatencyPercentiles_IsolatesTailLatency(t *testing.T) {
	if empty := ComputeLatencyPercentiles(nil); empty.SampleCount != 0 || empty.P99Ms != 0 {
		t.Fatalf("Expected zero stats on empty slice, got %+v", empty)
	}

	// Build 100 samples: 95 fast (1ms..1.94ms) + 5 extreme tail spikes (50ms..100ms):
	samples := make([]float64, 0, 100)
	for i := 0; i < 95; i++ {
		samples = append(samples, 1.0+float64(i)*0.01)
	}
	samples = append(samples, 50.0, 65.0, 80.0, 90.0, 100.0)

	stats := ComputeLatencyPercentiles(samples)
	if stats.SampleCount != 100 {
		t.Fatalf("Expected 100 samples, got %d", stats.SampleCount)
	}
	if stats.P50Ms >= 5.0 {
		t.Fatalf("Expected median P50 to remain fast (<5ms), got %.2fms", stats.P50Ms)
	}
	if stats.P99Ms < 85.0 {
		t.Fatalf("Expected P99 to catch the heavy tail spike (>=85ms), got %.2fms", stats.P99Ms)
	}
	if stats.MaxMs != 100.0 {
		t.Fatalf("Expected MaxMs == 100.0, got %.2f", stats.MaxMs)
	}
}

// TestSaveAndLoadBaselineArtifacts_AndCompareRegression proves baseline snapshots persist
// to disk cleanly and catch future P95 regressions deterministically.
func TestSaveAndLoadBaselineArtifacts_AndCompareRegression(t *testing.T) {
	tmpDir := t.TempDir()

	base := BaselineReport{
		SchemaVersion: "novaris_day33_go_baseline_v1",
		CapturedAtUTC: "2026-12-03T12:00:00Z",
		Outcome:       "Baseline latency/throughput captured.",
		Config: FlowRunConfig{
			Profile:    ProfileBaseline,
			Workers:    12,
			TotalFlows: 500,
		},
		Throughput: ThroughputMetrics{
			TotalHTTPRequests:  1050,
			HTTPRequestsPerSec: 840.5,
			FlowsPerSec:        400.2,
		},
		FullFlowLatency: LatencyPercentiles{
			SampleCount: 500,
			P50Ms:       1.25,
			P95Ms:       4.00,
			P99Ms:       9.50,
		},
		SLAGate: SLAGateVerdict{Passed: true},
	}

	jsonPath, mdPath, err := SaveBaselineArtifacts(tmpDir, "day33_test", base)
	if err != nil {
		t.Fatalf("SaveBaselineArtifacts failed: %v", err)
	}

	loaded, err := LoadBaselineReport(jsonPath)
	if err != nil {
		t.Fatalf("LoadBaselineReport failed: %v", err)
	}
	if loaded.FullFlowLatency.P95Ms != 4.00 || loaded.Throughput.HTTPRequestsPerSec != 840.5 {
		t.Fatalf("Loaded report mismatch: %+v", loaded)
	}

	mdBytes, err := os.ReadFile(mdPath)
	if err != nil || !strings.Contains(string(mdBytes), "Baseline latency/throughput captured.") {
		t.Fatalf("Markdown baseline report missing outcome line cleanly: err=%v path=%s", err, filepath.Base(mdPath))
	}

	// Candidate 1: Stable +5% variance -> PASSES within +20% gate!
	healthyCand := loaded
	healthyCand.FullFlowLatency.P95Ms = 4.20
	cmpOK := CompareBaselines(loaded, healthyCand, 20.0)
	if !cmpOK.Passed {
		t.Fatalf("Expected +5%% variance to pass +20%% regression gate, got %+v", cmpOK)
	}

	// Candidate 2: Degraded +60% P95 spike -> MUST FAIL regression gate!
	slowCand := loaded
	slowCand.FullFlowLatency.P95Ms = 6.40
	cmpFail := CompareBaselines(loaded, slowCand, 20.0)
	if cmpFail.Passed {
		t.Fatalf("Expected +60%% P95 regression to fail +20%% gate, got %+v", cmpFail)
	}
}

// TestMeasureFullTransactionFlow_EndToEndHarness verifies health probe, signed POST,
// idempotent replay header validation, and velocity endpoint correlation cleanly offline.
func TestMeasureFullTransactionFlow_EndToEndHarness(t *testing.T) {
	var seenMu sync.Mutex
	seenKeys := make(map[string]string)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/healthz":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case "/v1/payments":
			key := r.Header.Get("Idempotency-Key")
			seenMu.Lock()
			prevTx, exists := seenKeys[key]
			if !exists {
				prevTx = "tx-" + key
				seenKeys[key] = prevTx
			}
			seenMu.Unlock()

			if exists {
				w.Header().Set("Idempotent-Replayed", "true")
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status":         "initiated",
				"transaction_id": prevTx,
			})
		case "/v1/features/velocity":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"count":1,"total_amount_cents":1500}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg := FlowRunConfig{
		BaseURL:          srv.URL,
		Profile:          ProfileSmoke,
		Workers:          6,
		TotalFlows:       60,
		ReplayEveryN:     5, // 12 flows trigger replay verification
		RequestTimeout:   2 * time.Second,
		P95BudgetMs:      100.0,
		P99BudgetMs:      250.0,
		MinThroughputRPS: 20.0,
	}

	report, err := MeasureFullTransactionFlow(context.Background(), cfg)
	if err != nil {
		t.Fatalf("MeasureFullTransactionFlow failed: %v", err)
	}
	if !report.SLAGate.Passed {
		t.Fatalf("Expected SLA gate to pass, got %+v", report.SLAGate)
	}
	if report.Throughput.PaymentsSettled != 60 || report.Throughput.ReplaysVerified != 12 || report.Throughput.VelocityVerified != 60 {
		t.Fatalf("Unexpected flow counters: %+v", report.Throughput)
	}
}
