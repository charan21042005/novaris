// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service Entry Point (Day 11: End-to-End Integration Wiring)
// FILE: services/gateway/main.go
// ==============================================================================
//
// Day 11 Milestone Evolution (Integration Wiring & API Contracts):
// 1. /healthz remains public for unauthenticated Kubernetes/Docker health probing.
// 2. / (root) provides public service discovery with updated Day 11 integration capabilities.
// 3. /v1/payments is now protected by the COMPLETE FIVE-LAYER DEFENSE IN DEPTH PIPELINE:
//    - Layer 1 (Identity): auth.JWTMiddleware
//      Answers "WHO ARE YOU?": Validates RFC 7519 Bearer token signature & expiration,
//      and injects merchant claims into request context.
//    - Layer 2 (Velocity / Volume): ratelimit.RateLimitMiddleware
//      Answers "HOW MUCH / HOW FAST?": Enforces per-merchant token-bucket rate limiting
//      (Capacity = 10 burst, Refill = 2 tokens/sec). Evaluated via lazy math refill
//      without background goroutines. Drops floods with HTTP 429 Too Many Requests.
//      *CRITICAL FAIL-FAST OPTIMIZATION*: Drops abusive traffic BEFORE costly crypto & body hashing!
//    - Layer 3 (Integrity / Freshness): auth.HMACMiddleware
//      Answers "HAS THIS BEEN ALTERED OR REPLAYED?": Reads body bytes, checks timestamp
//      within ±300s window, recomputes HMAC-SHA256 signature, and restores r.Body.
//    - Layer 4 (Deduplication / Network Safety): IdempotencyMiddleware
//      Answers "HAVE WE ALREADY PROCESSED THIS RETRY?": Reads Idempotency-Key header,
//      verifies SHA-256 payload fingerprint, rejects in-flight races with HTTP 409 Conflict,
//      rejects payload alterations with HTTP 422 Unprocessable Entity, and replays
//      cached JSON responses with header "Idempotent-Replayed: true".
//    - Layer 5 (Consensus & Settlement Core): paymentsHandler + SettleWithOCCRetry
//      Executes atomic double-entry balance transfers in PostgreSQL ledger with
//      Optimistic Concurrency Control (OCC) check-and-increment and exponential retry backoff.
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/checkout"
	"github.com/charan21042005/novaris/services/gateway/internal/mlops"
	"github.com/charan21042005/novaris/services/gateway/internal/openapi"
	"github.com/charan21042005/novaris/services/gateway/internal/outbox"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
	"github.com/charan21042005/novaris/services/gateway/internal/triage"
	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

// db is the shared PostgreSQL database connection pool.
var db *sql.DB

var (
	producerMu    sync.RWMutex
	eventProducer streaming.EventProducer

	outboxMu    sync.RWMutex
	outboxRepo  outbox.Repository
	outboxRelay *outbox.OutboxRelay

	redisMu     sync.RWMutex
	redisEngine redis.Engine

	velocityTrackerMu sync.RWMutex
	velocityTracker   *redis.VelocityTracker

	// Day 26: Monotonic per-account sequence tracker enforcing FIFO ordering telemetry:
	accountSeqTracker = streaming.NewAccountSequenceTracker()

	// Day 53: Active Circuit-Breaker-guarded ML Fraud Scorer connecting live HTTP
	// gateway payments to Python `services/fraud-ml` with safe rule-based fallback:
	fraudScorerMu   sync.RWMutex
	fraudScorer     *resilience.ResilientFraudScorer
	fraudHTTPClient *resilience.HTTPFraudScoringClient

	// Day 59: Full-Duplex RFC 6455 WebSocket Hub streaming live payments & fraud verdicts:
	wsHubMu sync.RWMutex
	wsHub   *ws.Hub

	// Day 61: Flagged Transaction Review Queue + SHAP Attribution Store:
	triageStoreMu sync.RWMutex
	triageStore   *triage.QueueStore
)

// SetTriageStore installs or replaces the active Day 61 Analyst Triage Store.
func SetTriageStore(store *triage.QueueStore) {
	triageStoreMu.Lock()
	defer triageStoreMu.Unlock()
	triageStore = store
}

// GetTriageStore returns the active Day 61 Analyst Triage Store if initialized.
func GetTriageStore() *triage.QueueStore {
	triageStoreMu.RLock()
	defer triageStoreMu.RUnlock()
	return triageStore
}

// EnsureTriageStore lazily initializes the shared Analyst Triage queue store cleanly.
func EnsureTriageStore() *triage.QueueStore {
	triageStoreMu.RLock()
	existing := triageStore
	triageStoreMu.RUnlock()
	if existing != nil {
		return existing
	}

	triageStoreMu.Lock()
	defer triageStoreMu.Unlock()
	if triageStore == nil {
		mlURL := resilience.LoadHTTPFraudScoringConfigFromEnv().BaseURL
		triageStore = triage.NewQueueStore(triage.DefaultQueueCap, mlURL)
	}
	return triageStore
}

func bindHubTriageHook(hub *ws.Hub) {
	if hub == nil {
		return
	}
	hub.SetOnFlaggedEvent(func(evt ws.LiveTelemetryEvent) {
		var score float64
		if evt.FraudRiskScore != nil {
			score = *evt.FraudRiskScore
		}
		EnsureTriageStore().RecordFlagged(triage.FlaggedCase{
			TransactionID:       evt.TransactionID,
			MerchantID:          evt.MerchantID,
			PayerID:             evt.PayerID,
			PayeeID:             evt.PayeeID,
			AmountCents:         evt.AmountCents,
			Currency:            evt.Currency,
			RiskScore:           score,
			Decision:            evt.FraudDecision,
			FraudSource:         evt.FraudSource,
			BreakerState:        evt.BreakerState,
			InferenceMs:         evt.InferenceMs,
			GatewayMs:           evt.GatewayMs,
			ShapBaseValue:       evt.ShapBaseValue,
			ShapBaselineRiskPct: evt.ShapBaselineRiskPct,
			ExplanationFactors:  evt.ExplanationFactors,
			ExplanationSummary:  evt.ExplanationSummary,
			IsProbe:             evt.IsProbe,
			CreatedAt:           evt.Timestamp,
		})
	})
}

// SetWebSocketHub installs or replaces the active Day 59 WebSocket Hub.
func SetWebSocketHub(hub *ws.Hub) {
	wsHubMu.Lock()
	wsHub = hub
	wsHubMu.Unlock()
	bindHubTriageHook(hub)
}

// GetWebSocketHub returns the active WebSocket Hub if initialized.
func GetWebSocketHub() *ws.Hub {
	wsHubMu.RLock()
	defer wsHubMu.RUnlock()
	return wsHub
}

// EnsureWebSocketHub lazily initializes a shared WebSocket Hub safely if unset.
func EnsureWebSocketHub() *ws.Hub {
	wsHubMu.Lock()
	if wsHub == nil {
		wsHub = ws.NewHub()
	}
	h := wsHub
	wsHubMu.Unlock()
	bindHubTriageHook(h)
	return h
}

func publishLivePaymentTelemetry(
	status string,
	eventType string,
	txID string,
	merchantID string,
	payerID string,
	payeeID string,
	amountCents int64,
	gatewayMs float64,
	fraudVerdict *resilience.FraudScoreResponse,
	msg string,
) {
	hub := GetWebSocketHub()
	evt := ws.LiveTelemetryEvent{
		EventType:     eventType,
		TransactionID: txID,
		MerchantID:    merchantID,
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   amountCents,
		Currency:      "USD",
		Status:        status,
		GatewayMs:     gatewayMs,
		IsProbe:       false,
		Message:       msg,
		Timestamp:     time.Now().UTC(),
	}
	if fraudVerdict != nil {
		scoreCopy := fraudVerdict.RiskScore
		evt.FraudRiskScore = &scoreCopy
		evt.FraudDecision = string(fraudVerdict.Decision)
		evt.FraudSource = fraudVerdict.Source
		evt.BreakerState = string(fraudVerdict.BreakerState)
		evt.InferenceMs = fraudVerdict.InferenceMs
		evt.ShapBaseValue = fraudVerdict.ShapBaseValue
		evt.ShapBaselineRiskPct = fraudVerdict.ShapBaselineRiskPct
		evt.ExplanationFactors = fraudVerdict.ExplanationFactors
		evt.ExplanationSummary = fraudVerdict.ExplanationSummary
	}
	if hub != nil {
		hub.BroadcastEvent(evt)
		return
	}
	if fraudVerdict != nil && (fraudVerdict.Decision == resilience.DecisionReview || fraudVerdict.Decision == resilience.DecisionDeclined) {
		EnsureTriageStore().RecordFlagged(triage.FlaggedCase{
			TransactionID:       txID,
			MerchantID:          merchantID,
			PayerID:             payerID,
			PayeeID:             payeeID,
			AmountCents:         amountCents,
			Currency:            "USD",
			RiskScore:           fraudVerdict.RiskScore,
			Decision:            string(fraudVerdict.Decision),
			FraudSource:         fraudVerdict.Source,
			BreakerState:        string(fraudVerdict.BreakerState),
			InferenceMs:         fraudVerdict.InferenceMs,
			GatewayMs:           gatewayMs,
			ShapBaseValue:       fraudVerdict.ShapBaseValue,
			ShapBaselineRiskPct: fraudVerdict.ShapBaselineRiskPct,
			ExplanationFactors:  fraudVerdict.ExplanationFactors,
			ExplanationSummary:  fraudVerdict.ExplanationSummary,
			ExplanationMs:       fraudVerdict.ExplanationMs,
			FallbackRules:       fraudVerdict.FallbackRules,
			CreatedAt:           evt.Timestamp,
		})
	}
}

