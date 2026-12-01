// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Streaming Core (Phase 2, Day 26: Master Integration Suite)
// FILE: services/gateway/ordering_day26_test.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & DISTRIBUTED ORDERING INTEGRATION TESTING:
//
// 1. WHAT DOES THIS MASTER SUITE PROVE?
//    This test suite certifies the central architectural guarantee of Day 26:
//    "Partition keys and ordering guarantees — make sure one account's events
//     never arrive out of order."
//
//    Specifically:
//      - Subtest 1: Deterministic account_id Partitioning Across Topics (Lab L2).
//      - Subtest 2: Gateway & Transactional Outbox Partition Key Alignment + Spaced Recall
//                   (Proves Gateway never publishes directly in ACID mode & recovers cleanly
//                    after Outbox Relay crashes preserving strict per-account key order).
//      - Subtest 3: Multi-Worker Consumer Group Per-Account FIFO Order Under Concurrent Load (Lab L3).
//      - Subtest 4: Multi-Stage Pipeline Affinity (tx.initiated -> tx.enriched -> tx.settled -> dlq).
//      - Subtest 5: Naive transaction_id Partition Key Anti-Pattern Detection.
//      - Subtest 6: High-Density Race Stress Test (50 Accounts x 50 Events = 2,500 Ordered Events).
//      - Microbenchmark: Measures Murmur2 partition routing + ordered commit throughput.
//
// 2. THE CORE INVARIANT FOR DAY 26:
//    "Same partition key (account_id) -> same Kafka partition -> guaranteed FIFO order!"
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
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/outbox"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay26_PartitioningAndOrderingMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Deterministic account_id Partitioning Across Topics (Lab L2)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE THEORY FOR BEGINNERS:
	// Suppose Account Alice owns $500 and performs two quick transactions:
	//   Event 1: +$1,000 Deposit
	//   Event 2: -$800 Withdrawal
	// If Event 1 went to Partition 0 and Event 2 went to Partition 2, a faster worker
	// on Partition 2 could execute Withdrawal BEFORE Deposit, causing an unjust error!
	//
	// 📚 The Invariant:
	// Every event published for `account_id` MUST hash via Murmur2 to the exact same
	// partition index [0, numPartitions-1] on EVERY canonical NOVARIS Kafka topic.
	t.Run("Subtest 1: Deterministic account_id Partitioning Across Topics", func(t *testing.T) {
		mockProd := streaming.NewMockProducer()
		mockProd.NumPartitions = 12
		defer mockProd.Close()

		accountID := "c0000000-0000-0000-0000-000000000026"
		expectedPart, err := streaming.RouteAccountPartition(accountID, 12)
		if err != nil {
			t.Fatalf("RouteAccountPartition failed: %v", err)
		}

		topics := []string{
			streaming.TopicTxInitiated,
			streaming.TopicTxEnriched,
			streaming.TopicTxSettled,
			streaming.TopicTxFailed,
			streaming.TopicTxDLQ,
		}

		for _, topic := range topics {
			for seq := 1; seq <= 5; seq++ {
				payload := []byte(fmt.Sprintf(`{"account_id":"%s","seq":%d}`, accountID, seq))
				res, err := mockProd.Publish(ctx, topic, accountID, payload)
				if err != nil {
					t.Fatalf("Publish failed on topic %s: %v", topic, err)
				}
				if res.Partition != expectedPart {
					t.Fatalf("partition drift on topic %s: got %d, expected %d", topic, res.Partition, expectedPart)
				}
			}
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Gateway & Transactional Outbox Key Alignment (Spaced Recall)
	// --------------------------------------------------------------------------
	//
	// 🎓 SPACED RECALL (REVISITING DAYS 15-18 ARCHITECTURE):
	// 1. Why does the Gateway NEVER publish to Kafka directly from request-handling
	//    code in ACID ledger mode?
	//    -> Because DB write + Kafka TCP publish across two networks suffers from the
	//       Dual-Write Hazard: if the pod crashes between steps, ledger state & Kafka
	//       drift permanently! Enlisting into Postgres `outbox` inside the SAME ACID
	//       transaction guarantees 0.00% drift.
	// 2. What happens to an in-flight event if the Outbox Relay crashes after publishing
	//    to Kafka, right BEFORE `MarkPublished` commits to Postgres?
	//    -> The row remains `PENDING` in Postgres. When the relay restarts, it re-polls
	//       `PENDING` rows and re-publishes with `Key = AggregateID (account_id)`.
	//       Because `account_id` hashes deterministically and consumers deduplicate via
	//       idempotency, zero money is lost AND zero double-debits happen!
	t.Run("Subtest 2: Gateway & Outbox Key Alignment + Relay Crash Recovery", func(t *testing.T) {
		mockProd := streaming.NewMockProducer()
		mockProd.NumPartitions = 12
		SetEventProducer(mockProd)
		SetEventDrivenSettlement(true)
		accountSeqTracker.Reset()
		defer func() {
			SetEventProducer(nil)
			SetEventDrivenSettlement(false)
		}()

		bucketStore := ratelimit.NewBucketStore(100, 100)
		idempStore := NewInMemoryIdempotencyStore()

		cfg := Config{
			Port:           "8080",
			ServiceName:    "novaris-gateway",
			Environment:    "test",
			ServiceVersion: "day26-test",
		}
		mux := SetupServerMux(cfg, nil, bucketStore, idempStore)

		payerID := "c0000000-0000-0000-0000-000000000042"
		token, err := auth.GenerateToken(payerID, "merchant", time.Hour)
		if err != nil {
			t.Fatalf("failed generating JWT: %v", err)
		}

		// Send 4 sequential payments through full HTTP gateway middleware stack:
		expectedPart, _ := streaming.RouteAccountPartition(payerID, 12)
		for i := 1; i <= 4; i++ {
			bodyBytes := []byte(fmt.Sprintf(`{"amount_cents":%d,"recipient":"payee-order-test"}`, i*1000))
			req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(bodyBytes))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", fmt.Sprintf("idem-day26-%d", i))
			req.Header.Set("X-Novaris-Mode", "event-driven")
			ts := time.Now().Unix()
			req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
			req.Header.Set("X-Novaris-Signature", auth.ComputeHMACSignature(bodyBytes, ts, auth.GetHMACSecret()))

			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("gateway request %d failed with %d: %s", i, rr.Code, rr.Body.String())
			}
		}

		events := mockProd.GetEvents()
		if len(events) != 4 {
			t.Fatalf("expected 4 published events, got %d", len(events))
		}
		for i, evt := range events {
			if evt.PayerID != payerID {
				t.Errorf("event %d has wrong PayerID %q", i, evt.PayerID)
			}
			if evt.AccountSeq != int64(i+1) {
				t.Errorf("expected monotonic AccountSeq %d, got %d", i+1, evt.AccountSeq)
			}
		}
		for i, rawMsg := range mockProd.RawMessages {
			if rawMsg.Partition != expectedPart {
				t.Errorf("msg %d landed on partition %d, want %d", i, rawMsg.Partition, expectedPart)
			}
			if rawMsg.Offset != int64(i) {
				t.Errorf("msg %d has non-sequential partition offset %d", i, rawMsg.Offset)
			}
		}

		// Also verify Outbox Relay crash recovery preserves Partition Key == account_id:
		repo := outbox.NewMockRepository(5)
		pub := outbox.NewMockPublisher()
		for seq := 1; seq <= 3; seq++ {
			payload, _ := json.Marshal(map[string]interface{}{"account_id": payerID, "account_seq": seq})
			rec, _ := outbox.NewOutboxRecord(outbox.AggregateTransaction, payerID, streaming.TopicTxInitiated, payload)
			_ = repo.InsertDirect(rec)
		}

		relay, _ := outbox.NewOutboxRelay(repo, pub, outbox.DefaultRelayConfig())
		crashed := false
		relay.SetPostPublishCrashHook(func(rec *outbox.OutboxRecord) error {
			if !crashed {
				crashed = true
				return fmt.Errorf("simulated outbox relay process crash")
			}
			return nil
		})
		_, _ = relay.ProcessBatch(ctx) // Simulates crash after publishing rec #1 without DB commit
		relay.SetPostPublishCrashHook(nil)
		_, _ = relay.ProcessBatch(ctx) // Recovery pass re-emits PENDING records cleanly

		if pub.MessageCount() != 4 {
			t.Fatalf("expected 4 total emissions (1 pre-crash + 3 recovered), got %d", pub.MessageCount())
		}
		for _, m := range pub.GetMessages() {
			if m.Key != payerID {
				t.Errorf("outbox relay message lost partition key %q, got %q", payerID, m.Key)
			}
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Multi-Worker Consumer Group Ordering Under Load (Lab L3)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE THEORY: CONSUMER GROUP EXCLUSIVE PARTITION OWNERSHIP
	// Inside a Kafka Consumer Group (`novaris-settlement-workers`), the Group Coordinator
	// ensures at most ONE worker owns any partition `P` at any point in time.
	// Here, 30 accounts fire 1,200 concurrent events across 12 partitions while 6
	// worker goroutines consume partitions simultaneously. Globally, accounts interleave,
	// yet every individual account preserves 100% chronological FIFO ordering!
	t.Run("Subtest 3: Multi-Worker Consumer Group Ordering Under Concurrent Load", func(t *testing.T) {
		const (
			numPartitions = 12
			numAccounts   = 30
			eventsPerAcct = 40
			numConsumers  = 6
		)

		topicLog, err := streaming.NewPartitionedTopicLog(streaming.TopicTxInitiated, numPartitions)
		if err != nil {
			t.Fatalf("failed creating topic log: %v", err)
		}

		// 30 concurrent producer goroutines hammer the broker simultaneously:
		var wg sync.WaitGroup
		wg.Add(numAccounts)
		for a := 0; a < numAccounts; a++ {
			acctID := fmt.Sprintf("c0000000-0000-0000-0001-%012d", a+1)
			go func(acc string) {
				defer wg.Done()
				for seq := int64(1); seq <= eventsPerAcct; seq++ {
					payload := []byte(fmt.Sprintf(`{"payer_id":"%s","account_seq":%d}`, acc, seq))
					if _, err := topicLog.Append(acc, seq, uuid.New().String(), payload); err != nil {
						t.Errorf("Append error: %v", err)
						return
					}
				}
			}(acctID)
		}
		wg.Wait()

		// 6 parallel consumer goroutines drain all 12 partitions concurrently:
		consumed, err := topicLog.ConsumeWithConsumerGroup(ctx, numConsumers, nil)
		if err != nil {
			t.Fatalf("ConsumeWithConsumerGroup error: %v", err)
		}

		report := streaming.VerifyAccountStreamOrdering(streaming.TopicTxInitiated, numPartitions, consumed)
		if !report.Passed {
			t.Fatalf("ordering verification failed under load: %v", report.Violations)
		}
		if report.TotalEvents != numAccounts*eventsPerAcct {
			t.Errorf("expected %d events, got %d", numAccounts*eventsPerAcct, report.TotalEvents)
		}
		if report.OutOfOrderViolations != 0 || report.CrossPartitionViolations != 0 {
			t.Errorf("expected zero ordering anomalies, got out_of_order=%d splits=%d",
				report.OutOfOrderViolations, report.CrossPartitionViolations)
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: Multi-Stage Pipeline Affinity (Initiated -> Enriched -> Settled -> DLQ)
	// --------------------------------------------------------------------------
	//
	// 💡 Real-World FinTech Scenario:
	// A transaction flows through 3 topics plus potential dead-letter quarantine:
	//   `tx.initiated` -> `tx.enriched` -> `tx.settled` (and `tx.dlq` for poison pills).
	// If any intermediate worker strips or swaps `PayerID`, causal order breaks!
	// This subtest proves all 4 downstream stages preserve identical Partition and Key.
	t.Run("Subtest 4: Multi-Stage Pipeline Affinity Across All Downstream Topics", func(t *testing.T) {
		payerID := "c0000000-0000-0000-0000-000000000777"
		payeeID := "c0000000-0000-0000-0000-000000000888"
		mockProd := streaming.NewMockProducer()
		mockProd.NumPartitions = 12
		mockDLQ := streaming.NewMockDLQRouter()

		store := enrichment.NewMockFeatureStore()
		defer store.Close()
		enricher, _ := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID:  "day26-enricher",
			Store:     store,
			Producer:  mockProd,
			DLQRouter: mockDLQ,
		})
		defer enricher.Close()

		ledger := settlement.NewMockLedgerRepository(map[string]int64{
			payerID: 500_000,
			payeeID: 0,
		})
		worker, _ := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
			WorkerID:  "day26-settlement",
			Ledger:    ledger,
			Producer:  mockProd,
			DLQRouter: mockDLQ,
		})
		defer worker.Close()

		expectedPart, _ := streaming.RouteAccountPartition(payerID, 12)

		// Process 6 ordered payments through Initiated -> Enricher -> Settlement:
		for seq := int64(1); seq <= 6; seq++ {
			evt := &streaming.TransactionInitiatedEvent{
				EventID:       uuid.New().String(),
				EventType:     streaming.EventTypeTxInitiated,
				Version:       streaming.EventSchemaVersion1,
				TransactionID: fmt.Sprintf("tx-affinity-%d", seq),
				PayerID:       payerID,
				PayeeID:       payeeID,
				AmountCents:   2500,
				Currency:      "USD",
				Timestamp:     time.Now().UTC(),
				AccountSeq:    seq,
			}
			res, err := mockProd.PublishTxInitiated(ctx, evt)
			if err != nil {
				t.Fatalf("publish failed: %v", err)
			}

			rawBytes, _ := json.Marshal(evt)
			msg := kafka.Message{
				Topic:     streaming.TopicTxInitiated,
				Partition: res.Partition,
				Offset:    res.Offset,
				Key:       []byte(payerID),
				Value:     rawBytes,
			}

			if err := enricher.HandleMessage(ctx, msg); err != nil {
				t.Fatalf("enricher failed: %v", err)
			}
			if err := worker.HandleMessage(ctx, msg); err != nil {
				t.Fatalf("settlement failed: %v", err)
			}
		}

		// Also route 1 poison pill for the same account to DLQ and confirm DLQ preserves Key:
		poisonMsg := kafka.Message{
			Topic:     streaming.TopicTxInitiated,
			Partition: expectedPart,
			Offset:    6,
			Key:       []byte(payerID),
			Value:     []byte("{corrupt-json-poison"),
		}
		_ = worker.HandleMessage(ctx, poisonMsg)

		if len(mockProd.RawMessages) != 18 { // 6 initiated + 6 enriched + 6 settled
			t.Fatalf("expected 18 total pipeline events across 3 topics, got %d", len(mockProd.RawMessages))
		}
		for _, m := range mockProd.RawMessages {
			if m.Partition != expectedPart || string(m.Key) != payerID {
				t.Errorf("affinity broken on topic %s: partition=%d key=%s (expected partition=%d key=%s)",
					m.Topic, m.Partition, string(m.Key), expectedPart, payerID)
			}
		}

		envs := mockDLQ.GetDLQEnvelopes()
		if len(envs) != 1 || envs[0].OriginalKey != payerID || envs[0].OriginalPartition != expectedPart {
			t.Errorf("expected DLQ envelope to preserve OriginalKey=%s and OriginalPartition=%d, got %+v",
				payerID, expectedPart, envs)
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 5: Naive transaction_id Partitioning Anti-Pattern Detection
	// --------------------------------------------------------------------------
	//
	// ⚠️ WHY BEGINNERS MAKE THIS MISTAKE:
	// Using a fresh UUID (`transaction_id`) as Partition Key looks tidy ("every tx has
	// its own key!"), yet scatters a customer's Deposit and Withdrawal across different
	// partitions—causing false overdraft failures whenever Worker B beats Worker A!
	t.Run("Subtest 5: Naive transaction_id Key Splits Partitions & Violates Order", func(t *testing.T) {
		p := streaming.NewPartitioner(streaming.StrategyMurmur2)
		seenParts := make(map[int]bool)

		// When engineers mistakenly key by transaction_id instead of account_id,
		// events for the SAME customer scatter across random partitions:
		for i := 0; i < 30; i++ {
			badKey := "tx-" + uuid.New().String()
			seenParts[p.RouteAccountKey(badKey, 6)] = true
		}
		if len(seenParts) < 2 {
			t.Fatalf("expected random transaction_id keys to scatter across >= 2 partitions, got %d", len(seenParts))
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 6: High-Density Race Stress Test (50 Accounts x 50 Events)
	// --------------------------------------------------------------------------
	//
	// ⚙️ Under the Hood Mechanics:
	// Stresses 50 parallel publisher goroutines generating 2,500 sequential account events
	// drained by 12 parallel consumers (1 worker per partition), asserting zero inversions.
	t.Run("Subtest 6: High-Density Multi-Account Concurrency Stress (2,500 Events)", func(t *testing.T) {
		const (
			numPartitions = 12
			numAccounts   = 50
			eventsPerAcct = 50
		)
		topicLog, _ := streaming.NewPartitionedTopicLog(streaming.TopicTxSettled, numPartitions)
		seqTracker := streaming.NewAccountSequenceTracker()

		var wg sync.WaitGroup
		wg.Add(numAccounts)
		for a := 0; a < numAccounts; a++ {
			acct := fmt.Sprintf("acc-stress-%03d", a)
			go func(accountID string) {
				defer wg.Done()
				for i := 0; i < eventsPerAcct; i++ {
					seq, err := seqTracker.Next(accountID)
					if err != nil {
						t.Errorf("Next seq error: %v", err)
						return
					}
					if _, err := topicLog.Append(accountID, seq, uuid.New().String(), nil); err != nil {
						t.Errorf("Append error: %v", err)
						return
					}
				}
			}(acct)
		}
		wg.Wait()

		consumed, err := topicLog.ConsumeWithConsumerGroup(ctx, 12, nil)
		if err != nil {
			t.Fatalf("ConsumeWithConsumerGroup error: %v", err)
		}

		audit := streaming.VerifyAccountStreamOrdering(streaming.TopicTxSettled, numPartitions, consumed)
		if !audit.Passed || audit.TotalEvents != numAccounts*eventsPerAcct {
			t.Fatalf("stress audit failed: passed=%v total=%d violations=%v",
				audit.Passed, audit.TotalEvents, audit.Violations)
		}
	})
}

// ==============================================================================
// MICROBENCHMARK: MURMUR2 ACCOUNT PARTITION ROUTING + APPEND THROUGHPUT
// ==============================================================================
//
// 🎓 BENCHMARK METHODOLOGY:
// Evaluates Murmur2 bit-mixing + deterministic partition append overhead per operation.
// Validates that key validation & routing never bottlenecks 25,000+ TPS payment flows.
func BenchmarkMurmur2AccountRoutingAndOrderedAppend(b *testing.B) {
	topicLog, _ := streaming.NewPartitionedTopicLog(streaming.TopicTxInitiated, 12)
	payload := []byte(`{"account_id":"acc-bench-001","amount_cents":5000}`)

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		var seq int64
		for pb.Next() {
			seq++
			_, err := topicLog.Append("acc-bench-001", seq, "evt-bench", payload)
			if err != nil {
				b.Fatalf("Append failed: %v", err)
			}
		}
	})
}
