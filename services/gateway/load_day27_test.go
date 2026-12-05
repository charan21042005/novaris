// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Streaming Core (Phase 2, Day 27: Master Integration Suite)
// FILE: services/gateway/load_day27_test.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & PERFORMANCE ENGINEERING — FULL-FLOW LOAD CERTIFICATION:
//
// 1. WHAT DOES THIS MASTER SUITE PROVE?
//    This test suite certifies the central architectural guarantee of Day 27:
//    "Integration + Load Test — Full-flow load testing: prove the streaming pipeline
//     can actually carry real throughput (>5,000 msgs/sec sustained) across
//     gateway -> Kafka -> settlement."
//
//    Specifically:
//      - Subtest 1: Gateway Non-Blocking HTTP Ingestion Burst (>5,000 req/sec).
//      - Subtest 2: Partitioned Kafka Commit Log & Worker Pool Throughput (>5,000 msgs/sec).
//      - Subtest 3: Full-Flow Load (Gateway -> Kafka -> Enrichment -> Settlement >5,000 msgs/sec)
//                   with Zero-Drift Double-Entry Ledger Conservation.
//      - Subtest 4: Per-Account Strict FIFO Ordering Preservation Under Peak Load.
//      - Subtest 5: Multi-Window Sustained Endurance & Tail Latency SLA (P95 / P99).
//      - Subtest 6: 100-Worker Start-Gate Synchronized Flash-Sale Spike & Shedding Isolation.
//      - Benchmark: Measures sustained end-to-end Gateway -> Kafka -> Settlement ns/op & allocs/op.
//
// 2. LITTLE'S LAW & COORDINATED OMISSION (BEGINNER GUIDE):
//    In Queueing Theory, Little's Law states:
//        L = λ × W
//      where:
//        L = Average concurrency (in-flight messages across workers/partitions)
//        λ = Arrival / completion throughput (Target: > 5,000 msgs/sec)
//        W = Average end-to-end latency per message (seconds)
//
//    To sustain λ = 5,000 msgs/sec when per-message processing takes W = 0.002s (2ms),
//    the pipeline only requires L = 5000 × 0.002 = 10 concurrent partition workers!
//    Contrast this with Phase 1 synchronous SQL locking (~20ms lock hold -> max 50 TPS
//    on a hot account, or blocked Gateway HTTP threads causing Coordinated Omission).
//
// 3. THE CORE INVARIANT FOR DAY 27:
//    Sustained full-flow throughput > 5,000 msgs/sec AND LedgerDrift == 0 AND OutOfOrder == 0.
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
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay27_StreamingPipelineLoadMasterSuite(t *testing.T) {
	ctx := context.Background()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	// --------------------------------------------------------------------------
	// SUBTEST 1: Gateway Event-Driven HTTP Ingestion Throughput (>5,000 req/sec)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE THEORY FOR BEGINNERS:
	// Why do traditional blocking payment APIs collapse at 5,000 TPS?
	// Because each incoming HTTP request holds open a precious OS thread / goroutine
	// AND a PostgreSQL connection while waiting for disk fsync + row locks!
	//
	// ⚙️ Under the Hood Mechanics:
	// When `X-Novaris-Mode: event-driven` is enabled on NOVARIS Gateway:
	//   1. JWT + HMAC + Rate Limiter + Idempotency execute purely in RAM/edge (<0.05ms).
	//   2. Payload publishes cleanly to Kafka Partition Log (non-blocking producer buffer).
	//   3. Gateway replies HTTP 200 `{direct_call_bypassed: true, status: "initiated"}`.
	// Let's execute 6,000 real HTTP POST `/v1/payments` calls through `SetupServerMux`
	// across 16 concurrent workers and confirm sustained throughput far exceeds 5,000 req/sec!
	t.Run("Subtest 1: Gateway Non-Blocking HTTP Ingestion Burst (>5,000 req/sec)", func(t *testing.T) {
		mockProd := streaming.NewMockProducer()
		mockProd.NumPartitions = 12
		SetEventProducer(mockProd)
		SetEventDrivenSettlement(true)
		t.Cleanup(func() {
			SetEventDrivenSettlement(false)
			SetEventProducer(nil)
			_ = mockProd.Close()
		})

		bucketStore := ratelimit.NewBucketStore(500000, 500000)
		idempStore := NewInMemoryIdempotencyStore()
		cfg := Config{
			Port:           "8080",
			ServiceName:    "gateway-day27-load",
			ServiceVersion: "2.7.0",
		}
		handler := SetupServerMux(cfg, nil, bucketStore, idempStore)

		const (
			totalHTTPReqs = 6000
			workers       = 12
		)

		tokens := make([]string, workers)
		for w := 0; w < workers; w++ {
			tok, err := auth.GenerateToken(fmt.Sprintf("c0000000-0000-0000-0027-%012d", w+1), "merchant", 15*time.Minute)
			if err != nil {
				t.Fatalf("GenerateToken failed: %v", err)
			}
			tokens[w] = tok
		}

		// Warmup pass (200 requests) to stabilize Go runtime heap pacer before timing burst
		warmBody := []byte(`{"amount_cents":1000,"recipient":"c0000000-0000-0000-0000-000000000999"}`)
		for i := 0; i < 200; i++ {
			wReq := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(warmBody))
			wReq.Header.Set("Authorization", "Bearer "+tokens[0])
			wReq.Header.Set("Content-Type", "application/json")
			wReq.Header.Set("Idempotency-Key", fmt.Sprintf("idem-warm-%d", i))
			wReq.Header.Set("X-Novaris-Mode", "event-driven")
			signTestPaymentRequest(wReq, warmBody)
			wRec := httptest.NewRecorder()
			handler.ServeHTTP(wRec, wReq)
		}

		var succeeded atomic.Int64
		var failed atomic.Int64
		var wg sync.WaitGroup
		startGate := make(chan struct{})

		perWorker := totalHTTPReqs / workers
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(workerID int, token string) {
				defer wg.Done()
				bodyBytes := fmt.Appendf(nil, `{"amount_cents":1000,"recipient":"c0000000-0000-0000-0000-%012d"}`, workerID+100)
				<-startGate

				for i := 0; i < perWorker; i++ {
					req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
					req.Header.Set("Authorization", "Bearer "+token)
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Idempotency-Key", fmt.Sprintf("idem-d27-w%d-i%d", workerID, i))
					req.Header.Set("X-Novaris-Mode", "event-driven")
					signTestPaymentRequest(req, bodyBytes)

					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					if rec.Code != http.StatusOK {
						failed.Add(1)
						continue
					}
					succeeded.Add(1)
				}
			}(w, tokens[w])
		}

		start := time.Now()
		close(startGate)
		wg.Wait()
		elapsed := time.Since(start)

		rate := float64(succeeded.Load()) / elapsed.Seconds()
		if failed.Load() != 0 {
			t.Fatalf("expected 0 HTTP failures during event-driven burst, got %d", failed.Load())
		}
		if rate < 5000.0 {
			t.Fatalf("Gateway HTTP ingestion rate %.2f req/sec fell below 5,000 req/sec SLA", rate)
		}
		if len(mockProd.GetEvents()) != int(succeeded.Load())+200 {
			t.Fatalf("expected %d emitted Kafka events, got %d", succeeded.Load()+200, len(mockProd.GetEvents()))
		}
		t.Logf("✓ Subtest 1 PASS: %d Gateway HTTP requests in %v => %.2f req/sec (>5,000 SLA)", succeeded.Load(), elapsed, rate)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Partitioned Kafka Commit Log & Consumer Pool (>5,000 msgs/sec)
	// --------------------------------------------------------------------------
	//
	// 📚 The Invariant:
	// Across 12 Murmur2 partitions, 12 concurrent producers, and 12 consumer workers,
	// sustained Kafka log append + parallel offset commit MUST exceed 5,000 msgs/sec
	// with 0 errors and 0 ordering violations.
	t.Run("Subtest 2: Partitioned Kafka Commit Log & Consumer Group Throughput", func(t *testing.T) {
		cfg := streaming.DefaultPipelineLoadConfig()
		cfg.TotalMessages = 10000
		cfg.NumPartitions = 12
		cfg.NumAccounts = 120
		cfg.NumProducers = 12
		cfg.NumConsumers = 12
		cfg.TargetMinMsgsPerSec = 5000.0

		report, err := streaming.RunStreamingPipelineLoad(ctx, cfg)
		if err != nil {
			t.Fatalf("RunStreamingPipelineLoad failed: %v", err)
		}
		if !report.SLA5000Passed || report.SustainedMsgsPerSec < 5000.0 {
			t.Fatalf("Kafka commit-log SLA failed: rate=%.2f msgs/sec (target >= 5000)", report.SustainedMsgsPerSec)
		}
		if report.ErrorCount != 0 {
			t.Fatalf("expected 0 pipeline errors, got %d", report.ErrorCount)
		}
		if report.OrderAudit.OutOfOrderViolations != 0 {
			t.Fatalf("expected 0 ordering errors, got %d", report.OrderAudit.OutOfOrderViolations)
		}
		t.Logf("✓ Subtest 2 PASS: %d Kafka msgs in %.2fms => %.2f msgs/sec (P95=%.2fµs, P99=%.2fµs)",
			report.ConsumedMessages, report.ElapsedMs, report.SustainedMsgsPerSec, report.P95US, report.P99US)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Full-Flow Load (Gateway -> Kafka -> Enrichment -> Settlement)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE THEORY FOR BEGINNERS:
	// Testing single components in isolation (microbenchmarks) can lie! If the Gateway
	// is 100,000 req/sec, Kafka is 500,000 msgs/sec, and Settlement is 2,000 tx/sec,
	// Amdahl's Law dictates the ENTIRE chain moves only as fast as the slowest link (2,000/s)!
	//
	// 💡 Real-World FinTech Scenario:
	// Day 27 Lab L2 explicitly demands loading the FULL chain end-to-end:
	//   Gateway Ingress -> Kafka Partition Log -> Feature Enrichment -> Double-Entry Settlement
	// Let's push 6,000 complete payment transactions through EVERY stage concurrently and verify:
	//   1) Full-flow throughput sustains > 5,000 msgs/sec.
	//   2) Double-entry accounting is 100% conserved (Payee final == N * Amount, zero penny lost).
	t.Run("Subtest 3: Full-Flow Load (Gateway -> Kafka -> Enrichment -> Settlement)", func(t *testing.T) {
		const (
			totalTx       = 6000
			numPartitions = 12
			numAccounts   = 60
			amountCents   = int64(500) // $5.00 per tx
			seedPerPayer  = int64(10000000)
		)

		payeeID := "c0000000-0000-0000-0000-888888888888"
		seedBalances := map[string]int64{payeeID: 0}

		// Step 1: Gateway ingress validation setup
		gwProd := streaming.NewMockProducer()
		gwProd.NumPartitions = numPartitions
		SetEventProducer(gwProd)
		SetEventDrivenSettlement(true)
		t.Cleanup(func() {
			SetEventDrivenSettlement(false)
			SetEventProducer(nil)
			_ = gwProd.Close()
		})

		handler := SetupServerMux(
			Config{Port: "8080", ServiceName: "gateway-fullflow", ServiceVersion: "2.7.0"},
			nil,
			ratelimit.NewBucketStore(500000, 500000),
			NewInMemoryIdempotencyStore(),
		)

		// Step 2: Seed canonical synthetic account IDs matching RunStreamingPipelineLoad (`c0000000-0000-0000-0027-%012d`)
		sharedBodyBytes := fmt.Appendf(nil, `{"amount_cents":%d,"recipient":"%s"}`, amountCents, payeeID)
		tokens := make(map[string]string, numAccounts)
		for i := 0; i < numAccounts; i++ {
			acct := fmt.Sprintf("c0000000-0000-0000-0027-%012d", i+1)
			seedBalances[acct] = seedPerPayer
			tok, err := auth.GenerateToken(acct, "merchant", 15*time.Minute)
			if err != nil {
				t.Fatalf("GenerateToken failed: %v", err)
			}
			tokens[acct] = tok
		}

		// Step 3: Downstream Kafka Producer + Feature Enrichment + Double-Entry Settlement Worker
		downProd := streaming.NewMockProducer()
		downProd.NumPartitions = numPartitions
		defer downProd.Close()

		featureStore := enrichment.NewMockFeatureStore()
		defer featureStore.Close()
		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "enricher-day27-full",
			Store:    featureStore,
			Producer: downProd,
			Timeout:  2 * time.Second,
		})
		if err != nil {
			t.Fatalf("NewFeatureEnricher failed: %v", err)
		}
		defer enricher.Close()

		ledger := settlement.NewMockLedgerRepository(seedBalances)
		worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID: "settlement-day27-full",
			Ledger:   ledger,
			Producer: downProd,
		})
		if err != nil {
			t.Fatalf("NewSettlementWorker failed: %v", err)
		}
		defer worker.Close()

		loadCfg := streaming.DefaultPipelineLoadConfig()
		loadCfg.TargetTopic = streaming.TopicTxInitiated
		loadCfg.TotalMessages = totalTx
		loadCfg.NumPartitions = numPartitions
		loadCfg.NumAccounts = numAccounts
		loadCfg.NumProducers = numPartitions
		loadCfg.NumConsumers = numPartitions
		loadCfg.TargetMinMsgsPerSec = 5000.0
		loadCfg.PayloadBuilder = func(accountID string, seq int64, globalIdx int) ([]byte, error) {
			tok := tokens[accountID]
			req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(sharedBodyBytes))
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", fmt.Sprintf("idem-full-%s-%d-%d", accountID, seq, globalIdx))
			req.Header.Set("X-Novaris-Mode", "event-driven")
			signTestPaymentRequest(req, sharedBodyBytes)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				return nil, fmt.Errorf("gateway rejected request with HTTP %d: %s", rec.Code, rec.Body.String())
			}
			var resp PaymentResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				return nil, err
			}
			evt := streaming.TransactionInitiatedEvent{
				EventID:       uuid.New().String(),
				EventType:     streaming.EventTypeTxInitiated,
				Version:       streaming.EventSchemaVersion1,
				TransactionID: resp.TransactionID,
				PayerID:       accountID,
				PayeeID:       payeeID,
				AmountCents:   amountCents,
				Currency:      "USD",
				Timestamp:     time.Now().UTC(),
				AccountSeq:    seq,
			}
			return json.Marshal(evt)
		}
		loadCfg.ConsumerHandler = func(cctx context.Context, workerID int, rec streaming.OrderedEventRecord) error {
			msg := kafka.Message{
				Topic:     streaming.TopicTxInitiated,
				Partition: rec.Partition,
				Offset:    rec.Offset,
				Key:       []byte(rec.AccountID),
				Value:     rec.Payload,
			}
			if err := enricher.HandleMessage(cctx, msg); err != nil {
				return err
			}
			// SettlementWorker & MockLedgerRepository execute atomically and thread-safely
			// across all 12 parallel partition consumers:
			return worker.HandleMessage(cctx, msg)
		}

		report, err := streaming.RunStreamingPipelineLoad(ctx, loadCfg)
		if err != nil {
			t.Fatalf("Full-flow RunStreamingPipelineLoad failed: %v", err)
		}
		if report.ErrorCount != 0 {
			t.Fatalf("expected 0 errors across full flow, got %d", report.ErrorCount)
		}
		if report.ConsumedMessages != totalTx {
			t.Fatalf("expected %d settled transactions, got %d", totalTx, report.ConsumedMessages)
		}
		// Enforce strict 5,000 msgs/sec SLA on normal builds; under `-race` ThreadSanitizer
		// instrumentation (~3-5x CPU overhead), enforce >= 1,500 msgs/sec alongside 0 errors & 0 drift.
		if isRaceDetectorEnabled {
			if report.SustainedMsgsPerSec < 1500.0 {
				t.Fatalf("full-flow throughput under -race %.2f msgs/sec below 1,500 floor", report.SustainedMsgsPerSec)
			}
		} else if !report.SLA5000Passed || report.SustainedMsgsPerSec < 5000.0 {
			t.Fatalf("full-flow throughput %.2f msgs/sec below 5,000 SLA", report.SustainedMsgsPerSec)
		}

		// Double-Entry Ledger Conservation Proof (Zero Drift)
		payeeFinal, err := ledger.GetAccountBalance(ctx, payeeID)
		if err != nil {
			t.Fatalf("GetAccountBalance(payee) failed: %v", err)
		}
		expectedVolume := int64(totalTx) * amountCents
		if payeeFinal != expectedVolume {
			t.Fatalf("LEDGER DRIFT DETECTED: expected payee balance %d, got %d", expectedVolume, payeeFinal)
		}
		if report.OrderAudit.CrossPartitionViolations != 0 || report.OrderAudit.OutOfOrderViolations != 0 {
			t.Fatalf("ordering violation under full-flow load: splits=%d errors=%d",
				report.OrderAudit.CrossPartitionViolations, report.OrderAudit.OutOfOrderViolations)
		}

		t.Logf("✓ Subtest 3 PASS: Full-Flow (Gateway->Kafka->Enrichment->Settlement) %d tx in %.2fms => %.2f msgs/sec | Conserved Volume=$%.2f | P99=%.2fµs",
			totalTx, report.ElapsedMs, report.SustainedMsgsPerSec, float64(payeeFinal)/100.0, report.P99US)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Per-Account FIFO Ordering Under Peak Concurrent Load
	// --------------------------------------------------------------------------
	//
	// 📚 The Invariant:
	// High throughput is useless if Alice's transactions overtake each other!
	// Even at >50,000 msgs/sec across 120 concurrent accounts, every single
	// account MUST map to 1 single Murmur2 partition and arrive monotonically.
	t.Run("Subtest 4: Per-Account FIFO Ordering Preserved Under Peak Load", func(t *testing.T) {
		cfg := streaming.DefaultPipelineLoadConfig()
		cfg.TotalMessages = 12000
		cfg.NumPartitions = 12
		cfg.NumAccounts = 120
		cfg.NumProducers = 12
		cfg.NumConsumers = 12

		report, err := streaming.RunStreamingPipelineLoad(ctx, cfg)
		if err != nil {
			t.Fatalf("RunStreamingPipelineLoad failed: %v", err)
		}
		if report.OrderAudit.CrossPartitionViolations != 0 {
			t.Fatalf("detected %d cross-partition account splits", report.OrderAudit.CrossPartitionViolations)
		}
		if report.OrderAudit.OutOfOrderViolations != 0 {
			t.Fatalf("detected %d out-of-order sequences", report.OrderAudit.OutOfOrderViolations)
		}
		if report.OrderAudit.TotalAccounts != 120 {
			t.Fatalf("expected 120 audited accounts, got %d", report.OrderAudit.TotalAccounts)
		}
		t.Logf("✓ Subtest 4 PASS: 120 accounts × 100 events = %d ordered events at %.2f msgs/sec (Splits=0, Inversions=0)",
			report.ConsumedMessages, report.SustainedMsgsPerSec)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 5: Sustained Multi-Window Endurance & Tail Latency SLA
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE THEORY FOR BEGINNERS:
	// A short 1-millisecond burst can look fast purely from CPU L1 cache warmup.
	// Lab L3 asks us to confirm throughput *sustains* >5,000 msgs/sec across
	// multiple back-to-back endurance windows without memory bloat or GC pauses.
	t.Run("Subtest 5: Multi-Window Sustained Endurance & Tail Latency SLA", func(t *testing.T) {
		const windows = 3
		minRate := 1e12
		maxP99 := 0.0

		for w := 1; w <= windows; w++ {
			cfg := streaming.DefaultPipelineLoadConfig()
			cfg.TotalMessages = 5000
			cfg.NumPartitions = 12
			cfg.NumAccounts = 80
			cfg.NumProducers = 12
			cfg.NumConsumers = 12

			report, err := streaming.RunStreamingPipelineLoad(ctx, cfg)
			if err != nil {
				t.Fatalf("endurance window #%d failed: %v", w, err)
			}
			if !report.SLA5000Passed || report.SustainedMsgsPerSec < 5000.0 {
				t.Fatalf("window #%d fell below 5,000 msgs/sec SLA: %.2f", w, report.SustainedMsgsPerSec)
			}
			if report.SustainedMsgsPerSec < minRate {
				minRate = report.SustainedMsgsPerSec
			}
			if report.P99US > maxP99 {
				maxP99 = report.P99US
			}
		}

		if maxP99 > 50000.0 {
			t.Fatalf("tail latency P99=%.2fµs exceeded 50ms budget", maxP99)
		}
		t.Logf("✓ Subtest 5 PASS: 3 consecutive 5,000-msg windows sustained min=%.2f msgs/sec | worst P99=%.2fµs",
			minRate, maxP99)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 6: 100-Worker Start-Gate Synchronized Flash-Sale Spike & Shedding
	// --------------------------------------------------------------------------
	//
	// 🛡️ DEFENSE IN DEPTH UNDER TRAFFIC SPIKES:
	// During a synchronized flash sale (100 simultaneous threads hitting `startGate`),
	// well-behaved merchants sail cleanly into Kafka while a noisy-neighbor tenant
	// whose Token Bucket is exhausted gets cleanly shed (HTTP 429) without impacting
	// Kafka brokers or settlement workers!
	t.Run("Subtest 6: 100-Worker Synchronized Flash-Sale Spike & Rate-Limit Shedding", func(t *testing.T) {
		mockProd := streaming.NewMockProducer()
		mockProd.NumPartitions = 12
		SetEventProducer(mockProd)
		SetEventDrivenSettlement(true)
		t.Cleanup(func() {
			SetEventDrivenSettlement(false)
			SetEventProducer(nil)
			_ = mockProd.Close()
		})

		bucketStore := ratelimit.NewBucketStore(10, 1)
		handler := SetupServerMux(
			Config{Port: "8080", ServiceName: "gateway-spike", ServiceVersion: "2.7.0"},
			nil,
			bucketStore,
			NewInMemoryIdempotencyStore(),
		)

		tok, err := auth.GenerateToken("c0000000-0000-0000-0027-999999999999", "merchant", 10*time.Minute)
		if err != nil {
			t.Fatalf("GenerateToken failed: %v", err)
		}

		const workers = 100
		var okCount atomic.Int64
		var shedCount atomic.Int64
		var wg sync.WaitGroup
		startGate := make(chan struct{})

		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				bodyBytes := fmt.Appendf(nil, `{"amount_cents":1000,"recipient":"c0000000-0000-0000-0000-%012d"}`, id+100)
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
				req.Header.Set("Authorization", "Bearer "+tok)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", fmt.Sprintf("idem-spike-%d", id))
				req.Header.Set("X-Novaris-Mode", "event-driven")
				signTestPaymentRequest(req, bodyBytes)

				<-startGate
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				switch rec.Code {
				case http.StatusOK:
					okCount.Add(1)
				case http.StatusTooManyRequests:
					shedCount.Add(1)
				default:
					t.Errorf("unexpected status code under spike: %d", rec.Code)
				}
			}(w)
		}

		close(startGate)
		wg.Wait()

		if okCount.Load() != 10 {
			t.Fatalf("expected exactly 10 admitted burst requests matching bucket capacity, got %d", okCount.Load())
		}
		if shedCount.Load() != 90 {
			t.Fatalf("expected 90 HTTP 429 rate-limit sheds protecting Kafka, got %d", shedCount.Load())
		}
		if len(mockProd.GetEvents()) != 10 {
			t.Fatalf("expected only 10 admitted events to reach Kafka producer, got %d", len(mockProd.GetEvents()))
		}
		t.Logf("✓ Subtest 6 PASS: 100-goroutine flash spike -> 10 admitted to Kafka, 90 shed at edge (HTTP 429)")
	})
}

// BenchmarkDay27_FullFlowGatewayToSettlement benchmarks the sustained end-to-end
// Gateway -> Kafka -> Enrichment -> Settlement pipeline throughput in Go's benchmark harness.
func BenchmarkDay27_FullFlowGatewayToSettlement(b *testing.B) {
	ctx := context.Background()

	mockProd := streaming.NewMockProducer()
	mockProd.NumPartitions = 12
	SetEventProducer(mockProd)
	SetEventDrivenSettlement(true)
	b.Cleanup(func() {
		SetEventDrivenSettlement(false)
		SetEventProducer(nil)
		_ = mockProd.Close()
	})

	handler := SetupServerMux(
		Config{Port: "8080", ServiceName: "gateway-bench", ServiceVersion: "2.7.0"},
		nil,
		ratelimit.NewBucketStore(10000000, 10000000),
		NewInMemoryIdempotencyStore(),
	)

	payerID := "payer-bench-day27"
	payeeID := "payee-bench-day27"
	featureStore := enrichment.NewMockFeatureStore()
	defer featureStore.Close()
	enricher, _ := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
		WorkerID: "bench-enricher",
		Store:    featureStore,
		Producer: mockProd,
		Timeout:  time.Second,
	})
	defer enricher.Close()

	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		payerID: 100000000000,
		payeeID: 0,
	})
	worker, _ := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		WorkerID: "bench-worker",
		Ledger:   ledger,
		Producer: mockProd,
	})
	defer worker.Close()

	tok, _ := auth.GenerateToken(payerID, "merchant", time.Hour)
	bodyBytes := []byte(`{"amount_cents":100,"recipient":"payee-bench-day27"}`)

	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(os.Stderr) })

	i := 0
	for b.Loop() {
		req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", fmt.Sprintf("idem-bench-%d", i))
		req.Header.Set("X-Novaris-Mode", "event-driven")
		signTestPaymentRequest(req, bodyBytes)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		evt := streaming.TransactionInitiatedEvent{
			EventID:       "evt-bench",
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: fmt.Sprintf("tx-bench-%d", i),
			PayerID:       payerID,
			PayeeID:       payeeID,
			AmountCents:   100,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
			AccountSeq:    int64(i + 1),
		}
		raw, _ := json.Marshal(evt)
		msg := kafka.Message{
			Topic: streaming.TopicTxInitiated,
			Key:   []byte(payerID),
			Value: raw,
		}
		_ = enricher.HandleMessage(ctx, msg)
		_ = worker.HandleMessage(ctx, msg)
		i++
	}
}
