// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Streaming Core (Phase 2, Day 25: Feature Enrichment)
// FILE: services/gateway/internal/streaming/events_enriched.go
// PURPOSE: Canonical Enriched Transaction Event & Feature Vector Schema Contracts
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & FEATURE STORE THEORY FOR BEGINNERS:
//
// 1. WHAT IS A FEATURE STORE?
//    In production Machine Learning systems (e.g. Feast, Hopsworks, Tecton), a
//    "Feature Store" is a centralized data layer that manages the lifecycle of
//    ML signals. It bridges two fundamentally different workloads:
//      - Offline Store (Data Lake / Warehouse): For historical batch training and
//        point-in-time time-travel joins without target leakage.
//      - Online Store (Ultra-Low Latency Key-Value Cache): For real-time sub-millisecond
//        feature retrieval during live payment authorization.
//
// 2. SEPARATING "COMPUTE A SIGNAL" FROM "USE A SIGNAL":
//    In naive architectures, the Fraud ML service directly queries PostgreSQL to
//    compute counts and sums on the fly (e.g., `SELECT count(*) FROM transactions
//    WHERE payer_id = $1 AND created_at > NOW() - INTERVAL '5 minutes'`).
//    Problems:
//      - Slow SQL queries add 50ms - 200ms latency to every payment.
//      - High traffic locks the database and exhausts connection pools.
//      - "Training-Serving Skew": The SQL logic in production often drifts from
//        the Python pandas code used by data scientists during model training.
//
// 3. THE NOVARIS STREAMING ENRICHMENT PATTERN (DAY 25):
//    - Background aggregators (like our Day 20 Redis Sliding-Window Velocity Tracker)
//      continually maintain pre-computed signals in Redis.
//    - The Feature Enrichment Service intercepts raw `tx.initiated` events, performs
//      an ultra-fast multi-key pipeline read from Redis (< 1ms), attaches the structured
//      `FeatureVector`, and emits `novaris.tx.enriched`.
//    - The downstream Fraud AI Engine (XGBoost / ONNX) consumes `novaris.tx.enriched`
//      and performs sub-12ms vector scoring without touching any database or cache!
// ==============================================================================

package streaming

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	// EventTypeTxEnriched is emitted by the Feature Enrichment Service after augmenting
	// raw transaction events with real-time Redis-derived behavioral feature vectors:
	EventTypeTxEnriched = "novaris.tx.enriched"

	// FeatureStoreVersion1 identifies the initial canonical Feast-compatible feature contract:
	FeatureStoreVersion1 = "feast-novaris-v1.0"
)

var (
	// ErrMissingFeatures is returned when an enriched event lacks a feature vector payload:
	ErrMissingFeatures = errors.New("streaming: feature vector payload cannot be empty")
)

// ==============================================================================
// FEATURE VECTOR CONTRACT (Feast-Compatible Online Feature Set)
// ==============================================================================