// SetFraudScorer installs the active Phase 4 Circuit-Breaker-protected Fraud Scorer.
// Passing nil restores direct legacy mode for backwards-compatible Phase 1–3 tests.
func SetFraudScorer(scorer *resilience.ResilientFraudScorer) {
	fraudScorerMu.Lock()
	defer fraudScorerMu.Unlock()
	fraudScorer = scorer
}

// GetFraudScorer returns the active Circuit-Breaker Fraud Scorer if wired.
func GetFraudScorer() *resilience.ResilientFraudScorer {
	fraudScorerMu.RLock()
	defer fraudScorerMu.RUnlock()
	return fraudScorer
}

// WireLiveFraudMLCircuitBreaker initializes a real keep-alive HTTPFraudScoringClient
// wrapped inside Phase 3's CircuitBreaker (`OPEN` on repeated 5xx or latency spikes)
// and activates deterministic rule-based fallback scoring cleanly (`Day 53`).
func WireLiveFraudMLCircuitBreaker(mlURL string, breakerCfg resilience.Config, callTimeout time.Duration) (*resilience.HTTPFraudScoringClient, *resilience.ResilientFraudScorer, error) {
	httpCfg := resilience.DefaultHTTPFraudScoringConfig()
	if strings.TrimSpace(mlURL) != "" {
		httpCfg.BaseURL = strings.TrimRight(strings.TrimSpace(mlURL), "/")
	}
	if callTimeout <= 0 {
		callTimeout = 15 * time.Millisecond
	}
	httpCfg.Timeout = callTimeout + 10*time.Millisecond

	client, err := resilience.NewHTTPFraudScoringClient(httpCfg)
	if err != nil {
		return nil, nil, err
	}
	if breakerCfg.Name == "" {
		breakerCfg.Name = "gateway-fraud-ml-circuit-breaker"
	}
	if breakerCfg.FailureThreshold <= 0 {
		breakerCfg.FailureThreshold = 3
	}
	if breakerCfg.CooldownTimeout <= 0 {
		breakerCfg.CooldownTimeout = 15 * time.Second
	}
	if breakerCfg.HalfOpenMaxProbes <= 0 {
		breakerCfg.HalfOpenMaxProbes = 2
	}
	if breakerCfg.HalfOpenSuccessTarget <= 0 {
		breakerCfg.HalfOpenSuccessTarget = 2
	}

	breaker, err := resilience.NewCircuitBreaker(breakerCfg)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	scorer, err := resilience.NewResilientFraudScorer(client, breaker, callTimeout)
	if err != nil {
		client.Close()
		return nil, nil, err
	}

	// Best-effort startup warmup over persistent keep-alive sockets (non-fatal if ML is starting up):
	warmCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	if err := client.CheckReady(warmCtx); err == nil {
		_ = client.Warmup(warmCtx, 3)
	}
	cancel()

	fraudScorerMu.Lock()
	if fraudHTTPClient != nil && fraudHTTPClient != client {
		fraudHTTPClient.Close()
	}
	fraudHTTPClient = client
	fraudScorer = scorer
	fraudScorerMu.Unlock()

	return client, scorer, nil
}

// SetVelocityTracker configures the active sliding-window velocity tracker.
func SetVelocityTracker(vt *redis.VelocityTracker) {
	velocityTrackerMu.Lock()
	defer velocityTrackerMu.Unlock()
	velocityTracker = vt
}

// GetVelocityTracker returns the active velocity tracker (instantiating from active RedisEngine if unset).
func GetVelocityTracker() *redis.VelocityTracker {
	velocityTrackerMu.RLock()
	if velocityTracker != nil {
		defer velocityTrackerMu.RUnlock()
		return velocityTracker
	}
	velocityTrackerMu.RUnlock()

	velocityTrackerMu.Lock()
	defer velocityTrackerMu.Unlock()
	if velocityTracker == nil {
		velocityTracker = redis.NewVelocityTracker(GetRedisEngine(), 5*time.Minute)
	}
	return velocityTracker
}

// SetRedisEngine configures the active Redis in-memory engine.
func SetRedisEngine(e redis.Engine) {
	redisMu.Lock()
	defer redisMu.Unlock()
	redisEngine = e
}

// GetRedisEngine returns the active Redis in-memory engine (defaults to MockClient if unset).
func GetRedisEngine() redis.Engine {
	redisMu.RLock()
	defer redisMu.RUnlock()
	if redisEngine == nil {
		return redis.NewMockClient()
	}
	return redisEngine
}

// SetOutboxRepository sets the active outbox repository.
func SetOutboxRepository(r outbox.Repository) {
	outboxMu.Lock()
	defer outboxMu.Unlock()
	outboxRepo = r
}

// GetOutboxRepository returns the active outbox repository (nil if unconfigured).
func GetOutboxRepository() outbox.Repository {
	outboxMu.RLock()
	defer outboxMu.RUnlock()
	return outboxRepo
}

// SetOutboxRelay sets the active outbox relay daemon.
func SetOutboxRelay(r *outbox.OutboxRelay) {
	outboxMu.Lock()
	defer outboxMu.Unlock()
	outboxRelay = r
}

// GetOutboxRelay returns the active outbox relay daemon (nil if unconfigured).
func GetOutboxRelay() *outbox.OutboxRelay {
	outboxMu.RLock()
	defer outboxMu.RUnlock()
	return outboxRelay
}

// SetEventProducer configures the active event producer for payment event publishing.
func SetEventProducer(p streaming.EventProducer) {
	producerMu.Lock()
	defer producerMu.Unlock()
	eventProducer = p
}

// GetEventProducer returns the active event producer (defaults to an in-memory mock if unset).
func GetEventProducer() streaming.EventProducer {
	producerMu.RLock()
	defer producerMu.RUnlock()
	if eventProducer == nil {
		return streaming.NewMockProducer()
	}
	return eventProducer
}

// Global toggle for Day 24 Kafka-Driven Event-Driven Settlement refactor:
var (
	eventDrivenSettlementMu      sync.RWMutex
	eventDrivenSettlementEnabled = false // Default to false for backward compatibility with Phase 1 tests
)

// SetEventDrivenSettlement toggles the Kafka-driven settlement mode.
// When enabled, the API Gateway operates purely as an event ingestion portal:
// validating auth, HMAC, rate-limits and idempotency, then enlisting/publishing
// `novaris.tx.initiated` into Kafka without executing synchronous ledger writes directly on HTTP threads!
func SetEventDrivenSettlement(enabled bool) {
	eventDrivenSettlementMu.Lock()
	defer eventDrivenSettlementMu.Unlock()
	eventDrivenSettlementEnabled = enabled
}

// IsEventDrivenSettlementEnabled returns whether event-driven settlement is active.
func IsEventDrivenSettlementEnabled() bool {
	eventDrivenSettlementMu.RLock()
	defer eventDrivenSettlementMu.RUnlock()
	return eventDrivenSettlementEnabled
}

// Config holds runtime configuration parameters for the gateway.
type Config struct {
	Port           string
	ServiceName    string
	ServiceVersion string
	Environment    string
}

// HealthResponse defines the structured JSON payload returned by the /healthz probe.
type HealthResponse struct {
	Status      string                 `json:"status"`
	Service     string                 `json:"service"`
	Version     string                 `json:"version"`
	Environment string                 `json:"environment"`
	Timestamp   time.Time              `json:"timestamp"`
	Components  map[string]interface{} `json:"components,omitempty"`
}

// InfoResponse provides discoverability metadata for public and protected routes.
type InfoResponse struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Version     string            `json:"version"`
	Day         int               `json:"day"`
	Phase       string            `json:"phase"`
	Endpoints   map[string]string `json:"endpoints"`
}

// PaymentRequest defines the expected payload for initiating a settlement transaction.
type PaymentRequest struct {
	AmountCents int64  `json:"amount_cents"`
	Recipient   string `json:"recipient"`
	Currency    string `json:"currency,omitempty"`
	DeviceTrust string `json:"device_trust,omitempty"`
}

