// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 32: Fraud Breaker Shell)
// FILE: services/gateway/internal/resilience/fraud_scorer.go
// ==============================================================================
//
// 📚 LAB L2 ARCHITECTURE: CIRCUIT BREAKER SHELL AROUND THE FUTURE FRAUD-SCORING CALL:
//
// Looking at `docs/adr/0011` and `docs/adr/0012` (Day 29 CAP Classification):
//   - In Phase 4 (Weeks 7–8), NOVARIS introduces the Python ONNX/XGBoost Fraud Engine
//     (`services/fraud-ml`) running with a strict `< 15ms` inference SLA.
//   - Today (Day 32, Phase 3 Lab L2), we build the Go Gateway Circuit Breaker Shell
//     wrapping `FraudScoringClient` BEFORE Phase 4 ML pods are even attached!
//
// 🛡️ CAP / AP GRACEFUL DEGRADATION GUARANTEE WHEN THE BREAKER TRIPS OPEN:
//   When ML inference crashes or spikes past latency budgets:
//     1. Failures trip the CircuitBreaker from `CLOSED` -> `OPEN`.
//     2. Subsequent checkout requests hit `ErrCircuitOpen` in < 1 microsecond without
//        burning TCP sockets or starving Gateway worker pools!
//     3. `ResilientFraudScorer.EvaluateWithFallback()` catches `ErrCircuitOpen` /
//        timeouts automatically and runs our deterministic rule-based perimeter fallback:
//          - Normal small/medium low-velocity transfer -> `DecisionCleared` (`FallbackUsed=true`)
//          - Large amount (`>= $5,000`) or extreme burst velocity (`>= 10 tx/5m`) -> `DecisionReview`
//        Wait-free safety with ZERO platform downtime!
// ==============================================================================

package resilience

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// FraudDecision matches ADR-0011's canonical risk decision thresholds cleanly.
type FraudDecision string

const (
	DecisionCleared  FraudDecision = "CLEARED"  // Risk Score < 70 -> proceed to Kafka/Ledger
	DecisionReview   FraudDecision = "REVIEW"   // Risk Score 70..89 or degraded high-value hold
	DecisionDeclined FraudDecision = "DECLINED" // Risk Score >= 90 -> reject transaction immediately
)

// FraudScoreRequest carries transactional + Day 25 Redis velocity + Day 51 Feast features into Phase 4 scoring.
// All Day 48/50/51 extensions use `omitempty` so Day 32–41 callers remain 100% backward-compatible.
type FraudScoreRequest struct {
	TransactionID  string             `json:"transaction_id"`
	AccountID      string             `json:"account_id"`
	AmountCents    int64              `json:"amount_cents"`
	Velocity5M     int64              `json:"velocity_5m"`
	Velocity1H     int64              `json:"velocity_1h"`
	DeviceTrust    string             `json:"device_trust,omitempty"`
	IPLatitude     *float64           `json:"ip_latitude,omitempty"`
	IPLongitude    *float64           `json:"ip_longitude,omitempty"`
	TimeSeconds    *float64           `json:"time_seconds,omitempty"`
	UseFeastOnline bool               `json:"use_feast_online,omitempty"`
	Features       []float64          `json:"features,omitempty"`
	RawTabular     map[string]float64 `json:"raw_tabular,omitempty"`
}

// ShapFactor mirrors services/fraud-ml/app/schemas.py::ShapFeatureFactor (`Day 50`).
type ShapFactor struct {
	Feature               string  `json:"feature"`
	HumanLabel            string  `json:"human_label"`
	FeatureValue          float64 `json:"feature_value"`
	ShapLogOdds           float64 `json:"shap_log_odds"`
	ProbabilityDeltaPct   float64 `json:"probability_delta_pct"`
	AbsImportanceSharePct float64 `json:"abs_importance_share_pct"`
	Direction             string  `json:"direction"`
}

