// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2 / PHASE 4 BRIDGE: Kafka Fraud Decision Topics & Scored Event Schema
// FILE: services/gateway/internal/streaming/events_fraud.go
// PURPOSE: Canonical Contracts for `novaris.tx.fraud_cleared`, `novaris.tx.fraud_reviews`,
//          and `novaris.tx.declined` Emitted After Live ONNX + TreeSHAP ML Scoring (Day 52)
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW ("WHY THREE SEPARATE OUTPUT TOPICS?"):
//
// After `KafkaFraudPipeline` consumes an `EnrichedTransactionEvent` from `novaris.tx.enriched`
// and obtains a real ONNX risk score (0.00% – 100.00%) + TreeSHAP explanation factors
// from Python `services/fraud-ml`, downstream microservices do NOT want to parse every score:
//   1. `novaris.tx.fraud_cleared`  (risk < 70)     -> Settlement service writes Double-Entry Ledger immediately!
//   2. `novaris.tx.fraud_reviews`  (70 <= risk < 90 or high-value degraded fallback) -> Compliance Analyst queue (`fraud_reviews` SQL table)!
//   3. `novaris.tx.declined`       (risk >= 90)    -> Gateway Rejection Webhook + Security Audit without touching balances!
// Splitting verdicts onto topic-per-decision lets Settlement, Compliance UI, and Rejection
// workers scale independently with ZERO cross-filtering overhead!
// ==============================================================================

package streaming

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

const (
	// EventTypeTxFraudCleared is emitted on `novaris.tx.fraud_cleared` when risk < 70.
	EventTypeTxFraudCleared = "novaris.tx.fraud_cleared"

	// EventTypeTxFraudReview is emitted on `novaris.tx.fraud_reviews` when 70 <= risk < 90 or fallback holds.
	EventTypeTxFraudReview = "novaris.tx.fraud_reviews"

	// EventTypeTxDeclined is emitted on `novaris.tx.declined` when risk >= 90.
	EventTypeTxDeclined = "novaris.tx.declined"

	// FraudConsumerGroupID is the canonical Kafka consumer group reading `novaris.tx.enriched`.
	FraudConsumerGroupID = "novaris-fraud-scoring-workers"
)

var (
	// ErrInvalidFraudDecision indicates an unsupported decision outside CLEARED/REVIEW/DECLINED.
	ErrInvalidFraudDecision = errors.New("streaming: unsupported fraud decision verdict")
)

// FraudScoredEvent represents the immutable ML scoring verdict emitted to downstream Kafka topics.
type FraudScoredEvent struct {
	EventID             string                   `json:"event_id"`
	EventType           string                   `json:"event_type"`
	Version             string                   `json:"version"`
	TransactionID       string                   `json:"transaction_id"`
	PayerID             string                   `json:"payer_id"`
	PayeeID             string                   `json:"payee_id"`
	AmountCents         int64                    `json:"amount_cents"`
	Currency            string                   `json:"currency"`
	MerchantID          string                   `json:"merchant_id"`
	AccountSeq          int64                    `json:"account_seq,omitempty"`
	RiskScore           float64                  `json:"risk_score"`
	Decision            resilience.FraudDecision `json:"decision"`
	TargetTopic         string                   `json:"target_topic"`
	Source              string                   `json:"source"`
	ModelVersion        string                   `json:"model_version,omitempty"`
	FallbackUsed        bool                     `json:"fallback_used"`
	BreakerState        resilience.State         `json:"breaker_state"`
	InferenceMs         float64                  `json:"inference_ms"`
	ExplanationMs       float64                  `json:"explanation_ms"`
	PipelineE2EMs       float64                  `json:"pipeline_e2e_ms"`
	ShapBaseValue       float64                  `json:"shap_base_value,omitempty"`
	ExplanationSummary  string                   `json:"explanation_summary,omitempty"`
	ExplanationFactors  []resilience.ShapFactor  `json:"explanation_factors,omitempty"`
	FeatureStoreVersion string                   `json:"feature_store_version,omitempty"`
	Timestamp           time.Time                `json:"timestamp"`
}

// RouteDecisionTopic resolves a `FraudDecision` to its exact canonical Kafka topic & event type.
func RouteDecisionTopic(decision resilience.FraudDecision) (topic string, eventType string, err error) {
	switch decision {
	case resilience.DecisionCleared:
		return TopicTxFraudCleared, EventTypeTxFraudCleared, nil
	case resilience.DecisionReview:
		return TopicTxFraudReviews, EventTypeTxFraudReview, nil
	case resilience.DecisionDeclined:
		return TopicTxDeclined, EventTypeTxDeclined, nil
	default:
		return "", "", fmt.Errorf("%w: %q", ErrInvalidFraudDecision, decision)
	}
}