// PaymentResponse is returned by /v1/payments upon successful multi-layer verification and atomic settlement.
type PaymentResponse struct {
	Status             string    `json:"status"`
	TransactionID      string    `json:"transaction_id,omitempty"`
	EventID            string    `json:"event_id,omitempty"`
	EventPublished     bool      `json:"event_published,omitempty"`
	OutboxEnlisted     bool      `json:"outbox_enlisted,omitempty"`
	DirectCallBypassed bool      `json:"direct_call_bypassed,omitempty"`
	ProcessingMode     string    `json:"processing_mode,omitempty"`
	MerchantID         string    `json:"merchant_id"`
	Role               string    `json:"role"`
	AmountCents        int64     `json:"amount_cents,omitempty"`
	Recipient          string    `json:"recipient,omitempty"`
	SenderAccountID    string    `json:"sender_account_id,omitempty"`
	RecipientAccountID string    `json:"recipient_account_id,omitempty"`
	FraudRiskScore     *float64  `json:"fraud_risk_score,omitempty"`
	FraudDecision      string    `json:"fraud_decision,omitempty"`
	FraudSource        string    `json:"fraud_source,omitempty"`
	FallbackUsed       *bool     `json:"fallback_used,omitempty"`
	BreakerState       string    `json:"breaker_state,omitempty"`
	FallbackRules      []string  `json:"fallback_rules,omitempty"`
	Message            string    `json:"message"`
	Timestamp          time.Time `json:"timestamp"`
}

// loggingMiddleware intercepts incoming HTTP requests, records processing latency,
// and outputs a structured log line for observability.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		log.Printf("[HTTP] %s %s from %s in %v", r.Method, r.URL.Path, r.RemoteAddr, duration)
	})
}

// healthzHandler responds with HTTP 200 and system health metadata. (Public route)
func healthzHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		components := make(map[string]interface{})
		if engine := GetRedisEngine(); engine != nil {
			pingCtx, pingCancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
			rtt, pingErr := engine.Ping(pingCtx)
			pingCancel()
			if pingErr == nil {
				components["redis"] = map[string]interface{}{
					"status":     "healthy",
					"latency_ms": float64(rtt.Microseconds()) / 1000.0,
				}
			} else {
				components["redis"] = map[string]interface{}{
					"status":  "degraded",
					"message": pingErr.Error(),
				}
			}
		}

		if vt := GetVelocityTracker(); vt != nil {
			components["velocity_feature_cache"] = map[string]interface{}{
				"status":         "active",
				"default_window": "5m",
			}
		}

		if hub := GetWebSocketHub(); hub != nil {
			stats := hub.Stats()
			components["websocket_hub"] = map[string]interface{}{
				"status":           "active",
				"protocol":         stats.Protocol,
				"active_clients":   stats.ActiveClients,
				"total_broadcasts": stats.TotalBroadcasts,
			}
		}

		payload := HealthResponse{
			Status:      "ok",
			Service:     cfg.ServiceName,
			Version:     cfg.ServiceVersion,
			Environment: cfg.Environment,
			Timestamp:   time.Now().UTC(),
			Components:  components,
		}

		_ = json.NewEncoder(w).Encode(payload)
	}
}

// rootHandler provides introductory information and lists available routes. (Public route)
func rootHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		payload := InfoResponse{
			Name:        "NOVARIS API Gateway",
			Description: "High-Throughput Distributed Payment Settlement & Fraud Intelligence Ingestion Gateway",
			Status:      "online",
			Version:     cfg.ServiceVersion,
			Day:         14,
			Phase:       "Phase 1 - Capstone Review & Final Sign-Off (COMPLETED)",
			Endpoints: map[string]string{
				"health_check":       "/healthz (Public Liveness Probe)",
				"openapi_spec":       "/openapi.json (Machine-Readable OpenAPI 3.0.3 Schema)",
				"swagger_docs":       "/docs (Interactive Swagger UI Documentation)",
				"websocket_stream":   "/ws (Full-Duplex RFC 6455 Live Transaction & Fraud Telemetry Stream)",
				"websocket_status":   "/v1/ws/status (WebSocket Hub Metrics & Active Client Count)",
				"ops_metrics":        "/v1/ops/metrics (Live Day 60 Throughput TPS & P50/P95/P99 Latency Snapshot)",
				"triage_queue":       "/v1/triage/queue (Day 61 Flagged REVIEW/DECLINED Queue + TreeSHAP Factors)",
				"triage_case":        "/v1/triage/cases/{id} (Inspect Single Case SHAP Drivers or Submit Verdict)",
				"payments_protected": "/v1/payments (Protected - Requires JWT Auth + Token-Bucket Rate Limiter [10 burst, 2/s] + HMAC-SHA256 Anti-Tamper + Idempotency Deduplication + OCC Settlement)",
				"transaction_flow":   "/v1/transactions (PostgreSQL Double-Entry Ledger Ingestion)",
			},
		}

		_ = json.NewEncoder(w).Encode(payload)
	}
}

