// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: MLOPS & AIRFLOW STATUS ADAPTER TESTS (Phase 5, Day 65)
// FILE: services/gateway/internal/mlops/status_test.go
// PURPOSE: Certifies Both Honest `UNRUN` Degradation (Empty Workspace) AND Real
//          `HEALTHY_SCHEDULED` Receipt Decoding Over HTTP `GET /v1/mlops/airflow/status`
// ==============================================================================

package mlops

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectAirflowStatus_HonestUnrunWhenNoReportExists(t *testing.T) {
	tmp := t.TempDir()
	snap := InspectAirflowStatus(tmp)
	if snap.ReportPresent {
		t.Fatalf("expected ReportPresent=false in empty tempdir")
	}
	if snap.Status != "UNRUN" {
		t.Fatalf("expected Status=UNRUN, got %s", snap.Status)
	}
	if snap.ScheduledRunsCount != 0 {
		t.Fatalf("expected zero scheduled runs, got %d", snap.ScheduledRunsCount)
	}
}

func TestInspectAirflowStatus_ReadsRealScheduledScheduleReceipt(t *testing.T) {
	tmp := t.TempDir()
	dagDir := filepath.Join(tmp, "services", "mlops", "airflow", "dags")
	repDir := filepath.Join(tmp, "services", "mlops", "reports")
	if err := os.MkdirAll(dagDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(repDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dagDir, "day65_novaris_heartbeat_dag.py"), []byte("# dag"), 0o644); err != nil {
		t.Fatal(err)
	}
	sample := map[string]interface{}{
		"dag_id":               "novaris_day65_pipeline_heartbeat",
		"schedule":             "* * * * *",
		"status":               "HEALTHY_SCHEDULED",
		"latest_run_id":        "scheduled__2026-12-28T07:05:00+00:00",
		"total_recorded_runs":  1,
		"scheduled_runs_count": 1,
		"topo_order":           []string{"validate_environment", "check_storage_contracts"},
	}
	raw, _ := json.Marshal(sample)
	if err := os.WriteFile(filepath.Join(repDir, "day65_airflow_schedule_report.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	h := NewAirflowStatusHandler(tmp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/airflow/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var out AirflowStatusSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.DagFilePresent || !out.ReportPresent || out.Status != "HEALTHY_SCHEDULED" || out.ScheduledRunsCount != 1 {
		t.Fatalf("unexpected decoded status: %+v", out)
	}
}

func TestInspectRetrainingStatus_HonestUnrunWhenNoReportExists(t *testing.T) {
	tmp := t.TempDir()
	snap := InspectRetrainingStatus(tmp)
	if snap.ReportPresent || snap.CandidateONNXExists {
		t.Fatalf("expected unrun false flags in empty tempdir, got %+v", snap)
	}
	if snap.Status != "UNRUN" {
		t.Fatalf("expected Status=UNRUN, got %s", snap.Status)
	}
	if len(snap.Tasks) != 0 || len(snap.RecentRuns) != 0 {
		t.Fatalf("expected preinitialized empty slices, got %+v", snap)
	}
}

func TestInspectRetrainingStatus_ReadsRetrainedCandidateReceipt(t *testing.T) {
	tmp := t.TempDir()
	dagDir := filepath.Join(tmp, "services", "mlops", "airflow", "dags")
	repDir := filepath.Join(tmp, "services", "mlops", "reports")
	modDir := filepath.Join(tmp, "services", "fraud-ml", "models")
	for _, d := range []string{dagDir, repDir, modDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dagDir, "day66_novaris_retraining_dag.py"), []byte("# dag"), 0o644)
	_ = os.WriteFile(filepath.Join(modDir, "xgb_fraud_candidate_day66.onnx"), []byte("onnx"), 0o644)

	sample := map[string]interface{}{
		"dag_id":                "novaris_day66_nightly_retraining",
		"schedule":              "0 2 * * *",
		"status":                "RETRAINED_CANDIDATE_READY",
		"latest_run_id":         "scheduled__2026-12-29T02:00:00+00:00",
		"scheduled_runs_count":  1,
		"total_recorded_runs":   1,
		"candidate_onnx_sha256": "deadbeef1234",
		"sha256_verified":       true,
		"topo_order":            []string{"verify_retraining_topology", "collect_verified_labels"},
	}
	raw, _ := json.Marshal(sample)
	if err := os.WriteFile(filepath.Join(repDir, "day66_retraining_report.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	h := NewRetrainingStatusHandler(tmp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/retraining/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var out RetrainingStatusSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.DagFilePresent || !out.ReportPresent || !out.CandidateONNXExists || out.Status != "RETRAINED_CANDIDATE_READY" {
		t.Fatalf("unexpected decoded retraining status: %+v", out)
	}
}
