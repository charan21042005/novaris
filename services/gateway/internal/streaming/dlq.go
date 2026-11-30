// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: STREAMING CORE & DISTRIBUTED STATE (Phase 2, Day 22: DLQ & Backoff)
// FILE: services/gateway/internal/streaming/dlq.go
// PURPOSE: Dead Letter Queue (DLQ) & Tiered Exponential Backoff Routing Engine
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & DISTRIBUTED SYSTEMS MASTERCLASS FOR BEGINNERS:
//
// 1. THE HEAD-OF-LINE (HoL) BLOCKING CATASTROPHE IN PARTITIONED COMMIT LOGS:
//    In Apache Kafka, a partition is a strictly ordered, append-only log of records.
//    A consumer group worker reads records sequentially by incrementing its offset:
//        [Offset 0] -> [Offset 1] -> [Offset 2] -> [Offset 3] -> ...
//
//    Suppose Offset 1 contains a "Poison Pill" — for example, corrupt bytes,
//    malformed JSON (missing closing braces), or an invalid financial state (e.g., negative amount).
//    When the consumer tries to deserialize or validate this record, processing FAILS.
//
//    If the developer naively writes:
//        for err != nil {
//            time.Sleep(1 * time.Second)
//            err = process(msg) // Retries the SAME poison record forever!
//        }
//    The consumer thread is trapped in an infinite loop!
//    Because Kafka partitions preserve total FIFO ordering, Offset 2, 3, 4, 5...
//    (which may represent thousands of completely healthy $10,000 customer payments)
//    can NEVER be processed. This failure cascade is known as "Head-of-Line (HoL) Blocking".
//
// 2. THE DUAL TAXONOMY OF DISTRIBUTED SYSTEM ERRORS:
//    To prevent partition starvation, an engineering team MUST bifurcate failures into
//    two distinct fundamental categories:
//
//    A) Transient Failures (Temporary / Recoverable):
//       - Network socket connection timeouts (dial tcp i/o timeout)
//       - Database connection pool exhaustion under sudden traffic spikes
//       - Optimistic Concurrency Control (OCC) account version collisions
//       - HTTP 503 Service Unavailable from external identity/fraud microservices
//       Treatment: RETRY with exponential backoff and jitter. Giving the downstream
//       subsystem 1s, 5s, or 30s allows connection pools to drain and locks to release!
//
//    B) Non-Transient Failures / Poison Pills (Permanent / Unrecoverable):
//       - Unparseable JSON syntax (e.g. `{"amount": 100`)
//       - Business rule violations (e.g. negative transfer amounts, non-existent currency)
//       - Schema evolution incompatibilities (missing mandatory schema fields)
//       - Invalid UUID formats or cryptographic signature corruption
//       Treatment: Retrying these records 1,000,000 times will NEVER succeed.
//       Retrying is a pure waste of CPU, memory, and database I/O.
//       They must IMMEDIATELY skip retries and route directly to the Dead Letter Queue!
//
// 3. THE CONFLUENT TIERED RETRY TOPIC ARCHITECTURE:
//    How do we achieve delayed retries without blocking the primary partition?
//    We NEVER call `time.Sleep()` on the consumer loop thread.
//    Instead, we publish the failing record to a dedicated RETRY TOPIC, and then
//    IMMEDIATELY COMMIT the offset on the primary partition!
//
//    Our Tiered Topology:
//      - Attempt 0 fails (Transient) -> Publish to `novaris.tx.retry.1` (Backoff: 1s)
//        -> Commit primary topic offset -> NEXT healthy transaction executes immediately!
//      - Dedicated background worker reads `novaris.tx.retry.1` after 1s delay.
//      - If it fails again -> Publish to `novaris.tx.retry.2` (Backoff: 5s)
//      - If it fails again -> Publish to `novaris.tx.retry.3` (Backoff: 30s)
//      - If Attempt 3 fails -> RETRIES EXHAUSTED -> Publish to `novaris.tx.dlq`!
//
// 4. FORENSIC DEAD LETTER ENVELOPE:
//    When a poisoned or exhausted record lands in the Dead Letter Queue (`novaris.tx.dlq`),
//    it is encapsulated in an immutable forensic envelope containing:
//      - Unique envelope UUID and UTC failure timestamp
//      - Original topic, partition number, and log offset
//      - Full diagnostic error message and classified error category
//      - Exact retry attempt count
//      - Original Kafka headers (distributed trace IDs, span contexts)
//      - The pristine, untouched raw payload bytes for post-mortem re-drive!
// ==============================================================================