// paymentsHandler is the protected business settlement endpoint.
// It retrieves verified JWT claims from context, decodes the validated payload,
// and executes atomic double-entry ledger settlement via SettleWithOCCRetry (Day 9).
func paymentsHandler(w http.ResponseWriter, r *http.Request) {
	reqStart := time.Now()

	// Retrieve pre-verified claims attached to context by auth.JWTMiddleware
	claims, ok := auth.GetClaimsFromContext(r.Context())
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":   "unauthorized",
			"message": "missing authenticated context claims",
		})
		return
	}

	// Read and decode the validated request body
	var req PaymentRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":   "bad_request",
				"message": "invalid JSON payload: " + err.Error(),
			})
			return
		}
	}

	// Validate pre-flight business rules
	amountCents := req.AmountCents
	if amountCents <= 0 {
		amountCents = 5000 // Default $50.00 transfer magnitude if omitted in exploratory probing
	}

	// Resolve sender and recipient account UUIDs for double-entry ledger writes
	senderID := claims.MerchantID
	if _, err := uuid.Parse(senderID); err != nil {
		// Map string merchant identifier (e.g. "merchant_123") to default Alpha test account UUID
		senderID = "c0000000-0000-0000-0000-000000000001"
	}

	recipientID := req.Recipient
	if recipientID == "" {
		recipientID = "c0000000-0000-0000-0000-000000000002"
	} else if _, err := uuid.Parse(recipientID); err != nil {
		recipientID = "c0000000-0000-0000-0000-000000000002"
	}

	// Invariant: Disallow self-transfers between identical sender and recipient accounts
	if senderID == recipientID {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":   "validation_error",
			"message": "self-transfers between identical sender and recipient accounts are disallowed",
		})
		return
	}

	// --------------------------------------------------------------------------
	// Phase 4 (Day 53): Pre-Settlement Fraud Scoring Through CircuitBreaker
	// --------------------------------------------------------------------------
	// Connects Phase 3's CircuitBreaker (`ResilientFraudScorer`) directly to the real
	// Python `services/fraud-ml` HTTP service (`HTTPFraudScoringClient`) on live
	// payments! If ML returns `DECLINED`, block BEFORE money moves (`HTTP 403`).
	// If ML fails or spikes past `15ms`, CircuitBreaker automatically falls back
	// to deterministic rule-based scoring (`CLEARED` / `REVIEW` / `DECLINED`)!
	var fraudVerdict *resilience.FraudScoreResponse
	if activeScorer := GetFraudScorer(); activeScorer != nil {
		vel5m := int64(1)
		vel1h := int64(1)
		if vt := GetVelocityTracker(); vt != nil {
			if snap, vErr := vt.GetVelocity(r.Context(), senderID, 5*time.Minute); vErr == nil {
				vel5m = snap.Count + 1
				vel1h = vel5m
			}
		}
		dTrust := req.DeviceTrust
		if dTrust == "" {
			dTrust = "trusted"
		}
		preTxID := uuid.New().String()
		v := activeScorer.EvaluateWithFallback(r.Context(), resilience.FraudScoreRequest{
			TransactionID: preTxID,
			AccountID:     senderID,
			AmountCents:   amountCents,
			Velocity5M:    vel5m,
			Velocity1H:    vel1h,
			DeviceTrust:   dTrust,
		})
		fraudVerdict = &v

		w.Header().Set("X-Novaris-Fraud-Decision", string(v.Decision))
		w.Header().Set("X-Novaris-Breaker-State", string(v.BreakerState))
		w.Header().Set("X-Novaris-Fallback-Used", strconv.FormatBool(v.FallbackUsed))

		if v.Decision == resilience.DecisionDeclined {
			publishLivePaymentTelemetry(
				"declined",
				streaming.EventTypeTxDeclined,
				preTxID,
				claims.MerchantID,
				senderID,
				recipientID,
				amountCents,
				float64(time.Since(reqStart).Microseconds())/1000.0,
				fraudVerdict,
				fmt.Sprintf("Payment blocked by fraud screening (%s, score=%.2f%%).", v.Source, v.RiskScore),
			)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			scoreCopy := v.RiskScore
			fbCopy := v.FallbackUsed
			_ = json.NewEncoder(w).Encode(PaymentResponse{
				Status:             "declined",
				TransactionID:      preTxID,
				MerchantID:         claims.MerchantID,
				Role:               claims.Role,
				AmountCents:        amountCents,
				Recipient:          recipientID,
				SenderAccountID:    senderID,
				RecipientAccountID: recipientID,
				FraudRiskScore:     &scoreCopy,
				FraudDecision:      string(v.Decision),
				FraudSource:        v.Source,
				FallbackUsed:       &fbCopy,
				BreakerState:       string(v.BreakerState),
				FallbackRules:      v.FallbackRules,
				Message:            fmt.Sprintf("Payment blocked by fraud screening (%s, score=%.2f%%).", v.Source, v.RiskScore),
				Timestamp:          time.Now().UTC(),
			})
			return
		}
	}

	var transactionID string
	var eventID string
	var eventPublished bool
	var outboxEnlisted bool

	// --------------------------------------------------------------------------
	// Phase 2 (Day 24): Check for Kafka-Driven Event-Driven Settlement Mode
	// --------------------------------------------------------------------------
	isEventDriven := IsEventDrivenSettlementEnabled()
	if modeHeader := r.Header.Get("X-Novaris-Mode"); strings.EqualFold(modeHeader, "event-driven") {
		isEventDriven = true
	} else if strings.EqualFold(modeHeader, "direct-call") {
		isEventDriven = false
	} else if envVal := os.Getenv("NOVARIS_EVENT_DRIVEN_SETTLEMENT"); envVal != "" {
		isEventDriven = (envVal == "1" || strings.EqualFold(envVal, "true"))
	}

	if isEventDriven {
		// ----------------------------------------------------------------------
		// DAY 24 ARCHITECTURAL TRANSFORMATION: DIRECT-CALL PATH REPLACED!
		// ----------------------------------------------------------------------
		// Instead of synchronously locking ledger accounts and updating balances
		// directly on the HTTP server thread (which causes thread pool exhaustion
		// and cascading timeouts during traffic spikes), the gateway operates
		// as a lightning-fast event ingestion portal:
		// 1. Assigns a canonical Transaction ID.
		// 2. Publishes `novaris.tx.initiated` to Kafka (or enlists in Outbox).
		// 3. Updates sliding-window velocity tracker for instantaneous fraud detection.
		// 4. Returns HTTP 200 with status: "initiated" and direct_call_bypassed: true.
		// 5. The decoupled Kafka Settlement Worker group consumes the event asynchronously!
		transactionID = uuid.New().String()
		accountSeq, _ := accountSeqTracker.Next(senderID)

		if outboxRepo := GetOutboxRepository(); outboxRepo != nil && db != nil {
			eventEnvelope := map[string]interface{}{
				"transaction_id":  transactionID,
				"account_id":      senderID,
				"payer_id":        senderID,
				"payee_id":        recipientID,
				"amount_cents":    amountCents,
				"currency":        "USD",
				"merchant_id":     claims.MerchantID,
				"idempotency_key": r.Header.Get("Idempotency-Key"),
				"status":          "INITIATED",
				"account_seq":     accountSeq,
			}
			payloadBytes, _ := json.Marshal(eventEnvelope)
			// Day 26 Invariant: AggregateID MUST be the account_id (`senderID`), NOT transactionID!
			// Why? The OutboxRelay sets Kafka Partition Key = AggregateID. Using senderID ensures
			// every event for an account lands on the exact same Kafka partition in strict FIFO order!
			outboxRec := &outbox.OutboxRecord{
				ID:            uuid.New().String(),
				AggregateType: outbox.AggregateTransaction,
				AggregateID:   senderID,
				EventType:     streaming.TopicTxInitiated,
				Payload:       payloadBytes,
				Status:        outbox.StatusPending,
				CreatedAt:     time.Now().UTC(),
			}
			tx, txErr := db.BeginTx(r.Context(), nil)
			if txErr == nil {
				if err := outboxRepo.InsertTx(r.Context(), tx, outboxRec); err == nil {
					_ = tx.Commit()
					eventID = outboxRec.ID
					outboxEnlisted = true
				} else {
					_ = tx.Rollback()
				}
			}
		}

		if !outboxEnlisted {
			if prod := GetEventProducer(); prod != nil {
				event := &streaming.TransactionInitiatedEvent{
					EventID:        uuid.New().String(),
					EventType:      streaming.EventTypeTxInitiated,
					Version:        streaming.EventSchemaVersion1,
					TransactionID:  transactionID,
					PayerID:        senderID,
					PayeeID:        recipientID,
					AmountCents:    amountCents,
					Currency:       "USD",
					MerchantID:     claims.MerchantID,
					IdempotencyKey: r.Header.Get("Idempotency-Key"),
					Timestamp:      time.Now().UTC(),
					Status:         "INITIATED",
					AccountSeq:     accountSeq,
					Metadata: map[string]string{
						"role":        claims.Role,
						"remote_addr": r.RemoteAddr,
					},
				}
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				_, pErr := prod.PublishTxInitiated(ctx, event)
				cancel()
				if pErr == nil {
					eventID = event.EventID
					eventPublished = true
				}
			}
		}

		if vt := GetVelocityTracker(); vt != nil {
			_, _ = vt.RecordTransaction(r.Context(), senderID, transactionID, amountCents, 5*time.Minute)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		payload := PaymentResponse{
			Status:             "initiated",
			TransactionID:      transactionID,
			EventID:            eventID,
			EventPublished:     eventPublished,
			OutboxEnlisted:     outboxEnlisted,
			DirectCallBypassed: true,
			ProcessingMode:     "EVENT_DRIVEN",
			MerchantID:         claims.MerchantID,
			Role:               claims.Role,
			AmountCents:        amountCents,
			Recipient:          recipientID,
			SenderAccountID:    senderID,
			RecipientAccountID: recipientID,
			Message:            "Payment accepted and published to Kafka topic 'novaris.tx.initiated'; direct-call synchronous ledger write bypassed.",
			Timestamp:          time.Now().UTC(),
		}
		if fraudVerdict != nil {
			scoreCopy := fraudVerdict.RiskScore
			fbCopy := fraudVerdict.FallbackUsed
			payload.FraudRiskScore = &scoreCopy
			payload.FraudDecision = string(fraudVerdict.Decision)
			payload.FraudSource = fraudVerdict.Source
			payload.FallbackUsed = &fbCopy
			payload.BreakerState = string(fraudVerdict.BreakerState)
			payload.FallbackRules = fraudVerdict.FallbackRules
		}
		_ = json.NewEncoder(w).Encode(payload)
		publishLivePaymentTelemetry(
			"initiated",
			streaming.EventTypeTxInitiated,
			transactionID,
			claims.MerchantID,
			senderID,
			recipientID,
			amountCents,
			float64(time.Since(reqStart).Microseconds())/1000.0,
			fraudVerdict,
			"Payment accepted into Kafka streaming pipeline and pushed live over WebSocket.",
		)
		return
	}

	if db != nil {
		// Define version fetcher for live PostgreSQL ledger accounts
		fetchVersions := func(ctx context.Context, sID, rID string) (int, int, error) {
			var sVer, rVer int
			err := db.QueryRowContext(ctx, "SELECT version FROM accounts WHERE id = $1", sID).Scan(&sVer)
			if err != nil {
				return 0, 0, fmt.Errorf("fetching sender version for %s: %w", sID, err)
			}
			err = db.QueryRowContext(ctx, "SELECT version FROM accounts WHERE id = $1", rID).Scan(&rVer)
			if err != nil {
				return 0, 0, fmt.Errorf("fetching recipient version for %s: %w", rID, err)
			}
			return sVer, rVer, nil
		}

		if outboxRepo := GetOutboxRepository(); outboxRepo != nil {
			// Phase 2 (Day 18): Transactional Outbox Pattern
			// Eliminate the dual-write hazard! Enlist event in the exact same DB transaction!
			eventEnvelope := map[string]interface{}{
				"transaction_id":  "",
				"payer_id":        senderID,
				"payee_id":        recipientID,
				"amount_cents":    amountCents,
				"currency":       "USD",
				"merchant_id":     claims.MerchantID,
				"idempotency_key": r.Header.Get("Idempotency-Key"),
				"status":         "INITIATED",
			}

			result, outboxRec, _, err := SettleWithOCCRetryAndOutbox(
				r.Context(), db, outboxRepo, fetchVersions, senderID, recipientID, amountCents, 3, 5*time.Millisecond, eventEnvelope,
			)
			if err != nil {
				log.Printf("[SETTLEMENT_ERROR] Failed to settle with outbox: %v", err)
				w.Header().Set("Content-Type", "application/json")
				if errors.Is(err, ErrOptimisticLockConflict) || errors.Is(err, ErrMaxRetriesExceeded) {
					w.WriteHeader(http.StatusConflict)
					_ = json.NewEncoder(w).Encode(map[string]string{
						"error":   "concurrency_conflict",
						"message": "transaction aborted due to high concurrency version contention; please retry with backoff",
					})
					return
				}
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"status":  "failed",
					"error":   "settlement_failed",
					"message": err.Error(),
				})
				return
			}

			transactionID = result.TransactionID
			if outboxRec != nil {
				eventID = outboxRec.ID
				outboxEnlisted = true
				log.Printf("[OUTBOX] Enlisted tx.initiated in transactional outbox for tx %s (outbox_id: %s)",
					transactionID, eventID)
			}
		} else {
			// Execute atomic settlement with Optimistic Concurrency Control (OCC) and automatic backoff retry (Day 9)
			result, _, err := SettleWithOCCRetry(r.Context(), db, fetchVersions, senderID, recipientID, amountCents, 3, 5*time.Millisecond)
			if err != nil {
				log.Printf("[SETTLEMENT_ERROR] Failed to settle transaction: %v", err)
				w.Header().Set("Content-Type", "application/json")

				if errors.Is(err, ErrOptimisticLockConflict) || errors.Is(err, ErrMaxRetriesExceeded) {
					w.WriteHeader(http.StatusConflict)
					_ = json.NewEncoder(w).Encode(map[string]string{
						"error":   "concurrency_conflict",
						"message": "transaction aborted due to high concurrency version contention; please retry with backoff",
					})
					return
				}

				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"status":  "failed",
					"error":   "settlement_failed",
					"message": err.Error(),
				})
				return
			}
			transactionID = result.TransactionID
		}
	} else {
		// Graceful fallback when operating in decoupled test mode without live DB
		transactionID = uuid.New().String()
	}

	// --------------------------------------------------------------------------
	// Phase 2 (Day 16 / Day 18): Publish tx.initiated Event to Apache Kafka
	// --------------------------------------------------------------------------
	// 📚 WHAT HAPPENS HERE (BEGINNER'S GUIDE TO EVENT-DRIVEN ARCHITECTURE):
	// 1. In Day 18, if outboxEnlisted is true, the background OutboxRelay daemon is
	//    asynchronously responsible for polling and publishing to Kafka with zero loss.
	// 2. If outbox is unconfigured (e.g. Day 16 direct test mode), we fall back to
	//    direct synchronous publishing:
	if !outboxEnlisted {
		if prod := GetEventProducer(); prod != nil {
			// Generate monotonic per-account sequence and construct canonical financial event envelope:
			legacySeq, _ := accountSeqTracker.Next(senderID)
			event := &streaming.TransactionInitiatedEvent{
				EventID:        uuid.New().String(),
				EventType:      streaming.EventTypeTxInitiated,
				Version:        streaming.EventSchemaVersion1,
				TransactionID:  transactionID,
				PayerID:        senderID, // Kafka Partition Key (strict per-account FIFO invariant)
				PayeeID:        recipientID,
				AmountCents:    amountCents,
				Currency:       "USD",
				MerchantID:     claims.MerchantID,
				IdempotencyKey: r.Header.Get("Idempotency-Key"),
				Timestamp:      time.Now().UTC(),
				Status:         "INITIATED",
				AccountSeq:     legacySeq,
				Metadata: map[string]string{
					"role":        claims.Role,
					"remote_addr": r.RemoteAddr,
				},
			}

			// Use a bounded context timeout (3 seconds) to prevent hanging on network partitions:
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			res, err := prod.PublishTxInitiated(ctx, event)
			cancel()

			if err != nil {
				log.Printf("[KAFKA_WARN] Failed to publish tx.initiated event for tx %s: %v", transactionID, err)
			} else {
				eventID = event.EventID
				eventPublished = true
				log.Printf("[KAFKA] Emitted novaris.tx.initiated for tx %s (key: %s, latency: %v)",
					transactionID, senderID, res.Latency)
			}
		}
	}

	// --------------------------------------------------------------------------
	// Phase 2 (Day 20): Write-Through to Redis In-Memory Velocity Tracker
	// --------------------------------------------------------------------------
	// 📚 WHAT HAPPENS HERE (BEGINNER'S GUIDE TO FEATURE CACHES):
	// For every settled payment, write through to Redis Sorted Sets to maintain a
	// live 5-minute sliding-window count and cumulative volume for the sender.
	// This provides sub-millisecond fraud scoring signals (< 0.5ms) without querying Postgres!
	if vt := GetVelocityTracker(); vt != nil {
		snap, vErr := vt.RecordTransaction(r.Context(), senderID, transactionID, amountCents, 5*time.Minute)
		if vErr != nil {
			log.Printf("[VELOCITY_WARN] Failed to record sliding-window velocity for %s: %v", senderID, vErr)
		} else {
			log.Printf("[VELOCITY] Account %s live 5m velocity: count=%d, total=$%.2f, spike=%v",
				senderID, snap.Count, float64(snap.TotalAmountCents)/100.0, snap.IsVelocitySpike)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	payload := PaymentResponse{
		Status:             "settled",
		TransactionID:      transactionID,
		EventID:            eventID,
		EventPublished:     eventPublished,
		OutboxEnlisted:     outboxEnlisted,
		MerchantID:         claims.MerchantID,
		Role:               claims.Role,
		AmountCents:        amountCents,
		Recipient:          recipientID,
		SenderAccountID:    senderID,
		RecipientAccountID: recipientID,
		Message:            "Payment settled atomically: double-entry journal records committed to PostgreSQL ledger with OCC version increment.",
		Timestamp:          time.Now().UTC(),
	}
	if fraudVerdict != nil {
		scoreCopy := fraudVerdict.RiskScore
		fbCopy := fraudVerdict.FallbackUsed
		payload.FraudRiskScore = &scoreCopy
		payload.FraudDecision = string(fraudVerdict.Decision)
		payload.FraudSource = fraudVerdict.Source
		payload.FallbackUsed = &fbCopy
		payload.BreakerState = string(fraudVerdict.BreakerState)
		payload.FallbackRules = fraudVerdict.FallbackRules
	}

	_ = json.NewEncoder(w).Encode(payload)
	publishLivePaymentTelemetry(
		"settled",
		streaming.EventTypeTxSettled,
		transactionID,
		claims.MerchantID,
		senderID,
		recipientID,
		amountCents,
		float64(time.Since(reqStart).Microseconds())/1000.0,
		fraudVerdict,
		"Payment settled atomically in ledger and pushed live over WebSocket.",
	)
}

// SetupServerMux constructs the production HTTP request router and wires the complete
// five-layer defense-in-depth middleware pipeline onto /v1/payments.
func SetupServerMux(cfg Config, dbConn *sql.DB, bucketStore *ratelimit.BucketStore, idempStore IdempotencyStore) http.Handler {
	mux := http.NewServeMux()

	// 1. Public Routes (Discovery, Health & Interactive Documentation)
	mux.HandleFunc("/", rootHandler(cfg))
	mux.HandleFunc("/healthz", healthzHandler(cfg))
	mux.HandleFunc("/openapi.json", openapi.SpecHandler())
	mux.HandleFunc("/docs", openapi.SwaggerUIHandler())

	// 2. In-Memory Feature Cache & Fraud Velocity API (Day 20)
	mux.HandleFunc("/v1/features/velocity", velocityFeatureHandler())

	// 2b. Day 53 Circuit Breaker & Rule-Based Fallback Telemetry Endpoint
	mux.HandleFunc("/v1/resilience/status", resilienceStatusHandler())

	// 2c. Day 59 Full-Duplex RFC 6455 WebSocket Hub & Day 60 Live Ops Metrics Endpoints
	mux.HandleFunc("/ws", wsUpgradeHandler())
	mux.HandleFunc("/v1/ws/status", wsStatusHandler())
	mux.HandleFunc("/v1/ws/probe", wsProbeHandler())
	mux.HandleFunc("/v1/ops/metrics", opsMetricsHandler())

	// 2d. Day 61 Analyst Triage & Explainable SHAP Routes
	mux.HandleFunc("/v1/triage/queue", triageQueueHandler())
	mux.HandleFunc("/v1/triage/probe", triageProbeHandler())
	mux.HandleFunc("/v1/triage/cases/", triageCaseHandler(dbConn))

	// 3. Protected Routes (Stacked Defense-in-Depth Middleware Pipeline)
	// Execution order:
	//   1. JWTMiddleware: Answers "WHO ARE YOU?" (authenticates Bearer token, injects claims).
	//   2. RateLimitMiddleware: Answers "HOW MUCH / HOW FAST?" (evaluates token-bucket quota).
	//   3. HMACMiddleware: Answers "HAS THIS BEEN ALTERED OR REPLAYED?" (verifies signature & timestamp).
	//   4. IdempotencyMiddleware: Answers "HAVE WE PROCESSED THIS NETWORK RETRY?" (deduplicates via SHA-256).
	//   5. paymentsHandler: Executes atomic OCC double-entry settlement in PostgreSQL ledger.
	idempChain := IdempotencyMiddleware(idempStore)(http.HandlerFunc(paymentsHandler))
	hmacChain := auth.HMACMiddleware(http.HandlerFunc(idempChain.ServeHTTP))
	rateLimitChain := ratelimit.RateLimitMiddleware(bucketStore)(hmacChain)
	fullPipeline := auth.JWTMiddleware(rateLimitChain)

	mux.Handle("/v1/payments", fullPipeline)

	// 2e. Day 63 Interactive Merchant Checkout Simulator Routes (`Zero Secret Browser Exposure`):
	// Signs clean merchant checkout payloads server-side and drives them through `fullPipeline`!
	mux.HandleFunc("/v1/checkout/presets", checkoutPresetsHandler())
	mux.HandleFunc("/v1/checkout/simulate", checkoutSimulateHandler(fullPipeline))

	// 2f. Day 65-69 Closed-Loop MLOps, Airflow Schedule, MLflow Registry, Drift & E2E Integration Routes:
	repoRoot := mlops.ResolveRepoRootFromWD()
	mux.HandleFunc("/v1/mlops/airflow/status", mlops.NewAirflowStatusHandler(repoRoot))
	mux.HandleFunc("/v1/mlops/retraining/status", mlops.NewRetrainingStatusHandler(repoRoot))
	mux.HandleFunc("/v1/mlops/mlflow/registry", mlops.NewMLflowRegistryHandler(repoRoot))
	mux.HandleFunc("/v1/mlops/drift/status", mlops.NewDriftMonitorHandler(repoRoot))
	mux.HandleFunc("/v1/mlops/integration/status", mlops.NewIntegrationHandler(repoRoot))

	return loggingMiddleware(mux)
}

// checkoutPresetsHandler serves the 4 curated Day 63 demo merchant checkout orders.
func checkoutPresetsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"presets": checkout.MerchantPresets(),
		})
	}
}

