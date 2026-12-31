// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 68 GATEWAY EVIDENTLY DRIFT ROUTE INTEGRATION VERIFICATION
// FILE: services/gateway/mlops_day68_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/drift/status` Against Real Host Receipts & Blocks POST
// ==============================================================================
//
// 📚 TEST INVARIANTS VERIFIED:
//    1. Unauthenticated Telemetry Read Access: `GET /v1/mlops/drift/status`
//       sits cleanly on Go's public ops telemetry multiplexer alongside Days 65–67
//       routes so React TanStack Query polls never leak merchant HMAC/JWT keys!
//    2. Zero-Null & Disk Receipt Contract: Unmarshals real on-disk Evidently
//       manifest (`day68_evidently_drift_report.json` + `.html`), verifying
//       `DRIFT_MONITOR_VERIFIED`, HTML existence & >= 10 monitored columns.
//    3. Method Isolation (`HTTP 405`): Rejects mutating `POST` probes cleanly so
//       browser UI polls remain strictly side-effect-free.
// ==============================================================================

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/charan21042005/novaris/services/gateway/internal/mlops"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
)

func TestDay68_GatewayDriftMonitorRoute(t *testing.T) {
	// Spin up full production-equivalent Go Gateway multiplexer in-memory (`Port: "0"`):
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d68",
		ServiceVersion: "day68-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	// Step 1: Dispatch GET /v1/mlops/drift/status against real repository report artifacts:
	req := httptest.NewRequest(http.MethodGet, "/v1/mlops/drift/status", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 on GET /v1/mlops/drift/status, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Step 2: Confirm strong Go struct decoding, DAG presence, HTML presence & column depth:
	var out mlops.DriftMonitorSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON from /v1/mlops/drift/status: %v", err)
	}
	if !out.DagFilePresent || !out.ReportPresent || !out.HTMLReportExists || out.Status != "DRIFT_MONITOR_VERIFIED" || out.MonitoredFeaturesCount < 10 {
		t.Fatalf("expected populated Day 68 Evidently drift receipt on disk, got %+v", out)
	}

	// Step 3: Enforce strict HTTP 405 Method Not Allowed on write methods:
	reqPost := httptest.NewRequest(http.MethodPost, "/v1/mlops/drift/status", nil)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected HTTP 405 on POST /v1/mlops/drift/status, got %d", recPost.Code)
	}
}