package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// ==============================================================================
// 1. ERROR CLASSIFICATION TYPES & CONSTANTS
// ==============================================================================

// FailureCategory classifies the survivability and retry viability of an error.
type FailureCategory string

const (
	// CategoryTransient indicates a temporary environment hiccup (e.g. DB timeout, OCC conflict).
	// Transient errors should be routed through tiered retry topics with exponential backoff.
	CategoryTransient FailureCategory = "TRANSIENT"

	// CategoryNonTransient indicates a semantic or domain invariant violation (e.g. negative amount).
	// These errors will never succeed and must be quarantined directly to the DLQ.
	CategoryNonTransient FailureCategory = "NON_TRANSIENT"

	// CategoryPoisonPill indicates a structurally corrupted payload (e.g. invalid JSON, bad encoding).
	// Poison pills bypass all retry tiers immediately with zero retries wasted.
	CategoryPoisonPill FailureCategory = "POISON_PILL"
)

// DLQAction dictates the immediate routing decision made by the DLQ engine.
type DLQAction string

const (
	// ActionRetry directs the message to the next staged retry topic (retry.1, retry.2, retry.3).
	ActionRetry DLQAction = "RETRY"

	// ActionDLQ isolates the message into the dead letter queue (novaris.tx.dlq).
	ActionDLQ DLQAction = "DLQ"

	// ActionDiscard discards the message without forwarding (used for ignorable test records).
	ActionDiscard DLQAction = "DISCARD"
)

// Tiered retry delay constants matching Day 22 requirements:
// Key idea: Retry 1: wait 1s. Retry 2: wait 5s. Retry 3: wait 30s. Then -> DLQ.
const (
	RetryDelayTier1 = 1 * time.Second
	RetryDelayTier2 = 5 * time.Second
	RetryDelayTier3 = 30 * time.Second
	MaxRetryTiers   = 3
)

// ==============================================================================
// 2. FORENSIC DEAD LETTER ENVELOPE
// ==============================================================================

// DeadLetterEnvelope captures complete forensic metadata surrounding a failed message.
// In high-stakes financial processing, discarding a record without metadata is a compliance
// and audit violation. This envelope guarantees 100% forensic post-mortem fidelity.
type DeadLetterEnvelope struct {
	// ID is a globally unique identifier (UUIDv4) for this forensic quarantine entry.
	ID string `json:"id"`

	// OriginalTopic is the Kafka topic where the message originated (e.g. novaris.tx.initiated).
	OriginalTopic string `json:"original_topic"`

	// OriginalPartition is the numeric partition index of the originating commit log.
	OriginalPartition int `json:"original_partition"`

	// OriginalOffset is the 64-bit integer log offset where the message was situated.
	OriginalOffset int64 `json:"original_offset"`

	// OriginalKey is the routing key (e.g. Account UUID) used for partition placement.
	OriginalKey string `json:"original_key"`

	// ErrorMessage is the exact error string returned by the deserializer or handler.
	ErrorMessage string `json:"error_message"`

	// Category classifies the root cause (TRANSIENT, NON_TRANSIENT, POISON_PILL).
	Category FailureCategory `json:"category"`

	// RetryCount records the number of retry attempts executed before final DLQ quarantine.
	RetryCount int `json:"retry_count"`

	// FailedAt is the immutable UTC timestamp when the failure occurred.
	FailedAt time.Time `json:"failed_at"`

	// Headers stores all original message headers (e.g. W3C TraceContext, correlation IDs).
	Headers map[string]string `json:"headers,omitempty"`

	// RawPayload preserves the exact pristine byte sequence of the original message value.
	RawPayload json.RawMessage `json:"raw_payload"`
}