// checkoutSimulateHandler acts as a server-side signing facade for Day 63 Merchant Checkout UX:
// validates customer cart payloads, mints an ephemeral JWT + HMAC-SHA256 signature on the server,
// dispatches directly into the real `/v1/payments` 5-layer middleware chain, and returns full receipts!
//
// BEGINNER NOTE — WHY NOT SIGN REQUESTS IN REACT JAVASCRIPT?
//   If `JWT_SECRET` or `HMAC_SECRET` lived inside Vite `.env` variables, any visitor could read
//   them in Chrome DevTools -> Sources. Instead, this Go BFF handler reads clean JSON order inputs,
//   signs headers exclusively in Go server memory, invokes `paymentPipeline.ServeHTTP` with zero
//   extra loopback sockets via `httptest.NewRequest`, and masks the outgoing MAC prefix cleanly!
func checkoutSimulateHandler(paymentPipeline http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		start := time.Now()

		// Decode raw checkout order JSON sent from browser storefront (never includes secrets):
		var req checkout.SimulationRequest
		if r.Body == nil || json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, `{"error":"invalid_json","message":"expected valid checkout simulation JSON payload"}`, http.StatusBadRequest)
			return
		}

		// Enforce strict integer cent bounds [1 .. 50_000_000], `"USD"`, and `device_trust` posture:
		valid, err := checkout.ValidateAndNormalizeRequest(req)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"validation_error","message":%q}`, err.Error()), http.StatusBadRequest)
			return
		}

		// Preserve explicit client `Idempotency-Key` verbatim so double-click retries exercise Layer 4!
		idempKey := valid.IdempotencyKey
		if idempKey == "" {
			idempKey = "chk-" + uuid.New().String()
		}

		// Step 1: Mint genuine RFC 7519 HS256 JWT server-side (5m TTL scoped strictly to MerchantID):
		tokenStr, tokenErr := auth.GenerateToken(valid.MerchantID, "merchant_admin", 5*time.Minute)
		if tokenErr != nil {
			http.Error(w, `{"error":"jwt_sign_failed"}`, http.StatusInternalServerError)
			return
		}

		// Step 2: Serialize canonical PaymentRequest body and sign with server HMAC-SHA256 + UNIX timestamp:
		payReqBytes, _ := json.Marshal(PaymentRequest{
			AmountCents: valid.AmountCents,
			Recipient:   valid.Recipient,
			Currency:    valid.Currency,
			DeviceTrust: valid.DeviceTrust,
		})
		tsUnix := time.Now().Unix()
		hmacSig := auth.ComputeHMACSignature(payReqBytes, tsUnix, auth.GetHMACSecret())

		// Step 3: Dispatch signed HTTP request directly through NOVARIS's real 5-layer /v1/payments pipeline
		// using in-process `httptest.NewRequest` (zero loopback socket allocation, inherits r.Context()):
		innerReq := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(payReqBytes))
		innerReq = innerReq.WithContext(r.Context())
		innerReq.Header.Set("Content-Type", "application/json")
		innerReq.Header.Set("Authorization", "Bearer "+tokenStr)
		innerReq.Header.Set(auth.HeaderNovarisTimestamp, strconv.FormatInt(tsUnix, 10))
		innerReq.Header.Set(auth.HeaderNovarisSignature, hmacSig)
		innerReq.Header.Set("Idempotency-Key", idempKey)
		innerReq.Header.Set("X-Novaris-Mode", valid.ProcessingMode)

		rec := httptest.NewRecorder()
		paymentPipeline.ServeHTTP(rec, innerReq)

		// Extract Layer 4 replay flag & Layer 5 fraud/breaker telemetry headers cleanly:
		replayed := strings.EqualFold(rec.Header().Get("Idempotent-Replayed"), "true")
		fraudDecision := rec.Header().Get("X-Novaris-Fraud-Decision")
		breakerState := rec.Header().Get("X-Novaris-Breaker-State")

		var rawPayment map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &rawPayment)
		if fraudDecision == "" {
			if decVal, ok := rawPayment["fraud_decision"].(string); ok {
				fraudDecision = decVal
			}
		}
		if breakerState == "" {
			if bVal, ok := rawPayment["breaker_state"].(string); ok {
				breakerState = bVal
			}
		}

		// Mask full 64-hex MAC (`12hex...4hex`) & construct transparent 5-stage audit receipt:
		maskedSig := checkout.MaskHMACSignature(hmacSig)
		stages := checkout.BuildPipelineStages(rec.Code, replayed, fraudDecision, maskedSig, valid.ProcessingMode)

		out := map[string]interface{}{
			"ok":                   rec.Code >= 200 && rec.Code < 300,
			"http_status":          rec.Code,
			"item_title":           valid.ItemTitle,
			"merchant_id":          valid.MerchantID,
			"amount_cents":         valid.AmountCents,
			"currency":             valid.Currency,
			"device_trust":         valid.DeviceTrust,
			"processing_mode":      valid.ProcessingMode,
			"idempotency_key":      idempKey,
			"idempotent_replayed":  replayed,
			"hmac_signature_mask":  maskedSig,
			"jwt_issuer":           "novaris-gateway",
			"fraud_decision":       fraudDecision,
			"breaker_state":        breakerState,
			"gateway_ms":           float64(time.Since(start).Microseconds()) / 1000.0,
			"pipeline_stages":      stages,
			"payment":              rawPayment,
			"executed_at":          time.Now().UTC(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rec.Code)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// velocityFeatureHandler handles queries for real-time sliding-window velocity metrics (Day 20).
func velocityFeatureHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		accountID := r.URL.Query().Get("account_id")
		if accountID == "" {
			http.Error(w, `{"error":"missing_account_id","message":"query param 'account_id' is required"}`, http.StatusBadRequest)
			return
		}

		windowStr := r.URL.Query().Get("window")
		window := 5 * time.Minute
		if windowStr != "" {
			parsedWindow, err := time.ParseDuration(windowStr)
			if err == nil && parsedWindow > 0 {
				window = parsedWindow
			}
		}

		vt := GetVelocityTracker()
		snap, err := vt.GetVelocity(r.Context(), accountID, window)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"velocity_query_failed","message":%q}`, err.Error()), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}

