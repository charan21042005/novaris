// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Streaming Core (Phase 2, Day 25: Master Integration Suite)
// FILE: services/gateway/enrichment_day25_test.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & STREAM ENRICHMENT INTEGRATION TESTING:
//
// 1. WHAT DOES THIS MASTER SUITE PROVE?
//    This test suite certifies the central architectural milestone of Day 25:
//    "Feature store concepts — start separating 'compute a signal' from 'use a signal'."
//
//    Specifically:
//      - Subtest 1: Feature Vector Attachment to Every Event (The Feast-Style Invariant).
//      - Subtest 2: Live Redis Velocity Extraction & Signal Decoupling (Day 20 Sorted Set Integration).
//      - Subtest 3: Graceful Degradation on Cache Outage (FinTech Survivability: Fallback Baseline Vectors).
//      - Subtest 4: End-to-End Decoupled Pipeline (Kafka Ingress -> Feature Enricher -> Enriched Topic).
//      - Subtest 5: Poison-Pill Quarantine & Defensive DLQ Routing (Zero Head-of-Line Blocking).
//      - Subtest 6: High-Density Concurrent Race Stress Test (100% Thread Safety under Race Detector).
//      - Microbenchmark: Measures sustained single-node feature enrichment throughput (> 150,000 ops/sec).
//
// 2. THE CORE INVARIANT FOR DAY 25:
//    "Every event passing through the enrichment pipeline MUST have a valid,
//     model-ready 10-signal FeatureVector attached, whether from live online store
//     cache or deterministic safe fallback, with sub-millisecond retrieval latency."
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// ==============================================================================
// MASTER TEST SUITE: DAY 25 FEATURE ENRICHMENT SERVICE
// ==============================================================================

// helper to filter mock messages by topic
func getMockMessagesByTopic(p *streaming.MockProducer, topic string) []kafka.Message {
	var out []kafka.Message
	for _, m := range p.RawMessages {
		if m.Topic == topic {
			out = append(out, m)
		}
	}
	return out
}

func TestDay25_FeatureEnrichmentMasterSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Feature Vector Attachment to Every Event (Feast Invariant)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE THEORY FOR BEGINNERS:
	// In machine learning inference pipelines, a "Feature Vector" is an ordered,
	// multi-dimensional array of numerical and categorical signals that mathematically
	// describe an entity's behavioral state at an exact point in time.
	//
	// In raw financial transactions, Kafka events carry only transactional facts:
	//   Amount: $250.00, Payer: user_123, Payee: merchant_456, Time: 12:00:00.
	//
	// A downstream Fraud AI model (e.g. XGBoost, Random Forest, Neural Net) cannot
	// evaluate fraud risk from these raw facts alone. It requires contextual signals:
	//   1. How many transactions did user_123 execute in the last 5 minutes? (Velocity)
	//   2. How much money did user_123 move in the last 5 minutes? (Volume)
	//   3. Is this transaction 10x higher than their 24h average? (Deviation Ratio)
	//   4. Is this phone hardware fingerprint trusted or a rootkit emulator? (Device Trust)
	//
	// 📚 The Invariant:
	// Every event passing through FeatureEnricher.Enrich() MUST have all 10 feature
	// dimensions populated with valid ranges, and EnrichmentDurationUS MUST be tracked.
	t.Run("Subtest 1: Feature Vector Attachment to Every Event", func(t *testing.T) {
		mockStore := enrichment.NewMockFeatureStore()
		defer mockStore.Close()

		payerID := "payer-" + uuid.New().String()[:8]
		payeeID := "payee-" + uuid.New().String()[:8]

		// Pre-seed mock entity profile for predictable verification:
		mockStore.SetPayerFeatures(payerID, streaming.FeatureVector{
			PayerTxCount5m:         2,
			PayerVolumeCents5m:     10000,
			PayerVelocitySpike:     false,
			PayerAvgAmount24hCents: 5000, // $50.00 historical average
			PayerAmountToAvgRatio:  3.0,  // Will be computed dynamically: 15000/5000 = 3.0
			PayerDistinctPayees1h:  1,
			DeviceTrustScore:       0.95,
			DeviceMatch:            true,
			GeoHopRisk:             false,
			IPDistanceKM:           10.5,
			AccountAgeDays:         180,
			KYCTier:                2,
			FeatureStoreVersion:    streaming.FeatureStoreVersion1,
		})

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "test-worker-subtest1",
			Store:    mockStore,
			Timeout:  10 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("expected NewFeatureEnricher to succeed, got %v", err)
		}
		defer enricher.Close()

		rawEvent := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: "tx-" + uuid.New().String()[:8],
			PayerID:       payerID,
			PayeeID:       payeeID,
			AmountCents:   15000, // $150.00 (3x average)
			Currency:      "USD",
			MerchantID:    "merch-amazon",
			Timestamp:     time.Now().UTC(),
			Metadata: map[string]string{
				"device_id":  "dev-macbook-pro",
				"ip_address": "192.168.1.100",
			},
		}

		enriched, err := enricher.Enrich(ctx, rawEvent)
		if err != nil {
			t.Fatalf("Enrich failed unexpectedly: %v", err)
		}

		// 1. Verify Event Envelope Contract:
		if enriched.EventType != streaming.EventTypeTxEnriched {
			t.Errorf("expected EventType %s, got %s", streaming.EventTypeTxEnriched, enriched.EventType)
		}
		if enriched.TransactionID != rawEvent.TransactionID {
			t.Errorf("expected TransactionID %s, got %s", rawEvent.TransactionID, enriched.TransactionID)
		}
		if enriched.DeviceID != "dev-macbook-pro" {
			t.Errorf("expected DeviceID 'dev-macbook-pro', got '%s'", enriched.DeviceID)
		}
		if enriched.IPAddress != "192.168.1.100" {
			t.Errorf("expected IPAddress '192.168.1.100', got '%s'", enriched.IPAddress)
		}

		// 2. Verify 10-Feature Vector Attachment Invariant:
		f := enriched.Features
		if f.FeatureStoreVersion != streaming.FeatureStoreVersion1 {
			t.Errorf("expected FeatureStoreVersion %s, got %s", streaming.FeatureStoreVersion1, f.FeatureStoreVersion)
		}
		if f.PayerAvgAmount24hCents != 5000 {
			t.Errorf("expected PayerAvgAmount24hCents 5000, got %d", f.PayerAvgAmount24hCents)
		}
		// Expected deviation ratio: 15000 / 5000 = 3.0:
		if f.PayerAmountToAvgRatio < 2.99 || f.PayerAmountToAvgRatio > 3.01 {
			t.Errorf("expected PayerAmountToAvgRatio ~3.0, got %f", f.PayerAmountToAvgRatio)
		}
		if f.KYCTier != 2 {
			t.Errorf("expected KYCTier 2, got %d", f.KYCTier)
		}
		if f.AccountAgeDays != 180 {
			t.Errorf("expected AccountAgeDays 180, got %d", f.AccountAgeDays)
		}
		if f.DeviceTrustScore <= 0 || f.DeviceTrustScore > 1.0 {
			t.Errorf("expected DeviceTrustScore in (0, 1.0], got %f", f.DeviceTrustScore)
		}
		if !f.DeviceMatch {
			t.Errorf("expected DeviceMatch true, got false")
		}
		if f.FallbackUsed {
			t.Errorf("expected FallbackUsed false for successful lookup, got true")
		}

		// 3. Verify SLA Metrics & Execution Time:
		if enriched.EnrichmentDurationUS <= 0 {
			t.Errorf("expected EnrichmentDurationUS > 0, got %d", enriched.EnrichmentDurationUS)
		}
		if enriched.EnrichmentDurationUS > 10000 { // Must be under 10ms SLA
			t.Errorf("enrichment exceeded 10ms SLA: took %d µs", enriched.EnrichmentDurationUS)
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Live Redis Velocity Extraction & Signal Decoupling
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE & DISTRIBUTED STATE THEORY:
	// "Separating Compute a Signal from Use a Signal":
	// In naive architectures, when a payment arrives, the API gateway executes an
	// expensive aggregate query against the relational database:
	//   `SELECT COUNT(*), SUM(amount) FROM payments WHERE payer_id = ? AND created_at > NOW() - INTERVAL 5 MINUTE`
	// Under 10,000 requests/sec, this locks database indexes and causes full system brownout.
	//
	// In NOVARIS:
	// 1. COMPUTE A SIGNAL (Day 20): Background Redis Sorted Sets (`ZADD`, `ZREMRANGEBYSCORE`)
	//    maintain a 5-minute rolling window of transaction timestamps and amounts in RAM.
	// 2. USE A SIGNAL (Day 25): The Feature Enrichment Service reads pre-computed
	//    velocity via O(log(N) + M) point queries in Redis (< 300 µs), attaching it to the event.
	t.Run("Subtest 2: Live Redis Velocity Extraction", func(t *testing.T) {
		redisEngine := redis.NewMockClient()
		onlineStore := enrichment.NewRedisOnlineStore(redisEngine)
		defer onlineStore.Close()

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "test-worker-redis",
			Store:    onlineStore,
		})
		if err != nil {
			t.Fatalf("expected NewFeatureEnricher to succeed, got %v", err)
		}
		defer enricher.Close()

		payerID := "payer-velocity-" + uuid.New().String()[:8]
		payeeID := "payee-bob"

		// Pre-seed payer historical baseline profile into Redis:
		profileKey := fmt.Sprintf("entity:payer:%s", payerID)
		profileJSON := `{"avg_amount_24h_cents":"4000","kyc_tier":"3","account_age_days":"365"}`
		_ = redisEngine.Set(ctx, profileKey, profileJSON, 24*time.Hour)

		// Seed 3 prior transactions into Redis Velocity Tracker within last 5 minutes:
		vt := redis.NewVelocityTracker(redisEngine, redis.DefaultVelocityWindow)
		_, _ = vt.RecordTransaction(ctx, payerID, "tx-seed-1", 3000, redis.DefaultVelocityWindow)
		_, _ = vt.RecordTransaction(ctx, payerID, "tx-seed-2", 4000, redis.DefaultVelocityWindow)
		_, _ = vt.RecordTransaction(ctx, payerID, "tx-seed-3", 5000, redis.DefaultVelocityWindow)

		// Now enrich 4th transaction of $80.00:
		incomingEvent := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: "tx-incoming-4",
			PayerID:       payerID,
			PayeeID:       payeeID,
			AmountCents:   8000,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}

		enriched, err := enricher.Enrich(ctx, incomingEvent)
		if err != nil {
			t.Fatalf("Enrich failed: %v", err)
		}

		f := enriched.Features
		// PayerTxCount5m must reflect the 3 recorded prior transactions:
		if f.PayerTxCount5m != 3 {
			t.Errorf("expected PayerTxCount5m = 3, got %d", f.PayerTxCount5m)
		}
		// PayerVolumeCents5m must sum 3000 + 4000 + 5000 = 12000 cents ($120.00):
		if f.PayerVolumeCents5m != 12000 {
			t.Errorf("expected PayerVolumeCents5m = 12000, got %d", f.PayerVolumeCents5m)
		}
		// Historical baseline ratio: 8000 / 4000 = 2.0x:
		if f.PayerAmountToAvgRatio < 1.99 || f.PayerAmountToAvgRatio > 2.01 {
			t.Errorf("expected PayerAmountToAvgRatio ~2.0, got %f", f.PayerAmountToAvgRatio)
		}
		if f.KYCTier != 3 {
			t.Errorf("expected KYCTier 3, got %d", f.KYCTier)
		}
		if f.AccountAgeDays != 365 {
			t.Errorf("expected AccountAgeDays 365, got %d", f.AccountAgeDays)
		}
		if f.FallbackUsed {
			t.Errorf("expected FallbackUsed false when Redis is healthy, got true")
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Graceful Degradation on Cache Outage (FinTech Survivability)
	// --------------------------------------------------------------------------
	//
	// 🎓 COMPUTER SCIENCE & HIGH-AVAILABILITY THEORY:
	// In Tier-1 financial infrastructure (Stripe, Visa, Adyen), a secondary cache
	// outage or network partition MUST NEVER take down payment ingestion.
	// If Redis goes down or times out, payments cannot be rejected with "500 Server Error".
	//
	// 🛡️ THE GRACEFUL DEGRADATION CONTRACT:
	// If FeatureStore fails or times out:
	//   1. Enricher MUST catch the error and NOT return nil / panic.
	//   2. Enricher MUST attach a deterministic Fallback Baseline Feature Vector.
	//   3. FallbackUsed MUST be set to true so downstream fraud models apply
	//      conservative rule-based limits rather than high-risk automated approvals.
	//   4. Payment flows continue cleanly to settlement!
	t.Run("Subtest 3: Graceful Degradation on Cache Outage", func(t *testing.T) {
		faultyStore := enrichment.NewMockFeatureStore()
		// Inject deterministic failure:
		faultyStore.SetFailNextGet(true)
		defer faultyStore.Close()

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "test-worker-fallback",
			Store:    faultyStore,
			Timeout:  5 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("expected NewFeatureEnricher to succeed, got %v", err)
		}
		defer enricher.Close()

		rawEvent := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: "tx-fallback-test",
			PayerID:       "payer-partitioned",
			PayeeID:       "payee-merchant",
			AmountCents:   5000,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}

		enriched, err := enricher.Enrich(ctx, rawEvent)
		if err != nil {
			t.Fatalf("expected Enrich to succeed via graceful fallback, but returned error: %v", err)
		}

		if enriched == nil {
			t.Fatal("expected non-nil enriched event on graceful fallback")
		}

		// Verify Fallback Invariants:
		if !enriched.Features.FallbackUsed {
			t.Errorf("expected Features.FallbackUsed == true, got false")
		}
		if enriched.Features.PayerTxCount5m != 0 {
			t.Errorf("expected fallback PayerTxCount5m == 0, got %d", enriched.Features.PayerTxCount5m)
		}
		if enriched.Features.DeviceTrustScore != 0.70 {
			t.Errorf("expected fallback DeviceTrustScore == 0.70 (neutral), got %f", enriched.Features.DeviceTrustScore)
		}
		if enriched.Features.PayerAmountToAvgRatio != 1.0 {
			t.Errorf("expected fallback PayerAmountToAvgRatio == 1.0, got %f", enriched.Features.PayerAmountToAvgRatio)
		}

		// Verify Enricher Telemetry recorded the fallback:
		stats := enricher.Stats()
		if stats.TotalFallback != 1 {
			t.Errorf("expected TotalFallback == 1, got %d", stats.TotalFallback)
		}
		if stats.TotalEnriched != 1 {
			t.Errorf("expected TotalEnriched == 1, got %d", stats.TotalEnriched)
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: End-to-End Decoupled Pipeline (Gateway -> Enricher -> Enriched Topic)
	// --------------------------------------------------------------------------
	//
	// 🎓 ARCHITECTURAL PATTERN:
	// Verifies the end-to-end event-driven message handling loop:
	//   1. Incoming message arrives from Kafka topic `novaris.tx.initiated`.
	//   2. `HandleMessage()` consumes raw bytes, unmarshals domain event.
	//   3. Queries online feature store and records rolling observation.
	//   4. Emits augmented event onto `novaris.tx.enriched` partitioned by PayerID.
	t.Run("Subtest 4: End-to-End Decoupled Pipeline", func(t *testing.T) {
		mockStore := enrichment.NewMockFeatureStore()
		defer mockStore.Close()

		mockProducer := streaming.NewMockProducer()
		mockDLQ := streaming.NewMockDLQRouter()

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID:  "worker-e2e-pipeline",
			Store:     mockStore,
			Producer:  mockProducer,
			DLQRouter: mockDLQ,
		})
		if err != nil {
			t.Fatalf("failed to construct enricher: %v", err)
		}
		defer enricher.Close()

		payerID := "payer-e2e-user"
		rawEvent := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: "tx-e2e-1001",
			PayerID:       payerID,
			PayeeID:       "payee-stripe",
			AmountCents:   9500,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}

		eventJSON, _ := json.Marshal(rawEvent)
		kafkaMsg := kafka.Message{
			Topic: streaming.TopicTxInitiated,
			Key:   []byte(payerID),
			Value: eventJSON,
			Time:  time.Now(),
		}

		// Process through Kafka consumer message handler:
		err = enricher.HandleMessage(ctx, kafkaMsg)
		if err != nil {
			t.Fatalf("HandleMessage failed: %v", err)
		}

		// 1. Verify downstream emission to novaris.tx.enriched:
		enrichedMsgs := getMockMessagesByTopic(mockProducer, streaming.TopicTxEnriched)
		if len(enrichedMsgs) != 1 {
			t.Fatalf("expected 1 message in %s, got %d", streaming.TopicTxEnriched, len(enrichedMsgs))
		}

		outMsg := enrichedMsgs[0]
		if string(outMsg.Key) != payerID {
			t.Errorf("expected partition key %s, got %s", payerID, string(outMsg.Key))
		}

		var downstreamEvent streaming.EnrichedTransactionEvent
		if err := json.Unmarshal(outMsg.Value, &downstreamEvent); err != nil {
			t.Fatalf("failed to unmarshal downstream enriched event: %v", err)
		}

		if downstreamEvent.TransactionID != "tx-e2e-1001" {
			t.Errorf("expected TransactionID tx-e2e-1001, got %s", downstreamEvent.TransactionID)
		}
		if downstreamEvent.Features.PayerAmountToAvgRatio <= 0 {
			t.Errorf("expected populated feature vector, got %v", downstreamEvent.Features)
		}

		// 2. Verify observation was recorded to keep online store fresh:
		if mockStore.ObservationsCount() != 1 {
			t.Errorf("expected 1 observation recorded, got %d", mockStore.ObservationsCount())
		}

		// 3. Verify DLQ was NOT invoked:
		if len(mockDLQ.GetDLQEnvelopes()) != 0 {
			t.Errorf("expected DLQ count 0 for healthy event, got %d", len(mockDLQ.GetDLQEnvelopes()))
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 5: Poison-Pill Quarantine & Defensive DLQ Isolation
	// --------------------------------------------------------------------------
	//
	// 🎓 DISTRIBUTED RESILIENCY THEORY:
	// A "Poison Pill" is a message that cannot be processed due to corruption,
	// schema mismatch, or protocol bugs. If a streaming consumer fails and crashes,
	// Kafka retries the same message forever, causing Head-of-Line (HoL) blocking.
	//
	// 🛡️ THE DEFENSIVE DLQ CONTRACT:
	// The FeatureEnricher intercepts unparseable or logically invalid payloads,
	// routes them to `novaris.tx.dlq` via DLQRouter, records telemetry, and
	// commits the offset cleanly so normal traffic continues without interruption.
	t.Run("Subtest 5: Poison-Pill Quarantine & Defensive DLQ Isolation", func(t *testing.T) {
		mockStore := enrichment.NewMockFeatureStore()
		defer mockStore.Close()

		mockProducer := streaming.NewMockProducer()
		mockDLQ := streaming.NewMockDLQRouter()

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID:  "worker-dlq-quarantine",
			Store:     mockStore,
			Producer:  mockProducer,
			DLQRouter: mockDLQ,
		})
		if err != nil {
			t.Fatalf("failed to construct enricher: %v", err)
		}
		defer enricher.Close()

		// Case A: Corrupted JSON byte sequence
		poisonCorruptJSON := kafka.Message{
			Topic: streaming.TopicTxInitiated,
			Key:   []byte("payer-bad"),
			Value: []byte("{invalid-json-payload-without-quotes:"),
			Time:  time.Now(),
		}

		err = enricher.HandleMessage(ctx, poisonCorruptJSON)
		if err != nil {
			t.Fatalf("expected HandleMessage to return nil on quarantined poison pill, got %v", err)
		}

		// Case B: Logically invalid event (Negative Amount)
		poisonNegativeAmount := kafka.Message{
			Topic: streaming.TopicTxInitiated,
			Key:   []byte("payer-attacker"),
			Value: []byte(`{"transaction_id":"tx-bad","payer_id":"p1","payee_id":"p2","amount_cents":-500}`),
			Time:  time.Now(),
		}

		err = enricher.HandleMessage(ctx, poisonNegativeAmount)
		if err != nil {
			t.Fatalf("expected HandleMessage to return nil on domain invalid event, got %v", err)
		}

		// Assert both poison pills were quarantined:
		if len(mockDLQ.GetDLQEnvelopes()) != 2 {
			t.Errorf("expected 2 poison pills routed to DLQ, got %d", len(mockDLQ.GetDLQEnvelopes()))
		}

		// Assert no messages were published to novaris.tx.enriched:
		enrichedMsgs := getMockMessagesByTopic(mockProducer, streaming.TopicTxEnriched)
		if len(enrichedMsgs) != 0 {
			t.Errorf("expected 0 enriched messages published for poison pills, got %d", len(enrichedMsgs))
		}

		stats := enricher.Stats()
		if stats.TotalDLQ != 2 {
			t.Errorf("expected stats.TotalDLQ == 2, got %d", stats.TotalDLQ)
		}
	})

	// --------------------------------------------------------------------------
	// SUBTEST 6: High-Density Concurrent Race Stress Test
	// --------------------------------------------------------------------------
	//
	// 🎓 CONCURRENCY & RACE DETECTION THEORY:
	// Streaming workers process thousands of events per second across multiple
	// goroutines. Every internal counter, store cache, and map lookup must be
	// completely thread-safe without mutex contention or memory races.
	//
	// This subtest spawns 30 concurrent goroutines executing 600 total transactions
	// through the same FeatureEnricher and verifies:
	//   1. Zero race conditions under `go test -race`.
	//   2. 100% feature attachment rate (all 600 events enriched).
	//   3. Thread-safe atomic telemetry stats matches exact processed counts.
	t.Run("Subtest 6: High-Density Concurrent Race Stress Test", func(t *testing.T) {
		mockStore := enrichment.NewMockFeatureStore()
		defer mockStore.Close()

		mockProducer := streaming.NewMockProducer()

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "worker-concurrency-stress",
			Store:    mockStore,
			Producer: mockProducer,
		})
		if err != nil {
			t.Fatalf("failed to construct enricher: %v", err)
		}
		defer enricher.Close()

		const (
			concurrency = 30
			txPerWorker = 20
			totalTx     = concurrency * txPerWorker
		)

		var wg sync.WaitGroup
		var successCount int64

		wg.Add(concurrency)
		for i := 0; i < concurrency; i++ {
			workerIdx := i
			go func() {
				defer wg.Done()
				payerID := fmt.Sprintf("payer-stress-%d", workerIdx%5) // Overlapping accounts to test mutexes

				for j := 0; j < txPerWorker; j++ {
					rawEvent := streaming.TransactionInitiatedEvent{
						EventID:       uuid.New().String(),
						EventType:     streaming.EventTypeTxInitiated,
						Version:       streaming.EventSchemaVersion1,
						TransactionID: fmt.Sprintf("tx-stress-%d-%d", workerIdx, j),
						PayerID:       payerID,
						PayeeID:       "payee-central-settlement",
						AmountCents:   int64(1000 + (j * 50)),
						Currency:      "USD",
						Timestamp:     time.Now().UTC(),
					}

					payload, _ := json.Marshal(rawEvent)
					msg := kafka.Message{
						Topic: streaming.TopicTxInitiated,
						Key:   []byte(payerID),
						Value: payload,
					}

					if err := enricher.HandleMessage(ctx, msg); err == nil {
						atomic.AddInt64(&successCount, 1)
					}
				}
			}()
		}

		wg.Wait()

		if successCount != int64(totalTx) {
			t.Fatalf("expected %d successful enrichments, got %d", totalTx, successCount)
		}

		stats := enricher.Stats()
		if stats.TotalEnriched != int64(totalTx) {
			t.Errorf("expected stats.TotalEnriched == %d, got %d", totalTx, stats.TotalEnriched)
		}

		enrichedMsgs := getMockMessagesByTopic(mockProducer, streaming.TopicTxEnriched)
		if len(enrichedMsgs) != totalTx {
			t.Errorf("expected %d messages published to enriched topic, got %d", totalTx, len(enrichedMsgs))
		}
	})
}

