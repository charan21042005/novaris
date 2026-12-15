// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 INTEGRATION: Real Gateway Circuit Breaker Wiring (`Day 53`)
// FILE: services/gateway/circuitbreaker_day53_test.go
// PURPOSE: Connect Phase 3's `CircuitBreaker` Directly to Live Fraud-Scoring HTTP Calls
//          Inside `POST /v1/payments`, Simulate Real Service Failure (`503` + Latency Tarpit),
//          Confirm Seamless Rule-Based Fallback (`CLEARED` / `REVIEW` / `DECLINED`)
//          and Verify Automatic Half-Open -> Closed Self-Healing + Telemetry Endpoint
// ==============================================================================

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func TestDay53_GatewayCircuitBreaker_ConnectsRealCallAndFallsBackToRulesOnFailure(t *testing.T) {
	// Save & restore globals cleanly so sibling Phase 1–3 tests remain isolated:
	prevScorer := GetFraudScorer()
	prevEvtMode := IsEventDrivenSettlementEnabled()
	prevProd := GetEventProducer()
	prevVT := GetVelocityTracker()
	defer func() {
		SetFraudScorer(prevScorer)
		SetEventDrivenSettlement(prevEvtMode)
		SetEventProducer(prevProd)
		SetVelocityTracker(prevVT)
	}()

	SetEventDrivenSettlement(true)
	SetEventProducer(streaming.NewMockProducer())
	SetVelocityTracker(redis.NewVelocityTracker(redis.NewMockClient(), 5*time.Minute))

	// Simulated Fraud-ML HTTP microservice:
	//   mode 0 -> healthy real ML scoring (< 70 CLEARED, >= 90 DECLINED)
	//   mode 1 -> HTTP 503 Service Unavailable
	//   mode 2 -> slow latency tarpit (> 20ms timeout)
	var mlMode atomic.Int32
	var mlHits atomic.Int64
	mlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ready":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ready":true,"onnx_loaded":true,"shap_loaded":true}`))
		case "/v1/score":
			mlHits.Add(1)
			m := mlMode.Load()
			if m == 1 {
				http.Error(w, "simulated ml pod failure (503)", http.StatusServiceUnavailable)
				return
			}
			if m == 2 {
				time.Sleep(60 * time.Millisecond)
			}
			var req resilience.FraudScoreRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			score := 6.5
			dec := resilience.DecisionCleared
			if req.AmountCents >= 800000 {
				score = 94.5
				dec = resilience.DecisionDeclined
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resilience.FraudScoreResponse{
				TransactionID: req.TransactionID,
				RiskScore:     score,
				Decision:      dec,
				FallbackUsed:  false,
				Source:        "ml-onnx-model",
				ModelVersion:  "0.2.6-day53",
				InferenceMs:   0.35,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mlServer.Close()

	// Virtual clock + real HTTPFraudScoringClient wired directly into Gateway!
	var clkMu sync.Mutex
	virtualNow := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	clk := func() time.Time {
		clkMu.Lock()
		defer clkMu.Unlock()
		return virtualNow
	}

	httpClient, scorer, err := WireLiveFraudMLCircuitBreaker(
		mlServer.URL,
		resilience.Config{
			Name:                  "day53-gateway-breaker",
			FailureThreshold:      3,
			CooldownTimeout:       12 * time.Second,
			HalfOpenMaxProbes:     1,
			HalfOpenSuccessTarget: 1,
			Now:                   clk,
		},
		25*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("WireLiveFraudMLCircuitBreaker failed: %v", err)
	}
	defer httpClient.Close()

	// Reset warmup counts? No — warmup called live /v1/score cleanly while CLOSED!
	warmupHits := mlHits.Load()
	harness := newTestServerHarness(t, 100.0, 50.0)
	defer harness.Server.Close()

	sendPayment := func(amountCents int64, deviceTrust string) (int, PaymentResponse) {
		bodyMap := map[string]interface{}{
			"amount_cents": amountCents,
			"recipient":    "c0000000-0000-0000-0000-000000000002",
			"currency":     "USD",
		}
		if deviceTrust != "" {
			bodyMap["device_trust"] = deviceTrust
		}
		bodyBytes, _ := json.Marshal(bodyMap)
		req := buildFullStackRequest(t, harness.Server.URL, "merchant_day53", "idem-"+uuid.New().String(), bodyBytes, 0, false)
		resp, doErr := harness.Client.Do(req)
		if doErr != nil {
			t.Fatalf("gateway request failed: %v", doErr)
		}
		defer resp.Body.Close()
		var out PaymentResponse
		if decErr := json.NewDecoder(resp.Body).Decode(&out); decErr != nil {
			t.Fatalf("decode PaymentResponse failed: %v", decErr)
		}
		return resp.StatusCode, out
	}

	// --------------------------------------------------------------------------
	// Phase 1: Healthy Live ML Scoring (`CLOSED`)
	// --------------------------------------------------------------------------
	status, okPay := sendPayment(2500, "trusted")
	if status != http.StatusOK || okPay.FallbackUsed == nil || *okPay.FallbackUsed || okPay.FraudDecision != "CLEARED" || okPay.FraudSource != "ml-onnx-model" {
		t.Fatalf("expected live ML CLEARED response, got status=%d resp=%+v", status, okPay)
	}

	statusBlock, blkPay := sendPayment(900000, "untrusted")
	if statusBlock != http.StatusForbidden || blkPay.FraudDecision != "DECLINED" || blkPay.FallbackUsed == nil || *blkPay.FallbackUsed {
		t.Fatalf("expected live ML HTTP 403 DECLINED before settlement, got status=%d resp=%+v", statusBlock, blkPay)
	}

	// --------------------------------------------------------------------------
	// Phase 2: Simulated HTTP 503 Failure -> Trips Breaker OPEN -> Falls Back to Rules!
	// --------------------------------------------------------------------------
	mlMode.Store(1) // Real downstream ML server now throws HTTP 503!
	hitsBeforeOutage := mlHits.Load()

	// Send 6 payments across low/medium/critical rule bands:
	// First 3 fail with 503 and trip OPEN; next 3 NEVER touch failing ML server!
	s1, fbClear := sendPayment(1800, "trusted")
	if s1 != http.StatusOK || fbClear.FallbackUsed == nil || !*fbClear.FallbackUsed || fbClear.FraudDecision != "CLEARED" || fbClear.FraudSource != "circuit-fallback-guard" {
		t.Fatalf("expected rule-based fallback CLEARED on outage, got status=%d resp=%+v", s1, fbClear)
	}

	s2, fbReview := sendPayment(750000, "trusted") // >= $5,000 -> fallback holds in REVIEW!
	if s2 != http.StatusOK || fbReview.FallbackUsed == nil || !*fbReview.FallbackUsed || fbReview.FraudDecision != "REVIEW" {
		t.Fatalf("expected rule-based fallback REVIEW on $7,500 outage, got status=%d resp=%+v", s2, fbReview)
	}

	s3, fbUntrusted := sendPayment(150000, "untrusted") // $1,500 + untrusted -> rule triggers REVIEW & trips 3rd error OPEN!
	if s3 != http.StatusOK || fbUntrusted.FallbackUsed == nil || !*fbUntrusted.FallbackUsed || fbUntrusted.FraudDecision != "REVIEW" || fbUntrusted.BreakerState != "OPEN" {
		t.Fatalf("expected breaker OPEN + untrusted fallback REVIEW on 3rd failure, got status=%d resp=%+v", s3, fbUntrusted)
	}

	// Now breaker is strictly OPEN: $30,000 whale MUST fall back to DECLINED (`HTTP 403`) with 0 downstream ML hits!
	s4, fbWhale := sendPayment(3000000, "trusted")
	if s4 != http.StatusForbidden || fbWhale.FraudDecision != "DECLINED" || fbWhale.FallbackUsed == nil || !*fbWhale.FallbackUsed || fbWhale.BreakerState != "OPEN" {
		t.Fatalf("expected rule-based whale DECLINED (`HTTP 403`) while OPEN, got status=%d resp=%+v", s4, fbWhale)
	}

	// Low-dollar order while OPEN -> rule clears with 0 ML RPCs!
	s5, fbFast := sendPayment(999, "trusted")
	if s5 != http.StatusOK || fbFast.FraudDecision != "CLEARED" || fbFast.BreakerState != "OPEN" {
		t.Fatalf("expected fast rule CLEARED while OPEN, got status=%d resp=%+v", s5, fbFast)
	}

	if outageHits := mlHits.Load() - hitsBeforeOutage; outageHits != 3 {
		t.Fatalf("expected exact 3 downstream 503 hits to open breaker (and 0 thereafter), got %d (warmup=%d)", outageHits, warmupHits)
	}

	// Verify GET /v1/resilience/status exposes wired CircuitBreaker + fallback telemetry!
	statResp, err := harness.Client.Get(harness.Server.URL + "/v1/resilience/status")
	if err != nil || statResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/resilience/status failed: err=%v status=%v", err, statResp)
	}
	var telemetry struct {
		Wired bool                   `json:"wired"`
		Stats resilience.ScorerStats `json:"stats"`
	}
	_ = json.NewDecoder(statResp.Body).Decode(&telemetry)
	statResp.Body.Close()
	if !telemetry.Wired || telemetry.Stats.FallbackCount != 5 || telemetry.Stats.BreakerSnapshot.State != resilience.StateOpen {
		t.Fatalf("unexpected /v1/resilience/status telemetry: %+v", telemetry)
	}

	// --------------------------------------------------------------------------
	// Phase 3: Restore ML Service + Advance Virtual Clock -> Self-Heals Back to CLOSED!
	// --------------------------------------------------------------------------
	mlMode.Store(0)
	clkMu.Lock()
	virtualNow = virtualNow.Add(13 * time.Second)
	clkMu.Unlock()

	sHeal, healedPay := sendPayment(2200, "trusted")
	if sHeal != http.StatusOK || healedPay.FallbackUsed == nil || *healedPay.FallbackUsed || healedPay.BreakerState != "CLOSED" || healedPay.FraudSource != "ml-onnx-model" {
		t.Fatalf("expected auto-recovery back to live ML CLEARED + CLOSED, got status=%d resp=%+v", sHeal, healedPay)
	}
	if scorer.Breaker().State() != resilience.StateClosed {
		t.Fatalf("expected final CircuitBreaker state CLOSED, got %s", scorer.Breaker().State())
	}
}
