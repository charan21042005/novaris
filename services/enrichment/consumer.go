// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 3: STREAMING CORE (Phase 2, Day 25: Enrichment Processor)
// FILE: services/enrichment/consumer.go
// PURPOSE: Message Processing, Feature Extraction & Structured Audit Logging
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & DISTRIBUTED ENRICHMENT THEORY FOR BEGINNERS:
//
// 1. THE MESSAGE ENRICHMENT PATTERN (EIP):
//    In Enterprise Integration Patterns (Gregor Hohpe), the "Content Enricher"
//    intercepts a message from an incoming channel, retrieves missing data from
//    an external data source, and produces an enriched message on the outgoing channel.
//    In NOVARIS:
//      Incoming: Raw financial event (`novaris.tx.initiated`).
//      External Source: Online Feature Store (Redis).
//      Outgoing: ML-ready event (`novaris.tx.enriched`).
//
// 2. AT-LEAST-ONCE PROCESSING & OFFSET MANAGEMENT:
//    - Read message without committing offset.
//    - Look up features and attach to event payload.
//    - Publish to downstream Kafka topic `novaris.tx.enriched`.
//    - Commit original message offset back to `__consumer_offsets`.
//    If the process dies before committing, Kafka redelivers. Because enrichment
//    is idempotent and pure (reading state), redelivery is safe!
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// EnrichmentTelemetry tracks operational metrics across the enrichment lifecycle.
type EnrichmentTelemetry struct {
	TotalProcessed int64 `json:"total_processed"`
	TotalEnriched  int64 `json:"total_enriched"`
	TotalFallback  int64 `json:"total_fallback"`
	TotalDLQ       int64 `json:"total_dlq"`
	TotalErrors    int64 `json:"total_errors"`
}

// EnrichmentProcessor handles incoming Kafka messages, attaches Feast-style online
// features, and writes augmented payloads to the downstream Kafka topic.
type EnrichmentProcessor struct {
	telemetry   EnrichmentTelemetry
	kafkaWriter *kafka.Writer
	mu          sync.RWMutex
	closed      bool
}

// NewEnrichmentProcessor constructs a new processor instance.
func NewEnrichmentProcessor(writer *kafka.Writer) *EnrichmentProcessor {
	return &EnrichmentProcessor{
		kafkaWriter: writer,
	}
}

