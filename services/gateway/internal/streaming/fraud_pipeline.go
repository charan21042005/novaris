// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2 / PHASE 4 ENGINE: Event-Driven Kafka Fraud Scoring Pipeline (`Day 52`)
// FILE: services/gateway/internal/streaming/fraud_pipeline.go
// PURPOSE: Consume `novaris.tx.enriched` via `segmentio/kafka-go`, Score Live Over
//          `ResilientFraudScorer` -> Python ONNX + TreeSHAP + Feast, Route Verdicts
//          onto `fraud_cleared` / `fraud_reviews` / `declined` or Poison-Isolate to DLQ
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW ("AT-LEAST-ONCE EVENT-DRIVEN ML SERVING"):
//
// Why don't high-throughput fintech gateways run XGBoost/ONNX synchronously inside
// every PostgreSQL connection?
//   1. Decoupling Ingress From Scoring (`novaris.tx.initiated -> enriched -> scored`):
//      Kafka buffers bursts cleanly on disk so PostgreSQL locks never stall during fraud bursts.
//   2. Poison-Pill Isolation (`novaris.tx.dlq` Zero Head-of-Line Blocking):
//      If a corrupt message enters Partition 0 at Offset 42, naive consumers crash and restart
//      forever on Offset 42! Instead, `KafkaFraudPipeline` catches JSON/validation errors once,
//      forwards the untouched raw bytes in a `DeadLetterEnvelope` to `novaris.tx.dlq`, and
//      returns `nil` to `ConsumerGroup` so Offset 42 is COMMITTED and Offset 43 flows!
//   3. Strict Per-Account FIFO (`PartitionKey = PayerID`):
//      Every output record written to `fraud_cleared` / `fraud_reviews` / `declined` preserves
//      `Key = event.PayerID`, ensuring `Murmur2Balancer` pins all verdicts for one customer
//      to the exact same partition in chronological order!
//   4. Manual Commit After Downstream ACK:
//      `ConsumerGroup` calls `CommitMessages(msg)` ONLY AFTER `producer.Publish(targetTopic, ...)`
//      receives Kafka Leader ACK (guaranteed durability without dual-write silent drops!).
// ==============================================================================

package streaming

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

var (
	// ErrNilScorer indicates `KafkaFraudPipeline` was constructed without a `ResilientFraudScorer`.
	ErrNilScorer = errors.New("streaming: ResilientFraudScorer cannot be nil")

	// ErrNilPipelineProducer indicates `KafkaFraudPipeline` lacks an output `EventProducer`.
	ErrNilPipelineProducer = errors.New("streaming: output EventProducer cannot be nil")
)

// FraudPipelineOutcome records the exact result of processing one enriched Kafka record.
type FraudPipelineOutcome struct {
	TransactionID   string                   `json:"transaction_id"`
	PayerID         string                   `json:"payer_id"`
	InputTopic      string                   `json:"input_topic"`
	InputPartition  int                      `json:"input_partition"`
	InputOffset     int64                    `json:"input_offset"`
	RoutedToDLQ     bool                     `json:"routed_to_dlq"`
	OutputTopic     string                   `json:"output_topic"`
	OutputPartition int                      `json:"output_partition"`
	OutputOffset    int64                    `json:"output_offset"`
	Decision        resilience.FraudDecision `json:"decision,omitempty"`
	RiskScore       float64                  `json:"risk_score"`
	Source          string                   `json:"source,omitempty"`
	FallbackUsed    bool                     `json:"fallback_used"`
	BreakerState    resilience.State         `json:"breaker_state,omitempty"`
	ShapFactorCount int                      `json:"shap_factor_count"`
	E2ELatencyMs    float64                  `json:"e2e_latency_ms"`
	ScoredEvent     *FraudScoredEvent        `json:"scored_event,omitempty"`
}

// FraudPipelineStats tracks cumulative telemetry & tail latency quantiles for Day 52 SLA checks.
type FraudPipelineStats struct {
	TotalConsumed int64     `json:"total_consumed"`
	TotalCleared  int64     `json:"total_cleared"`
	TotalReview   int64     `json:"total_review"`
	TotalDeclined int64     `json:"total_declined"`
	TotalFallback int64     `json:"total_fallback"`
	TotalDLQ      int64     `json:"total_dlq"`
	TotalErrors   int64     `json:"total_errors"`
	MeanE2EMs     float64   `json:"mean_e2e_ms"`
	P50E2EMs      float64   `json:"p50_e2e_ms"`
	P95E2EMs      float64   `json:"p95_e2e_ms"`
	P99E2EMs      float64   `json:"p99_e2e_ms"`
	MaxE2EMs      float64   `json:"max_e2e_ms"`
	SamplesMs     []float64 `json:"samples_ms,omitempty"`
}

// KafkaFraudPipeline wires Kafka consumption (`novaris.tx.enriched`) -> Circuit-Breaker ML Scoring -> Kafka Decision Production.
type KafkaFraudPipeline struct {
	scorer    *resilience.ResilientFraudScorer
	producer  EventProducer
	dlqRouter DLQRouter

	mu        sync.Mutex
	stats     FraudPipelineStats
	samplesMs []float64
}

