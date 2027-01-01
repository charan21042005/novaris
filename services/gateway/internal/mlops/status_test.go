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

func TestInspectMLflowRegistryStatus_HonestUnrunWhenEmpty(t *testing.T) {
	tmp := t.TempDir()
	snap := InspectMLflowRegistryStatus(tmp)
	if snap.ReportPresent || snap.DBPresent || snap.DagFilePresent {
		t.Fatalf("expected false presence flags in empty workspace, got %+v", snap)
	}
	if snap.Status != "UNRUN" {
		t.Fatalf("expected Status=UNRUN, got %s", snap.Status)
	}
	if len(snap.Versions) != 0 || len(snap.Tasks) != 0 {
		t.Fatalf("expected empty non-nil slices, got %+v", snap)
	}
}

func TestInspectMLflowRegistryStatus_ReadsRealRegistryReceipt(t *testing.T) {
	tmp := t.TempDir()
	dagDir := filepath.Join(tmp, "services", "mlops", "airflow", "dags")
	repDir := filepath.Join(tmp, "services", "mlops", "reports")
	mlfDir := filepath.Join(tmp, "services", "mlops", "mlflow")
	for _, d := range []string{dagDir, repDir, mlfDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dagDir, "day67_novaris_mlflow_registry_dag.py"), []byte("# dag"), 0o644)
	_ = os.WriteFile(filepath.Join(mlfDir, "mlflow.db"), []byte("sqlite"), 0o644)

	sample := map[string]interface{}{
		"day":                   67,
		"dag_id":                "novaris_day67_mlflow_registry_sync",
		"status":                "MLFLOW_REGISTRY_VERIFIED",
		"mlflow_version":        "2.22.5",
		"experiment_name":       "novaris-fraud-detection",
		"registered_model_name": "novaris-fraud-xgb-onnx",
		"production_version":    1,
		"staging_version":       2,
		"total_runs":            3,
		"total_versions":        3,
		"outcome_certified":     "Model versions tracked and comparable.",
		"versions": []map[string]interface{}{
			{"version": 1, "run_name": "Day_46_Champion_Baseline", "aliases": []string{"production"}, "pr_auc": 0.8452},
			{"version": 2, "run_name": "Day_66_Nightly_Candidate", "aliases": []string{"staging"}, "pr_auc": 0.8411},
		},
	}
	raw, _ := json.Marshal(sample)
	if err := os.WriteFile(filepath.Join(repDir, "day67_mlflow_registry_report.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	h := NewMLflowRegistryHandler(tmp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/mlflow/registry", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var out MLflowRegistrySnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.DBPresent || !out.ReportPresent || !out.DagFilePresent || out.Status != "MLFLOW_REGISTRY_VERIFIED" || out.TotalVersions != 3 {
		t.Fatalf("unexpected decoded mlflow registry status: %+v", out)
	}
}

func TestInspectDriftMonitorStatus_HonestUnrunWhenEmpty(t *testing.T) {
	tmp := t.TempDir()
	snap := InspectDriftMonitorStatus(tmp)
	if snap.ReportPresent || snap.HTMLReportExists || snap.DagFilePresent {
		t.Fatalf("expected zero disk presence flags in empty tempdir, got %+v", snap)
	}
	if snap.Status != "UNRUN" {
		t.Fatalf("expected Status=UNRUN, got %s", snap.Status)
	}
	if len(snap.Tasks) != 0 || len(snap.TopoOrder) != 0 {
		t.Fatalf("expected preinitialized empty slices, got %+v", snap)
	}
}

func TestInspectDriftMonitorStatus_ReadsRealEvidentlyReceipt(t *testing.T) {
	tmp := t.TempDir()
	dagDir := filepath.Join(tmp, "services", "mlops", "airflow", "dags")
	repDir := filepath.Join(tmp, "services", "mlops", "reports")
	for _, d := range []string{dagDir, repDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dagDir, "day68_novaris_evidently_drift_dag.py"), []byte("# dag"), 0o644)
	_ = os.WriteFile(filepath.Join(repDir, "day68_evidently_drift_report.html"), []byte("<html>ok</html>"), 0o644)

	sample := map[string]interface{}{
		"day":                      68,
		"dag_id":                   "novaris_day68_evidently_drift_monitor",
		"status":                   "DRIFT_MONITOR_VERIFIED",
		"evidently_version":        "0.7.23",
		"monitored_features_count": 13,
		"baseline_drift_detected":  false,
		"shifted_drift_detected":   true,
		"shifted_prediction_psi":   0.42,
		"retraining_recommended":   true,
		"outcome_certified":        "Drift reports generated automatically.",
	}
	raw, _ := json.Marshal(sample)
	if err := os.WriteFile(filepath.Join(repDir, "day68_evidently_drift_report.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	h := NewDriftMonitorHandler(tmp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/drift/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var out DriftMonitorSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.ReportPresent || !out.HTMLReportExists || !out.DagFilePresent || out.Status != "DRIFT_MONITOR_VERIFIED" || !out.RetrainingRecommended {
		t.Fatalf("unexpected decoded drift monitor status: %+v", out)
	}
}

func TestInspectIntegrationStatus_HonestUnrunWhenEmpty(t *testing.T) {
	// Empty temp workspace simulates an unexecuted environment with zero JSON receipts:
	tmp := t.TempDir()
	snap := InspectIntegrationStatus(tmp)
	// Enforce strict Zero Mock Data contract: missing disk artifacts MUST report false flags!
	if snap.ReportPresent || snap.DagFilePresent {
		t.Fatalf("expected false presence flags in empty tempdir, got %+v", snap)
	}
	if snap.Status != "UNRUN" {
		t.Fatalf("expected Status=UNRUN, got %s", snap.Status)
	}
	// Verify empty arrays stay pre-allocated so JSON serialization never emits `null`:
	if len(snap.ScoringProbes) != 0 || len(snap.StageTimings) != 0 || len(snap.Tasks) != 0 {
		t.Fatalf("expected preinitialized non-nil empty slices, got %+v", snap)
	}
}

func TestInspectIntegrationStatus_ReadsRealClosedLoopReceipt(t *testing.T) {
	// Provision realistic Airflow DAG + atomic JSON report tree inside ephemeral tempdir:
	tmp := t.TempDir()
	dagDir := filepath.Join(tmp, "services", "mlops", "airflow", "dags")
	repDir := filepath.Join(tmp, "services", "mlops", "reports")
	for _, d := range []string{dagDir, repDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(dagDir, "day69_novaris_mlops_integration_dag.py"), []byte("# dag"), 0o644)

	// Construct genuine Day 69 receipt schema asserting live version switch + rollback pass:
	sample := map[string]interface{}{
		"day":                                69,
		"dag_id":                             "novaris_day69_e2e_mlops_loop",
		"status":                             "MLOPS_INTEGRATION_VERIFIED",
		"new_model_reached_scoring_service":  true,
		"zero_downtime_verified":             true,
		"rollback_restore_verified":          true,
		"mlflow_promoted_version":            2,
		"live_after_version":                 "v2",
		"live_after_sha256_prefix":           "742e5ac2b6a27f74",
		"live_reload_count":                  3,
		"outcome_certified":                  "New model version reaches scoring service.",
	}
	raw, _ := json.Marshal(sample)
	if err := os.WriteFile(filepath.Join(repDir, "day69_mlops_integration_report.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute HTTP GET handler and assert decoded Go struct integrity:
	h := NewIntegrationHandler(tmp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mlops/integration/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var out IntegrationLoopSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.ReportPresent || !out.DagFilePresent || !out.NewModelReachedScoringService || out.LiveAfterVersion != "v2" {
		t.Fatalf("unexpected decoded integration status: %+v", out)
	}
}
