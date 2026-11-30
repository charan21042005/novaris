// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 2, Day 24: Master Integration Suite)
// FILE: services/gateway/settlement_day24_test.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & SYSTEM INTEGRATION TESTING:
//
// 1. WHAT DOES THIS MASTER SUITE PROVE?
//    This test suite proves the central architectural transformation of Day 24:
//    "Event-driven refactor — replace the direct-call settlement path with a real Kafka consumer."
//
//    Specifically:
//      - Subtest 1: Gateway Ingress bypasses direct-call database writes and enlists/publishes tx.initiated.
//      - Subtest 2: The Settlement Worker consumes from Kafka consumer group "novaris-settlement-workers".
//      - Subtest 3: Redis Redlock prevents concurrent balance corruption across multiple worker routines.
//      - Subtest 4: End-to-end decoupled pipeline (Gateway -> Kafka -> Worker -> Redlock -> Ledger -> Settled Event).
//      - Subtest 5: Idempotency deduplication guarantees that Kafka redeliveries NEVER double-debit.
//      - Subtest 6: Poison-pill payloads are safely quarantined to DLQ without Head-of-Line blocking.
//      - Microbenchmark: Measures sustained single-node settlement worker processing throughput.
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// helper to sign requests matching Gateway middleware pipeline
func signTestPaymentRequest(req *http.Request, body []byte) {
	ts := time.Now().Unix()
	req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("X-Novaris-Signature", auth.ComputeHMACSignature(body, ts, auth.GetHMACSecret()))
}

func TestDay24_KafkaDrivenSettlementMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Gateway Direct-Call Bypass (Ingress Event-Driven Mode)
	// --------------------------------------------------------------------------
	t.Run("Subtest 1: Gateway Direct-Call Bypass", func(t *testing.T) {
		mockProd := streaming.NewMockProducer()
		SetEventProducer(mockProd)
		defer SetEventProducer(nil)

		bucketStore := ratelimit.NewBucketStore(100, 100)
		idempStore := NewInMemoryIdempotencyStore()

		cfg := Config{
			Port:           "8080",
			ServiceName:    "gateway-day24-test",
			ServiceVersion: "2.0.0",
		}

		handler := SetupServerMux(cfg, nil, bucketStore, idempStore)

		senderMerchant := "merchant_day24_alpha"
		token, err := auth.GenerateToken(senderMerchant, "merchant", 15*time.Minute)
		if err != nil {
			t.Fatalf("Failed to generate test token: %v", err)
		}

		bodyBytes := []byte(`{"amount_cents": 15000, "recipient": "c0000000-0000-0000-0000-000000000002"}`)
		req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "idem-day24-"+uuid.New().String())
		req.Header.Set("X-Novaris-Mode", "event-driven")

		signTestPaymentRequest(req, bodyBytes)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("Expected HTTP 200, got %d: %s", rec.Code, rec.Body.String())
		}

		var resp PaymentResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("Failed to unmarshal payment response: %v", err)
		}

		if resp.Status != "initiated" {
			t.Errorf("Expected status 'initiated', got '%s'", resp.Status)
		}
		if !resp.DirectCallBypassed {
			t.Errorf("Expected DirectCallBypassed to be true")
		}
		if resp.ProcessingMode != "EVENT_DRIVEN" {
			t.Errorf("Expected ProcessingMode 'EVENT_DRIVEN', got '%s'", resp.ProcessingMode)
		}

		// Verify event arrived in mock Kafka producer
		events := mockProd.GetEvents()
		if len(events) != 1 {
			t.Fatalf("Expected 1 event emitted to Kafka producer, got %d", len(events))
		}
		if events[0].TransactionID != resp.TransactionID {
			t.Errorf("Mismatched transaction ID: resp=%s, kafka=%s", resp.TransactionID, events[0].TransactionID)
		}
		t.Logf("✓ Subtest 1: Gateway direct-call bypass verified (tx_id: %s, mode: EVENT_DRIVEN)", resp.TransactionID)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Settlement Worker Consumer Group Ingestion
	// --------------------------------------------------------------------------
	t.Run("Subtest 2: Settlement Worker Consumer Group Ingestion", func(t *testing.T) {
		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			"payer-1": 80000,
			"payee-1": 10000,
		})

		worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID: "worker-test-sub2",
			Ledger:   ledger,
		})
		if err != nil {
			t.Fatalf("Failed to create worker: %v", err)
		}
		defer worker.Close()

		evt := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.TopicTxInitiated,
			TransactionID: "tx-sub2-100",
			PayerID:       "payer-1",
			PayeeID:       "payee-1",
			AmountCents:   25000,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}
		payload, _ := json.Marshal(evt)
		msg := kafka.Message{
			Topic:     streaming.TopicTxInitiated,
			Partition: 0,
			Offset:    1,
			Key:       []byte("payer-1"),
			Value:     payload,
		}

		if err := worker.HandleMessage(ctx, msg); err != nil {
			t.Fatalf("Worker HandleMessage returned error: %v", err)
		}

		bal, _ := ledger.GetAccountBalance(ctx, "payer-1")
		if bal != 55000 {
			t.Errorf("Expected payer balance 55000, got %d", bal)
		}

		stats := worker.Stats()
		if stats.TotalProcessed != 1 || stats.TotalSettled != 1 {
			t.Errorf("Unexpected stats: %+v", stats)
		}
		t.Logf("✓ Subtest 2: Settlement worker successfully consumed and settled message (offset: 1)")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Redlock Mutual Exclusion Under High Contention
	// --------------------------------------------------------------------------
	t.Run("Subtest 3: Redlock Mutual Exclusion Under High Contention", func(t *testing.T) {
		payerID := uuid.New().String()
		payeeID := uuid.New().String()

		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			payerID: 200000, // $2,000.00
			payeeID: 0,
		})

		redisClient := redis.NewMockClient()
		redlock, err := redis.NewRedlock([]redis.Engine{redisClient},
			redis.WithRedlockRetry(30, 10*time.Millisecond, 5*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("Failed to initialize Redlock: %v", err)
		}
		accountMutex := redis.NewAccountMutex(redlock)

		worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:     "worker-test-sub3",
			Ledger:       ledger,
			AccountMutex: accountMutex,
		})
		if err != nil {
			t.Fatalf("Failed to create worker: %v", err)
		}
		defer worker.Close()

		const concurrentWorkers = 20
		var wg sync.WaitGroup
		var settled atomic.Int64

		for i := 0; i < concurrentWorkers; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				evt := streaming.TransactionInitiatedEvent{
					EventID:       uuid.New().String(),
					EventType:     streaming.TopicTxInitiated,
					TransactionID: fmt.Sprintf("tx-contention-%d", idx),
					PayerID:       payerID,
					PayeeID:       payeeID,
					AmountCents:   5000, // $50.00 each
					Currency:      "USD",
					Timestamp:     time.Now().UTC(),
				}
				data, _ := json.Marshal(evt)
				msg := kafka.Message{
					Topic: streaming.TopicTxInitiated,
					Value: data,
				}
				if err := worker.HandleMessage(ctx, msg); err == nil {
					settled.Add(1)
				}
			}(i)
		}

		wg.Wait()

		if settled.Load() != concurrentWorkers {
			t.Fatalf("Expected %d successful settlements, got %d", concurrentWorkers, settled.Load())
		}

		// Exact balance invariant: 200000 - (20 * 5000) = 100000
		finalBal, _ := ledger.GetAccountBalance(ctx, payerID)
		if finalBal != 100000 {
			t.Errorf("Balance drift! Expected 100000, got %d", finalBal)
		}
		t.Logf("✓ Subtest 3: Redlock serialized 20 concurrent transactions without race conditions")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: End-to-End Decoupled Pipeline
	// --------------------------------------------------------------------------
	t.Run("Subtest 4: End-to-End Decoupled Pipeline", func(t *testing.T) {
		// Stage A: Gateway Ingress
		mockKafkaBroker := streaming.NewMockProducer()
		SetEventProducer(mockKafkaBroker)
		defer SetEventProducer(nil)

		bucketStore := ratelimit.NewBucketStore(100, 100)
		idempStore := NewInMemoryIdempotencyStore()

		cfg := Config{Port: "8080", ServiceName: "gateway-e2e", ServiceVersion: "2.0.0"}
		gatewayHandler := SetupServerMux(cfg, nil, bucketStore, idempStore)

		token, _ := auth.GenerateToken("merchant_e2e", "merchant", 15*time.Minute)
		payerAcc := "c0000000-0000-0000-0000-000000000001"
		payeeAcc := "c0000000-0000-0000-0000-000000000002"

		bodyBytes := []byte(fmt.Sprintf(`{"amount_cents": 12000, "recipient": "%s"}`, payeeAcc))
		httpReq := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
		httpReq.Header.Set("Authorization", "Bearer "+token)
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Idempotency-Key", "idem-e2e-"+uuid.New().String())
		httpReq.Header.Set("X-Novaris-Mode", "event-driven")
		signTestPaymentRequest(httpReq, bodyBytes)

		httpRec := httptest.NewRecorder()
		gatewayHandler.ServeHTTP(httpRec, httpReq)

		if httpRec.Code != http.StatusOK {
			t.Fatalf("Gateway rejected payment: %s", httpRec.Body.String())
		}

		var gatewayResp PaymentResponse
		_ = json.Unmarshal(httpRec.Body.Bytes(), &gatewayResp)

		if len(mockKafkaBroker.RawMessages) != 1 {
			t.Fatalf("Expected 1 Kafka message published, got %d", len(mockKafkaBroker.RawMessages))
		}
		rawKafkaMsg := mockKafkaBroker.RawMessages[0]

		// Stage B: Decoupled Kafka Settlement Worker
		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			payerAcc: 50000,
			payeeAcc: 10000,
		})
		downstreamProducer := streaming.NewMockProducer()
		redisClient := redis.NewMockClient()
		redlock, _ := redis.NewRedlock([]redis.Engine{redisClient})
		accountMutex := redis.NewAccountMutex(redlock)

		worker, _ := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:     "worker-e2e",
			Ledger:       ledger,
			AccountMutex: accountMutex,
			Producer:     downstreamProducer,
		})
		defer worker.Close()

		if err := worker.HandleMessage(ctx, rawKafkaMsg); err != nil {
			t.Fatalf("Settlement worker failed to process message: %v", err)
		}

		// Stage C: Verify final ledger state
		pBal, _ := ledger.GetAccountBalance(ctx, payerAcc)
		rBal, _ := ledger.GetAccountBalance(ctx, payeeAcc)

		if pBal != 38000 || rBal != 22000 {
			t.Errorf("Ledger balances mismatch: payer=%d (want 38000), payee=%d (want 22000)", pBal, rBal)
		}

		// Stage D: Verify downstream novaris.tx.settled event
		if len(downstreamProducer.RawMessages) != 1 {
			t.Fatalf("Expected 1 downstream settled event, got %d", len(downstreamProducer.RawMessages))
		}
		if downstreamProducer.RawMessages[0].Topic != streaming.TopicTxSettled {
			t.Errorf("Expected topic %s, got %s", streaming.TopicTxSettled, downstreamProducer.RawMessages[0].Topic)
		}

		t.Logf("✓ Subtest 4: End-to-end decoupled pipeline passed: Gateway -> Kafka -> Worker -> Redlock -> Ledger -> novaris.tx.settled")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 5: Idempotent Redelivery Safe Skip
	// --------------------------------------------------------------------------
	t.Run("Subtest 5: Idempotent Redelivery Safe Skip", func(t *testing.T) {
		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			"acc-payer-5": 10000,
			"acc-payee-5": 0,
		})
		worker, _ := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			Ledger: ledger,
		})
		defer worker.Close()

		txID := uuid.New().String()
		evt := streaming.TransactionInitiatedEvent{
			TransactionID: txID,
			PayerID:       "acc-payer-5",
			PayeeID:       "acc-payee-5",
			AmountCents:   3000,
		}
		data, _ := json.Marshal(evt)
		msg := kafka.Message{Value: data}

		// 1st delivery
		if err := worker.HandleMessage(ctx, msg); err != nil {
			t.Fatalf("First delivery failed: %v", err)
		}

		// 2nd delivery (Kafka partition rebalance duplicate)
		if err := worker.HandleMessage(ctx, msg); err != nil {
			t.Fatalf("Second delivery failed: %v", err)
		}

		bal, _ := ledger.GetAccountBalance(ctx, "acc-payer-5")
		if bal != 7000 {
			t.Errorf("Duplicate delivery double-debited! Balance: %d, expected 7000", bal)
		}

		stats := worker.Stats()
		if stats.TotalDuplicates != 1 {
			t.Errorf("Expected TotalDuplicates=1, got %d", stats.TotalDuplicates)
		}
		t.Logf("✓ Subtest 5: Duplicate delivery safely skipped with zero double-debiting")
	})

	// --------------------------------------------------------------------------
	// SUBTEST 6: Poison Pill DLQ Isolation
	// --------------------------------------------------------------------------
	t.Run("Subtest 6: Poison Pill DLQ Isolation", func(t *testing.T) {
		ledger := settlement.NewMockLedgerRepository(nil)
		dlqRouter := streaming.NewMockDLQRouter()
		worker, _ := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			Ledger:    ledger,
			DLQRouter: dlqRouter,
		})
		defer worker.Close()

		poisonMsg := kafka.Message{
			Topic: streaming.TopicTxInitiated,
			Value: []byte("{ invalid malformed json bytes"),
		}

		if err := worker.HandleMessage(ctx, poisonMsg); err != nil {
			t.Fatalf("HandleMessage should return nil to commit offset for poison pills, got: %v", err)
		}

		envelopes := dlqRouter.GetDLQEnvelopes()
		if len(envelopes) != 1 {
			t.Fatalf("Expected 1 envelope routed to DLQ, got %d", len(envelopes))
		}

		stats := worker.Stats()
		if stats.TotalDLQ != 1 {
			t.Errorf("Expected TotalDLQ=1, got %d", stats.TotalDLQ)
		}
		t.Logf("✓ Subtest 6: Poison pill safely routed to DLQ without blocking consumer partition")
	})
}

// ==============================================================================
// MICROBENCHMARK: Settlement Worker Processing Throughput
// ==============================================================================
func BenchmarkSettlementWorkerThroughput(b *testing.B) {
	ctx := context.Background()
	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		"bench-payer": 100_000_000_000, // Very large balance for sustained benchmark
		"bench-payee": 0,
	})

	worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		Ledger: ledger,
	})
	if err != nil {
		b.Fatalf("Failed to initialize worker: %v", err)
	}
	defer worker.Close()

	// Pre-generate benchmark messages to exclude JSON encoding from throughput calculation:
	messages := make([]kafka.Message, b.N)
	for i := 0; i < b.N; i++ {
		evt := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.TopicTxInitiated,
			TransactionID: fmt.Sprintf("tx-bench-%d", i),
			PayerID:       "bench-payer",
			PayeeID:       "bench-payee",
			AmountCents:   100, // $1.00
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}
		data, _ := json.Marshal(evt)
		messages[i] = kafka.Message{Value: data}
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if err := worker.HandleMessage(ctx, messages[i]); err != nil {
			b.Fatalf("Benchmark error on iteration %d: %v", i, err)
		}
	}
}