// NewKafkaFraudPipeline validates dependencies and returns a concurrency-safe Day 52 Kafka fraud bridge.
func NewKafkaFraudPipeline(
	scorer *resilience.ResilientFraudScorer,
	producer EventProducer,
	dlqRouter DLQRouter,
) (*KafkaFraudPipeline, error) {
	if scorer == nil {
		return nil, ErrNilScorer
	}
	if producer == nil {
		return nil, ErrNilPipelineProducer
	}
	return &KafkaFraudPipeline{
		scorer:    scorer,
		producer:  producer,
		dlqRouter: dlqRouter,
		samplesMs: make([]float64, 0, 128),
	}, nil
}

// HandleKafkaMessage implements `streaming.MessageHandler` so `ConsumerGroup.Start()` can drive
// real `segmentio/kafka-go` partition assignments with manual commit-after-publish guarantees.
func (p *KafkaFraudPipeline) HandleKafkaMessage(ctx context.Context, msg kafka.Message) error {
	_, err := p.ProcessMessage(ctx, msg)
	return err
}

// ProcessMessage executes the complete Day 52 event-driven ML scoring lifecycle on one `kafka.Message`:
//  1. Decode & validate `EnrichedTransactionEvent`; isolate poison pills immediately to `novaris.tx.dlq`.
//  2. Project Redis/Feast features into `resilience.FraudScoreRequest`.
//  3. Score via `ResilientFraudScorer` (live HTTP C++ ONNX + TreeSHAP or AP fallback on breaker trip).
//  4. Marshal `FraudScoredEvent` & publish to `fraud_cleared` / `fraud_reviews` / `declined` keyed by `PayerID`.
func (p *KafkaFraudPipeline) ProcessMessage(ctx context.Context, msg kafka.Message) (*FraudPipelineOutcome, error) {
	start := time.Now()

	// 1. Decode enriched JSON payload & verify financial + entity invariants:
	var enriched EnrichedTransactionEvent
	if err := json.Unmarshal(msg.Value, &enriched); err != nil {
		return p.quarantinePoisonPill(ctx, msg, fmt.Errorf("poison json decode: %w", err), start)
	}
	if err := enriched.Validate(); err != nil {
		return p.quarantinePoisonPill(ctx, msg, fmt.Errorf("poison invariant failure: %w", err), start)
	}

	// 2. Project Kafka FeatureVector into live ML `/v1/score` schema:
	scoreReq := BuildFraudScoreRequest(enriched)

	// 3. Evaluate through Day 32 CircuitBreaker + Keep-Alive HTTPFraudScoringClient:
	verdict := p.scorer.EvaluateWithFallback(ctx, scoreReq)
	e2eMs := float64(time.Since(start).Microseconds()) / 1000.0

	// 4. Build immutable decision envelope & publish keyed by PayerID (`Murmur2` per-account FIFO!):
	scoredEvt, err := NewFraudScoredEvent(enriched, verdict, e2eMs)
	if err != nil {
		p.recordPublishError()
		return nil, fmt.Errorf("streaming: build FraudScoredEvent failed: %w", err)
	}
	payload, err := scoredEvt.ToJSON()
	if err != nil {
		p.recordPublishError()
		return nil, fmt.Errorf("streaming: marshal FraudScoredEvent failed: %w", err)
	}

	pubRes, err := p.producer.Publish(ctx, scoredEvt.TargetTopic, scoredEvt.PayerID, payload)
	if err != nil {
		p.recordPublishError()
		// Returning non-nil error prevents ConsumerGroup from committing the input offset!
		return nil, fmt.Errorf("streaming: publish scored event to %s failed: %w", scoredEvt.TargetTopic, err)
	}

	totalMs := float64(time.Since(start).Microseconds()) / 1000.0
	scoredEvt.PipelineE2EMs = math.Round(totalMs*10000) / 10000
	p.recordVerdict(verdict, totalMs)

	return &FraudPipelineOutcome{
		TransactionID:   enriched.TransactionID,
		PayerID:         enriched.PayerID,
		InputTopic:      msg.Topic,
		InputPartition:  msg.Partition,
		InputOffset:     msg.Offset,
		RoutedToDLQ:     false,
		OutputTopic:     pubRes.Topic,
		OutputPartition: pubRes.Partition,
		OutputOffset:    pubRes.Offset,
		Decision:        verdict.Decision,
		RiskScore:       verdict.RiskScore,
		Source:          verdict.Source,
		FallbackUsed:    verdict.FallbackUsed,
		BreakerState:    verdict.BreakerState,
		ShapFactorCount: len(verdict.ExplanationFactors),
		E2ELatencyMs:    math.Round(totalMs*10000) / 10000,
		ScoredEvent:     scoredEvt,
	}, nil
}

