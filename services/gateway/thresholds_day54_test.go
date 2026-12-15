// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 INTEGRATION: Blueprint 0-30 / 30-70 / 70-100 Thresholds (`Day 54`)
// FILE: services/gateway/thresholds_day54_test.go
// PURPOSE: Prove Live Go Gateway `POST /v1/payments` Enforces Calibrated NOVARIS
//          Blueprint Score Bands (`0-30 CLEARED -> 200`, `30-70 REVIEW -> 200 + Header`,
//          `70-100 DECLINED -> HTTP 403`) Across Boundary Scores & Keep-Alive HTTP
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE & FINTECH GATEWAY PRIMER:
//
// Why does a payment API Gateway enforce THREE distinct outcomes instead of just Accept/Reject?
//   1. `0 <= RiskScore < 30` (`CLEARED` -> HTTP `200 OK`):
//      99.85% of real-world transactions sit here. Money flows straight into Kafka (`novaris.tx.initiated`)
//      and PostgreSQL double-entry settlement with zero user friction.
//   2. `30 <= RiskScore < 70` (`REVIEW` -> HTTP `200 OK` + `X-Novaris-Fraud-Decision: REVIEW`):
//      Ambiguous risk zone matching Day 5's PostgreSQL `fraud_reviews` schema (`migrations/002`).
//      Rather than causing false-decline churn on innocent buyers, NOVARIS flags the decision cleanly
//      for downstream compliance triage & analyst inspection alongside Day 50 TreeSHAP factors!
//   3. `70 <= RiskScore <= 100` (`DECLINED` -> HTTP `403 Forbidden`):
//      High-confidence fraud (Precision = 94.07% on Kaggle holdout) stops BEFORE touching Kafka or ledger
//      balances, protecting merchants from chargeback losses!
//
// 🔍 WHAT THIS INTEGRATION TEST VERIFIES:
//   - Exercises all 5 Defense-in-Depth Gateway security layers (`JWT -> RateLimit -> HMAC -> Idempotency -> CircuitBreaker`)
//   - Probes exact half-open boundary scores (`29.99`, `30.00`, `69.99`, `70.00`, `96.40`) over real loopback HTTP!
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

// classifyBlueprintScoreForGatewayTest mirrors `services/fraud-ml/app/score_bands.py` cleanly:
//   - `[0, 30)`   -> CLEARED
//   - `[30, 70)`  -> REVIEW
//   - `[70, 100]` -> DECLINED
// Notice strict `>= 70.0` check runs BEFORE `>= 30.0` so scores at exact integer cuts (`70.0`, `30.0`)
// never double-match or fall through a `< vs <=` gap!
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
	// Step 1: Snapshot & defer-restore all shared package-level gateway singletons so sibling
	// Phase 1–3 tests remain 100% deterministic & isolated regardless of test execution order:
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

	// Route settled approvals onto in-memory mock Kafka & RAM Redis velocity tracker:
	SetEventDrivenSettlement(true)
	SetEventProducer(streaming.NewMockProducer())
	SetVelocityTracker(redis.NewVelocityTracker(redis.NewMockClient(), 5*time.Minute))

	// Step 2: Spin up a realistic Fraud-ML downstream microservice over local HTTP/1.1 (`httptest`)
	// mapping distinct dollar amounts to exact NOVARIS Day 54 calibration boundary values:
	//   - $25.00 (`2500`c)  -> `29.99` -> Just inside `[0, 30)`   CLEARED
	//   - $45.00 (`4500`c)  -> `30.00` -> Exact entry `[30, 70)` REVIEW
	//   - $69.00 (`6900`c)  -> `69.99` -> Upper edge `[30, 70)` REVIEW
	//   - $70.00 (`7000`c)  -> `70.00` -> Exact entry `[70, 100]` DECLINED
	//   - $1500 (`150000`c) -> `96.40` -> Deep fraud tail `[70, 100]` DECLINED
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
			// Mirror live Python FastAPI Day 54 score-band telemetry header:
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

	// Step 3: Wire keep-alive HTTP client + Phase 3 CircuitBreaker directly into Go Gateway:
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

	// Boot complete 5-layer Go Gateway server harness (JWT + Token Bucket + HMAC-SHA256 + Idempotency + Fraud Guard):
	harness := newTestServerHarness(t, 100.0, 50.0)
	defer harness.Server.Close()

	// Step 4: Table-driven assertion across every Blueprint half-open boundary edge:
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
		// Build cryptographically signed request (valid Bearer JWT + fresh Timestamp + HMAC-SHA256 + unique Idempotency-Key):
		req := buildFullStackRequest(t, harness.Server.URL, "merchant_day54", "idem-d54-"+uuid.New().String(), bodyBytes, 0, false)
		resp, doErr := harness.Client.Do(req)
		if doErr != nil {
			t.Fatalf("%s request failed: %v", tc.name, doErr)
		}
		var out PaymentResponse
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()

		// Confirm Gateway HTTP status (`200` vs `403`), response header (`X-Novaris-Fraud-Decision`), and JSON body match Blueprint spec:
		hdrDec := resp.Header.Get("X-Novaris-Fraud-Decision")
		if resp.StatusCode != tc.wantStatus || hdrDec != tc.wantDecision || out.FraudDecision != tc.wantDecision || out.Status != tc.wantRespStatus {
			t.Fatalf("%s mismatch: got status=%d header=%q body.decision=%q body.status=%q, want status=%d decision=%q status=%q",
				tc.name, resp.StatusCode, hdrDec, out.FraudDecision, out.Status, tc.wantStatus, tc.wantDecision, tc.wantRespStatus)
		}
	}
}
