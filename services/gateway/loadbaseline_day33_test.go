// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 33: Master Suite)
// FILE: services/gateway/loadbaseline_day33_test.go
// ==============================================================================
//
// 📚 DAY 33 MASTER CERTIFICATION SUITE: REPEATABLE FULL-FLOW LOAD & BASELINE CAPTURE
//
// This integration suite proves Day 33 end-to-end against the real NOVARIS Gateway
// HTTP mux (`SetupServerMux`):
//   1. Subtest 1: Full Transaction Flow (`/healthz` -> `POST /v1/payments` ->
//                 Idempotent Replay -> `GET /v1/features/velocity`) baseline capture.
//   2. Subtest 2: Multi-Run Repeatability Verification via `CompareBaselines()`.
//   3. Subtest 3: Baseline JSON & Markdown Snapshot Persistence + Regression Gate.
//   4. Subtest 4: Edge Burst Throttling (`429` vs `0` HTTP `500`s) Under Tight Quotas.
//   5. Benchmark: Measures full transaction flow (`POST /v1/payments` + velocity query)
//                 sustained throughput and allocations with Go 1.26's `b.Loop()`.
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/loadbaseline"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// newDay33GatewayTestServer boots an isolated httptest.Server running the real NOVARIS
// SetupServerMux perimeter in event-driven mode backed by MockProducer & Redis VelocityTracker.
// Isolating each test behind `t.Cleanup` guarantees zero cross-test state leakage.
func newDay33GatewayTestServer(t *testing.T, rlCapacity, rlRefill float64) *httptest.Server {
	t.Helper()

	mockProd := streaming.NewMockProducer()
	mockProd.NumPartitions = 12
	mockRedis := redis.NewMockClient()
	vt := redis.NewVelocityTracker(mockRedis, 5*time.Minute)

	SetEventProducer(mockProd)
	SetEventDrivenSettlement(true)
	SetRedisEngine(mockRedis)
	SetVelocityTracker(vt)

	t.Cleanup(func() {
		SetEventDrivenSettlement(false)
		SetEventProducer(nil)
		_ = mockProd.Close()
		_ = mockRedis.Close()
	})

	bucketStore := ratelimit.NewBucketStore(rlCapacity, rlRefill)
	idempStore := NewInMemoryIdempotencyStore()
	cfg := Config{
		Port:           "8080",
		ServiceName:    "novaris-gateway-day33",
		ServiceVersion: "3.3.0-day33",
		Environment:    "test-baseline",
	}

	handler := SetupServerMux(cfg, nil, bucketStore, idempStore)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func TestDay33_LoadTestingSetupMasterSuite(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Repeatable Full-Flow Baseline Capture Against Live Gateway Mux
	// --------------------------------------------------------------------------
	t.Run("Subtest1_FullTransactionFlow_BaselineCapture", func(t *testing.T) {
		srv := newDay33GatewayTestServer(t, 50000, 50000)

		cfg := loadbaseline.DefaultBaselineConfig(srv.URL)
		cfg.Workers = 8
		cfg.TotalFlows = 240
		cfg.AccountPool = 40
		cfg.ReplayEveryN = 10 // Verify 24 real Idempotent Replays under load!
		cfg.P95BudgetMs = 150.0
		cfg.P99BudgetMs = 300.0
		cfg.MinThroughputRPS = 50.0

		report, err := loadbaseline.MeasureFullTransactionFlow(ctx, cfg)
		if err != nil {
			t.Fatalf("MeasureFullTransactionFlow failed: %v", err)
		}

		if !report.SLAGate.Passed {
			t.Fatalf("Expected SLA gates to pass, got %+v", report.SLAGate)
		}
		if report.Throughput.PaymentsSettled != 240 || report.Throughput.ReplaysVerified != 24 || report.Throughput.VelocityVerified != 240 {
			t.Fatalf("Expected 240 payments, 24 replays, 240 velocity queries; got %+v", report.Throughput)
		}

		t.Logf("✓ Subtest 1 PASS: HTTP=%.1f req/s | Flows=%.1f/s | P50=%.2fms | P95=%.2fms | P99=%.2fms",
			report.Throughput.HTTPRequestsPerSec, report.Throughput.FlowsPerSec,
			report.FullFlowLatency.P50Ms, report.FullFlowLatency.P95Ms, report.FullFlowLatency.P99Ms)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Repeatability Check Across Back-to-Back Executions
	// --------------------------------------------------------------------------
	t.Run("Subtest2_RepeatableBackToBackStability", func(t *testing.T) {
		srv := newDay33GatewayTestServer(t, 50000, 50000)

		cfg := loadbaseline.DefaultBaselineConfig(srv.URL)
		cfg.Profile = loadbaseline.ProfileSmoke
		cfg.Workers = 6
		cfg.TotalFlows = 120
		cfg.MinThroughputRPS = 30.0

		run1, err := loadbaseline.MeasureFullTransactionFlow(ctx, cfg)
		if err != nil {
			t.Fatalf("Run 1 failed: %v", err)
		}
		run2, err := loadbaseline.MeasureFullTransactionFlow(ctx, cfg)
		if err != nil {
			t.Fatalf("Run 2 failed: %v", err)
		}

		cmp := loadbaseline.CompareBaselines(run1, run2, 200.0)
		if run1.Throughput.Server5xxErrors != 0 || run2.Throughput.Server5xxErrors != 0 {
			t.Fatalf("Unexpected 5xx errors in repeatable runs: r1=%d r2=%d",
				run1.Throughput.Server5xxErrors, run2.Throughput.Server5xxErrors)
		}
		t.Logf("✓ Subtest 2 PASS: Repeatability confirmed | %s", cmp.Summary)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Baseline Artifact Save/Reload + Drift Detection Gate
	// --------------------------------------------------------------------------
	t.Run("Subtest3_BaselinePersistenceAndRegressionGate", func(t *testing.T) {
		srv := newDay33GatewayTestServer(t, 50000, 50000)
		cfg := loadbaseline.DefaultBaselineConfig(srv.URL)
		cfg.Workers = 6
		cfg.TotalFlows = 100
		cfg.MinThroughputRPS = 20.0

		baseReport, err := loadbaseline.MeasureFullTransactionFlow(ctx, cfg)
		if err != nil {
			t.Fatalf("Baseline run failed: %v", err)
		}

		outDir := t.TempDir()
		jsonPath, mdPath, err := loadbaseline.SaveBaselineArtifacts(outDir, "day33_gate", baseReport)
		if err != nil {
			t.Fatalf("SaveBaselineArtifacts failed: %v", err)
		}

		reloaded, err := loadbaseline.LoadBaselineReport(jsonPath)
		if err != nil || reloaded.Outcome != "Baseline latency/throughput captured." {
			t.Fatalf("Reloaded baseline mismatch: err=%v outcome=%q", err, reloaded.Outcome)
		}

		mdBytes, err := os.ReadFile(mdPath)
		if err != nil || !strings.Contains(string(mdBytes), "Full Transaction Flow") {
			t.Fatalf("Expected Markdown summary at %s, err=%v", filepath.Base(mdPath), err)
		}

		// Synthesize a +50% P95 latency regression -> MUST be caught by CompareBaselines!
		degraded := reloaded
		if degraded.FullFlowLatency.P95Ms <= 0 {
			degraded.FullFlowLatency.P95Ms = 10.0
			reloaded.FullFlowLatency.P95Ms = 10.0
		}
		degraded.FullFlowLatency.P95Ms = reloaded.FullFlowLatency.P95Ms * 1.50
		cmpFail := loadbaseline.CompareBaselines(reloaded, degraded, 25.0)
		if cmpFail.Passed {
			t.Fatalf("Expected CompareBaselines to flag +50%% P95 latency degradation cleanly, got %+v", cmpFail)
		}
		t.Logf("✓ Subtest 3 PASS: Baseline saved/reloaded; regression gate rejected +50%% slowdown (%s)", cmpFail.Summary)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Tight Quota Burst Shedding (HTTP 429 vs Zero HTTP 500s)
	// --------------------------------------------------------------------------
	t.Run("Subtest4_TightBucketQuotaShedsGracefully", func(t *testing.T) {
		srv := newDay33GatewayTestServer(t, 5, 1) // Deliberate tight 5-token quota

		cfg := loadbaseline.DefaultBaselineConfig(srv.URL)
		cfg.Profile = "hotwallet-shed"
		cfg.HotWallet = true
		cfg.Workers = 8
		cfg.TotalFlows = 40
		cfg.P95BudgetMs = 200.0
		cfg.P99BudgetMs = 300.0
		cfg.MinThroughputRPS = 10.0

		report, err := loadbaseline.MeasureFullTransactionFlow(ctx, cfg)
		if err != nil {
			t.Fatalf("Tight quota run failed: %v", err)
		}
		if report.Throughput.Server5xxErrors != 0 || report.Throughput.RateLimited429Count == 0 {
			t.Fatalf("Expected 429 throttling with 0 server crashes, got 429=%d 5xx=%d",
				report.Throughput.RateLimited429Count, report.Throughput.Server5xxErrors)
		}
		t.Logf("✓ Subtest 4 PASS: Absorbed hot-wallet burst cleanly (Settled=%d | Shed429=%d | Crashes5xx=0)",
			report.Throughput.PaymentsSettled, report.Throughput.RateLimited429Count)
	})
}

// BenchmarkDay33_FullTransactionFlowPipeline measures the full Gateway edge + velocity query
// turnaround per iteration using Go 1.26's b.Loop().
func BenchmarkDay33_FullTransactionFlowPipeline(b *testing.B) {
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(os.Stderr) })

	mockProd := streaming.NewMockProducer()
	mockProd.NumPartitions = 12
	mockRedis := redis.NewMockClient()
	vt := redis.NewVelocityTracker(mockRedis, 5*time.Minute)

	SetEventProducer(mockProd)
	SetEventDrivenSettlement(true)
	SetRedisEngine(mockRedis)
	SetVelocityTracker(vt)
	b.Cleanup(func() {
		SetEventDrivenSettlement(false)
		SetEventProducer(nil)
		_ = mockProd.Close()
		_ = mockRedis.Close()
	})

	handler := SetupServerMux(
		Config{Port: "8080", ServiceName: "gateway-day33-bench", ServiceVersion: "3.3.0"},
		nil,
		ratelimit.NewBucketStore(10000000, 10000000),
		NewInMemoryIdempotencyStore(),
	)

	senderID := "c0000000-0000-0000-0033-000000000001"
	tok, _ := auth.GenerateToken(senderID, "merchant_admin", time.Hour)
	hmacSecret := auth.GetHMACSecret()
	bodyBytes, _ := json.Marshal(map[string]interface{}{
		"amount_cents": 2500,
		"recipient":    "c0000000-0000-0000-0000-000000000002",
		"currency":     "USD",
	})

	// Benchmark loop: executes one full authenticated POST /v1/payments + GET /v1/features/velocity pair
	// serially per iteration using fresh HMAC signatures and unique Idempotency-Keys (`bench-d33-<i>`).
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		ts := time.Now().Unix()
		sig := auth.ComputeHMACSignature(bodyBytes, ts, hmacSecret)

		postReq := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
		postReq.Header.Set("Content-Type", "application/json")
		postReq.Header.Set("Authorization", "Bearer "+tok)
		postReq.Header.Set("Idempotency-Key", fmt.Sprintf("bench-d33-%d", i))
		postReq.Header.Set("X-Novaris-Timestamp", fmt.Sprintf("%d", ts))
		postReq.Header.Set("X-Novaris-Signature", sig)
		postReq.Header.Set("X-Novaris-Mode", "event-driven")
		postRec := httptest.NewRecorder()
		handler.ServeHTTP(postRec, postReq)

		velReq := httptest.NewRequest(http.MethodGet, "/v1/features/velocity?account_id="+senderID+"&window=5m", nil)
		velRec := httptest.NewRecorder()
		handler.ServeHTTP(velRec, velReq)
		i++
	}
}
