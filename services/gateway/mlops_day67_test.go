// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 67 GATEWAY MLFLOW REGISTRY ROUTE INTEGRATION VERIFICATION
// FILE: services/gateway/mlops_day67_test.go
// PURPOSE: End-to-End Multiplexer Verification Proving `SetupServerMux` Mounts
//          `GET /v1/mlops/mlflow/registry` Against Real Host Repository & Blocks POST
// ==============================================================================
//
// 📚 TEST INVARIANTS VERIFIED:
//    1. Unauthenticated Ops Read Access: `GET /v1/mlops/mlflow/registry` lives
//       cleanly on the public ops telemetry mux (alongside `/v1/mlops/airflow/status`
//       and `/v1/mlops/retraining/status`) so browser TanStack Query polls never
//       require merchant JWT keys!
//    2. Zero-Null Typed Decoding: Unmarshals live disk receipt (`mlflow.db` +
//       `day67_mlflow_registry_report.json`) verifying `RegisteredModelName` &
//       `>= 2` tracked versions.
//    3. Method Isolation (`HTTP 405`): Rejects `POST` cleanly ensuring read-only
//       dashboard routes cannot trigger mutating MLflow state changes!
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
	// Construct isolated full HTTP multiplexer using shared rate-limit & idempotency stores:
	cfg := Config{
		Port:           "0",
		ServiceName:    "novaris-gateway-d67",
		ServiceVersion: "day67-test",
		Environment:    "test",
	}
	mux := SetupServerMux(cfg, nil, ratelimit.NewBucketStore(50, 10), NewInMemoryIdempotencyStore())

	// Step 1: Exercise read-only GET probe directly against live host repository files:
	req := httptest.NewRequest(http.MethodGet, "/v1/mlops/mlflow/registry", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 on GET /v1/mlops/mlflow/registry, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Step 2: Validate schema fields, SQLite presence flags & >= 2 comparable versions:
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

	// Step 3: Enforce strict HTTP 405 Method Not Allowed against unintended mutations:
	reqPost := httptest.NewRequest(http.MethodPost, "/v1/mlops/mlflow/registry", nil)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected HTTP 405 on POST /v1/mlops/mlflow/registry, got %d", recPost.Code)
	}
}