// RouteResult describes the concrete action and destination selected for a failed message.
type RouteResult struct {
	// Action specifies whether the record is retried (ActionRetry) or quarantined (ActionDLQ).
	Action DLQAction `json:"action"`

	// TargetTopic is the destination Kafka topic (e.g. retry.1, retry.2, retry.3, or dlq).
	TargetTopic string `json:"target_topic"`

	// BackoffDelay is the mandated sleep/deferral duration before the message should be re-processed.
	BackoffDelay time.Duration `json:"backoff_delay_ns"`

	// NextRetryCount is the updated retry attempt counter (attempt + 1).
	NextRetryCount int `json:"next_retry_count"`

	// UnblockedOriginal signals to the consumer loop that it is safe to commit the original
	// partition offset immediately, guaranteeing zero Head-of-Line blocking!
	UnblockedOriginal bool `json:"unblocked_original"`

	// Envelope contains the fully populated forensic envelope if quarantined to DLQ.
	Envelope *DeadLetterEnvelope `json:"envelope,omitempty"`
}

// ==============================================================================
// 3. FAILURE CLASSIFICATION LOGIC
// ==============================================================================

// ClassifyFailure performs automated semantic triage on an error and raw payload.
// It inspects payload syntax and error signatures to distinguish transient blips
// from permanent bugs or malformed poison pills.
func ClassifyFailure(err error, rawPayload []byte) FailureCategory {
	if err == nil {
		return CategoryTransient
	}

	errStr := strings.ToLower(err.Error())

	// 1. Inspect Payload Syntax & JSON Parser Signatures:
	// If the payload is unparseable or the JSON parser choked, it is a POISON PILL.
	if len(rawPayload) > 0 && !json.Valid(rawPayload) {
		return CategoryPoisonPill
	}
	if strings.Contains(errStr, "invalid character") ||
		strings.Contains(errStr, "unexpected end of json") ||
		strings.Contains(errStr, "syntax error") ||
		strings.Contains(errStr, "unparseable") ||
		strings.Contains(errStr, "malformed") {
		return CategoryPoisonPill
	}

	// 2. Inspect Semantic & Business Validation Errors:
	// Negative amounts, invalid UUID format, or unauthorized states are permanent.
	if strings.Contains(errStr, "validation failed") ||
		strings.Contains(errStr, "negative amount") ||
		strings.Contains(errStr, "invalid uuid") ||
		strings.Contains(errStr, "format") ||
		strings.Contains(errStr, "unsupported") ||
		strings.Contains(errStr, "forbidden") ||
		strings.Contains(errStr, "not permitted") ||
		strings.Contains(errStr, "unauthorized") {
		return CategoryNonTransient
	}

	// 3. Inspect Transient Infrastructure & Concurrency Errors:
	// Database pool exhaustion, timeouts, deadlocks, and OCC collisions will heal.
	if strings.Contains(errStr, "connection pool exhausted") ||
		strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "deadline exceeded") ||
		strings.Contains(errStr, "collision") ||
		strings.Contains(errStr, "deadlock") ||
		strings.Contains(errStr, "503") ||
		strings.Contains(errStr, "temporarily unavailable") ||
		strings.Contains(errStr, "temporary") ||
		strings.Contains(errStr, "transient") ||
		strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "broken pipe") {
		return CategoryTransient
	}

	// Default fallback: if error is not recognized as transient, treat conservatively as non-transient.
	return CategoryNonTransient
}

