// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: STREAMING CORE & DISTRIBUTED STATE (Phase 2, Day 22: DLQ Unit Tests)
// FILE: services/gateway/internal/streaming/dlq_test.go
// PURPOSE: Comprehensive Test Suite for DLQ Classification, Envelopes & Routing
// ==============================================================================

package streaming

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/segmentio/kafka-go"
)

// TestClassifyFailure verifies the accurate triaging of failures into
// Transient, NonTransient, and PoisonPill categories.
func TestClassifyFailure(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		payload     []byte
		expectedCat FailureCategory
	}{
		{
			name:        "Postgres connection timeout",
			err:         errors.New("pq: connection pool exhausted (timeout 2000ms)"),
			payload:     []byte(`{"payer_id":"c1","amount_cents":1000}`),
			expectedCat: CategoryTransient,
		},
		{
			name:        "OCC version mismatch",
			err:         errors.New("occ: account version collision detected"),
			payload:     []byte(`{"payer_id":"c1","amount_cents":1000}`),
			expectedCat: CategoryTransient,
		},
		{
			name:        "TCP socket dial timeout",
			err:         errors.New("dial tcp: i/o timeout"),
			payload:     []byte(`{"payer_id":"c1","amount_cents":1000}`),
			expectedCat: CategoryTransient,
		},
		{
			name:        "Negative transfer amount",
			err:         errors.New("validation failed: negative amount not permitted"),
			payload:     []byte(`{"payer_id":"c1","amount_cents":-500}`),
			expectedCat: CategoryNonTransient,
		},
		{
			name:        "Invalid account UUID",
			err:         errors.New("invalid uuid format for payee_id"),
			payload:     []byte(`{"payer_id":"c1","payee_id":"invalid-uuid"}`),
			expectedCat: CategoryNonTransient,
		},
		{
			name:        "Truncated JSON payload",
			err:         errors.New("unexpected end of JSON input"),
			payload:     []byte(`{"payer_id": "c1", "amount`),
			expectedCat: CategoryPoisonPill,
		},
		{
			name:        "Malformed syntax with unquoted token",
			err:         errors.New("json: invalid character 'u' looking for beginning of value"),
			payload:     []byte(`{"status": unquoted_garbage}`),
			expectedCat: CategoryPoisonPill,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyFailure(tt.err, tt.payload)
			if got != tt.expectedCat {
				t.Fatalf("ClassifyFailure() = %s, expected %s", got, tt.expectedCat)
			}
		})
	}
}

// TestDeadLetterEnvelopeSerialization verifies that forensic envelopes
// serialize and deserialize cleanly with all metadata preserved.
func TestDeadLetterEnvelopeSerialization(t *testing.T) {
	msg := kafka.Message{
		Topic:     TopicTxInitiated,
		Partition: 2,
		Offset:    4096,
		Key:       []byte("c0000000-0000-0000-0000-000000000042"),
		Value:     []byte(`{"payer_id":"c001","payee_id":"c002","amount_cents":5000}`),
		Headers: []kafka.Header{
			{Key: "X-Trace-ID", Value: []byte("trace-test-uuid-42")},
			{Key: "X-Merchant-ID", Value: []byte("merch-999")},
		},
	}
	originalErr := errors.New("simulated fatal validation error")

	env := BuildDeadLetterEnvelope(msg, originalErr, CategoryNonTransient, 2)

	if env.ID == "" {
		t.Fatal("expected non-empty envelope UUID")
	}
	if env.OriginalTopic != TopicTxInitiated {
		t.Fatalf("topic mismatch: got %s, expected %s", env.OriginalTopic, TopicTxInitiated)
	}
	if env.OriginalPartition != 2 {
		t.Fatalf("partition mismatch: got %d, expected 2", env.OriginalPartition)
	}
	if env.OriginalOffset != 4096 {
		t.Fatalf("offset mismatch: got %d, expected 4096", env.OriginalOffset)
	}
	if env.ErrorMessage != originalErr.Error() {
		t.Fatalf("error message mismatch: got %s, expected %s", env.ErrorMessage, originalErr.Error())
	}
	if env.Category != CategoryNonTransient {
		t.Fatalf("category mismatch: got %s, expected %s", env.Category, CategoryNonTransient)
	}
	if env.RetryCount != 2 {
		t.Fatalf("retry count mismatch: got %d, expected 2", env.RetryCount)
	}
	if env.Headers["X-Trace-ID"] != "trace-test-uuid-42" {
		t.Fatalf("header trace-id mismatch: got %s", env.Headers["X-Trace-ID"])
	}

	// Test JSON marshal / unmarshal:
	bytes, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("failed to marshal envelope: %v", err)
	}

	var roundtrip DeadLetterEnvelope
	if err := json.Unmarshal(bytes, &roundtrip); err != nil {
		t.Fatalf("failed to unmarshal envelope: %v", err)
	}

	if roundtrip.ID != env.ID || roundtrip.OriginalOffset != env.OriginalOffset {
		t.Fatalf("roundtrip integrity failed: %+v vs %+v", roundtrip, env)
	}
}

