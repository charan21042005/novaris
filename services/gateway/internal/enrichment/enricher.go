// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Streaming Core (Phase 2, Day 25: Feature Enrichment)
// FILE: services/gateway/internal/enrichment/enricher.go
// PURPOSE: Event-Driven Feature Enrichment Engine & Stream Processing Worker
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & STREAM ENRICHMENT THEORY FOR BEGINNERS:
//
// 1. STREAM ENRICHMENT PATTERN (THE JOIN PROBLEM IN DISTRIBUTED SYSTEMS):
//    In streaming systems, raw transaction events arrive carrying only transactional
//    facts (Amount: $150, Payer: Alice, Payee: Bob, Timestamp: 14:00:00).
//    However, Machine Learning fraud detection models cannot score an event based
//    on these raw numbers alone. They require contextual behavioral features:
//      - "How does this $150 compare to Alice's historical average?"
//      - "Has Alice initiated 10 transactions in the last 60 seconds?"
//      - "Is Alice's phone a known device or an unauthorized hardware emulator?"
//
// 2. WHY STREAM ENRICHMENT PREVENTS SYSTEM BOTTLENECKS:
//    Instead of making every downstream microservice (Settlement, Fraud AI, Webhooks)
//    repeatedly hammer Redis and PostgreSQL to query the exact same user profile,
//    the Feature Enrichment Service does this once at the edge of the event backbone:
//
//      [novaris.tx.initiated]
//              │
//              ▼
//      [FeatureEnricher Worker] <───(Ultra-Low Latency Pipeline Read)─── [Redis Online Store]
//              │
//              ▼ (Attaches FeatureVector)
//      [novaris.tx.enriched] ───> [Fraud AI Engine] (Zero-DB Scoring in < 12ms!)
//
// 3. ZERO-DATA-LOSS & DEFENSIVE HEAD-OF-LINE (HoL) BLOCKING DEFENSE:
//    - If an incoming message payload is corrupted (poison pill), the enricher
//      quarantines it immediately to `novaris.tx.dlq` via DLQRouter and commits the
//      offset, allowing healthy traffic to proceed uninterrupted.
//    - If the Redis online store times out (> 5ms) or experiences network partitions,
//      the enricher gracefully falls back to deterministic safe baseline signals,
//      attaching `fallback_used: true`, so checkout never stalls.
// ==============================================================================

package enrichment

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

var (
	// ErrNilStore is returned when constructing an enricher without a FeatureStore:
	ErrNilStore = errors.New("enrichment: feature store cannot be nil")

	// ErrEnricherClosed is returned when operations are performed on a terminated enricher:
	ErrEnricherClosed = errors.New("enrichment: feature enricher is closed")

	// DefaultEnrichmentTimeout is the strict SLA budget for online feature lookup:
	DefaultEnrichmentTimeout = 10 * time.Millisecond
)

// ==============================================================================
// ENRICHER CONFIGURATION & TELEMETRY
// ==============================================================================

// EnricherConfig defines dependency injection parameters for the FeatureEnricher.
type EnricherConfig struct {
	// WorkerID identifies this worker instance in distributed consumer groups:
	WorkerID string

	// Store is the Feast-compatible Online Feature Store (Redis or Mock):
	Store FeatureStore

	// Producer publishes enriched events to `novaris.tx.enriched`:
	Producer streaming.EventProducer

	// DLQRouter isolates poisoned or malformed payloads into `novaris.tx.dlq`:
	DLQRouter streaming.DLQRouter

	// Timeout enforces strict SLA deadlines on feature lookups:
	Timeout time.Duration
}

// EnrichmentStats provides thread-safe real-time telemetry metrics.
type EnrichmentStats struct {
	TotalProcessed   int64 `json:"total_processed"`
	TotalEnriched    int64 `json:"total_enriched"`
	TotalFallback    int64 `json:"total_fallback"`
	TotalDLQ         int64 `json:"total_dlq"`
	TotalErrors      int64 `json:"total_errors"`
	TotalDurationUS  int64 `json:"total_duration_us"`
	AvgEnrichmentUS  int64 `json:"avg_enrichment_us"`
}

// ==============================================================================
// FEATURE ENRICHER CORE ENGINE
// ==============================================================================

// FeatureEnricher is the high-throughput streaming worker that consumes raw payment
// events, queries online feature vectors, attaches them, and emits enriched events.
type FeatureEnricher struct {
	cfg       EnricherConfig
	stats     EnrichmentStats
	mu        sync.RWMutex
	closeOnce sync.Once
	closed    chan struct{}
}

