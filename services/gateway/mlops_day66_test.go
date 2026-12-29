// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 66 NIGHTLY RETRAINING DAG GATEWAY VERIFICATION
// FILE: services/gateway/mlops_day66_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/retraining/status` Against Real Repo Day 66 DAG Files!
// ==============================================================================

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
)

func TestDay66_RetrainingStatusEndpointSurfacesRealDagPresenceCleanly(t *testing.T) {
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d66",
		ServiceVersion: "day66-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/retraining/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/mlops/retraining/status, got %d: %s", rec.Code, rec.Body.String())
	}

	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("failed decoding JSON: %v", err)
	}
	if out["dag_id"] != "novaris_day66_nightly_retraining" {
		t.Fatalf("expected dag_id novaris_day66_nightly_retraining, got %v", out["dag_id"])
	}
	if ok, _ := out["dag_file_present"].(bool); !ok {
		t.Fatalf("expected dag_file_present=true on disk, got %+v", out)
	}
}