// TestMockDLQRouterTieredRetries verifies that transient failures traverse
// retry.1 -> retry.2 -> retry.3 -> dlq with correct backoffs.
func TestMockDLQRouterTieredRetries(t *testing.T) {
	ctx := context.Background()
	router := NewMockDLQRouter()
	defer router.Close()

	transientErr := errors.New("temporary database connection timeout")
	msg := kafka.Message{
		Topic:     TopicTxInitiated,
		Partition: 0,
		Offset:    101,
		Key:       []byte("c1"),
		Value:     []byte(`{"payer_id":"c1","amount_cents":100}`),
	}

	// Attempt 0 -> Tier 1 (1s backoff)
	r1, err := router.Route(ctx, msg, transientErr, 0)
	if err != nil || r1.Action != ActionRetry || r1.TargetTopic != TopicTxRetry1 || r1.BackoffDelay != RetryDelayTier1 {
		t.Fatalf("Tier 1 failed: %+v (err: %v)", r1, err)
	}
	if !r1.UnblockedOriginal {
		t.Fatal("expected UnblockedOriginal to be true")
	}

	// Attempt 1 -> Tier 2 (5s backoff)
	r2, err := router.Route(ctx, msg, transientErr, 1)
	if err != nil || r2.Action != ActionRetry || r2.TargetTopic != TopicTxRetry2 || r2.BackoffDelay != RetryDelayTier2 {
		t.Fatalf("Tier 2 failed: %+v (err: %v)", r2, err)
	}

	// Attempt 2 -> Tier 3 (30s backoff)
	r3, err := router.Route(ctx, msg, transientErr, 2)
	if err != nil || r3.Action != ActionRetry || r3.TargetTopic != TopicTxRetry3 || r3.BackoffDelay != RetryDelayTier3 {
		t.Fatalf("Tier 3 failed: %+v (err: %v)", r3, err)
	}

	// Attempt 3 -> DLQ Escalation
	r4, err := router.Route(ctx, msg, transientErr, 3)
	if err != nil || r4.Action != ActionDLQ || r4.TargetTopic != TopicTxDLQ || r4.Envelope == nil {
		t.Fatalf("DLQ escalation failed: %+v (err: %v)", r4, err)
	}
	if r4.Envelope.RetryCount != 3 {
		t.Fatalf("expected envelope retry count 3, got %d", r4.Envelope.RetryCount)
	}

	// Verify in-memory queues:
	if len(router.GetRetryMessages(TopicTxRetry1)) != 1 {
		t.Fatal("expected 1 message in retry.1")
	}
	if len(router.GetRetryMessages(TopicTxRetry2)) != 1 {
		t.Fatal("expected 1 message in retry.2")
	}
	if len(router.GetRetryMessages(TopicTxRetry3)) != 1 {
		t.Fatal("expected 1 message in retry.3")
	}
	if len(router.GetDLQEnvelopes()) != 1 {
		t.Fatal("expected 1 envelope in DLQ")
	}
}

// TestMockDLQRouterPoisonPillBypass verifies that poison pill records skip
// retry topics entirely and land immediately in novaris.tx.dlq with 0 retries.
func TestMockDLQRouterPoisonPillBypass(t *testing.T) {
	ctx := context.Background()
	router := NewMockDLQRouter()
	defer router.Close()

	poisonErr := errors.New("json: invalid character 'X' looking for beginning of value")
	poisonMsg := kafka.Message{
		Topic:     TopicTxInitiated,
		Partition: 1,
		Offset:    555,
		Key:       []byte("c99"),
		Value:     []byte(`XXXX_CORRUPTED_STREAM_BYTES_####`),
	}

	// Route attempt 0:
	res, err := router.Route(ctx, poisonMsg, poisonErr, 0)
	if err != nil {
		t.Fatalf("route error: %v", err)
	}
	if res.Action != ActionDLQ {
		t.Fatalf("expected ActionDLQ, got %s", res.Action)
	}
	if res.TargetTopic != TopicTxDLQ {
		t.Fatalf("expected TargetTopic %s, got %s", TopicTxDLQ, res.TargetTopic)
	}
	if res.Envelope.Category != CategoryPoisonPill {
		t.Fatalf("expected CategoryPoisonPill, got %s", res.Envelope.Category)
	}
	if res.NextRetryCount != 0 {
		t.Fatalf("expected 0 retries, got %d", res.NextRetryCount)
	}

	// Verify retry queues were NOT touched:
	if len(router.GetRetryMessages(TopicTxRetry1)) != 0 {
		t.Fatal("poison pill should never enter retry.1")
	}
	if len(router.GetDLQEnvelopes()) != 1 {
		t.Fatal("expected 1 envelope in DLQ")
	}
}

// TestMockDLQRouterConcurrentSafety verifies that the mock router handles
// high-concurrency access without data races or corruption.
func TestMockDLQRouterConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	router := NewMockDLQRouter()
	defer router.Close()

	var wg sync.WaitGroup
	workers := 10
	iterations := 50

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				var err error
				var val []byte
				if i%2 == 0 {
					err = errors.New("pq: connection pool exhausted")
					val = []byte(`{"amount_cents":100}`)
				} else {
					err = errors.New("json: invalid character '!'")
					val = []byte(`{"bad":!}`)
				}

				msg := kafka.Message{
					Topic:     TopicTxInitiated,
					Partition: workerID % 3,
					Offset:    int64(i),
					Key:       []byte("key"),
					Value:     val,
				}

				_, _ = router.Route(ctx, msg, err, 0)
			}
		}(w)
	}

	wg.Wait()

	envelopes := router.GetDLQEnvelopes()
	// Half were poison pills and landed in DLQ:
	expectedDLQ := (workers * iterations) / 2
	if len(envelopes) != expectedDLQ {
		t.Fatalf("expected %d DLQ envelopes, got %d", expectedDLQ, len(envelopes))
	}
}

// TestKafkaDLQRouterConstructor tests initialization validation for the live router.
func TestKafkaDLQRouterConstructor(t *testing.T) {
	// Empty brokers should return error:
	_, err := NewKafkaDLQRouter([]string{}, TopicTxDLQ)
	if err == nil {
		t.Fatal("expected error on empty broker list")
	}

	// Valid config:
	router, err := NewKafkaDLQRouter([]string{"localhost:9092"}, TopicTxDLQ)
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}
	if err := router.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
}