// NewFeatureEnricher constructs and validates a new FeatureEnricher engine.
func NewFeatureEnricher(cfg EnricherConfig) (*FeatureEnricher, error) {
	if cfg.Store == nil {
		return nil, ErrNilStore
	}
	if cfg.WorkerID == "" {
		cfg.WorkerID = "enricher-" + uuid.New().String()[:8]
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultEnrichmentTimeout
	}

	return &FeatureEnricher{
		cfg:    cfg,
		closed: make(chan struct{}),
	}, nil
}

// Enrich accepts a typed raw transaction event, performs feature lookup against the
// online store with SLA timeout enforcement, and returns the augmented EnrichedTransactionEvent.
//
// 🎓 COMPUTER SCIENCE THEORY: THE STREAM ENRICHMENT PATTERN & CONTEXT SLA BUDGETING
// In stream processing architectures, raw transaction events contain minimal state.
// Downstream Machine Learning models require contextual features to make accurate risk decisions.
// By enriching events at the streaming boundary, downstream microservices avoid hammering
// databases with duplicate queries.
//
// 📚 The Invariant:
// 1. Every event passing through Enrich MUST have a populated 10-signal FeatureVector attached.
// 2. Strict SLA timeout budget (10ms): If Redis times out, the enricher gracefully falls back
//    to safe default baselines with `FallbackUsed = true` rather than dropping the transaction!
//
// 💡 Real-World FinTech Scenario:
// If a sudden cloud network partition isolates Redis from the worker pods, payments do NOT fail!
// The enricher attaches conservative baseline defaults, and the downstream fraud engine activates
// rule-based limits (e.g. max $500 per payment) until Redis recovers.
func (e *FeatureEnricher) Enrich(ctx context.Context, rawEvent streaming.TransactionInitiatedEvent) (*streaming.EnrichedTransactionEvent, error) {
	select {
	case <-e.closed:
		return nil, ErrEnricherClosed
	default:
	}

	start := time.Now()
	atomic.AddInt64(&e.stats.TotalProcessed, 1)

	// Validate incoming domain event invariants:
	if err := rawEvent.Validate(); err != nil {
		atomic.AddInt64(&e.stats.TotalErrors, 1)
		return nil, err
	}

	// Construct entity keys for Feast online feature lookup:
	keys := EntityKeys{
		PayerID:   rawEvent.PayerID,
		PayeeID:   rawEvent.PayeeID,
		MerchantID: rawEvent.MerchantID,
	}

	// Extract optional metadata hints:
	if rawEvent.Metadata != nil {
		if dev, ok := rawEvent.Metadata["device_id"]; ok {
			keys.DeviceID = dev
		}
		if ip, ok := rawEvent.Metadata["ip_address"]; ok {
			keys.IPAddress = ip
		}
	}

	// Enforce strict SLA timeout for Redis feature retrieval:
	fetchCtx, cancel := context.WithTimeout(ctx, e.cfg.Timeout)
	defer cancel()

	// Retrieve Feast online feature vector:
	vec, err := e.cfg.Store.GetOnlineFeatures(fetchCtx, keys, rawEvent.AmountCents)
	if err != nil {
		// Invariant: ML cache degradation MUST NOT crash payment flows!
		// Graceful fallback to baseline defaults:
		vec = defaultFallbackVector(rawEvent.AmountCents)
		vec.FallbackUsed = true
		atomic.AddInt64(&e.stats.TotalFallback, 1)
	} else if vec.FallbackUsed {
		atomic.AddInt64(&e.stats.TotalFallback, 1)
	}

	durationUS := time.Since(start).Microseconds()
	if durationUS == 0 {
		durationUS = 1 // Sub-microsecond execution clamped to 1µs resolution
	}
	atomic.AddInt64(&e.stats.TotalDurationUS, durationUS)

	// Construct canonical EnrichedTransactionEvent:
	enrichedEvent := &streaming.EnrichedTransactionEvent{
		EventID:              uuid.New().String(),
		EventType:            streaming.EventTypeTxEnriched,
		Version:              streaming.EventSchemaVersion1,
		TransactionID:        rawEvent.TransactionID,
		PayerID:              rawEvent.PayerID,
		PayeeID:              rawEvent.PayeeID,
		AmountCents:          rawEvent.AmountCents,
		Currency:             rawEvent.Currency,
		MerchantID:           rawEvent.MerchantID,
		DeviceID:             keys.DeviceID,
		IPAddress:            keys.IPAddress,
		OriginalTimestamp:    rawEvent.Timestamp,
		AccountSeq:           rawEvent.AccountSeq,
		Features:             vec,
		EnrichmentDurationUS: durationUS,
	}

	if err := enrichedEvent.Validate(); err != nil {
		atomic.AddInt64(&e.stats.TotalErrors, 1)
		return nil, err
	}

	atomic.AddInt64(&e.stats.TotalEnriched, 1)
	return enrichedEvent, nil
}

