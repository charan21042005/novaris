// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: ANALYST TRIAGE UI & SHAP VISUALIZATION (Phase 5, Day 61)
// FILE: services/gateway/triage_day61_test.go
// PURPOSE: End-to-End Integration Verification for Flagged REVIEW Queue,
//          TreeSHAP Feature Attribution Visibility & Analyst Verdict Push
// ==============================================================================

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
	"github.com/charan21042005/novaris/services/gateway/internal/triage"
	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

func TestDay61_GatewayTriageQueueCapturesFlaggedSHAPCasesAndBroadcastsVerdicts(t *testing.T) {
	// Snapshot and restore global Gateway singletons so Day 61 integration runs cleanly alongside Day 27/59/60 tests.
	prevHub := GetWebSocketHub()
	prevTriage := GetTriageStore()
	prevScorer := GetFraudScorer()
	prevEvtMode := IsEventDrivenSettlementEnabled()
	prevProd := GetEventProducer()
	defer func() {
		SetWebSocketHub(prevHub)
		SetTriageStore(prevTriage)
		SetFraudScorer(prevScorer)
		SetEventDrivenSettlement(prevEvtMode)
		SetEventProducer(prevProd)
	}()

	// Stub Fraud-ML service returning calibrated [30, 70) REVIEW verdict with ranked SHAP factors:
	mlMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req resilience.FraudScoreRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resilience.FraudScoreResponse{
			TransactionID:       req.TransactionID,
			RiskScore:           61.85,
			Decision:            resilience.DecisionReview,
			FallbackUsed:        false,
			Source:              "ml-onnx-model+shap",
			ModelVersion:        "0.2.8-day61",
			InferenceMs:         2.15,
			ShapBaseValue:       -4.10,
			ShapBaselineRiskPct: 1.63,
			ExplanationMs:       1.05,
			ExplanationSummary:  "Flagged REVIEW [30, 70): V14 anomaly (+2.31) and amount ratio (+1.42).",
			ExplanationFactors: []resilience.ShapFactor{
				{
					Feature:               "V14",
					HumanLabel:            "Top Global Fraud Anomaly Component V14",
					FeatureValue:          -4.12,
					ShapLogOdds:           2.31,
					ProbabilityDeltaPct:   36.4,
					AbsImportanceSharePct: 52.0,
					Direction:             "risk_increasing",
				},
				{
					Feature:               "amount_to_day44_median_ratio",
					HumanLabel:            "Spend Multiplier vs Cardholder $22 Median",
					FeatureValue:          38.5,
					ShapLogOdds:           1.42,
					ProbabilityDeltaPct:   22.4,
					AbsImportanceSharePct: 32.0,
					Direction:             "risk_increasing",
				},
				{
					Feature:               "hour_cos",
					HumanLabel:            "Cyclical Diurnal Midnight Wrap (Cosine)",
					FeatureValue:          0.85,
					ShapLogOdds:           -0.31,
					ProbabilityDeltaPct:   -4.9,
					AbsImportanceSharePct: 7.0,
					Direction:             "risk_decreasing",
				},
			},
		})
	}))
	defer mlMock.Close()

	// Wire live Resilience CircuitBreaker against our mock SHAP ML server and bind an isolated Triage QueueStore.
	httpClient, _, err := WireLiveFraudMLCircuitBreaker(mlMock.URL, resilience.DefaultConfig("day61-test"), 150*time.Millisecond)
	if err != nil {
		t.Fatalf("WireLiveFraudMLCircuitBreaker failed: %v", err)
	}
	defer httpClient.Close()

	// Create dedicated WS hub + bounded 50-case triage ring and enable async Kafka settlement mode.
	hub := ws.NewHub()
	defer hub.Close()
	store := triage.NewQueueStore(50, mlMock.URL)
	SetTriageStore(store)
	SetWebSocketHub(hub)
	SetEventDrivenSettlement(true)
	SetEventProducer(streaming.NewMockProducer())

	// Boot in-process Go HTTP/WebSocket test server with seeded $100 payer/payee ledger wallets.
	harness := newTestServerHarness(t, 100.0, 100.0)
	defer harness.Server.Close()

	// 1. Dial real RFC 6455 WebSocket client cleanly and consume initial greeting frame:
	conn, rdr := dialGatewayWS(t, harness.Server.URL)
	defer conn.Close()
	if _, err := ws.ReadFrame(rdr, false); err != nil {
		t.Fatalf("reading ws.hello: %v", err)
	}

	// 2. Submit authenticated signed checkout routed to REVIEW by ML+SHAP engine:
	rawBody, _ := json.Marshal(map[string]interface{}{
		"amount_cents": 84700,
		"recipient":    "c0000000-0000-0000-0000-000000000002",
		"currency":     "USD",
		"device_trust": "new_device",
	})
	tok, _ := auth.GenerateToken("merchant_day61", "merchant_admin", time.Hour)
	req, _ := http.NewRequest(http.MethodPost, harness.Server.URL+"/v1/payments", bytes.NewReader(rawBody))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "idem-day61-review-01")
	signTestPaymentRequest(req, rawBody)

	payResp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil || payResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK checkout, got err=%v resp=%v", err, payResp)
	}
	var pOut PaymentResponse
	_ = json.NewDecoder(payResp.Body).Decode(&pOut)
	payResp.Body.Close()
	if pOut.FraudDecision != "REVIEW" {
		t.Fatalf("expected REVIEW verdict, got %s", pOut.FraudDecision)
	}

	// 3. Assert live WebSocket frame includes ranked TreeSHAP factors automatically:
	wsFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("reading live payment WS frame: %v", err)
	}
	var wsEvt ws.LiveTelemetryEvent
	if err := json.Unmarshal(wsFrame.Payload, &wsEvt); err != nil {
		t.Fatalf("unmarshal WS frame: %v", err)
	}
	if len(wsEvt.ExplanationFactors) != 3 || wsEvt.ExplanationFactors[0].Feature != "V14" {
		t.Fatalf("expected 3 ranked SHAP factors pushed live over WS, got %+v", wsEvt.ExplanationFactors)
	}

	// 4. Verify GET /v1/triage/queue + GET /v1/triage/cases/{id} expose the exact flagged case & factors:
	qResp, err := http.Get(harness.Server.URL + "/v1/triage/queue?status=PENDING")
	if err != nil {
		t.Fatalf("GET /v1/triage/queue failed: %v", err)
	}
	var qSummary triage.QueueSummary
	_ = json.NewDecoder(qResp.Body).Decode(&qSummary)
	qResp.Body.Close()
	if qSummary.PendingCount != 1 || qSummary.Cases[0].TransactionID != pOut.TransactionID {
		t.Fatalf("unexpected triage queue summary: %+v", qSummary)
	}

	cResp, err := http.Get(harness.Server.URL + "/v1/triage/cases/" + pOut.TransactionID)
	if err != nil {
		t.Fatalf("GET /v1/triage/cases failed: %v", err)
	}
	var cDetail triage.FlaggedCase
	_ = json.NewDecoder(cResp.Body).Decode(&cDetail)
	cResp.Body.Close()
	if len(cDetail.ExplanationFactors) != 3 || cDetail.ShapBaseValue != -4.10 {
		t.Fatalf("unexpected case SHAP detail: %+v", cDetail)
	}

	// 5. Submit analyst verdict CONFIRMED_FRAUD -> assert HTTP 200 + live WS triaged broadcast:
	vBody, _ := json.Marshal(triage.VerdictRequest{
		Verdict:   "CONFIRMED_FRAUD",
		AnalystID: "analyst-day61-verifier",
		Notes:     "Verified credential stuffing pattern across V14 and spend spike.",
	})
	vResp, err := http.Post(harness.Server.URL+"/v1/triage/cases/"+pOut.TransactionID+"/verdict", "application/json", bytes.NewReader(vBody))
	if err != nil || vResp.StatusCode != http.StatusOK {
		t.Fatalf("POST verdict failed: err=%v resp=%v", err, vResp)
	}
	vResp.Body.Close()

	// Read back the exact triaged WebSocket broadcast frame confirming real-time multi-tab analyst sync:
	triagedFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("reading triaged WS broadcast: %v", err)
	}
	var triagedEvt ws.LiveTelemetryEvent
	_ = json.Unmarshal(triagedFrame.Payload, &triagedEvt)
	if triagedEvt.EventType != "novaris.fraud.triaged" || triagedEvt.Status != "confirmed_fraud" {
		t.Fatalf("expected novaris.fraud.triaged WS broadcast, got %+v", triagedEvt)
	}
}