// FraudScoreResponse captures the ML risk score, decision verdict, TreeSHAP drivers, and CircuitBreaker metadata.
type FraudScoreResponse struct {
	TransactionID       string        `json:"transaction_id"`
	RiskScore           float64       `json:"risk_score"`
	Decision            FraudDecision `json:"decision"`
	FallbackUsed        bool          `json:"fallback_used"`
	BreakerState        State         `json:"breaker_state"`
	Source              string        `json:"source"` // "ml-onnx-model", "ml-onnx-model+shap", or "circuit-fallback-guard"
	ModelVersion        string        `json:"model_version,omitempty"`
	InferenceMs         float64       `json:"inference_ms,omitempty"`
	ShapBaseValue       float64       `json:"shap_base_value,omitempty"`
	ShapBaselineRiskPct float64       `json:"shap_baseline_risk_pct,omitempty"`
	ExplanationFactors  []ShapFactor  `json:"explanation_factors,omitempty"`
	ExplanationSummary  string        `json:"explanation_summary,omitempty"`
	ExplanationMs       float64       `json:"explanation_ms,omitempty"`
}

// FraudScoringClient abstracts any downstream fraud-scoring transport (HTTP/gRPC Phase 4 Python pod
// or hermetic chaos mock).
type FraudScoringClient interface {
	ScoreTransaction(ctx context.Context, req FraudScoreRequest) (FraudScoreResponse, error)
}

// ResilientFraudScorer wraps a downstream `FraudScoringClient` inside a Day 32 `CircuitBreaker`
// with per-call SLA timeout enforcement and deterministic AP fallback protection.
type ResilientFraudScorer struct {
	client      FraudScoringClient
	breaker     *CircuitBreaker
	callTimeout time.Duration
}

// NewResilientFraudScorer constructs the production safety shell wrapping future Fraud ML inference.
func NewResilientFraudScorer(client FraudScoringClient, breaker *CircuitBreaker, callTimeout time.Duration) (*ResilientFraudScorer, error) {
	if client == nil {
		return nil, errors.New("resilience: FraudScoringClient cannot be nil")
	}
	if breaker == nil {
		return nil, errors.New("resilience: CircuitBreaker cannot be nil")
	}
	if callTimeout <= 0 {
		callTimeout = 15 * time.Millisecond // Matches ADR-0011 `<15ms` ML SLA
	}
	return &ResilientFraudScorer{
		client:      client,
		breaker:     breaker,
		callTimeout: callTimeout,
	}, nil
}

// Breaker exposes underlying FSM telemetry cleanly for diagnostics and CLI audits.
func (s *ResilientFraudScorer) Breaker() *CircuitBreaker {
	return s.breaker
}

// ScoreStrict invokes the downstream fraud model through the CircuitBreaker WITHOUT fallback,
// returning `ErrCircuitOpen` directly whenever the breaker is tripped OPEN.
func (s *ResilientFraudScorer) ScoreStrict(ctx context.Context, req FraudScoreRequest) (FraudScoreResponse, error) {
	return Execute(s.breaker, ctx, func(opCtx context.Context) (FraudScoreResponse, error) {
		cCtx, cancel := context.WithTimeout(opCtx, s.callTimeout)
		defer cancel()

		resp, err := s.client.ScoreTransaction(cCtx, req)
		if err != nil {
			return FraudScoreResponse{}, err
		}
		resp.BreakerState = StateClosed
		if resp.Source == "" {
			resp.Source = "ml-onnx-model"
		}
		return resp, nil
	})
}

// EvaluateWithFallback calls downstream scoring via the CircuitBreaker and seamlessly falls back
// to deterministic baseline fraud rules whenever the breaker is OPEN or a call fails/times out.
//
// ⚙️ Fallback Heuristic Rules (AP Availability Perimeter):
//   - Amount >= $5,000.00 (500,000 cents) OR 5-min velocity >= 10 tx -> hold in `REVIEW` (75.0 risk)
//   - Standard low-velocity payment                                   -> `CLEARED` (12.0 baseline risk)
func (s *ResilientFraudScorer) EvaluateWithFallback(ctx context.Context, req FraudScoreRequest) FraudScoreResponse {
	resp, err := s.ScoreStrict(ctx, req)
	if err == nil {
		return resp
	}

	// Deterministic safe fallback preserving checkout uptime while quarantining risky anomalies:
	decision := DecisionCleared
	score := 12.0
	if req.AmountCents >= 500000 || req.Velocity5M >= 10 {
		decision = DecisionReview
		score = 75.0
	}

	return FraudScoreResponse{
		TransactionID: req.TransactionID,
		RiskScore:     score,
		Decision:      decision,
		FallbackUsed:  true,
		BreakerState:  s.breaker.State(),
		Source:        "circuit-fallback-guard",
	}
}