// HandleMessage satisfies the Kafka consumer handler signature. It safely unmarshals
// incoming byte envelopes, catches poison pills, performs feature enrichment, and
// emits the enriched event to `novaris.tx.enriched`.
//
// 🎓 COMPUTER SCIENCE THEORY: POISON PILL TRIAGE & HEAD-OF-LINE BLOCKING IMMUNITY
// In distributed commit logs (Kafka), partitions are strictly ordered. If a consumer crashes
// on an unparseable byte sequence, restarting the worker will fetch the exact same bad message,
// resulting in an infinite crash loop that halts processing for all users on that partition!
//
// 📚 The Invariant:
// 1. Poison pills (invalid JSON or negative amounts) are routed immediately to `novaris.tx.dlq`.
// 2. The function returns `nil` so the consumer group offset commits, unblocking healthy traffic!
// 3. Emitted events are strictly partitioned by `PayerID` to preserve account FIFO ordering.
func (e *FeatureEnricher) HandleMessage(ctx context.Context, msg kafka.Message) error {
	select {
	case <-e.closed:
		return ErrEnricherClosed
	default:
	}

	// 1. Attempt to unmarshal canonical raw event from Kafka message payload:
	var rawEvent streaming.TransactionInitiatedEvent
	if err := json.Unmarshal(msg.Value, &rawEvent); err != nil {
		// Poison Pill: Corrupted JSON byte sequence!
		// Route to DLQ and return nil so the Kafka consumer group offset can commit!
		atomic.AddInt64(&e.stats.TotalDLQ, 1)
		if e.cfg.DLQRouter != nil {
			_, _ = e.cfg.DLQRouter.Route(ctx, msg, err, 0)
		}
		return nil
	}

	// 2. Validate financial domain invariants:
	if err := rawEvent.Validate(); err != nil {
		// Poison Pill: Missing required fields or negative amount!
		atomic.AddInt64(&e.stats.TotalDLQ, 1)
		if e.cfg.DLQRouter != nil {
			_, _ = e.cfg.DLQRouter.Route(ctx, msg, err, 0)
		}
		return nil
	}

	// 3. Execute feature enrichment:
	enriched, err := e.Enrich(ctx, rawEvent)
	if err != nil {
		atomic.AddInt64(&e.stats.TotalErrors, 1)
		return err
	}

	// 4. Record observation to keep online feature store fresh:
	_ = e.cfg.Store.RecordObservation(ctx, EntityKeys{
		PayerID:   rawEvent.PayerID,
		PayeeID:   rawEvent.PayeeID,
		MerchantID: rawEvent.MerchantID,
	}, rawEvent.TransactionID, rawEvent.AmountCents, rawEvent.Timestamp)

	// 5. Emit downstream enriched event if Producer is configured:
	if e.cfg.Producer != nil {
		payload, err := enriched.ToJSON()
		if err != nil {
			atomic.AddInt64(&e.stats.TotalErrors, 1)
			return err
		}
		// Invariant: Partition Key is PayerID to preserve account FIFO order downstream!
		_, _ = e.cfg.Producer.Publish(ctx, streaming.TopicTxEnriched, enriched.PayerID, payload)
	}

	return nil
}

// Stats returns a snapshot of enrichment performance telemetry.
func (e *FeatureEnricher) Stats() EnrichmentStats {
	totalProcessed := atomic.LoadInt64(&e.stats.TotalProcessed)
	totalEnriched := atomic.LoadInt64(&e.stats.TotalEnriched)
	totalDurationUS := atomic.LoadInt64(&e.stats.TotalDurationUS)

	var avgUS int64
	if totalEnriched > 0 {
		avgUS = totalDurationUS / totalEnriched
	}

	return EnrichmentStats{
		TotalProcessed:  totalProcessed,
		TotalEnriched:   totalEnriched,
		TotalFallback:   atomic.LoadInt64(&e.stats.TotalFallback),
		TotalDLQ:        atomic.LoadInt64(&e.stats.TotalDLQ),
		TotalErrors:     atomic.LoadInt64(&e.stats.TotalErrors),
		TotalDurationUS: totalDurationUS,
		AvgEnrichmentUS: avgUS,
	}
}

// Close gracefully terminates the enricher and closes underlying resources.
func (e *FeatureEnricher) Close() error {
	e.closeOnce.Do(func() {
		close(e.closed)
		if e.cfg.Store != nil {
			_ = e.cfg.Store.Close()
		}
	})
	return nil
}