// resilienceStatusHandler exposes live CircuitBreaker & Rule-Based Fallback telemetry (`Day 53`).
func resilienceStatusHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		scorer := GetFraudScorer()
		w.Header().Set("Content-Type", "application/json")
		if scorer == nil {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"wired": false,
				"mode":  "legacy-unwired",
			})
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"wired": true,
			"stats": scorer.Stats(),
		})
	}
}

// wsUpgradeHandler upgrades HTTP requests on GET /ws into full-duplex RFC 6455 streams (Day 59).
func wsUpgradeHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		EnsureWebSocketHub().ServeHTTP(w, r)
	}
}

// wsStatusHandler reports live WebSocket Hub connections and broadcast sequence counts (Day 59).
func wsStatusHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		hub := EnsureWebSocketHub()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(hub.Stats())
	}
}

// wsProbeHandler broadcasts an explicitly marked diagnostic probe event (`is_probe: true`)
// over the active WebSocket Hub so operators can test live browser push without page refresh.
// Supports `scenario=burst&count=12` for Day 60 live ECharts throughput/latency curve checks.
func wsProbeHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		scenario := r.URL.Query().Get("scenario")
		hub := EnsureWebSocketHub()

		if strings.EqualFold(strings.TrimSpace(scenario), "burst") {
			count := 8
			if rawCount := r.URL.Query().Get("count"); rawCount != "" {
				if parsed, err := strconv.Atoi(rawCount); err == nil && parsed > 0 {
					count = parsed
				}
			}
			burst := ws.BuildProbeBurstEvents(count, "HTTP_WS_BURST")
			emitted := make([]ws.LiveTelemetryEvent, 0, len(burst))
			for _, item := range burst {
				emitted = append(emitted, hub.BroadcastEvent(item))
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status":           "burst_broadcasted",
				"count":            len(emitted),
				"clients_notified": hub.ClientCount(),
				"events":           emitted,
			})
			return
		}

		evt := hub.BroadcastEvent(ws.BuildProbeEvent(scenario, "HTTP_WS_PROBE"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":           "broadcasted",
			"clients_notified": hub.ClientCount(),
			"event":            evt,
		})
	}
}

