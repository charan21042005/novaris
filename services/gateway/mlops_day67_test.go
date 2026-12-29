// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 67 GATEWAY MLFLOW REGISTRY ROUTE INTEGRATION VERIFICATION
// FILE: services/gateway/mlops_day67_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/mlflow/registry` Against Real Host Repository & Blocks POST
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

func TestDay67_GatewayMLflowRegistryRoute(t *testing.T) {
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d67",
		ServiceVersion: "day67-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	// Confirm GET succeeds cleanly without requiring merchant JWT headers:
	req := httptest.NewRequest(http.MethodGet, "/v1/mlops/mlflow/registry", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 on GET /v1/mlops/mlflow/registry, got %d (%s)", rec.Code, rec.Body.String())
	}

	var out mlops.MLflowRegistrySnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON from /v1/mlops/mlflow/registry: %v", err)
	}
	if out.RegisteredModelName != "novaris-fraud-xgb-onnx" {
		t.Fatalf("unexpected registered_model_name: %s", out.RegisteredModelName)
	}
	if !out.DagFilePresent || !out.ReportPresent || !out.DBPresent || out.TotalVersions < 2 {
		t.Fatalf("expected seeded MLflow SQLite + DAG + receipt on disk, got %+v", out)
	}

	// Confirm POST mutating calls remain blocked strictly (HTTP 405):
	reqPost := httptest.NewRequest(http.MethodPost, "/v1/mlops/mlflow/registry", nil)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected HTTP 405 on POST /v1/mlops/mlflow/registry, got %d", recPost.Code)
	}
}
