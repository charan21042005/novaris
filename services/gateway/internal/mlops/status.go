// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: MLOPS & AIRFLOW STATUS ADAPTER (Phase 5, Day 65: Airflow Setup)
// FILE: services/gateway/internal/mlops/status.go
// PURPOSE: Honest Read-Only Inspector Surfacing Genuine On-Disk Apache Airflow
//          DAG Contracts & Executed Schedule Receipts (`Zero Mock Data`)
// ==============================================================================
//
// 📚 WHY EXPOSE AIRFLOW SCHEDULE TELEMETRY VIA GO GATEWAY?
//    1. Security & Sandboxing: Chrome tabs cannot safely inspect arbitrary host
//       filesystem directories (`services/mlops/reports/`). Exposing read-only
//       JSON via `GET /v1/mlops/airflow/status` bridges MLOps state safely.
//    2. Zero-Mock Honesty Guarantee: If Airflow has never executed on this host,
//       `InspectAirflowStatus` returns explicit `Status: "UNRUN"` and `0` runs —
//       NEVER fake green scheduler badges!
//    3. Empty Slice Initialization: Pre-initializing `[]string{}`, `[]TaskNode{}`,
//       etc., forces Go `encoding/json` to emit `[]` rather than `null`, guarding
//       downstream TypeScript `.map()` & `.length` calls cleanly!
// ==============================================================================

package mlops

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// TaskNode describes one vertex inside the NOVARIS Airflow DAG graph.
type TaskNode struct {
	TaskID string `json:"task_id"`
	Stage  string `json:"stage"`
}

// RunRecord captures one real Airflow execution tick (`scheduled` or `manual`).
type RunRecord struct {
	RunID            string `json:"run_id"`
	RunType          string `json:"run_type"`
	LogicalDate      string `json:"logical_date"`
	CompletedAtUTC   string `json:"completed_at_utc"`
	AllContractsOK   bool   `json:"all_contracts_ok"`
	GatewayReachable bool   `json:"gateway_reachable"`
	FraudMLReachable bool   `json:"fraud_ml_reachable"`
}

// AirflowStatusSnapshot represents the complete honest on-disk state of Day 65 Airflow.
type AirflowStatusSnapshot struct {
	DagID              string                 `json:"dag_id"`
	Schedule           string                 `json:"schedule"`
	DagFilePresent     bool                   `json:"dag_file_present"`
	ReportPresent      bool                   `json:"report_present"`
	Status             string                 `json:"status"`
	LatestRunID        string                 `json:"latest_run_id,omitempty"`
	LatestLogicalDate  string                 `json:"latest_logical_date,omitempty"`
	UpdatedAtUTC       string                 `json:"updated_at_utc"`
	TotalRecordedRuns  int                    `json:"total_recorded_runs"`
	ScheduledRunsCount int                    `json:"scheduled_runs_count"`
	TopoOrder          []string               `json:"topo_order"`
	Tasks              []TaskNode             `json:"tasks"`
	Edges              [][]string             `json:"edges"`
	ContractAudit      map[string]interface{} `json:"contract_audit,omitempty"`
	RecentRuns         []RunRecord            `json:"recent_runs"`
}