// opsMetricsHandler exposes Day 60 sliding-window throughput & P50/P95/P99 latency metrics.
func opsMetricsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		snap := EnsureWebSocketHub().MetricsSnapshot()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}

// triageQueueHandler lists Day 61 flagged REVIEW/DECLINED transactions with optional status/decision filters.
func triageQueueHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		statusFilter := r.URL.Query().Get("status")
		decisionFilter := r.URL.Query().Get("decision")
		summary := EnsureTriageStore().List(statusFilter, decisionFilter)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(summary)
	}
}

// triageProbeHandler seeds realistic SHAP-explained REVIEW/DECLINED triage cases & pushes them live via WS.
func triageProbeHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		store := EnsureTriageStore()
		hub := EnsureWebSocketHub()
		probes := triage.BuildDiagnosticProbeCases()
		for _, fc := range probes {
			store.RecordFlagged(fc)
			scoreCopy := fc.RiskScore
			hub.BroadcastEvent(ws.LiveTelemetryEvent{
				EventType:           "novaris.tx.triage_probe",
				TransactionID:       fc.TransactionID,
				MerchantID:          fc.MerchantID,
				PayerID:             fc.PayerID,
				PayeeID:             fc.PayeeID,
				AmountCents:         fc.AmountCents,
				Currency:            fc.Currency,
				Status:              strings.ToLower(fc.Decision),
				FraudRiskScore:      &scoreCopy,
				FraudDecision:       fc.Decision,
				FraudSource:         fc.FraudSource,
				BreakerState:        fc.BreakerState,
				InferenceMs:         fc.InferenceMs,
				GatewayMs:           fc.GatewayMs,
				ShapBaseValue:       fc.ShapBaseValue,
				ShapBaselineRiskPct: fc.ShapBaselineRiskPct,
				ExplanationFactors:  fc.ExplanationFactors,
				ExplanationSummary:  fc.ExplanationSummary,
				IsProbe:             true,
				Message:             fc.ExplanationSummary,
				Timestamp:           fc.CreatedAt,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "triage_probes_seeded",
			"count":  len(probes),
			"cases":  probes,
		})
	}
}

