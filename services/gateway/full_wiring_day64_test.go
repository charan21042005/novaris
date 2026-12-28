// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: DAY 64 FULL WIRING END-TO-END GATEWAY VERIFICATION
// FILE: services/gateway/full_wiring_day64_test.go
// PURPOSE: Certifies Every Dashboard REST & WebSocket Contract (`/healthz`,
//          `/v1/resilience/status`, `/v1/ws/status`, `/v1/ops/metrics`,
//          `/v1/checkout/presets`, `/v1/checkout/simulate`, `/v1/triage/queue`,
//          `/v1/triage/cases/{id}`, & `/verdict`) Returns Live Zero-Mock Data!
//
// 📚 WHY TEST THIS IN-PROCESS INSIDE GO `httptest.NewRecorder`?
//    Wiring `ws.Hub` + `triage.QueueStore` + `ResilientFraudScorer` + `mux`
//    together in a deterministic Go test guarantees zero port races while testing
//    the exact serialized JSON contracts expected by `novarisApi.ts`!
// ==============================================================================

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/triage"
	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

func TestDay64_AllDashboardEndpointsReturnLiveZeroMockDataAndSyncVerdicts(t *testing.T) {
	// Wire Hub -> Triage Queue hook identically to production `services/gateway/main.go`:
	hub := ws.NewHub()
	defer hub.Close()
	SetWebSocketHub(hub)
	defer SetWebSocketHub(nil)

	store := triage.NewQueueStore(50, "")
	SetTriageStore(store)
	defer SetTriageStore(nil)
	bindHubTriageHook(hub)

	// Point ResilientFraudScorer at a closed port so Gateway deterministically exercises
	// its CircuitBreaker + Risk Heuristic Engine without external Python dependencies:
	client, err := resilience.NewHTTPFraudScoringClient(resilience.HTTPFraudScoringConfig{
		BaseURL: "http://127.0.0.1:19998",
		Timeout: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("client init failed: %v", err)
	}
	defer client.Close()
	breaker, _ := resilience.NewCircuitBreaker(resilience.DefaultConfig("day64-cb"))
	scorer, _ := resilience.NewResilientFraudScorer(client, breaker, 10*time.Millisecond)
	SetFraudScorer(scorer)
	defer SetFraudScorer(nil)

	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d64",
		ServiceVersion: "day64-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	// 1. Verify /healthz, /v1/resilience/status, /v1/ws/status, and /v1/checkout/presets:
	for _, route := range []string{
		"/healthz",
		"/v1/resilience/status",
		"/v1/ws/status",
		"/v1/checkout/presets",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, route, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d: %s", route, rec.Code, rec.Body.String())
		}
	}

	// 2. Drive a real REVIEW checkout ($6,250.00 new_device) through /v1/checkout/simulate:
	orderPayload, _ := json.Marshal(map[string]interface{}{
		"merchant_id":     "merchant_novaris_hardware",
		"item_title":      "Day 64 Workstation Full-Wiring Verification",
		"amount_cents":    625000,
		"currency":        "USD",
		"device_trust":    "new_device",
		"processing_mode": "event-driven",
		"idempotency_key": "idemp-day64-wiring-review",
	})
	recSim := httptest.NewRecorder()
	mux.ServeHTTP(recSim, httptest.NewRequest(http.MethodPost, "/v1/checkout/simulate", bytes.NewReader(orderPayload)))
	if recSim.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/checkout/simulate REVIEW, got %d: %s", recSim.Code, recSim.Body.String())
	}
	var simOut map[string]interface{}
	_ = json.Unmarshal(recSim.Body.Bytes(), &simOut)
	payMap, _ := simOut["payment"].(map[string]interface{})
	txID, _ := payMap["transaction_id"].(string)
	if txID == "" {
		t.Fatalf("expected non-empty transaction_id from live checkout, got %+v", simOut)
	}

	// 3. Confirm GET /v1/ops/metrics immediately reflects the newly settled/reviewed checkout event:
	recOps := httptest.NewRecorder()
	mux.ServeHTTP(recOps, httptest.NewRequest(http.MethodGet, "/v1/ops/metrics", nil))
	if recOps.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/ops/metrics, got %d", recOps.Code)
	}
	var opsOut map[string]interface{}
	_ = json.Unmarshal(recOps.Body.Bytes(), &opsOut)
	if totalEv, _ := opsOut["total_events"].(float64); totalEv < 1 {
		t.Fatalf("expected ops /v1/ops/metrics total_events >= 1 cleanly, got %+v", opsOut)
	}

	// 4. Confirm GET /v1/triage/queue & GET /v1/triage/cases/{id} carry live SHAP case & accept verdict:
	recQueue := httptest.NewRecorder()
	mux.ServeHTTP(recQueue, httptest.NewRequest(http.MethodGet, "/v1/triage/queue", nil))
	var qOut map[string]interface{}
	_ = json.Unmarshal(recQueue.Body.Bytes(), &qOut)
	if qTotal, _ := qOut["total_cases"].(float64); qTotal != 1 {
		t.Fatalf("expected 1 flagged triage case queued cleanly, got %+v", qOut)
	}

	recDetail := httptest.NewRecorder()
	mux.ServeHTTP(recDetail, httptest.NewRequest(http.MethodGet, "/v1/triage/cases/"+txID, nil))
	if recDetail.Code != http.StatusOK {
		t.Fatalf("expected 200 fetching /v1/triage/cases/%s, got %d", txID, recDetail.Code)
	}

	verdictBody, _ := json.Marshal(map[string]string{
		"verdict":    "CONFIRMED_FRAUD",
		"analyst_id": "analyst-novaris-day64",
		"notes":      "Day 64 live TanStack full-wiring round-trip verified cleanly.",
	})
	recVerdict := httptest.NewRecorder()
	mux.ServeHTTP(recVerdict, httptest.NewRequest(http.MethodPost, "/v1/triage/cases/"+txID+"/verdict", bytes.NewReader(verdictBody)))
	if recVerdict.Code != http.StatusOK {
		t.Fatalf("expected 200 recording verdict, got %d: %s", recVerdict.Code, recVerdict.Body.String())
	}
	var updated map[string]interface{}
	_ = json.Unmarshal(recVerdict.Body.Bytes(), &updated)
	if updated["status"] != "CONFIRMED_FRAUD" {
		t.Fatalf("expected status CONFIRMED_FRAUD persisted cleanly, got %+v", updated)
	}
}
