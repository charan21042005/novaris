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