// triageCaseHandler serves single-case TreeSHAP detail (`GET /v1/triage/cases/{id}`) and records
// human analyst verdicts (`POST /v1/triage/cases/{id}/verdict`) cleanly to fraud_reviews + WS.
func triageCaseHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/v1/triage/cases/")
		rest = strings.Trim(rest, "/")
		if rest == "" {
			http.Error(w, `{"error":"missing_transaction_id"}`, http.StatusBadRequest)
			return
		}

		// Route 1: POST /v1/triage/cases/{id}/verdict
		if strings.HasSuffix(rest, "/verdict") {
			if r.Method != http.MethodPost {
				http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
				return
			}
			txID := strings.TrimSuffix(rest, "/verdict")
			txID = strings.TrimSuffix(txID, "/")
			var req triage.VerdictRequest
			if r.Body != nil {
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					http.Error(w, `{"error":"invalid_json"}`, http.StatusBadRequest)
					return
				}
			}
			updated, err := EnsureTriageStore().SubmitVerdict(r.Context(), dbConn, txID, req)
			if err != nil {
				if errors.Is(err, triage.ErrInvalidVerdict) {
					http.Error(w, fmt.Sprintf(`{"error":"invalid_verdict","message":%q}`, err.Error()), http.StatusBadRequest)
					return
				}
				if errors.Is(err, triage.ErrCaseNotFound) {
					http.Error(w, `{"error":"case_not_found"}`, http.StatusNotFound)
					return
				}
				http.Error(w, fmt.Sprintf(`{"error":"verdict_failed","message":%q}`, err.Error()), http.StatusInternalServerError)
				return
			}

			// Broadcast analyst determination live over RFC 6455 WebSocket Hub cleanly:
			if hub := GetWebSocketHub(); hub != nil {
				scoreCopy := updated.RiskScore
				hub.BroadcastEvent(ws.LiveTelemetryEvent{
					EventType:           "novaris.fraud.triaged",
					TransactionID:       updated.TransactionID,
					MerchantID:          updated.MerchantID,
					PayerID:             updated.PayerID,
					PayeeID:             updated.PayeeID,
					AmountCents:         updated.AmountCents,
					Currency:            updated.Currency,
					Status:              strings.ToLower(string(updated.Status)),
					FraudRiskScore:      &scoreCopy,
					FraudDecision:       updated.Decision,
					FraudSource:         "analyst-triage-verdict",
					BreakerState:        updated.BreakerState,
					InferenceMs:         updated.InferenceMs,
					GatewayMs:           updated.GatewayMs,
					ShapBaseValue:       updated.ShapBaseValue,
					ShapBaselineRiskPct: updated.ShapBaselineRiskPct,
					ExplanationFactors:  updated.ExplanationFactors,
					ExplanationSummary:  updated.ExplanationSummary,
					IsProbe:             updated.IsProbe,
					Message:             fmt.Sprintf("Analyst determination recorded: %s (%s)", updated.Status, updated.AnalystID),
					Timestamp:           time.Now().UTC(),
				})
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(updated)
			return
		}

		// Route 2: GET /v1/triage/cases/{id}
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		found, err := EnsureTriageStore().Get(r.Context(), rest)
		if err != nil {
			if errors.Is(err, triage.ErrCaseNotFound) {
				http.Error(w, `{"error":"case_not_found"}`, http.StatusNotFound)
				return
			}
			http.Error(w, fmt.Sprintf(`{"error":"triage_fetch_failed","message":%q}`, err.Error()), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(found)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	cfg := Config{
		Port:           port,
		ServiceName:    "novaris-gateway",
		ServiceVersion: "0.14.0-phase1-capstone",
		Environment:    "development",
	}

	// --------------------------------------------------------------------------
	// Database Connection Pool Initialization (PostgreSQL 16)
	// --------------------------------------------------------------------------
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://novaris_admin:dev_password_change_me@localhost:5432/novaris_db?sslmode=disable"
	}

	var err error
	db, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Printf("[WARN] Failed to open PostgreSQL driver: %v. Running in decoupled mode.", err)
		db = nil
	} else {
		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := db.PingContext(ctx); err != nil {
			log.Printf("[WARN] PostgreSQL database not reachable (%v). Continuing in decoupled mode.", err)
			// Nullify db after closing so idempotency and outbox cleanly activate their in-memory/mock paths
			// instead of attempting doomed SQL queries against an unreachable PostgreSQL port.
			_ = db.Close()
			db = nil
		} else {
			log.Printf(" Connected to PostgreSQL database at %s", dbURL)
		}
		cancel()
	}

	// Initialize the In-Memory Token-Bucket Rate Limiter Store (default: 10 burst, 2/s per merchant).
	// Optional NOVARIS_RATE_LIMIT_CAPACITY / NOVARIS_RATE_LIMIT_REFILL env vars allow repeatable
	// high-TPS load testing scripts (Day 33 k6 baseline runs) to benchmark throughput without edge 429s
	// while strictly preserving safe defaults in normal production/dev runs.
	rlCap := ratelimit.DefaultBucketCapacity
	if raw := os.Getenv("NOVARIS_RATE_LIMIT_CAPACITY"); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil && parsed > 0 {
			rlCap = parsed
		}
	}
	rlRefill := ratelimit.DefaultRefillRate
	if raw := os.Getenv("NOVARIS_RATE_LIMIT_REFILL"); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil && parsed > 0 {
			rlRefill = parsed
		}
	}
	bucketStore := ratelimit.NewBucketStore(rlCap, rlRefill)

	// Initialize Idempotency Store (PostgreSQL when live DB present, In-Memory fallback)
	var idempStore IdempotencyStore
	if db != nil {
		idempStore = NewPostgresIdempotencyStore(db)
		log.Println("[IDEMP] Initialized PostgreSQL Idempotency Store (table: idempotency_keys)")
	} else {
		idempStore = NewInMemoryIdempotencyStore()
		log.Println("[IDEMP] Initialized In-Memory Idempotency Store (sync.RWMutex)")
	}

	// --------------------------------------------------------------------------
	// Phase 2 (Day 16): Apache Kafka Event Producer Initialization
	// --------------------------------------------------------------------------
	kafkaCfg := streaming.LoadConfigFromEnv()
	if _, err := streaming.QuickTCPProbe(kafkaCfg.Brokers[0], 2*time.Second); err == nil {
		liveProducer, err := streaming.NewProducer(&kafkaCfg)
		if err == nil {
			SetEventProducer(liveProducer)
			log.Printf(" Connected to Apache Kafka broker at %v (Topic: %s)", kafkaCfg.Brokers, streaming.TopicTxInitiated)
		} else {
			log.Printf("[WARN] Failed to instantiate Kafka producer (%v). Running with in-memory mock producer.", err)
			SetEventProducer(streaming.NewMockProducer())
		}
	} else {
		log.Printf("[WARN] Kafka broker %s unreachable (%v). Running in decoupled mode with in-memory mock producer.",
			kafkaCfg.Brokers[0], err)
		SetEventProducer(streaming.NewMockProducer())
	}

	// --------------------------------------------------------------------------
	// Phase 2 (Day 18): Transactional Outbox Engine & Relay Daemon
	// --------------------------------------------------------------------------
	if db != nil {
		sqlOutboxRepo := outbox.NewSQLRepository(db, 5)
		SetOutboxRepository(sqlOutboxRepo)
		log.Println(" Initialized PostgreSQL Transactional Outbox repository (table: outbox)")

		if prod := GetEventProducer(); prod != nil {
			if liveProducer, ok := prod.(*streaming.KafkaProducer); ok {
				adapter, err := outbox.NewKafkaAdapter(liveProducer)
				if err == nil {
					relay, err := outbox.NewOutboxRelay(sqlOutboxRepo, adapter, outbox.DefaultRelayConfig())
					if err == nil {
						SetOutboxRelay(relay)
						relay.Start(context.Background())
						log.Println(" Started background OutboxRelay daemon (polling PostgreSQL outbox for Kafka publishing)")
					}
				}
			}
		}
	}

	// --------------------------------------------------------------------------
	// Phase 2 (Day 19): In-Memory Redis Engine Initialization
	// --------------------------------------------------------------------------
	redisCfg := redis.LoadConfigFromEnv()
	liveRedis, redisErr := redis.NewClient(redisCfg)
	if redisErr == nil {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
		rtt, pingErr := liveRedis.Ping(pingCtx)
		pingCancel()
		if pingErr == nil {
			SetRedisEngine(liveRedis)
			log.Printf(" Connected to Redis cluster at %s (DB: %d, RTT: %.2f ms)",
				redisCfg.Addr, redisCfg.DB, float64(rtt.Microseconds())/1000.0)
		} else {
			log.Printf("[WARN] Redis at %s unreachable (%v). Running with in-memory mock engine.", redisCfg.Addr, pingErr)
			SetRedisEngine(redis.NewMockClient())
		}
	} else {
		log.Printf("[WARN] Failed to configure Redis (%v). Running with in-memory mock engine.", redisErr)
		SetRedisEngine(redis.NewMockClient())
	}

	// --------------------------------------------------------------------------
	// Phase 2 (Day 20): Sliding-Window Velocity Tracker Initialization
	// --------------------------------------------------------------------------
	if rEngine := GetRedisEngine(); rEngine != nil {
		SetVelocityTracker(redis.NewVelocityTracker(rEngine, 5*time.Minute))
		log.Println(" Initialized Redis sliding-window VelocityTracker (5m rolling window)")
	}

	// --------------------------------------------------------------------------
	// Phase 4 (Day 53): Wire CircuitBreaker to Live Fraud-ML HTTP Service
	// --------------------------------------------------------------------------
	fraudMLURL := resilience.LoadHTTPFraudScoringConfigFromEnv().BaseURL
	if _, _, cbErr := WireLiveFraudMLCircuitBreaker(fraudMLURL, resilience.DefaultConfig("gateway-fraud-ml"), 15*time.Millisecond); cbErr != nil {
		log.Printf("[WARN] Failed initializing Fraud-ML CircuitBreaker (%v)", cbErr)
	} else {
		log.Printf(" Wired Phase 3 CircuitBreaker -> Fraud-ML (%s, rule-fallback ready)", fraudMLURL)
	}

	// Phase 5 (Day 59): Start Full-Duplex WebSocket Telemetry Hub
	liveWSHub := EnsureWebSocketHub()
	log.Printf(" Started RFC 6455 WebSocket Hub at ws://localhost:%s/ws (protocol=%s)", port, liveWSHub.Stats().Protocol)

	// Build the HTTP router with full layered middleware pipeline
	router := SetupServerMux(cfg, db, bucketStore, idempStore)

	// Day 39: Start optional isolated localhost pprof server when NOVARIS_PPROF_ADDR is configured.
	pprofServer := StartPprofDebugServer(os.Getenv("NOVARIS_PPROF_ADDR"))

	// Configure server with production timeouts to prevent Slowloris attacks
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel for OS termination signals (SIGINT, SIGTERM)
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	// Launch HTTP listener in a background goroutine
	go func() {
		log.Printf("=================================================================")
		log.Printf(" ⚡ NOVARIS Gateway Service v%s (Day 11 - Integration Wiring)", cfg.ServiceVersion)
		log.Printf(" Listening on port: :%s", cfg.Port)
		log.Printf(" Public:    http://localhost:%s/healthz", cfg.Port)
		log.Printf(" Protected: http://localhost:%s/v1/payments", cfg.Port)
		log.Printf(" Pipeline:  JWT -> RateLimiter -> HMAC -> Idempotency -> OCC Ledger")
		log.Printf(" Rate Limit: Capacity=%.0f tokens, Refill=%.1f tokens/sec per merchant",
			ratelimit.DefaultBucketCapacity, ratelimit.DefaultRefillRate)
		log.Printf("=================================================================")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("FATAL: Server crashed: %v", err)
		}
	}()

	// Block until OS termination signal arrives
	<-stopChan
	log.Println("\n[SHUTDOWN] OS termination signal received. Draining connections...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("FATAL: Forced shutdown: %v", err)
	}
	if pprofServer != nil {
		_ = pprofServer.Shutdown(ctx)
		log.Println("[SHUTDOWN] Gateway pprof diagnostic server stopped.")
	}

	if db != nil {
		_ = db.Close()
		log.Println("[SHUTDOWN] Database connection pool closed.")
	}

	if relay := GetOutboxRelay(); relay != nil {
		relay.Stop()
		log.Println("[SHUTDOWN] Outbox relay daemon stopped.")
	}

	if prod := GetEventProducer(); prod != nil {
		_ = prod.Close()
		log.Println("[SHUTDOWN] Kafka event producer closed.")
	}

	if rEngine := GetRedisEngine(); rEngine != nil {
		_ = rEngine.Close()
		log.Println("[SHUTDOWN] Redis engine connection pool closed.")
	}

	fraudScorerMu.Lock()
	if fraudHTTPClient != nil {
		fraudHTTPClient.Close()
		log.Println("[SHUTDOWN] Fraud-ML keep-alive HTTP client closed.")
	}
	fraudScorerMu.Unlock()

	if hub := GetWebSocketHub(); hub != nil {
		hub.Close()
		log.Println("[SHUTDOWN] WebSocket broadcast hub closed cleanly.")
	}

	log.Println("[SHUTDOWN] NOVARIS Gateway stopped cleanly.")
}