// BuildDeadLetterEnvelope creates a standardized forensic envelope from a failed Kafka message.
func BuildDeadLetterEnvelope(msg kafka.Message, err error, cat FailureCategory, retryCount int) *DeadLetterEnvelope {
	headerMap := make(map[string]string)
	for _, h := range msg.Headers {
		headerMap[h.Key] = string(h.Value)
	}

	// Preserve raw bytes safely:
	var payload json.RawMessage
	if json.Valid(msg.Value) {
		payload = json.RawMessage(msg.Value)
	} else {
		// If bytes are not valid JSON, quote them as a raw JSON string to prevent serialization errors:
		quoted := strconvQuoteBytes(msg.Value)
		payload = json.RawMessage(quoted)
	}

	return &DeadLetterEnvelope{
		ID:                uuid.New().String(),
		OriginalTopic:     msg.Topic,
		OriginalPartition: msg.Partition,
		OriginalOffset:    msg.Offset,
		OriginalKey:       string(msg.Key),
		ErrorMessage:      err.Error(),
		Category:          cat,
		RetryCount:        retryCount,
		FailedAt:          time.Now().UTC(),
		Headers:           headerMap,
		RawPayload:        payload,
	}
}

func strconvQuoteBytes(b []byte) []byte {
	return []byte(fmt.Sprintf("%q", string(b)))
}

// ==============================================================================
// 4. DLQ ROUTER INTERFACE & IMPLEMENTATIONS
// ==============================================================================

// DLQRouter defines the abstraction for evaluating and dispatching failed streaming messages.
type DLQRouter interface {
	// Route evaluates a failed message and forwards it to either a staged retry topic or the DLQ.
	Route(ctx context.Context, msg kafka.Message, err error, currentAttempt int) (RouteResult, error)

	// Close terminates network connections and flushes buffers.
	Close() error
}

// ------------------------------------------------------------------------------
// MockDLQRouter: In-Memory Hermetic Implementation for Deterministic Unit Tests
// ------------------------------------------------------------------------------

// MockDLQRouter simulates DLQ and retry topic routing completely in-memory without external brokers.
type MockDLQRouter struct {
	mu            sync.RWMutex
	dlqEnvelopes  []DeadLetterEnvelope
	retryMessages map[string][]kafka.Message
	closed        bool
}

// NewMockDLQRouter constructs a new thread-safe in-memory mock router.
func NewMockDLQRouter() *MockDLQRouter {
	return &MockDLQRouter{
		dlqEnvelopes:  make([]DeadLetterEnvelope, 0),
		retryMessages: make(map[string][]kafka.Message),
	}
}

// Route implements DLQRouter for MockDLQRouter.
func (m *MockDLQRouter) Route(ctx context.Context, msg kafka.Message, err error, currentAttempt int) (RouteResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return RouteResult{}, fmt.Errorf("mock dlq router is closed")
	}

	cat := ClassifyFailure(err, msg.Value)

	// Case A: Poison Pill or Non-Transient Error -> Direct to DLQ with ZERO retries!
	if cat == CategoryPoisonPill || cat == CategoryNonTransient {
		env := BuildDeadLetterEnvelope(msg, err, cat, currentAttempt)
		m.dlqEnvelopes = append(m.dlqEnvelopes, *env)

		return RouteResult{
			Action:            ActionDLQ,
			TargetTopic:       TopicTxDLQ,
			BackoffDelay:      0,
			NextRetryCount:    currentAttempt,
			UnblockedOriginal: true,
			Envelope:          env,
		}, nil
	}

	// Case B: Transient Error with Retries Remaining -> Stage into Tiered Retry Topics:
	switch currentAttempt {
	case 0:
		m.retryMessages[TopicTxRetry1] = append(m.retryMessages[TopicTxRetry1], msg)
		return RouteResult{
			Action:            ActionRetry,
			TargetTopic:       TopicTxRetry1,
			BackoffDelay:      RetryDelayTier1, // 1s
			NextRetryCount:    1,
			UnblockedOriginal: true,
		}, nil

	case 1:
		m.retryMessages[TopicTxRetry2] = append(m.retryMessages[TopicTxRetry2], msg)
		return RouteResult{
			Action:            ActionRetry,
			TargetTopic:       TopicTxRetry2,
			BackoffDelay:      RetryDelayTier2, // 5s
			NextRetryCount:    2,
			UnblockedOriginal: true,
		}, nil

	case 2:
		m.retryMessages[TopicTxRetry3] = append(m.retryMessages[TopicTxRetry3], msg)
		return RouteResult{
			Action:            ActionRetry,
			TargetTopic:       TopicTxRetry3,
			BackoffDelay:      RetryDelayTier3, // 30s
			NextRetryCount:    3,
			UnblockedOriginal: true,
		}, nil

	default:
		// Attempt >= 3: Retries Exhausted! Escalate to Dead Letter Queue:
		env := BuildDeadLetterEnvelope(msg, err, cat, currentAttempt)
		m.dlqEnvelopes = append(m.dlqEnvelopes, *env)

		return RouteResult{
			Action:            ActionDLQ,
			TargetTopic:       TopicTxDLQ,
			BackoffDelay:      0,
			NextRetryCount:    currentAttempt,
			UnblockedOriginal: true,
			Envelope:          env,
		}, nil
	}
}

