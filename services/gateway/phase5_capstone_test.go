// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: DAY 70 PHASE 5 CAPSTONE MASTER GO INTEGRATION TEST SUITE
// FILE: services/gateway/phase5_capstone_test.go
// PURPOSE: Prove Complete End-to-End Bi-Directional Flow Inside Go Gateway:
//          Live Checkout Simulate -> Fraud-ML / Fallback Score -> Live RFC 6455
//          WebSocket Push -> Ops ECharts Metrics -> SHAP Triage Queue & Verdict
//          -> All 5 MLOps Read Telemetry Endpoints (`/v1/mlops/*/status`)!
// ==============================================================================

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/mlops"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/triage"
	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

func TestPhase5_Day70CapstoneEndToEndBiDirectionalFlowAndMLOpsRoutes(t *testing.T) {
	// Snapshot and restore all package-level Gateway singletons for crisp test hygiene:
	prevHub := GetWebSocketHub()
	prevTriage := GetTriageStore()
	prevScorer := GetFraudScorer()
	defer func() {
		SetWebSocketHub(prevHub)
		SetTriageStore(prevTriage)
		SetFraudScorer(prevScorer)
	}()

	hub := ws.NewHub()
	defer hub.Close()
	SetWebSocketHub(hub)

	store := triage.NewQueueStore(50, "")
	SetTriageStore(store)
	bindHubTriageHook(hub)

	// Wire local fallback resilient scorer proving full checkout -> WS -> triage without external Fraud-ML:
	unreachableClient, err := resilience.NewHTTPFraudScoringClient(resilience.HTTPFraudScoringConfig{
		BaseURL: "http://127.0.0.1:19998",
		Timeout: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("failed constructing scoring client: %v", err)
	}
	defer unreachableClient.Close()
	breaker, _ := resilience.NewCircuitBreaker(resilience.DefaultConfig("phase5-cap-cb"))
	scorer, _ := resilience.NewResilientFraudScorer(unreachableClient, breaker, 10*time.Millisecond)
	SetFraudScorer(scorer)

	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-phase5-cap",
		ServiceVersion: "day70-capstone",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// 1. Dial real RFC 6455 browser socket BEFORE firing checkout -> prove live bi-directional push:
	conn, rdr := dialGatewayWS(t, srv.URL)
	defer conn.Close()
	helloFr, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("failed reading ws.hello frame: %v", err)
	}
	var hello ws.ControlMessage
	if json.Unmarshal(helloFr.Payload, &hello) != nil || hello.Kind != "ws.hello" {
		t.Fatalf("expected ws.hello, got %s", string(helloFr.Payload))
	}

	// Verify client -> server `client.ping` receives `server.pong` round-trip:
	sentMs := time.Now().UnixMilli()
	pingJSON, _ := json.Marshal(ws.ClientCommand{Action: "client.ping", ClientSentAt: sentMs})
	if _, err := conn.Write(ws.EncodeMaskedClientFrame(ws.OpcodeText, pingJSON, [4]byte{0x01, 0x02, 0x03, 0x04})); err != nil {
		t.Fatalf("failed writing client.ping frame: %v", err)
	}
	pongFr, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("failed reading server.pong frame: %v", err)
	}
	var pong ws.ControlMessage
	if json.Unmarshal(pongFr.Payload, &pong) != nil || pong.Kind != "server.pong" || pong.EchoClientSentAt != sentMs {
		t.Fatalf("unexpected server.pong payload: %+v", pong)
	}

	// 2. Execute REVIEW checkout via Day 63 Checkout Simulator -> observe real-time /ws push automatically!
	revReqBody, _ := json.Marshal(map[string]interface{}{
		"merchant_id":     "merchant_cap_70",
		"item_title":      "Enterprise Workstation",
		"amount_cents":    625000,
		"currency":        "USD",
		"device_trust":    "new_device",
		"processing_mode": "event-driven",
		"idempotency_key": "idemp-d70-cap-review-01",
	})
	resp, err := http.Post(srv.URL+"/v1/checkout/simulate", "application/json", bytes.NewReader(revReqBody))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200 checkout simulate, got err=%v resp=%v", err, resp)
	}
	var simOut map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&simOut)
	resp.Body.Close()
	paymentMap, _ := simOut["payment"].(map[string]interface{})
	txID, _ := paymentMap["transaction_id"].(string)
	if simOut["fraud_decision"] != "REVIEW" || txID == "" {
		t.Fatalf("unexpected REVIEW checkout output: %+v", simOut)
	}

	// Confirm the WebSocket stream received the exact pushed tx.event frame with zero refresh:
	pushFr, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("failed receiving pushed checkout frame on /ws: %v", err)
	}
	var pushedEvt ws.LiveTelemetryEvent
	if json.Unmarshal(pushFr.Payload, &pushedEvt) != nil || pushedEvt.TransactionID != txID || pushedEvt.FraudDecision != "REVIEW" {
		t.Fatalf("expected live /ws push for tx=%s REVIEW, got %+v", txID, pushedEvt)
	}

	// 3. Submit Analyst Triage CONFIRMED_FRAUD verdict -> assert `novaris.fraud.triaged` WS push:
	vBody, _ := json.Marshal(triage.VerdictRequest{
		Verdict:   "CONFIRMED_FRAUD",
		AnalystID: "analyst-day70-cap",
		Notes:     "Verified end-to-end bi-directional push from Checkout -> WS -> SHAP Triage.",
	})
	vResp, err := http.Post(srv.URL+"/v1/triage/cases/"+txID+"/verdict", "application/json", bytes.NewReader(vBody))
	if err != nil || vResp.StatusCode != http.StatusOK {
		t.Fatalf("POST verdict failed: err=%v resp=%v", err, vResp)
	}
	vResp.Body.Close()

	triagedFr, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("failed receiving novaris.fraud.triaged WS frame: %v", err)
	}
	var triagedEvt ws.LiveTelemetryEvent
	if json.Unmarshal(triagedFr.Payload, &triagedEvt) != nil || triagedEvt.EventType != "novaris.fraud.triaged" {
		t.Fatalf("expected novaris.fraud.triaged push, got %+v", triagedEvt)
	}

	// 4. Verify live /v1/ops/metrics HTTP telemetry and all 5 MLOps console routes (`Days 65-69`):
	opsResp, err := http.Get(srv.URL + "/v1/ops/metrics")
	if err != nil || opsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/ops/metrics failed: err=%v", err)
	}
	opsResp.Body.Close()

	mlopsRoutes := []string{
		"/v1/mlops/airflow/status",
		"/v1/mlops/retraining/status",
		"/v1/mlops/mlflow/registry",
		"/v1/mlops/drift/status",
		"/v1/mlops/integration/status",
	}
	for _, route := range mlopsRoutes {
		r, rErr := http.Get(srv.URL + route)
		if rErr != nil || r.StatusCode != http.StatusOK {
			t.Fatalf("MLOps route %s failed: err=%v resp=%v", route, rErr, r)
		}
		r.Body.Close()
	}

	// Explicitly verify Day 69 integration status JSON reports real verified loop status:
	integResp, _ := http.Get(srv.URL + "/v1/mlops/integration/status")
	var integOut mlops.IntegrationLoopSnapshot
	_ = json.NewDecoder(integResp.Body).Decode(&integOut)
	integResp.Body.Close()
	if integOut.Status != "MLOPS_INTEGRATION_VERIFIED" || !integOut.NewModelReachedScoringService {
		t.Fatalf("expected verified Day 69 closed-loop status, got %+v", integOut)
	}
}