// FeatureVector represents the standardized feature payload attached to each transaction
// event before it reaches the downstream Fraud AI Engine.
// All signals are computed beforehand or cached in Redis, enabling zero-database-query inference.
type FeatureVector struct {
	// --- Payer Real-Time Velocity Signals (from Day 20 Redis Sliding Window) ---
	// PayerTxCount5m is the number of transactions initiated by this payer in the last 5 minutes:
	PayerTxCount5m int64 `json:"payer_tx_count_5m"`

	// PayerVolumeCents5m is the cumulative amount spent by this payer in the last 5 minutes:
	PayerVolumeCents5m int64 `json:"payer_volume_cents_5m"`

	// PayerVelocitySpike indicates whether rapid-fire velocity exceeded safe risk thresholds:
	PayerVelocitySpike bool `json:"payer_velocity_spike"`

	// --- Historical Behavioral Baselines (Feast Online Entity Aggregates) ---
	// PayerAvgAmount24hCents is the rolling 24-hour mean transaction size:
	PayerAvgAmount24hCents int64 `json:"payer_avg_amount_24h_cents"`

	// PayerAmountToAvgRatio is current_amount / 24h_avg. Ratios > 5.0 signal extreme deviation:
	PayerAmountToAvgRatio float64 `json:"payer_amount_to_avg_ratio"`

	// PayerDistinctPayees1h is the count of distinct recipients targeted in the last 60 minutes:
	PayerDistinctPayees1h int64 `json:"payer_distinct_payees_1h"`

	// --- Device & Geolocation Identity Signals ---
	// DeviceTrustScore ranges from 0.0 (high risk / emulator) to 1.0 (verified trusted hardware):
	DeviceTrustScore float64 `json:"device_trust_score"`

	// DeviceMatch is true if the current request device matches the account's historical profile:
	DeviceMatch bool `json:"device_match"`

	// GeoHopRisk is true if consecutive transactions occurred faster than physical travel speeds:
	GeoHopRisk bool `json:"geo_hop_risk"`

	// IPDistanceKM is the estimated geographic distance (km) from the previous authenticated login:
	IPDistanceKM float64 `json:"ip_distance_km"`

	// --- Account Profile Baselines ---
	// AccountAgeDays is the number of days since account registration:
	AccountAgeDays int64 `json:"account_age_days"`

	// KYCTier represents the identity verification grade (1 = unverified, 2 = basic, 3 = full passport/SSN):
	KYCTier int `json:"kyc_tier"`

	// --- Operational & Enrichment Metadata ---
	// FeaturesAttachedCount tracks the total count of non-default features populated:
	FeaturesAttachedCount int `json:"features_attached_count"`

	// FeatureStoreVersion identifies the Feast feature view schema version:
	FeatureStoreVersion string `json:"feature_store_version"`

	// RetrievalLatencyUS records the Redis pipeline lookup latency in microseconds:
	RetrievalLatencyUS int64 `json:"retrieval_latency_us"`

	// FallbackUsed is true if Redis timed out or was degraded, falling back to safe zero defaults:
	FallbackUsed bool `json:"fallback_used"`

	// EnrichedAt is the UTC timestamp when the enrichment service attached these features:
	EnrichedAt time.Time `json:"enriched_at"`
}

// ==============================================================================
// CANONICAL ENRICHED TRANSACTION EVENT
// ==============================================================================

// EnrichedTransactionEvent represents a transaction that has been augmented with real-time
// behavioral and identity features. This event is consumed by the Fraud ML Engine (XGBoost/ONNX),
// the Real-Time Rule Engine, and the Event Stream Analytics pipeline.
type EnrichedTransactionEvent struct {
	// EventID is a globally unique UUIDv4 identifying this enriched message envelope:
	EventID string `json:"event_id"`

	// EventType identifies the canonical domain classification ("novaris.tx.enriched"):
	EventType string `json:"event_type"`

	// Version identifies the schema contract version ("1.0"):
	Version string `json:"version"`

	// TransactionID is the canonical UUID of the underlying payment transaction:
	TransactionID string `json:"transaction_id"`

	// PayerID is the sender account UUID, serving as the Kafka Partition Key for FIFO ordering:
	PayerID string `json:"payer_id"`

	// PayeeID is the recipient account UUID:
	PayeeID string `json:"payee_id"`

	// AmountCents represents the transfer magnitude in integer cents ($150.00 = 15000):
	AmountCents int64 `json:"amount_cents"`

	// Currency is the standard ISO 4217 currency code (e.g. "USD"):
	Currency string `json:"currency"`

	// MerchantID is the authenticated tenant:
	MerchantID string `json:"merchant_id"`

	// DeviceID is the client hardware fingerprint hash:
	DeviceID string `json:"device_id,omitempty"`

	// IPAddress is the remote network address of the payment client:
	IPAddress string `json:"ip_address,omitempty"`

	// OriginalTimestamp is the exact time the payment was initially accepted at the gateway:
	OriginalTimestamp time.Time `json:"original_timestamp"`

	// AccountSeq preserves the monotonically increasing per-account sequence number from tx.initiated:
	AccountSeq int64 `json:"account_seq,omitempty"`

	// Features contains the Feast-style online behavioral signals extracted from Redis:
	Features FeatureVector `json:"features"`

	// EnrichmentDurationUS is the total time spent in the enrichment pipeline (in microseconds):
	EnrichmentDurationUS int64 `json:"enrichment_duration_us"`
}

// Validate inspects the enriched event to guarantee all invariants are satisfied
// before downstream publication onto `novaris.tx.enriched`.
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

	// Auto-populate default envelope metadata if missing:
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

// ToJSON marshals the enriched event into a byte slice.
func (e *EnrichedTransactionEvent) ToJSON() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(e)
}