// GetDLQEnvelopes returns a copy of all envelopes quarantined in memory.
func (m *MockDLQRouter) GetDLQEnvelopes() []DeadLetterEnvelope {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]DeadLetterEnvelope, len(m.dlqEnvelopes))
	copy(result, m.dlqEnvelopes)
	return result
}

// GetRetryMessages returns a copy of all messages routed to a specific retry topic.
func (m *MockDLQRouter) GetRetryMessages(topic string) []kafka.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	msgs := m.retryMessages[topic]
	result := make([]kafka.Message, len(msgs))
	copy(result, msgs)
	return result
}

// Close marks the mock router as closed.
func (m *MockDLQRouter) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil
}

// ------------------------------------------------------------------------------
// KafkaDLQRouter: Production Kafka Wire Client
// ------------------------------------------------------------------------------

// KafkaDLQRouter manages live Kafka writers for dead letter queues and staged retry topics.
type KafkaDLQRouter struct {
	brokers  []string
	dlqTopic string
	writer   *kafka.Writer
	mu       sync.Mutex
	closed   bool
}

// NewKafkaDLQRouter constructs a new production Kafka DLQ router connecting to the specified brokers.
func NewKafkaDLQRouter(brokers []string, dlqTopic string) (*KafkaDLQRouter, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers list cannot be empty")
	}
	if dlqTopic == "" {
		dlqTopic = TopicTxDLQ
	}

	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.Murmur2Balancer{},
		MaxAttempts:  5,
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireAll, // Strongest durability (acks=-1) for dead letters
		Async:        false,
	}

	return &KafkaDLQRouter{
		brokers:  brokers,
		dlqTopic: dlqTopic,
		writer:   w,
	}, nil
}

