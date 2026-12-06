// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 39: pprof Lab & Benchmarks)
// FILE: services/gateway/pprof_day39_test.go
// RUN: go test -v -count=1 -run TestDay39_PprofDiagnosticsMasterSuite ./services/gateway
//      go test -run="^$" -bench=BenchmarkDay39_ -benchmem -cpuprofile=cpu.pprof -memprofile=mem.pprof ./services/gateway
// ==============================================================================
//
// 📚 DAY 39 RESOURCE R1 + LAB L2/L3 — PROFILING GO PROGRAMS (`go tool pprof`):
//   1. Tests live isolated HTTP `net/http/pprof` routes (`/debug/pprof/`, `cmdline`,
//      `heap?debug=1`, `goroutine?debug=1`) WITHOUT exposing `/debug/pprof/` on the
//      public payment API mux!
//   2. Exercises real Gateway (`SetupServerMux` + JWT + RateLimit + HMAC + Idempotency)
//      AND Settlement Worker (`HandleMessage` + Redlock + OCC + MockLedger) under
//      `BenchmarkDay39_*` so `go tool pprof` captures authentic flame-graph hotspots!
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/profiler"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay39_PprofDiagnosticsMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Isolated `net/http/pprof` Mux Security & Live Route Verification
	// --------------------------------------------------------------------------
	t.Run("Subtest1_IsolatedDebugPprofRoutesHealthy_AndPublicMuxProtected", func(t *testing.T) {
		pprofMux := NewPprofMux()

		// Verify core diagnostic routes return HTTP 200 cleanly on isolated loopback mux:
		for _, path := range []string{"/debug/pprof/", "/debug/pprof/cmdline", "/debug/pprof/heap?debug=1", "/debug/pprof/goroutine?debug=1"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			pprofMux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
				t.Fatalf("expected HTTP 200 non-empty pprof response for %s, got code=%d len=%d", path, rec.Code, rec.Body.Len())
			}
		}

		// Security invariant: Public Gateway Mux MUST NOT accidentally expose /debug/pprof/!
		pubMux := SetupServerMux(
			Config{Port: "8080", ServiceName: "novaris-gw", ServiceVersion: "0.39.0", Environment: "test"},
			nil,
			ratelimit.NewBucketStore(100, 100),
			NewInMemoryIdempotencyStore(),
		)
		pubReq := httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil)
		pubRec := httptest.NewRecorder()
		pubMux.ServeHTTP(pubRec, pubReq)
		if pubRec.Code != http.StatusNotFound {
			t.Fatalf("SECURITY VIOLATION: public Gateway mux exposed /debug/pprof/ (got %d, want 404)", pubRec.Code)
		}
		t.Log("✓ Subtest 1 PASS: Isolated NewPprofMux serves runtime profiles cleanly while public mux returns 404!")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Programmatic CPU + Heap Profile Capture on Gateway & Settlement
	// --------------------------------------------------------------------------
	t.Run("Subtest2_RuntimePprofCapturesGatewayAndSettlementProfiles", func(t *testing.T) {
		tmpDir := t.TempDir()
		res, err := profiler.RunFullProfilingPass(ctx, profiler.ProfileConfig{
			OutputDir:   tmpDir,
			Iterations:  2000,
			Concurrency: 4,
		})
		if err != nil {
			t.Fatalf("RunFullProfilingPass failed: %v", err)
		}
		if !profiler.ValidateGzipPprofHeader(res.GatewayCPU.FilePath) || !profiler.ValidateGzipPprofHeader(res.SettlementHeap.FilePath) {
			t.Fatalf("captured profile missing gzip protobuf header: gw=%+v stl=%+v", res.GatewayCPU, res.SettlementHeap)
		}
		t.Logf("✓ Subtest 2 PASS: Gateway(%.0f ops/s, %dKB) + Settlement(%.0f ops/s, %dKB) profiles captured cleanly!",
			res.GatewayCPU.ThroughputOpsS, res.GatewayHeap.AllocDeltaKB,
			res.SettlementCPU.ThroughputOpsS, res.SettlementHeap.AllocDeltaKB)
	})
}