// NewFraudScoredEvent assembles a validated downstream Kafka event from an enriched input + ML verdict.
func NewFraudScoredEvent(
	in EnrichedTransactionEvent,
	verdict resilience.FraudScoreResponse,
	e2eMs float64,
) (*FraudScoredEvent, error) {
	topic, eventType, err := RouteDecisionTopic(verdict.Decision)
	if err != nil {
		return nil, err
	}

	evt := &FraudScoredEvent{
		EventID:             uuid.New().String(),
		EventType:           eventType,
		Version:             EventSchemaVersion1,
		TransactionID:       in.TransactionID,
		PayerID:             in.PayerID,
		PayeeID:             in.PayeeID,
		AmountCents:         in.AmountCents,
		Currency:            in.Currency,
		MerchantID:          in.MerchantID,
		AccountSeq:          in.AccountSeq,
		RiskScore:           verdict.RiskScore,
		Decision:            verdict.Decision,
		TargetTopic:         topic,
		Source:              verdict.Source,
		ModelVersion:        verdict.ModelVersion,
		FallbackUsed:        verdict.FallbackUsed,
		BreakerState:        verdict.BreakerState,
		InferenceMs:         verdict.InferenceMs,
		ExplanationMs:       verdict.ExplanationMs,
		PipelineE2EMs:       math.Round(e2eMs*10000) / 10000,
		ShapBaseValue:       verdict.ShapBaseValue,
		ExplanationSummary:  verdict.ExplanationSummary,
		ExplanationFactors:  verdict.ExplanationFactors,
		FeatureStoreVersion: in.Features.FeatureStoreVersion,
		Timestamp:           time.Now().UTC(),
	}
	if err := evt.Validate(); err != nil {
		return nil, err
	}
	return evt, nil
}

// Validate guarantees canonical Kafka decision contracts hold before producer serialization.
func (e *FraudScoredEvent) Validate() error {
	if e == nil {
		return ErrNilEvent
	}
	if strings.TrimSpace(e.TransactionID) == "" {
		return ErrMissingTxID
	}
	if strings.TrimSpace(e.PayerID) == "" {
		return ErrMissingPayerID
	}
	if e.AmountCents <= 0 {
		return ErrInvalidAmount
	}
	if math.IsNaN(e.RiskScore) || math.IsInf(e.RiskScore, 0) || e.RiskScore < 0 || e.RiskScore > 100 {
		return fmt.Errorf("streaming: invalid fraud risk_score %v (must be finite in [0,100])", e.RiskScore)
	}
	expectedTopic, expectedType, err := RouteDecisionTopic(e.Decision)
	if err != nil {
		return err
	}
	if e.TargetTopic == "" {
		e.TargetTopic = expectedTopic
	}
	if e.EventType == "" {
		e.EventType = expectedType
	}
	if e.EventID == "" {
		e.EventID = uuid.New().String()
	}
	if e.Version == "" {
		e.Version = EventSchemaVersion1
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	return nil
}

// ToJSON validates and serializes the scored fraud verdict to canonical JSON bytes.
func (e *FraudScoredEvent) ToJSON() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(e)
}

// ParseFraudScoredEvent unmarshals and validates a downstream fraud verdict record.
func ParseFraudScoredEvent(raw []byte) (*FraudScoredEvent, error) {
	var evt FraudScoredEvent
	if err := json.Unmarshal(raw, &evt); err != nil {
		return nil, fmt.Errorf("streaming: invalid FraudScoredEvent JSON: %w", err)
	}
	if err := evt.Validate(); err != nil {
		return nil, err
	}
	return &evt, nil
}

// BuildFraudScoreRequest projects a Day 25 Kafka `EnrichedTransactionEvent` into
// Day 48/50/51 Python `POST /v1/score` request shape with zero hot-path DB lookups.
func BuildFraudScoreRequest(in EnrichedTransactionEvent) resilience.FraudScoreRequest {
	velocity1H := in.Features.PayerTxCount5m
	// Incorporate distinct payees over 1h so high fan-out bursts remain visible downstream.
	if fanOut := in.Features.PayerDistinctPayees1h * 2; fanOut > velocity1H {
		velocity1H = fanOut
	}
	if velocity1H < 1 {
		velocity1H = 1
	}

	deviceTrust := "trusted"
	switch {
	case in.Features.DeviceTrustScore < 0.35:
		deviceTrust = "untrusted"
	case in.Features.DeviceTrustScore < 0.70 || !in.Features.DeviceMatch:
		deviceTrust = "unknown"
	}

	req := resilience.FraudScoreRequest{
		TransactionID: in.TransactionID,
		AccountID:     in.PayerID,
		AmountCents:   in.AmountCents,
		Velocity5M:    in.Features.PayerTxCount5m,
		Velocity1H:    velocity1H,
		DeviceTrust:   deviceTrust,
	}

	// Derive elapsed clock seconds from `Features.EnrichedAt` when available so
	// Python's cyclical Hour_sin / Hour_cos / is_night_tx transforms see exact time-of-day.
	if !in.Features.EnrichedAt.IsZero() {
		utc := in.Features.EnrichedAt.UTC()
		sec := float64(utc.Hour()*3600 + utc.Minute()*60 + utc.Second())
		req.TimeSeconds = &sec
	}

	// Map Day 25 impossible-travel geo-hop signals (`GeoHopRisk == true` or IP distance >= 1000km)
	// to high-distance spatial coordinates when explicit lat/lon aren't carried directly.
	if in.Features.GeoHopRisk || in.Features.IPDistanceKM >= 1000.0 {
		lat := 35.6762 // High-distance cross-continental probe coordinate (e.g. Tokyo hop)
		lon := 139.6503
		req.IPLatitude = &lat
		req.IPLongitude = &lon
	} else if in.Features.IPDistanceKM > 0 {
		lat := 40.7128 // Domestic baseline coordinate
		lon := -74.0060
		req.IPLatitude = &lat
		req.IPLongitude = &lon
	}

	return req
}