// Route evaluates the failure and produces to the appropriate retry topic or DLQ in Kafka.
func (k *KafkaDLQRouter) Route(ctx context.Context, msg kafka.Message, err error, currentAttempt int) (RouteResult, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	if k.closed {
		return RouteResult{}, fmt.Errorf("kafka dlq router is closed")
	}

	cat := ClassifyFailure(err, msg.Value)

	// Case A: Poison Pill or Non-Transient Error -> Direct to DLQ with ZERO retries!
	if cat == CategoryPoisonPill || cat == CategoryNonTransient {
		env := BuildDeadLetterEnvelope(msg, err, cat, currentAttempt)
		envBytes, marshalErr := json.Marshal(env)
		if marshalErr != nil {
			return RouteResult{}, fmt.Errorf("failed to marshal dlq envelope: %w", marshalErr)
		}

		dlqMsg := kafka.Message{
			Topic: k.dlqTopic,
			Key:   msg.Key,
			Value: envBytes,
			Headers: append(msg.Headers,
				kafka.Header{Key: "X-Novaris-DLQ-ID", Value: []byte(env.ID)},
				kafka.Header{Key: "X-Novaris-Error-Category", Value: []byte(string(cat))},
				kafka.Header{Key: "X-Novaris-Original-Topic", Value: []byte(msg.Topic)},
			),
			Time: time.Now().UTC(),
		}

		if writeErr := k.writer.WriteMessages(ctx, dlqMsg); writeErr != nil {
			return RouteResult{}, fmt.Errorf("failed to write message to dlq topic %s: %w", k.dlqTopic, writeErr)
		}

		return RouteResult{
			Action:            ActionDLQ,
			TargetTopic:       k.dlqTopic,
			BackoffDelay:      0,
			NextRetryCount:    currentAttempt,
			UnblockedOriginal: true,
			Envelope:          env,
		}, nil
	}

	// Case B: Transient Error with Retries Remaining:
	var targetTopic string
	var backoff time.Duration
	var nextAttempt int

	switch currentAttempt {
	case 0:
		targetTopic = TopicTxRetry1
		backoff = RetryDelayTier1
		nextAttempt = 1
	case 1:
		targetTopic = TopicTxRetry2
		backoff = RetryDelayTier2
		nextAttempt = 2
	case 2:
		targetTopic = TopicTxRetry3
		backoff = RetryDelayTier3
		nextAttempt = 3
	default:
		// Attempt >= 3: Retries Exhausted -> DLQ:
		env := BuildDeadLetterEnvelope(msg, err, cat, currentAttempt)
		envBytes, marshalErr := json.Marshal(env)
		if marshalErr != nil {
			return RouteResult{}, fmt.Errorf("failed to marshal dlq envelope: %w", marshalErr)
		}

		dlqMsg := kafka.Message{
			Topic: k.dlqTopic,
			Key:   msg.Key,
			Value: envBytes,
			Headers: append(msg.Headers,
				kafka.Header{Key: "X-Novaris-DLQ-ID", Value: []byte(env.ID)},
				kafka.Header{Key: "X-Novaris-Retry-Count", Value: []byte(fmt.Sprintf("%d", currentAttempt))},
				kafka.Header{Key: "X-Novaris-Error-Category", Value: []byte(string(cat))},
			),
			Time: time.Now().UTC(),
		}

		if writeErr := k.writer.WriteMessages(ctx, dlqMsg); writeErr != nil {
			return RouteResult{}, fmt.Errorf("failed to write exhausted message to dlq: %w", writeErr)
		}

		return RouteResult{
			Action:            ActionDLQ,
			TargetTopic:       k.dlqTopic,
			BackoffDelay:      0,
			NextRetryCount:    currentAttempt,
			UnblockedOriginal: true,
			Envelope:          env,
		}, nil
	}

	// Forward message to designated retry topic:
	retryMsg := kafka.Message{
		Topic: targetTopic,
		Key:   msg.Key,
		Value: msg.Value,
		Headers: append(msg.Headers,
			kafka.Header{Key: "X-Novaris-Retry-Attempt", Value: []byte(fmt.Sprintf("%d", nextAttempt))},
			kafka.Header{Key: "X-Novaris-Original-Topic", Value: []byte(msg.Topic)},
		),
		Time: time.Now().UTC(),
	}

	if writeErr := k.writer.WriteMessages(ctx, retryMsg); writeErr != nil {
		return RouteResult{}, fmt.Errorf("failed to write message to retry topic %s: %w", targetTopic, writeErr)
	}

	return RouteResult{
		Action:            ActionRetry,
		TargetTopic:       targetTopic,
		BackoffDelay:      backoff,
		NextRetryCount:    nextAttempt,
		UnblockedOriginal: true,
	}, nil
}

// Close flushes buffered records and closes the underlying Kafka writer.
func (k *KafkaDLQRouter) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()

	if k.closed {
		return nil
	}
	k.closed = true
	return k.writer.Close()
}
