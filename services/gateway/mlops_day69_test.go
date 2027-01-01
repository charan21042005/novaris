// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 69 GATEWAY E2E MLOPS INTEGRATION ROUTE VERIFICATION
// FILE: services/gateway/mlops_day69_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/integration/status` Against Real Host E2E Receipts
//          & Enforces Strict HTTP 405 Method Isolation!
// ==============================================================================
//
// 📚 TEST INVARIANTS VERIFIED FOR BEGINNERS:
//    1. Unauthenticated Ops Read Route: Mounts `/v1/mlops/integration/status`
//       cleanly alongside Days 65–68 public telemetry endpoints so React UI
//       polls never transmit merchant HMAC secrets.
//    2. Honest Disk Receipt Hydration: Decodes live Day 69 E2E integration receipt
//       checking `MLOPS_INTEGRATION_VERIFIED`, `NewModelReachedScoringService == true`,
//       5 pipeline stage timings, and live `/v1/score` SHA-256 probe proofs.
//    3. Method Isolation (`HTTP 405`): Rejects mutating `POST` probes cleanly so
//       browser telemetry routes remain strictly side-effect-free.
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

func TestDay69_GatewayIntegrationLoopRoute(t *testing.T) {
	// Spin up full production-equivalent Go Gateway HTTP router (`Port: "0"`):
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d69",
		ServiceVersion: "day69-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	// Step 1: Dispatch GET /v1/mlops/integration/status against real repository report artifacts:
	req := httptest.NewRequest(http.MethodGet, "/v1/mlops/integration/status", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 on GET /v1/mlops/integration/status, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Step 2: Verify strict Go struct decoding, DAG presence & live hot-reload verification fields:
	var out mlops.IntegrationLoopSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON from /v1/mlops/integration/status: %v", err)
	}
	if !out.DagFilePresent || !out.ReportPresent || out.Status != "MLOPS_INTEGRATION_VERIFIED" || !out.NewModelReachedScoringService {
		t.Fatalf("expected verified Day 69 E2E integration receipt on disk, got %+v", out)
	}
	if len(out.ScoringProbes) == 0 || len(out.StageTimings) < 5 {
		t.Fatalf("expected 5 stage timings & live scoring probes, got stages=%d probes=%d", len(out.StageTimings), len(out.ScoringProbes))
	}

	// Step 3: Enforce strict HTTP 405 Method Not Allowed on write methods:
	reqPost := httptest.NewRequest(http.MethodPost, "/v1/mlops/integration/status", nil)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected HTTP 405 on POST /v1/mlops/integration/status, got %d", recPost.Code)
	}
}