// quarantinePoisonPill routes corrupt/malformed payloads directly to `novaris.tx.dlq`
// and returns nil error so the consumer group commits the poison offset and unblocks the partition!
func (p *KafkaFraudPipeline) quarantinePoisonPill(
	ctx context.Context,
	msg kafka.Message,
	cause error,
	start time.Time,
) (*FraudPipelineOutcome, error) {
	if p.dlqRouter != nil {
		routeRes, dlqErr := p.dlqRouter.Route(ctx, msg, cause, 0)
		if dlqErr != nil {
			p.recordPublishError()
			return nil, fmt.Errorf("streaming: failed routing poison pill to DLQ: %w", dlqErr)
		}
		p.recordDLQ()
		elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
		return &FraudPipelineOutcome{
			InputTopic:     msg.Topic,
			InputPartition: msg.Partition,
			InputOffset:    msg.Offset,
			RoutedToDLQ:    true,
			OutputTopic:    routeRes.TargetTopic,
			Source:         "dlq-quarantine",
			E2ELatencyMs:   math.Round(elapsedMs*10000) / 10000,
		}, nil
	}

	// Fallback if no DLQRouter injected: still emit forensic wrapper onto TopicTxDLQ via producer.
	env := BuildDeadLetterEnvelope(msg, cause, CategoryPoisonPill, 0)
	envBytes, marshalErr := json.Marshal(env)
	if marshalErr != nil {
		p.recordPublishError()
		return nil, marshalErr
	}
	pubRes, pubErr := p.producer.Publish(ctx, TopicTxDLQ, string(msg.Key), envBytes)
	if pubErr != nil {
		p.recordPublishError()
		return nil, pubErr
	}
	p.recordDLQ()
	elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
	return &FraudPipelineOutcome{
		InputTopic:      msg.Topic,
		InputPartition:  msg.Partition,
		InputOffset:     msg.Offset,
		RoutedToDLQ:     true,
		OutputTopic:     pubRes.Topic,
		OutputPartition: pubRes.Partition,
		OutputOffset:    pubRes.Offset,
		Source:          "dlq-quarantine",
		E2ELatencyMs:    math.Round(elapsedMs*10000) / 10000,
	}, nil
}

func (p *KafkaFraudPipeline) recordVerdict(v resilience.FraudScoreResponse, latencyMs float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.TotalConsumed++
	switch v.Decision {
	case resilience.DecisionCleared:
		p.stats.TotalCleared++
	case resilience.DecisionReview:
		p.stats.TotalReview++
	case resilience.DecisionDeclined:
		p.stats.TotalDeclined++
	}
	if v.FallbackUsed {
		p.stats.TotalFallback++
	}
	p.samplesMs = append(p.samplesMs, latencyMs)
}

func (p *KafkaFraudPipeline) recordDLQ() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.TotalConsumed++
	p.stats.TotalDLQ++
}

func (p *KafkaFraudPipeline) recordPublishError() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.TotalErrors++
}

// Stats returns a thread-safe snapshot of scoring throughput, decision counts, & latency quantiles.
func (p *KafkaFraudPipeline) Stats() FraudPipelineStats {
	p.mu.Lock()
	defer p.mu.Unlock()

	snap := p.stats
	if len(p.samplesMs) == 0 {
		return snap
	}

	sorted := make([]float64, len(p.samplesMs))
	copy(sorted, p.samplesMs)
	sort.Float64s(sorted)

	var sum float64
	for _, v := range sorted {
		sum += v
	}
	n := len(sorted)
	snap.MeanE2EMs = math.Round((sum/float64(n))*10000) / 10000
	snap.P50E2EMs = math.Round(quantileSorted(sorted, 0.50)*10000) / 10000
	snap.P95E2EMs = math.Round(quantileSorted(sorted, 0.95)*10000) / 10000
	snap.P99E2EMs = math.Round(quantileSorted(sorted, 0.99)*10000) / 10000
	snap.MaxE2EMs = math.Round(sorted[n-1]*10000) / 10000

	samplesCopy := make([]float64, len(p.samplesMs))
	copy(samplesCopy, p.samplesMs)
	snap.SamplesMs = samplesCopy
	return snap
}

func quantileSorted(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	idx := q * float64(len(sorted)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	frac := idx - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// RunKafkaFraudConsumerLoop starts a real `segmentio/kafka-go` consumer group worker loop
// reading from `novaris.tx.enriched`, scoring live via `p`, and manually committing offsets.
func RunKafkaFraudConsumerLoop(ctx context.Context, consumerCfg ConsumerConfig, p *KafkaFraudPipeline) error {
	if p == nil {
		return errors.New("streaming: KafkaFraudPipeline cannot be nil")
	}
	if consumerCfg.GroupID == "" {
		consumerCfg.GroupID = FraudConsumerGroupID
	}
	if consumerCfg.Topic == "" {
		consumerCfg.Topic = TopicTxEnriched
	}
	// Always force CommitInterval = 0 so offsets commit ONLY after downstream verdict publish!
	consumerCfg.CommitInterval = 0

	cg, err := NewConsumerGroup(consumerCfg, p.HandleKafkaMessage)
	if err != nil {
		return err
	}
	defer cg.Close()

	return cg.Start(ctx)
}