// InspectAirflowStatus reads real DAG + schedule manifest files under repoRoot cleanly.
func InspectAirflowStatus(repoRoot string) AirflowStatusSnapshot {
	// Resolve exact expected host paths relative to repoRoot:
	dagPath := filepath.Join(repoRoot, "services", "mlops", "airflow", "dags", "day65_novaris_heartbeat_dag.py")
	reportPath := filepath.Join(repoRoot, "services", "mlops", "reports", "day65_airflow_schedule_report.json")

	_, dagErr := os.Stat(dagPath)
	dagPresent := dagErr == nil

	// Initialize honest UNRUN baseline cleanly before attempting report read:
	snap := AirflowStatusSnapshot{
		DagID:          "novaris_day65_pipeline_heartbeat",
		Schedule:       "* * * * *",
		DagFilePresent: dagPresent,
		ReportPresent:  false,
		Status:         "UNRUN",
		UpdatedAtUTC:   time.Now().UTC().Format(time.RFC3339),
		TopoOrder:      []string{},
		Tasks:          []TaskNode{},
		Edges:          [][]string{},
		RecentRuns:     []RunRecord{},
	}

	raw, err := os.ReadFile(reportPath)
	if err != nil {
		return snap
	}

	var parsed AirflowStatusSnapshot
	if uErr := json.Unmarshal(raw, &parsed); uErr != nil {
		return snap
	}
	parsed.DagFilePresent = dagPresent
	parsed.ReportPresent = true
	// Guarantee JSON arrays encode as [] even on sparse test fixtures:
	if parsed.TopoOrder == nil {
		parsed.TopoOrder = []string{}
	}
	if parsed.Tasks == nil {
		parsed.Tasks = []TaskNode{}
	}
	if parsed.Edges == nil {
		parsed.Edges = [][]string{}
	}
	if parsed.RecentRuns == nil {
		parsed.RecentRuns = []RunRecord{}
	}
	return parsed
}

