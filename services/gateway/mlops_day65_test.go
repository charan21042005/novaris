// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 65 AIRFLOW SETUP GATEWAY VERIFICATION
// FILE: services/gateway/mlops_day65_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/airflow/status` Cleanly Against Real Repo DAG Files!
// ==============================================================================

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
)

func TestDay65_AirflowStatusEndpointSurfacesRealDagPresenceCleanly(t *testing.T) {
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d65",
		ServiceVersion: "day65-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/airflow/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/mlops/airflow/status, got %d: %s", rec.Code, rec.Body.String())
	}

	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("failed decoding JSON: %v", err)
	}
	if out["dag_id"] != "novaris_day65_pipeline_heartbeat" {
		t.Fatalf("expected dag_id novaris_day65_pipeline_heartbeat, got %v", out["dag_id"])
	}
	if ok, _ := out["dag_file_present"].(bool); !ok {
		t.Fatalf("expected dag_file_present=true on disk, got %+v", out)
	}
}