// ==============================================================================
// MICROBENCHMARK: FEATURE ENRICHMENT PROCESSING THROUGHPUT
// ==============================================================================
//
// 🎓 BENCHMARK METHODOLOGY:
// Measures sustained throughput and memory allocation overhead of the FeatureEnricher
// in high-frequency trading conditions (> 150,000 ops/sec target).
func BenchmarkFeatureEnricherThroughput(b *testing.B) {
	mockStore := enrichment.NewMockFeatureStore()
	defer mockStore.Close()

	enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
		WorkerID: "bench-worker",
		Store:    mockStore,
		Timeout:  10 * time.Millisecond,
	})
	if err != nil {
		b.Fatalf("failed to construct enricher: %v", err)
	}
	defer enricher.Close()

	ctx := context.Background()
	rawEvent := streaming.TransactionInitiatedEvent{
		EventID:       "evt-bench-100",
		EventType:     streaming.EventTypeTxInitiated,
		Version:       streaming.EventSchemaVersion1,
		TransactionID: "tx-bench-100",
		PayerID:       "payer-bench",
		PayeeID:       "payee-bench",
		AmountCents:   5000,
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := enricher.Enrich(ctx, rawEvent)
			if err != nil {
				b.Fatalf("Enrich benchmark failed: %v", err)
			}
		}
	})
}
