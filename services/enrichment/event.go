// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 3: STREAMING CORE (Phase 2, Day 25: Canonical Enrichment Event Model)
// FILE: services/enrichment/event.go
// PURPOSE: Event Contracts & Feature Vector Schema for Feature Enrichment Daemon
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & EVENT CONTRACT DISCIPLINE FOR BEGINNERS:
//
// 1. WHAT IS AN EVENT SCHEMA CONTRACT?
//    In microservice ecosystems, independent services (Gateway, Settlement, Enrichment, Fraud)
//    do NOT share database tables or memory. Instead, they communicate exclusively via
//    immutable event contracts across Apache Kafka.
//    The Gateway emits `novaris.tx.initiated`, this service consumes it, enriches it with
//    Redis behavioral signals, and emits `novaris.tx.enriched`.
//
// 2. THE FEATURE STORE SEPARATION PRINCIPLE:
//    - Raw Event: Contains transaction facts (who, to whom, how much, when).
//    - Feature Vector: Contains pre-computed behavioral context (velocity counts, rolling
//      volumes, 24h averages, device trust scores).
//    - Enriched Event: The fusion of raw transaction facts + model-ready feature vector.
// ==============================================================================

package main

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Standard topic and event identifiers:
const (
	TopicTxInitiated     = "novaris.tx.initiated"
	TopicTxEnriched      = "novaris.tx.enriched"
	TopicTxDLQ           = "novaris.tx.dlq"
	EventTypeTxInitiated = "novaris.tx.initiated"
	EventTypeTxEnriched  = "novaris.tx.enriched"
	EventSchemaVersion1  = "1.0"
	FeatureStoreVersion1 = "feast-novaris-v1.0"
)

// Sentinel validation errors:
var (
	ErrNilEvent       = errors.New("enrichment: event cannot be nil")
	ErrMissingTxID    = errors.New("enrichment: transaction_id is required")
	ErrMissingPayerID = errors.New("enrichment: payer_id is required")
	ErrMissingPayeeID = errors.New("enrichment: payee_id is required")
	ErrInvalidAmount  = errors.New("enrichment: amount_cents must be strictly positive")
)

// TransactionInitiatedEvent models the raw payment event consumed from `novaris.tx.initiated`.
type TransactionInitiatedEvent struct {
	EventID        string            `json:"event_id"`
	EventType      string            `json:"event_type"`
	Version        string            `json:"version"`
	TransactionID  string            `json:"transaction_id"`
	PayerID        string            `json:"payer_id"`
	PayeeID        string            `json:"payee_id"`
	AmountCents    int64             `json:"amount_cents"`
	Currency       string            `json:"currency"`
	MerchantID     string            `json:"merchant_id"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Timestamp      time.Time         `json:"timestamp"`
	Status         string            `json:"status"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

// Validate ensures all mandatory financial invariants are satisfied.
func (e *TransactionInitiatedEvent) Validate() error {
	if e == nil {
		return ErrNilEvent
	}
	if e.TransactionID == "" {
		return ErrMissingTxID
	}
	if e.PayerID == "" {
		return ErrMissingPayerID
	}
	if e.PayeeID == "" {
		return ErrMissingPayeeID
	}
	if e.AmountCents <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

// FeatureVector represents the Feast-style online behavioral signals attached to each transaction.
type FeatureVector struct {
	PayerTxCount5m         int64     `json:"payer_tx_count_5m"`
	PayerVolumeCents5m     int64     `json:"payer_volume_cents_5m"`
	PayerVelocitySpike     bool      `json:"payer_velocity_spike"`
	PayerAvgAmount24hCents int64     `json:"payer_avg_amount_24h_cents"`
	PayerAmountToAvgRatio  float64   `json:"payer_amount_to_avg_ratio"`
	PayerDistinctPayees1h  int64     `json:"payer_distinct_payees_1h"`
	DeviceTrustScore       float64   `json:"device_trust_score"`
	DeviceMatch            bool      `json:"device_match"`
	GeoHopRisk             bool      `json:"geo_hop_risk"`
	IPDistanceKM           float64   `json:"ip_distance_km"`
	AccountAgeDays         int64     `json:"account_age_days"`
	KYCTier                int       `json:"kyc_tier"`
	FeaturesAttachedCount  int       `json:"features_attached_count"`
	FeatureStoreVersion    string    `json:"feature_store_version"`
	RetrievalLatencyUS     int64     `json:"retrieval_latency_us"`
	FallbackUsed           bool      `json:"fallback_used"`
	EnrichedAt             time.Time `json:"enriched_at"`
}

// EnrichedTransactionEvent models the augmented payment event published to `novaris.tx.enriched`.
type EnrichedTransactionEvent struct {
	EventID              string        `json:"event_id"`
	EventType            string        `json:"event_type"`
	Version              string        `json:"version"`
	TransactionID        string        `json:"transaction_id"`
	PayerID              string        `json:"payer_id"`
	PayeeID              string        `json:"payee_id"`
	AmountCents          int64         `json:"amount_cents"`
	Currency             string        `json:"currency"`
	MerchantID           string        `json:"merchant_id"`
	DeviceID             string        `json:"device_id,omitempty"`
	IPAddress            string        `json:"ip_address,omitempty"`
	OriginalTimestamp    time.Time     `json:"original_timestamp"`
	Features             FeatureVector `json:"features"`
	EnrichmentDurationUS int64         `json:"enrichment_duration_us"`
}

// Validate asserts that the enriched event conforms to schema requirements.
func (e *EnrichedTransactionEvent) Validate() error {
	if e == nil {
		return ErrNilEvent
	}
	if e.TransactionID == "" {
		return ErrMissingTxID
	}
	if e.PayerID == "" {
		return ErrMissingPayerID
	}
	if e.PayeeID == "" {
		return ErrMissingPayeeID
	}
	if e.AmountCents <= 0 {
		return ErrInvalidAmount
	}
	if e.EventID == "" {
		e.EventID = uuid.New().String()
	}
	if e.EventType == "" {
		e.EventType = EventTypeTxEnriched
	}
	if e.Version == "" {
		e.Version = EventSchemaVersion1
	}
	if e.Currency == "" {
		e.Currency = "USD"
	}
	if e.Features.FeatureStoreVersion == "" {
		e.Features.FeatureStoreVersion = FeatureStoreVersion1
	}
	if e.Features.EnrichedAt.IsZero() {
		e.Features.EnrichedAt = time.Now().UTC()
	}
	return nil
}

// ToJSON marshals the enriched event into JSON bytes.
func (e *EnrichedTransactionEvent) ToJSON() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(e)
}
