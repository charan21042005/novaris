// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 68 GATEWAY EVIDENTLY DRIFT ROUTE INTEGRATION VERIFICATION
// FILE: services/gateway/mlops_day68_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/drift/status` Against Real Host Receipts & Blocks POST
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
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d68",
		ServiceVersion: "day68-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	req := httptest.NewRequest(http.MethodGet, "/v1/mlops/drift/status", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 on GET /v1/mlops/drift/status, got %d (%s)", rec.Code, rec.Body.String())
	}

	var out mlops.DriftMonitorSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON from /v1/mlops/drift/status: %v", err)
	}
	if !out.DagFilePresent || !out.ReportPresent || !out.HTMLReportExists || out.Status != "DRIFT_MONITOR_VERIFIED" || out.MonitoredFeaturesCount < 10 {
		t.Fatalf("expected populated Day 68 Evidently drift receipt on disk, got %+v", out)
	}

	reqPost := httptest.NewRequest(http.MethodPost, "/v1/mlops/drift/status", nil)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected HTTP 405 on POST /v1/mlops/drift/status, got %d", recPost.Code)
	}
}
