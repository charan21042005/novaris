// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 3: STREAMING CORE (Phase 2, Day 25: Enrichment Processor Tests)
// FILE: services/enrichment/consumer_test.go
// PURPOSE: Hermetic Unit Tests for Standalone Feature Enrichment Service Daemon
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & TESTING THEORY FOR BEGINNERS:
//
// 1. HERMETIC STREAM PROCESSING TESTS:
//    In production, Kafka workers interact with live message brokers and distributed caches.
//    However, CI/CD pipelines require sub-second, hermetic tests that run in RAM without
//    spinning up heavy Docker containers.
//    By passing a nil or mock writer to NewEnrichmentProcessor, these tests verify:
//      - Message deserialization from raw byte envelopes.
//      - 10-signal feature attachment (Certified Lab L3).
//      - Poison-pill DLQ triage with zero uncommitted offset hangs.
//
// 2. THE ERROR VS. NIL CONTRACT FOR POISON PILLS:
//    When a consumer encounters unparseable bytes, returning an error causes Kafka to retry
//    forever. Returning nil allows the consumer group to commit the offset and unblock!
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

func TestEnrichmentProcessor_ValidEnrichment(t *testing.T) {
	ctx := context.Background()
	processor := NewEnrichmentProcessor(nil) // nil writer for in-memory unit testing

	rawEvt := TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     TopicTxInitiated,
		TransactionID: "tx-enrich-test-100",
		PayerID:       "payer-acc-1",
		PayeeID:       "payee-acc-1",
		AmountCents:   25000, // $250.00
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	payload, err := json.Marshal(rawEvt)
	if err != nil {
		t.Fatalf("failed to marshal raw event: %v", err)
	}

	msg := kafka.Message{
		Topic:     TopicTxInitiated,
		Partition: 0,
		Offset:    42,
		Key:       []byte("payer-acc-1"),
		Value:     payload,
	}

	enriched, err := processor.ProcessMessage(ctx, msg)
	if err != nil {
		t.Fatalf("ProcessMessage returned error: %v", err)
	}
	if enriched == nil {
		t.Fatal("expected non-nil enriched event")
	}

	// Invariant: Features attached to every event:
	if enriched.Features.FeaturesAttachedCount != 10 {
		t.Errorf("expected 10 features attached, got %d", enriched.Features.FeaturesAttachedCount)
	}
	if enriched.Features.PayerAmountToAvgRatio != 2.5 {
		t.Errorf("expected ratio 2.5 (25000/10000), got %f", enriched.Features.PayerAmountToAvgRatio)
	}
	if enriched.Features.PayerVolumeCents5m != 25000 {
		t.Errorf("expected volume 25000, got %d", enriched.Features.PayerVolumeCents5m)
	}
	if enriched.Features.FeatureStoreVersion != FeatureStoreVersion1 {
		t.Errorf("expected version %s, got %s", FeatureStoreVersion1, enriched.Features.FeatureStoreVersion)
	}

	telemetry := processor.Telemetry()
	if telemetry.TotalEnriched != 1 || telemetry.TotalProcessed != 1 {
		t.Errorf("telemetry mismatch: %+v", telemetry)
	}
}

func TestEnrichmentProcessor_PoisonPillReturnsNil(t *testing.T) {
	ctx := context.Background()
	processor := NewEnrichmentProcessor(nil)

	// 1. Unparseable JSON:
	garbageMsg := kafka.Message{
		Topic:     TopicTxInitiated,
		Partition: 1,
		Offset:    99,
		Value:     []byte("NOT VALID JSON {{"),
	}

	enriched, err := processor.ProcessMessage(ctx, garbageMsg)
	if err != nil {
		t.Errorf("expected nil error on poison pill to allow offset commit, got: %v", err)
	}
	if enriched != nil {
		t.Errorf("expected nil enriched event on poison pill, got %+v", enriched)
	}

	// 2. Semantic violation (negative amount):
	badEvt := TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		TransactionID: "tx-negative",
		PayerID:       "payer-1",
		PayeeID:       "payee-1",
		AmountCents:   -1000,
	}
	badPayload, _ := json.Marshal(badEvt)
	badMsg := kafka.Message{
		Topic: TopicTxInitiated,
		Value: badPayload,
	}

	enriched2, err := processor.ProcessMessage(ctx, badMsg)
	if err != nil {
		t.Errorf("expected nil error on semantic violation, got: %v", err)
	}
	if enriched2 != nil {
		t.Errorf("expected nil enriched event on invalid invariants, got %+v", enriched2)
	}

	telemetry := processor.Telemetry()
	if telemetry.TotalDLQ != 2 {
		t.Errorf("expected TotalDLQ=2, got %d", telemetry.TotalDLQ)
	}
}