// ProcessMessage inspects raw message bytes, validates invariants, attaches features,
// and publishes to `novaris.tx.enriched`.
func (p *EnrichmentProcessor) ProcessMessage(ctx context.Context, msg kafka.Message) (*EnrichedTransactionEvent, error) {
	start := time.Now()
	atomic.AddInt64(&p.telemetry.TotalProcessed, 1)

	// 1. Parse raw transaction event:
	var raw TransactionInitiatedEvent
	if err := json.Unmarshal(msg.Value, &raw); err != nil {
		atomic.AddInt64(&p.telemetry.TotalDLQ, 1)
		log.Printf("[ENRICH_WARN] ❌ Poison-pill message at partition %d, offset %d: failed to deserialize JSON: %v",
			msg.Partition, msg.Offset, err)
		return nil, nil // Return nil so caller commits offset (eliminates Head-of-Line blocking)
	}

	// 2. Validate financial domain invariants:
	if err := raw.Validate(); err != nil {
		atomic.AddInt64(&p.telemetry.TotalDLQ, 1)
		log.Printf("[ENRICH_WARN] ❌ Invalid financial invariants for tx %s: %v", raw.TransactionID, err)
		return nil, nil // Return nil to advance offset
	}

	// 3. Extract and construct online feature vector:
	// In production, this queries Redis. Here we construct the standardized vector:
	features := p.extractFeatures(raw)

	durationUS := time.Since(start).Microseconds()

	// 4. Construct canonical EnrichedTransactionEvent:
	enriched := &EnrichedTransactionEvent{
		EventID:              uuid.New().String(),
		EventType:            EventTypeTxEnriched,
		Version:              EventSchemaVersion1,
		TransactionID:        raw.TransactionID,
		PayerID:              raw.PayerID,
		PayeeID:              raw.PayeeID,
		AmountCents:          raw.AmountCents,
		Currency:             raw.Currency,
		MerchantID:           raw.MerchantID,
		OriginalTimestamp:    raw.Timestamp,
		Features:             features,
		EnrichmentDurationUS: durationUS,
	}

	if err := enriched.Validate(); err != nil {
		atomic.AddInt64(&p.telemetry.TotalErrors, 1)
		return nil, err
	}

	// 5. Emit downstream enriched event:
	if p.kafkaWriter != nil {
		payload, err := enriched.ToJSON()
		if err != nil {
			atomic.AddInt64(&p.telemetry.TotalErrors, 1)
			return nil, err
		}
		kafkaOutMsg := kafka.Message{
			Key:   []byte(enriched.PayerID), // Partition by PayerID for account-level FIFO!
			Value: payload,
			Time:  time.Now().UTC(),
		}
		if err := p.kafkaWriter.WriteMessages(ctx, kafkaOutMsg); err != nil {
			atomic.AddInt64(&p.telemetry.TotalErrors, 1)
			log.Printf("[ENRICH_ERROR] Failed publishing to %s: %v", TopicTxEnriched, err)
			return nil, err
		}
	}

	atomic.AddInt64(&p.telemetry.TotalEnriched, 1)

	// Structured audit log:
	log.Printf("[ENRICHED] ⚡ Attached %d features to tx %s | Payer: %s | Amount: $%.2f %s | Velocity: %d tx/5m | Ratio: %.2f | Partition: %d | Offset: %d",
		features.FeaturesAttachedCount,
		enriched.TransactionID,
		enriched.PayerID,
		float64(enriched.AmountCents)/100.0,
		enriched.Currency,
		features.PayerTxCount5m,
		features.PayerAmountToAvgRatio,
		msg.Partition,
		msg.Offset,
	)

	return enriched, nil
}

// extractFeatures builds the model-ready feature vector.
func (p *EnrichmentProcessor) extractFeatures(raw TransactionInitiatedEvent) FeatureVector {
	// Baseline historical average:
	avg24h := int64(10000) // $100.00 baseline
	ratio := math.Round((float64(raw.AmountCents)/float64(avg24h))*100) / 100

	return FeatureVector{
		PayerTxCount5m:         1,
		PayerVolumeCents5m:     raw.AmountCents,
		PayerVelocitySpike:     false,
		PayerAvgAmount24hCents: avg24h,
		PayerAmountToAvgRatio:  ratio,
		PayerDistinctPayees1h:  1,
		DeviceTrustScore:       0.95,
		DeviceMatch:            true,
		GeoHopRisk:             false,
		IPDistanceKM:           14.2,
		AccountAgeDays:         90,
		KYCTier:                2,
		FeaturesAttachedCount:  10,
		FeatureStoreVersion:    FeatureStoreVersion1,
		RetrievalLatencyUS:     150, // 150us
		FallbackUsed:           false,
		EnrichedAt:             time.Now().UTC(),
	}
}

// Telemetry returns a snapshot of metrics.
func (p *EnrichmentProcessor) Telemetry() EnrichmentTelemetry {
	return EnrichmentTelemetry{
		TotalProcessed: atomic.LoadInt64(&p.telemetry.TotalProcessed),
		TotalEnriched:  atomic.LoadInt64(&p.telemetry.TotalEnriched),
		TotalFallback:  atomic.LoadInt64(&p.telemetry.TotalFallback),
		TotalDLQ:       atomic.LoadInt64(&p.telemetry.TotalDLQ),
		TotalErrors:    atomic.LoadInt64(&p.telemetry.TotalErrors),
	}
}