// BenchmarkDay39_GatewayFullPipelineProfile drives the full Gateway HTTP defense pipeline
// (`JWT -> RateLimiter -> HMAC -> Idempotency -> Payment`) for real `go test -cpuprofile/-memprofile`
// hotspot extraction (`go tool pprof`).
func BenchmarkDay39_GatewayFullPipelineProfile(b *testing.B) {
	prevMode := IsEventDrivenSettlementEnabled()
	SetEventDrivenSettlement(true)
	defer SetEventDrivenSettlement(prevMode)

	prevProd := GetEventProducer()
	prod := streaming.NewMockProducer()
	SetEventProducer(prod)
	defer func() {
		prod.Close()
		SetEventProducer(prevProd)
	}()

	SetRedisEngine(redis.NewMockClient())
	buckets := ratelimit.NewBucketStore(10000000, 10000000)
	idemp := NewInMemoryIdempotencyStore()
	handler := SetupServerMux(
		Config{Port: "8080", ServiceName: "novaris-gateway", ServiceVersion: "0.39.0", Environment: "pprof"},
		nil,
		buckets,
		idemp,
	)

	tok, err := auth.GenerateToken("c0000000-0000-0000-0039-000000000001", "merchant_admin", time.Hour)
	if err != nil {
		b.Fatalf("GenerateToken failed: %v", err)
	}
	secret := auth.GetHMACSecret()
	payload := []byte(`{"amount_cents":2500,"recipient":"c0000000-0000-0000-0000-000000000002"}`)
	ts := time.Now().Unix()
	tsStr := strconv.FormatInt(ts, 10)
	sig := auth.ComputeHMACSignature(payload, ts, secret)

	// `b.ReportAllocs()` tracks exact per-op B/op & allocs/op alongside `b.Loop()`,
	// excluding setup initialization time cleanly from CPU & memory benchmarks.
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		// Unique idempotency keys mod 1024 prevent instant short-circuiting so pprof
		// captures authentic JWT validation, RateLimiter & HMAC work on every request!
		req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("X-Novaris-Timestamp", tsStr)
		req.Header.Set("X-Novaris-Signature", sig)
		req.Header.Set(HeaderIdempotencyKey, "pprof-gw-"+strconv.Itoa(i%1024))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("unexpected gateway HTTP status %d: %s", rec.Code, rec.Body.String())
		}
	}
}

// BenchmarkDay39_SettlementWorkerProfile drives the Settlement Consumer Worker hot path
// (`JSON Unmarshal -> Redlock AccountMutex -> OCC Ledger -> Event Emit`) for real `go tool pprof`
// CPU & heap flame-graph profiling!
func BenchmarkDay39_SettlementWorkerProfile(b *testing.B) {
	ctx := context.Background()
	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		"payer-pprof-bench": 1_000_000_000_000,
		"payee-pprof-bench": 0,
	})
	rlEngines := []redis.Engine{redis.NewMockClient(), redis.NewMockClient(), redis.NewMockClient()}
	rl, _ := redis.NewRedlock(rlEngines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(10, time.Millisecond, time.Millisecond))
	accMutex := redis.NewAccountMutex(rl)
	prod := streaming.NewMockProducer()
	defer prod.Close()
	policy := occ.DefaultRetryPolicy()

	worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		WorkerID:     "bench-stl-pprof",
		Ledger:       ledger,
		AccountMutex: accMutex,
		Producer:     prod,
		OCCPolicy:    &policy,
	})
	if err != nil {
		b.Fatalf("NewSettlementWorker failed: %v", err)
	}
	defer worker.Close()

	// Include heap allocation telemetry so `-memprofile` and `benchmem` expose Redlock/JSON churn!
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		// Generate fresh event + transaction UUIDs per message just like live gateway producers do.
		evt := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: uuid.New().String(),
			PayerID:       "payer-pprof-bench",
			PayeeID:       "payee-pprof-bench",
			AmountCents:   100,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}
		raw, _ := json.Marshal(evt)
		msg := kafka.Message{Topic: streaming.TopicTxInitiated, Partition: i % 4, Offset: int64(i), Key: []byte("payer-pprof-bench"), Value: raw}
		if err := worker.HandleMessage(ctx, msg); err != nil {
			b.Fatalf("HandleMessage failed: %v", err)
		}
	}
}
