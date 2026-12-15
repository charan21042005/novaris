// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 INTEGRATION: Blueprint 0-30 / 30-70 / 70-100 Thresholds (`Day 54`)
// FILE: services/gateway/thresholds_day54_test.go
// PURPOSE: Prove Live Go Gateway `POST /v1/payments` Enforces Calibrated NOVARIS
//          Blueprint Score Bands (`0-30 CLEARED -> 200`, `30-70 REVIEW -> 200 + Header`,
//          `70-100 DECLINED -> HTTP 403`) Across Boundary Scores & Keep-Alive HTTP
// ==============================================================================

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func classifyBlueprintScoreForGatewayTest(riskScore float64) resilience.FraudDecision {
	if riskScore >= 70.0 {
		return resilience.DecisionDeclined
	}
	if riskScore >= 30.0 {
		return resilience.DecisionReview
	}
	return resilience.DecisionCleared
}

func TestDay54_GatewayEnforcesBlueprint0To30To70To100Bands(t *testing.T) {
	// Save & restore shared gateway hooks cleanly so prior Day 1–53 tests remain isolated:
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

	// Simulated Fraud-ML service mapping payment amounts to exact Day 54 boundary scores:
	//   $25.00 (2500c) -> 29.99 -> CLEARED
	//   $45.00 (4500c) -> 30.00 -> REVIEW (exact lower review boundary!)
	//   $69.00 (6900c) -> 69.99 -> REVIEW (exact upper review boundary!)
	//   $70.00 (7000c) -> 70.00 -> DECLINED (exact lower decline boundary!)
	//   $1500  (150000c) -> 96.40 -> DECLINED
	mlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ready":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ready":true,"onnx_loaded":true,"shap_loaded":true}`))
		case "/v1/score":
			var req resilience.FraudScoreRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			score := 12.50
			switch req.AmountCents {
			case 2500:
				score = 29.99
			case 4500:
				score = 30.00
			case 6900:
				score = 69.99
			case 7000:
				score = 70.00
			case 150000:
				score = 96.40
			}
			dec := classifyBlueprintScoreForGatewayTest(score)
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Score-Bands", "0-30/30-70/70-100")
			_ = json.NewEncoder(w).Encode(resilience.FraudScoreResponse{
				TransactionID: req.TransactionID,
				RiskScore:     score,
				Decision:      dec,
				FallbackUsed:  false,
				Source:        "ml-onnx-model",
				ModelVersion:  "0.2.7-day54",
				InferenceMs:   0.31,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mlServer.Close()

	httpClient, _, err := WireLiveFraudMLCircuitBreaker(
		mlServer.URL,
		resilience.Config{
			Name:                  "day54-threshold-breaker",
			FailureThreshold:      3,
			CooldownTimeout:       15 * time.Second,
			HalfOpenMaxProbes:     1,
			HalfOpenSuccessTarget: 1,
		},
		40*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("WireLiveFraudMLCircuitBreaker failed: %v", err)
	}
	defer httpClient.Close()

	harness := newTestServerHarness(t, 100.0, 50.0)
	defer harness.Server.Close()

	cases := []struct {
		name           string
		amountCents    int64
		wantStatus     int
		wantDecision   string
		wantRespStatus string
	}{
		{"Lower Approve Edge (29.99)", 2500, http.StatusOK, "CLEARED", "initiated"},
		{"Exact Review Entry (30.00)", 4500, http.StatusOK, "REVIEW", "initiated"},
		{"Upper Review Edge (69.99)", 6900, http.StatusOK, "REVIEW", "initiated"},
		{"Exact Decline Entry (70.00)", 7000, http.StatusForbidden, "DECLINED", "declined"},
		{"Deep Fraud Tail (96.40)", 150000, http.StatusForbidden, "DECLINED", "declined"},
	}

	for _, tc := range cases {
		bodyBytes, _ := json.Marshal(map[string]interface{}{
			"amount_cents": tc.amountCents,
			"recipient":    "c0000000-0000-0000-0000-000000000002",
			"currency":     "USD",
			"device_trust": "trusted",
		})
		req := buildFullStackRequest(t, harness.Server.URL, "merchant_day54", "idem-d54-"+uuid.New().String(), bodyBytes, 0, false)
		resp, doErr := harness.Client.Do(req)
		if doErr != nil {
			t.Fatalf("%s request failed: %v", tc.name, doErr)
		}
		var out PaymentResponse
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()

		hdrDec := resp.Header.Get("X-Novaris-Fraud-Decision")
		if resp.StatusCode != tc.wantStatus || hdrDec != tc.wantDecision || out.FraudDecision != tc.wantDecision || out.Status != tc.wantRespStatus {
			t.Fatalf("%s mismatch: got status=%d header=%q body.decision=%q body.status=%q, want status=%d decision=%q status=%q",
				tc.name, resp.StatusCode, hdrDec, out.FraudDecision, out.Status, tc.wantStatus, tc.wantDecision, tc.wantRespStatus)
		}
	}
}
