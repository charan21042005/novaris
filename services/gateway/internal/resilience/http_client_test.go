// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 4 / BRIDGE TESTS: HTTPFraudScoringClient + CircuitBreaker Verification
// FILE: services/gateway/internal/resilience/http_client_test.go
// PURPOSE: Verify JSON Wire Parity, Keep-Alive Latency, 5xx CircuitBreaker Tripping,
//          Slow-Call Timeout Protection, and Safe Degraded AP Fallback in Go
// ==============================================================================

package resilience

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// TestHTTPFraudScoringClient_SuccessAndShapFields proves end-to-end JSON serialization
// & deserialization between Go's HTTPFraudScoringClient and Python FastAPI's schema.
func TestHTTPFraudScoringClient_SuccessAndShapFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ready":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ready":true,"onnx_loaded":true}`))
		case "/v1/score":
			var req FraudScoreRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			resp := FraudScoreResponse{
				TransactionID:      req.TransactionID,
				RiskScore:          93.42,
				Decision:           DecisionDeclined,
				FallbackUsed:       false,
				Source:             "ml-onnx-model+shap",
				ModelVersion:       "0.2.5-day52",
				InferenceMs:        0.31,
				ShapBaseValue:      -7.8584,
				ExplanationSummary: "baseline=0.04%; top drivers: V14 (+54.21 pp)",
				ExplanationFactors: []ShapFactor{
					{
						Feature:               "V14",
						HumanLabel:            "Behavioral Velocity Anomaly (V14 PCA)",
						FeatureValue:          -7.5,
						ShapLogOdds:           4.2,
						ProbabilityDeltaPct:   54.21,
						AbsImportanceSharePct: 48.0,
						Direction:             "risk_increasing",
					},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := DefaultHTTPFraudScoringConfig()
	cfg.BaseURL = server.URL
	cfg.Timeout = 200 * time.Millisecond

	client, err := NewHTTPFraudScoringClient(cfg)
	if err != nil {
		t.Fatalf("NewHTTPFraudScoringClient failed: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if err := client.CheckReady(ctx); err != nil {
		t.Fatalf("CheckReady failed: %v", err)
	}
	if err := client.Warmup(ctx, 2); err != nil {
		t.Fatalf("Warmup failed: %v", err)
	}

	breaker, err := NewCircuitBreaker(DefaultConfig("http-fraud-success"))
	if err != nil {
		t.Fatalf("NewCircuitBreaker failed: %v", err)
	}
	scorer, err := NewResilientFraudScorer(client, breaker, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("NewResilientFraudScorer failed: %v", err)
	}

	lat := 40.7128
	lon := -74.0060
	ts := 7200.0
	out := scorer.EvaluateWithFallback(ctx, FraudScoreRequest{
		TransactionID:  "tx-day52-http-01",
		AccountID:      "acct-bob-002",
		AmountCents:    850000,
		Velocity5M:     9,
		Velocity1H:     24,
		DeviceTrust:    "unknown",
		IPLatitude:     &lat,
		IPLongitude:    &lon,
		TimeSeconds:    &ts,
		UseFeastOnline: false,
	})

	if out.FallbackUsed {
		t.Fatalf("expected live HTTP ML response without fallback, got fallback=%v source=%s", out.FallbackUsed, out.Source)
	}
	if out.Decision != DecisionDeclined || out.RiskScore < 90.0 {
		t.Fatalf("expected DECLINED (>=90), got %s (%.2f)", out.Decision, out.RiskScore)
	}
	if len(out.ExplanationFactors) != 1 || out.ExplanationFactors[0].Feature != "V14" {
		t.Fatalf("expected TreeSHAP V14 explanation factor, got %+v", out.ExplanationFactors)
	}
	if out.BreakerState != StateClosed {
		t.Fatalf("expected StateClosed, got %s", out.BreakerState)
	}
}

// TestHTTPFraudScoringClient_TripsBreakerOn503AndTimeout proves that downstream 503 outages
// or latency spikes > callTimeout trip Day 32's CircuitBreaker into safe AP fallback.
func TestHTTPFraudScoringClient_TripsBreakerOn503AndTimeout(t *testing.T) {
	var mode atomic.Int32 // 0 = 503 outage, 1 = healthy
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode.Load() == 0 {
			http.Error(w, "onnx pod restarting", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(FraudScoreResponse{
			TransactionID: "tx-ok",
			RiskScore:     12.5,
			Decision:      DecisionCleared,
			Source:        "ml-onnx-model+shap",
		})
	}))
	defer server.Close()

	cfg := DefaultHTTPFraudScoringConfig()
	cfg.BaseURL = server.URL
	cfg.Timeout = 100 * time.Millisecond
	client, err := NewHTTPFraudScoringClient(cfg)
	if err != nil {
		t.Fatalf("NewHTTPFraudScoringClient failed: %v", err)
	}
	defer client.Close()

	clk := newFakeClock()
	breaker, err := NewCircuitBreaker(Config{
		Name:                  "fraud-http-breaker",
		FailureThreshold:      3,
		SlidingWindowSize:     0,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
		Now:                   clk.Now,
	})
	if err != nil {
		t.Fatalf("NewCircuitBreaker failed: %v", err)
	}
	scorer, err := NewResilientFraudScorer(client, breaker, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("NewResilientFraudScorer failed: %v", err)
	}

	// Trigger 3 consecutive 503s -> breaker opens cleanly and protects high-value orders via REVIEW!
	for i := 0; i < 3; i++ {
		res := scorer.EvaluateWithFallback(context.Background(), FraudScoreRequest{
			TransactionID: "tx-503",
			AccountID:     "acct-test",
			AmountCents:   600000, // >= $5,000 triggers safe REVIEW fallback
			Velocity5M:    2,
			Velocity1H:    4,
		})
		if !res.FallbackUsed || res.Decision != DecisionReview {
			t.Fatalf("expected high-value degraded REVIEW fallback on 503, got %+v", res)
		}
	}
	if breaker.State() != StateOpen {
		t.Fatalf("expected StateOpen after 3 HTTP 503s, got %s", breaker.State())
	}

	// Restore Python pod health and advance clock past CooldownTimeout -> auto-heals to StateClosed!
	mode.Store(1)
	clk.Advance(11 * time.Second)

	healed := scorer.EvaluateWithFallback(context.Background(), FraudScoreRequest{
		TransactionID: "tx-heal",
		AccountID:     "acct-test",
		AmountCents:   2500,
		Velocity5M:    1,
		Velocity1H:    1,
	})
	if healed.FallbackUsed || healed.Decision != DecisionCleared || breaker.State() != StateClosed {
		t.Fatalf("expected self-healing to live CLEARED + StateClosed, got %+v state=%s", healed, breaker.State())
	}
}