// ResolveRepoRootFromWD walks upward from Gateway working directory to locate NOVARIS root.
func ResolveRepoRootFromWD() string {
	// Explicit override cleanly supports containerized/systemd deployments:
	if env := os.Getenv("NOVARIS_REPO_ROOT"); env != "" {
		if info, err := os.Stat(env); err == nil && info.IsDir() {
			return env
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	cur := wd
	// Traverse up to 6 parent folders handling both `services/gateway` and nested `go test` runs:
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(cur, "services", "mlops")); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return wd
}

// NewAirflowStatusHandler returns a read-only JSON endpoint exposing live Day 65 Airflow state.
func NewAirflowStatusHandler(repoRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Enforce strict HTTP read semantics (never trigger DAG mutations from GET probes):
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		snap := InspectAirflowStatus(repoRoot)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}

// ==============================================================================
// DAY 66: NIGHTLY RETRAINING DAG & CANDIDATE MODEL INSPECTION (`Zero Mock Data`)
// ==============================================================================

// RetrainingRunRecord captures one real Day 66 retraining execution tick.
type RetrainingRunRecord struct {
	RunID               string   `json:"run_id"`
	RunType             string   `json:"run_type"`
	LogicalDate         string   `json:"logical_date"`
	CompletedAtUTC      string   `json:"completed_at_utc"`
	Status              string   `json:"status"`
	VerifiedLabelsTotal int      `json:"verified_labels_total"`
	ConfirmedFraudCount int      `json:"confirmed_fraud_count"`
	FalsePositiveCount  int      `json:"false_positive_count"`
	CandidatePRAUC      *float64 `json:"candidate_pr_auc,omitempty"`
	CandidateONNXSHA256 string   `json:"candidate_onnx_sha256,omitempty"`
	ParityPassed        bool     `json:"parity_passed"`
}

// RetrainingStatusSnapshot represents honest on-disk Day 66 retraining DAG telemetry.
type RetrainingStatusSnapshot struct {
	DagID               string                 `json:"dag_id"`
	Schedule            string                 `json:"schedule"`
	DagFilePresent      bool                   `json:"dag_file_present"`
	ReportPresent       bool                   `json:"report_present"`
	CandidateONNXExists bool                   `json:"candidate_onnx_exists"`
	Status              string                 `json:"status"`
	LatestRunID         string                 `json:"latest_run_id,omitempty"`
	LatestLogicalDate   string                 `json:"latest_logical_date,omitempty"`
	UpdatedAtUTC        string                 `json:"updated_at_utc"`
	TotalRecordedRuns   int                    `json:"total_recorded_runs"`
	ScheduledRunsCount  int                    `json:"scheduled_runs_count"`
	DatasetSource       string                 `json:"dataset_source,omitempty"`
	CandidateJSONPath   string                 `json:"candidate_json_path,omitempty"`
	CandidateONNXPath   string                 `json:"candidate_onnx_path,omitempty"`
	CandidateONNXSHA256 string                 `json:"candidate_onnx_sha256,omitempty"`
	CandidateONNXBytes  int64                  `json:"candidate_onnx_bytes"`
	DeltaPRAUC          *float64               `json:"delta_pr_auc,omitempty"`
	DeltaF1             *float64               `json:"delta_f1,omitempty"`
	TrainTimeMs         float64                `json:"train_time_ms"`
	SHA256Verified      bool                   `json:"sha256_verified"`
	OutcomeCertified    string                 `json:"outcome_certified,omitempty"`
	TopoOrder           []string               `json:"topo_order"`
	Tasks               []TaskNode             `json:"tasks"`
	Edges               [][]string             `json:"edges"`
	VerifiedLabels      map[string]interface{} `json:"verified_labels,omitempty"`
	ChampionMetrics     map[string]interface{} `json:"champion_metrics,omitempty"`
	CandidateMetrics    map[string]interface{} `json:"candidate_metrics,omitempty"`
	Calibration         map[string]interface{} `json:"calibration,omitempty"`
	ONNXParity          map[string]interface{} `json:"onnx_parity,omitempty"`
	RecentRuns          []RetrainingRunRecord  `json:"recent_runs"`
}

// InspectRetrainingStatus reads genuine Day 66 DAG + retraining report + `.onnx` state cleanly.
// Zero-Mock Design Rule: returns honest `UNRUN` baseline with initialized `[]` slices whenever
// no scheduled execution receipt exists on disk, preventing synthetic green UI illusions.
func InspectRetrainingStatus(repoRoot string) RetrainingStatusSnapshot {
	// Resolve host paths cleanly relative to repo root:
	dagPath := filepath.Join(repoRoot, "services", "mlops", "airflow", "dags", "day66_novaris_retraining_dag.py")
	reportPath := filepath.Join(repoRoot, "services", "mlops", "reports", "day66_retraining_report.json")
	onnxPath := filepath.Join(repoRoot, "services", "fraud-ml", "models", "xgb_fraud_candidate_day66.onnx")

	_, dagErr := os.Stat(dagPath)
	_, onnxErr := os.Stat(onnxPath)

	// Pre-initialize empty slices so Go JSON omits zero `null` arrays across TSX `.map()`:
	snap := RetrainingStatusSnapshot{
		DagID:               "novaris_day66_nightly_retraining",
		Schedule:            "0 2 * * *",
		DagFilePresent:      dagErr == nil,
		ReportPresent:       false,
		CandidateONNXExists: onnxErr == nil,
		Status:              "UNRUN",
		UpdatedAtUTC:        time.Now().UTC().Format(time.RFC3339),
		TopoOrder:           []string{},
		Tasks:               []TaskNode{},
		Edges:               [][]string{},
		RecentRuns:          []RetrainingRunRecord{},
	}

	raw, err := os.ReadFile(reportPath)
	if err != nil {
		return snap
	}

	var parsed RetrainingStatusSnapshot
	if uErr := json.Unmarshal(raw, &parsed); uErr != nil {
		// Corrupted or mid-write JSON degrades gracefully to UNRUN without HTTP 500 crashes:
		return snap
	}
	// Always recompute live disk file existence rather than trusting stale report flags:
	parsed.DagFilePresent = dagErr == nil
	parsed.ReportPresent = true
	parsed.CandidateONNXExists = onnxErr == nil
	if parsed.TopoOrder == nil {
		parsed.TopoOrder = []string{}
	}
	if parsed.Tasks == nil {
		parsed.Tasks = []TaskNode{}
	}
	if parsed.Edges == nil {
		parsed.Edges = [][]string{}
	}
	if parsed.RecentRuns == nil {
		parsed.RecentRuns = []RetrainingRunRecord{}
	}
	return parsed
}

// NewRetrainingStatusHandler exposes read-only Day 66 Retraining DAG status via HTTP GET.
func NewRetrainingStatusHandler(repoRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Enforce read-only semantics so browser polling never mutates training state:
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		snap := InspectRetrainingStatus(repoRoot)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}