// ==============================================================================
// HERMETIC FAULT-INJECTABLE FRAUD CLIENT SIMULATOR (Lab L3 Fault Injection)
// ==============================================================================

// FaultMode tunes simulated downstream ML service behavior cleanly offline.
type FaultMode string

const (
	FaultHealthy          FaultMode = "HEALTHY"
	FaultDownstream503    FaultMode = "DOWNSTREAM_503"
	FaultLatencyTimeout   FaultMode = "LATENCY_TIMEOUT"
)

// SimulatedFraudClient models Phase 4 ML inference with thread-safe dynamic fault injection,
// tracking total invocations reaching the downstream server (proving OPEN short-circuiting = 0 calls!).
type SimulatedFraudClient struct {
	mu           sync.RWMutex
	mode         FaultMode
	latency      time.Duration
	invocations  atomic.Int64
}

// NewSimulatedFraudClient instantiates a healthy simulated Fraud ML endpoint.
func NewSimulatedFraudClient() *SimulatedFraudClient {
	return &SimulatedFraudClient{mode: FaultHealthy}
}

// SetMode switches fault behavior dynamically (e.g. Healthy -> Downstream503 -> Healthy) during tests.
func (c *SimulatedFraudClient) SetMode(mode FaultMode, latency time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = mode
	c.latency = latency
}

// Invocations returns exact downstream RPC executions attempted (must NOT grow while breaker is OPEN!).
func (c *SimulatedFraudClient) Invocations() int64 {
	return c.invocations.Load()
}

// ScoreTransaction executes deterministic risk scoring or injected chaos failures.
func (c *SimulatedFraudClient) ScoreTransaction(ctx context.Context, req FraudScoreRequest) (FraudScoreResponse, error) {
	// Atomically count EVERY RPC that reaches the downstream server.
	// When the CircuitBreaker trips OPEN, `ScoreStrict` rejects calls BEFORE `Execute` runs this function,
	// so `c.invocations` remains frozen — proving downstream zero-load shedding.
	c.invocations.Add(1)

	c.mu.RLock()
	mode := c.mode
	lat := c.latency
	c.mu.RUnlock()

	// Simulate slow network / overloaded ML inference latency while strictly honoring `ctx.Done()` deadlines.
	if lat > 0 {
		timer := time.NewTimer(lat)
		select {
		case <-ctx.Done():
			// Always stop unused timers immediately to avoid leaking timer heap objects under timeout load.
			timer.Stop()
			return FraudScoreResponse{}, fmt.Errorf("fraud-ml upstream timeout after %v: %w", lat, ctx.Err())
		case <-timer.C:
		}
	}

	// Deterministic chaos fault branches: HTTP 503 outage vs inference worker timeout.
	if mode == FaultDownstream503 {
		return FraudScoreResponse{}, errors.New("fraud-ml: 503 Service Unavailable (ONNX runtime overloaded)")
	}
	if mode == FaultLatencyTimeout {
		return FraudScoreResponse{}, errors.New("fraud-ml: deadline exceeded waiting for inference worker")
	}

	// Healthy path: mimic Phase 4 ADR-0011 fraud decision bands (<70 CLEARED, 70..89 REVIEW, >=90 DECLINED).
	score := 15.0
	decision := DecisionCleared
	if req.AmountCents >= 1000000 || req.Velocity5M >= 20 {
		score = 94.0
		decision = DecisionDeclined
	} else if req.AmountCents >= 300000 || req.Velocity5M >= 8 {
		score = 78.0
		decision = DecisionReview
	}

	return FraudScoreResponse{
		TransactionID: req.TransactionID,
		RiskScore:     score,
		Decision:      decision,
		FallbackUsed:  false,
		Source:        "ml-onnx-model",
	}, nil
}
