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
	//
	// 🎓 COMPUTER SCIENCE & DISTRIBUTED INGRESS THEORY FOR BEGINNERS:
	//
	// In classical client-server web architectures (RPC / Monolith), the API Gateway
	// serves as both the edge ingress router and the synchronous coordinator of backend
	// operations. When a client issues `POST /v1/payments`, the HTTP thread:
	//   1. Parses HTTP request headers and payload.
	//   2. Opens a database transaction `BEGIN`.
	//   3. Runs `SELECT ... FOR UPDATE` row locks against SQL ledger tables.
	//   4. Updates account balances and writes journal entries.
	//   5. Commits `COMMIT` and flushes disk write-ahead logs (WAL).
	//   6. Writes HTTP 200 response back to client socket.
	//
	// ⚠️ THE ARCHITECTURAL BOTTLENECK:
	// If disk write latency is 40ms, a single HTTP worker thread can handle at most:
	//     1000ms / 40ms = 25 requests/second.
	// If 1,000 requests arrive concurrently, thread pools saturate, memory spikes,
	// and gateway latency degrades exponentially.
	//
	// 🛡️ THE EVENT-DRIVEN BYPASS SOLUTION:
	// In event-driven ingress mode, the Gateway performs ONLY stateless edge validations
	// (JWT, HMAC, Token Bucket rate limiting, Idempotency key lookup in memory).
	// Once validated, it enlists a `novaris.tx.initiated` event directly into Kafka (< 1ms)
	// and returns HTTP 200/202 to the client immediately with `direct_call_bypassed = true`
	// and `status = "initiated"`.
	//
	// 📚 The Invariant:
	// 1. Gateway MUST NOT execute synchronous SQL transactions on the client HTTP thread.
	// 2. Gateway MUST publish a valid `tx.initiated` event containing the transaction ID.
	// 3. Response payload MUST assert `direct_call_bypassed: true` and `processing_mode: "EVENT_DRIVEN"`.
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
	//
	// 🎓 COMPUTER SCIENCE & STREAM CONSUMPTION THEORY FOR BEGINNERS:
	//
	// In Apache Kafka, consumer groups allow horizontal scalability while preserving order:
	//   1. Partitions are the unit of parallelism.
	//   2. Within any single consumer group (e.g. "novaris-settlement-workers"),
	//      each partition is assigned to exactly one consumer process at a time.
	//   3. By choosing `PayerID` as the message key, all transactions for the same
	//      payer account route to the identical partition via Murmur2 hash:
	//          Partition = hash(PayerID) % numPartitions
	//      This guarantees strict FIFO event processing per account without inter-pod locking!
	//
	// 📚 The Invariant:
	// 1. SettlementWorker unmarshals JSON payloads from Kafka message byte buffers.
	// 2. Offsets are committed ONLY after the double-entry ledger transaction succeeds.
	// 3. Worker balances must accurately reflect debit and credit entries.
	//
	// 💡 Real-World FinTech Scenario:
	// When Amazon processes Prime Day purchases, billions of events stream into topics.
	// Settlement worker pods scale out from 10 to 100 instances dynamically. Kafka rebalances
	// partitions across workers without losing or duplicating a single transaction.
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
	//
	// 🎓 COMPUTER SCIENCE & CONCURRENCY CONTROL THEORY FOR BEGINNERS:
	//
	// In multi-threaded and distributed systems, concurrent workers touching the same
	// resource without synchronization trigger the classic "Lost Update" anomaly:
	//   Worker A: Reads Balance ($100).
	//   Worker B: Reads Balance ($100).
	//   Worker A: Deducts $50 -> Writes $50.
	//   Worker B: Deducts $30 -> Writes $70. (Overwrites A's update! $50 is lost!)
	//
	// 🛡️ THE REDIS REDLOCK DISTRIBUTED MUTEX:
	// By wrapping the settlement execution in an account-level Redlock mutex:
	//     key = "account:{payer_id}:mutex"
	// any worker attempting to debit `payer_id` must acquire a majority quorum across
	// independent Redis nodes before executing the database balance mutation.
	//
	// Under high contention (e.g., 20 concurrent goroutines racing to debit the same account),
	// Redlock serializes them cleanly via randomized backoff retries.
	//
	// 📚 The Invariant:
	// 1. Across N concurrent workers, balance mutations for an account are strictly serialized.
	// 2. Final balance MUST equal: InitialBalance - (TotalTransfers * Amount). Zero drift!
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
	//
	// 🎓 COMPUTER SCIENCE & DISTRIBUTED PIPELINING THEORY FOR BEGINNERS:
	//
	// In enterprise FinTech architectures (e.g. Stripe, PayPal, Visa Direct),
	// an end-to-end payment lifecycle flows through decoupled stages:
	//
	//   [Client]
	//      │ HTTP POST /v1/payments (JWT + HMAC + Idempotency)
	//      ▼
	//   [Gateway] ──(Emits novaris.tx.initiated)──> [Kafka Ingress Topic]
	//      │ Returns HTTP 200 (initiated, direct_call_bypassed=true)
	//      ▼
	//   [Kafka Partition Broker]
	//      │ Consumer Group: novaris-settlement-workers
	//      ▼
	//   [Settlement Worker Pod]
	//      │ 1. Acquire Redis Redlock on payer account (with fencing token)
	//      │ 2. Check Idempotency deduplication
	//      │ 3. Execute atomic PostgreSQL double-entry bookkeeping (DEBIT + CREDIT)
	//      │ 4. Release Redlock
	//      ▼
	//   [Kafka Egress Topic] ──(Emits novaris.tx.settled)──> [Notification & Analytics Workers]
	//
	// 📚 The Invariant:
	// 1. Full decoupling: Gateway has zero direct compile-time or runtime dependency on Ledger DB.
	// 2. Both balances (payer and payee) reflect the exact debit and credit amounts.
	// 3. A downstream `novaris.tx.settled` event is published with matching transaction ID.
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
	//
	// 🎓 COMPUTER SCIENCE & AT-LEAST-ONCE PROCESSING THEORY:
	//
	// Apache Kafka provides "At-Least-Once" message delivery semantics by default.
	// This means that if a consumer crashes or a network partition delays an offset commit,
	// Kafka's Group Coordinator will reassign the partition to another worker,
	// which will re-read and re-execute the same message:
	//
	//   Delivery 1: Processed & Settled in DB (Ledger Updated).
	//   ─── Worker crashes before CommitMessages(offset) reaches Kafka! ───
	//   Delivery 2: Rebalanced Worker reads the exact same offset!
	//
	// 🛡️ THE IDEMPOTENCY INVARIANT:
	// If the worker naively executes the debit again, the customer is double-charged!
	// In Novaris, the Settlement Worker queries `ledger.IsTransactionSettled(txID)`.
	// If true, the worker detects the duplicate, increments `TotalDuplicates` metric,
	// logs an idempotent skip notice, and returns nil without debiting the account.
	//
	// 📚 The Invariant:
	// 1. Multiple deliveries of the same transaction ID produce exactly one ledger debit.
	// 2. Subsequent deliveries MUST be safe no-ops and allow the offset to commit cleanly.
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
	// SUBTEST 6: Poison Pill DLQ Isolation (Dead Letter Queue Integration)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE & HEAD-OF-LINE BLOCKING THEORY FOR BEGINNERS:
	//
	// A "Poison Pill" is a message that cannot be processed successfully under any
	// circumstances (e.g. invalid JSON, missing mandatory fields, corrupted memory buffer).
	//
	// ⚠️ THE CRITICAL HEAD-OF-LINE (HoL) RISK:
	// If the consumer throws an error on a poison pill and refuses to commit the offset:
	//   1. The consumer group stalls at that exact partition offset forever.
	//   2. Thousands of valid, healthy payments sitting behind it in the partition queue
	//      are blocked from processing!
	//
	// 🛡️ THE DEAD LETTER QUEUE (DLQ) ESCAPE HATCH:
	// The worker intercepts permanent deserialization or validation errors,
	// packages the raw bytes into a `DLQEnvelope` with error diagnostic headers,
	// routes it to `novaris.tx.dlq`, and returns `nil`.
	// This instructs Kafka to advance the offset and process the next message immediately!
	//
	// 📚 The Invariant:
	// 1. Poison pills MUST NOT crash the consumer or cause infinite crash loops.
	// 2. Poison pills MUST land in the DLQ topic for forensic analysis and manual triage.
	// 3. Consumer offsets MUST advance, allowing healthy subsequent messages to clear.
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
//
// 🎓 COMPUTER SCIENCE & BENCHMARKING METHODOLOGY:
//
// In high-frequency payment gateways, microbenchmarking evaluates the upper-bound
// computational throughput of the core event-driven settlement worker loop.
//
// We isolate:
//   - JSON deserialization of Kafka message envelopes.
//   - In-memory idempotency check and state transitions.
//   - Double-entry ledger balance updates and journal append operations.
//   - Downstream event emission.
//
// Goal: Ensure single-node CPU throughput exceeds > 100,000 transactions/second
// with zero lock contention, minimal allocations (< 20 allocs/op), and sub-microsecond
// per-message execution time.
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
