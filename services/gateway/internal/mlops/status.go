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

// ==============================================================================
// DAY 67: MLFLOW EXPERIMENT TRACKING & MODEL REGISTRY INSPECTION (`Zero Mock`)
// ==============================================================================

// MLflowVersionEntry mirrors one immutable Registered Model Version from MLflow SQLite.
type MLflowVersionEntry struct {
	Version                  int      `json:"version"`
	RunID                    string   `json:"run_id"`
	RunName                  string   `json:"run_name"`
	Aliases                  []string `json:"aliases"`
	LifecycleStage           string   `json:"lifecycle_stage"`
	DayTag                   int      `json:"day_tag"`
	ModelNameLabel           string   `json:"model_name_label"`
	PRAUC                    float64  `json:"pr_auc"`
	ROCAUC                   float64  `json:"roc_auc"`
	Precision                float64  `json:"precision"`
	Recall                   float64  `json:"recall"`
	F1                       float64  `json:"f1"`
	Accuracy                 float64  `json:"accuracy"`
	BrierScore               *float64 `json:"brier_score,omitempty"`
	LogLossValue             *float64 `json:"log_loss_value,omitempty"`
	ExpectedCalibrationError *float64 `json:"expected_calibration_error,omitempty"`
	ONNXMaxAbsDiff           *float64 `json:"onnx_max_abs_diff,omitempty"`
	ONNXSHA256               string   `json:"onnx_sha256"`
	ONNXBytes                int64    `json:"onnx_bytes"`
	FeatureStoreVersion      string   `json:"feature_store_version"`
	ParityPassed             bool     `json:"parity_passed"`
	CreatedAtUTC             string   `json:"created_at_utc"`
	ArtifactURI              string   `json:"artifact_uri"`
}

// MLflowComparisonRow summarizes quantitative deltas between @staging and @production.
type MLflowComparisonRow struct {
	ChampionVersion     int      `json:"champion_version"`
	CandidateVersion    int      `json:"candidate_version"`
	ChampionAlias       string   `json:"champion_alias"`
	CandidateAlias      string   `json:"candidate_alias"`
	DeltaPRAUC          float64  `json:"delta_pr_auc"`
	DeltaROCAUC         float64  `json:"delta_roc_auc"`
	DeltaPrecision      float64  `json:"delta_precision"`
	DeltaRecall         float64  `json:"delta_recall"`
	DeltaF1             float64  `json:"delta_f1"`
	DeltaECE            *float64 `json:"delta_ece,omitempty"`
	PromotionGatePassed bool     `json:"promotion_gate_passed"`
	GateReason          string   `json:"gate_reason"`
	RecommendedAction   string   `json:"recommended_action"`
}

// MLflowRegistrySnapshot holds honest on-disk Day 67 MLflow Tracking + Registry telemetry.
type MLflowRegistrySnapshot struct {
	Day                 int                  `json:"day"`
	DagID               string               `json:"dag_id"`
	RunID               string               `json:"run_id,omitempty"`
	Status              string               `json:"status"`
	GeneratedAtUTC      string               `json:"generated_at_utc,omitempty"`
	UpdatedAtUTC        string               `json:"updated_at_utc"`
	MLflowVersion       string               `json:"mlflow_version,omitempty"`
	TrackingURI         string               `json:"tracking_uri,omitempty"`
	ArtifactRoot        string               `json:"artifact_root,omitempty"`
	ExperimentName      string               `json:"experiment_name"`
	ExperimentID        string               `json:"experiment_id,omitempty"`
	RegisteredModelName string               `json:"registered_model_name"`
	DBPresent           bool                 `json:"db_present"`
	ReportPresent       bool                 `json:"report_present"`
	DagFilePresent      bool                 `json:"dag_file_present"`
	ProductionVersion   *int                 `json:"production_version,omitempty"`
	StagingVersion      *int                 `json:"staging_version,omitempty"`
	TotalRuns           int                  `json:"total_runs"`
	TotalVersions       int                  `json:"total_versions"`
	Versions            []MLflowVersionEntry `json:"versions"`
	Comparison          *MLflowComparisonRow `json:"comparison,omitempty"`
	TopoOrder           []string             `json:"topo_order"`
	Tasks               []TaskNode           `json:"tasks"`
	Edges               [][]string           `json:"edges"`
	OutcomeCertified    string               `json:"outcome_certified,omitempty"`
}

// InspectMLflowRegistryStatus inspects genuine MLflow SQLite + report files under repoRoot cleanly.
func InspectMLflowRegistryStatus(repoRoot string) MLflowRegistrySnapshot {
	dbPath := filepath.Join(repoRoot, "services", "mlops", "mlflow", "mlflow.db")
	dagPath := filepath.Join(repoRoot, "services", "mlops", "airflow", "dags", "day67_novaris_mlflow_registry_dag.py")
	reportPath := filepath.Join(repoRoot, "services", "mlops", "reports", "day67_mlflow_registry_report.json")

	_, dbErr := os.Stat(dbPath)
	_, dagErr := os.Stat(dagPath)

	snap := MLflowRegistrySnapshot{
		Day:                 67,
		DagID:               "novaris_day67_mlflow_registry_sync",
		Status:              "UNRUN",
		UpdatedAtUTC:        time.Now().UTC().Format(time.RFC3339),
		ExperimentName:      "novaris-fraud-detection",
		RegisteredModelName: "novaris-fraud-xgb-onnx",
		DBPresent:           dbErr == nil,
		ReportPresent:       false,
		DagFilePresent:      dagErr == nil,
		Versions:            []MLflowVersionEntry{},
		TopoOrder:           []string{},
		Tasks:               []TaskNode{},
		Edges:               [][]string{},
	}

	raw, err := os.ReadFile(reportPath)
	if err != nil {
		return snap
	}

	var parsed MLflowRegistrySnapshot
	if uErr := json.Unmarshal(raw, &parsed); uErr != nil {
		return snap
	}
	parsed.DBPresent = dbErr == nil
	parsed.ReportPresent = true
	parsed.DagFilePresent = dagErr == nil
	if parsed.Versions == nil {
		parsed.Versions = []MLflowVersionEntry{}
	}
	for i := range parsed.Versions {
		if parsed.Versions[i].Aliases == nil {
			parsed.Versions[i].Aliases = []string{}
		}
	}
	if parsed.TopoOrder == nil {
		parsed.TopoOrder = []string{}
	}
	if parsed.Tasks == nil {
		parsed.Tasks = []TaskNode{}
	}
	if parsed.Edges == nil {
		parsed.Edges = [][]string{}
	}
	return parsed
}

// NewMLflowRegistryHandler returns a read-only JSON endpoint exposing live Day 67 MLflow versions.
func NewMLflowRegistryHandler(repoRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		snap := InspectMLflowRegistryStatus(repoRoot)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}

// ==============================================================================
// DAY 68: EVIDENTLY AI DATA & MODEL DRIFT SURVEILLANCE (`Zero Mock Data`)
// ==============================================================================

// DriftFeatureEntry summarizes statistical distribution tests per feature/score column.
type DriftFeatureEntry struct {
	FeatureName        string  `json:"feature_name"`
	EvidentlyMethod    string  `json:"evidently_method"`
	EvidentlyScore     float64 `json:"evidently_score"`
	EvidentlyThreshold float64 `json:"evidently_threshold"`
	DriftDetected      bool    `json:"drift_detected"`
	PSI                float64 `json:"psi"`
	KSStatistic        float64 `json:"ks_statistic"`
	KSPValue           float64 `json:"ks_pvalue"`
	WassersteinDist    float64 `json:"wasserstein_dist"`
	RefMean            float64 `json:"ref_mean"`
	CurMean            float64 `json:"cur_mean"`
	DeltaMean          float64 `json:"delta_mean"`
}

// DriftScenarioSummary summarizes one Evidently Report audit (`baseline_holdout` vs `shifted_canary`).
type DriftScenarioSummary struct {
	ScenarioName          string              `json:"scenario_name"`
	ReferenceRows         int                 `json:"reference_rows"`
	CurrentRows           int                 `json:"current_rows"`
	MonitoredColumns      int                 `json:"monitored_columns"`
	DriftedColumnsCount   int                 `json:"drifted_columns_count"`
	DriftShare            float64             `json:"drift_share"`
	DatasetDriftDetected  bool                `json:"dataset_drift_detected"`
	PredictionPSI         float64             `json:"prediction_psi"`
	PredictionKSStat      float64             `json:"prediction_ks_stat"`
	PredictionWasserstein float64             `json:"prediction_wasserstein"`
	MeanProbRef           float64             `json:"mean_prob_ref"`
	MeanProbCur           float64             `json:"mean_prob_cur"`
	ReviewRateRef         float64             `json:"review_rate_ref"`
	ReviewRateCur         float64             `json:"review_rate_cur"`
	DeclineRateRef        float64             `json:"decline_rate_ref"`
	DeclineRateCur        float64             `json:"decline_rate_cur"`
	PRAUCRef              float64             `json:"pr_auc_ref"`
	PRAUCCur              float64             `json:"pr_auc_cur"`
	ROCAUCRef             float64             `json:"roc_auc_ref"`
	ROCAUCCur             float64             `json:"roc_auc_cur"`
	F1Ref                 float64             `json:"f1_ref"`
	F1Cur                 float64             `json:"f1_cur"`
	DeltaPRAUC            float64             `json:"delta_pr_auc"`
	HTMLReportPath        string              `json:"html_report_path"`
	Features              []DriftFeatureEntry `json:"features"`
}

// DriftMonitorSnapshot mirrors honest on-disk Day 68 Evidently AI surveillance reports.
type DriftMonitorSnapshot struct {
	Day                     int                   `json:"day"`
	DagID                   string                `json:"dag_id"`
	RunID                   string                `json:"run_id,omitempty"`
	Schedule                string                `json:"schedule,omitempty"`
	Status                  string                `json:"status"`
	GeneratedAtUTC          string                `json:"generated_at_utc,omitempty"`
	UpdatedAtUTC            string                `json:"updated_at_utc"`
	EvidentlyVersion        string                `json:"evidently_version,omitempty"`
	ReferenceSource         string                `json:"reference_source,omitempty"`
	ModelArtifactPath       string                `json:"model_artifact_path,omitempty"`
	HTMLReportPath          string                `json:"html_report_path,omitempty"`
	BaselineHTMLReportPath  string                `json:"baseline_html_report_path,omitempty"`
	HTMLReportExists        bool                  `json:"html_report_exists"`
	ReportPresent           bool                  `json:"report_present"`
	DagFilePresent          bool                  `json:"dag_file_present"`
	MonitoredFeaturesCount  int                   `json:"monitored_features_count"`
	VerifiedLabelsTotal     int                   `json:"verified_labels_total"`
	ConfirmedFraudCount     int                   `json:"confirmed_fraud_count"`
	FalsePositiveCount      int                   `json:"false_positive_count"`
	BaselineDriftDetected   bool                  `json:"baseline_drift_detected"`
	BaselineDriftShare      float64               `json:"baseline_drift_share"`
	BaselinePredictionPSI   float64               `json:"baseline_prediction_psi"`
	ShiftedDriftDetected    bool                  `json:"shifted_drift_detected"`
	ShiftedDriftShare       float64               `json:"shifted_drift_share"`
	ShiftedPredictionPSI    float64               `json:"shifted_prediction_psi"`
	RetrainingRecommended   bool                  `json:"retraining_recommended"`
	RetrainingTriggerReason string                `json:"retraining_trigger_reason,omitempty"`
	BaselineSummary         *DriftScenarioSummary `json:"baseline_summary,omitempty"`
	ShiftedSummary          *DriftScenarioSummary `json:"shifted_summary,omitempty"`
	TopoOrder               []string              `json:"topo_order"`
	Tasks                   []TaskNode            `json:"tasks"`
	Edges                   [][]string            `json:"edges"`
	OutcomeCertified        string                `json:"outcome_certified,omitempty"`
}

// InspectDriftMonitorStatus reads authentic Day 68 Evidently JSON + HTML artifacts cleanly.
// Zero-Mock Design Rule: returns honest `UNRUN` baseline with initialized `[]` slices
// whenever no drift evaluation receipt exists yet, preventing synthetic green cards!
func InspectDriftMonitorStatus(repoRoot string) DriftMonitorSnapshot {
	// Resolve exact expected host paths relative to workspace root:
	dagPath := filepath.Join(repoRoot, "services", "mlops", "airflow", "dags", "day68_novaris_evidently_drift_dag.py")
	reportPath := filepath.Join(repoRoot, "services", "mlops", "reports", "day68_evidently_drift_report.json")
	htmlPath := filepath.Join(repoRoot, "services", "mlops", "reports", "day68_evidently_drift_report.html")

	_, dagErr := os.Stat(dagPath)
	_, htmlErr := os.Stat(htmlPath)

	// Pre-initialize slices so `encoding/json` serializes empty `[]` rather than `null`:
	snap := DriftMonitorSnapshot{
		Day:              68,
		DagID:            "novaris_day68_evidently_drift_monitor",
		Schedule:         "30 */6 * * *",
		Status:           "UNRUN",
		UpdatedAtUTC:     time.Now().UTC().Format(time.RFC3339),
		HTMLReportExists: htmlErr == nil,
		ReportPresent:    false,
		DagFilePresent:   dagErr == nil,
		TopoOrder:        []string{},
		Tasks:            []TaskNode{},
		Edges:            [][]string{},
	}

	raw, err := os.ReadFile(reportPath)
	if err != nil {
		return snap
	}

	var parsed DriftMonitorSnapshot
	if uErr := json.Unmarshal(raw, &parsed); uErr != nil {
		// Corrupted/partial reads degrade transparently to `UNRUN` instead of throwing HTTP 500:
		return snap
	}
	// Always recompute live disk file presence flags rather than trusting cached report JSON:
	parsed.DagFilePresent = dagErr == nil
	parsed.ReportPresent = true
	parsed.HTMLReportExists = htmlErr == nil
	if parsed.Schedule == "" {
		parsed.Schedule = "30 */6 * * *"
	}
	// Guard nested slice fields so React `.map()` calls never encounter `undefined`/`null`:
	if parsed.BaselineSummary != nil && parsed.BaselineSummary.Features == nil {
		parsed.BaselineSummary.Features = []DriftFeatureEntry{}
	}
	if parsed.ShiftedSummary != nil && parsed.ShiftedSummary.Features == nil {
		parsed.ShiftedSummary.Features = []DriftFeatureEntry{}
	}
	if parsed.TopoOrder == nil {
		parsed.TopoOrder = []string{}
	}
	if parsed.Tasks == nil {
		parsed.Tasks = []TaskNode{}
	}
	if parsed.Edges == nil {
		parsed.Edges = [][]string{}
	}
	return parsed
}

// NewDriftMonitorHandler exposes read-only Day 68 Evidently AI drift telemetry over HTTP GET.
func NewDriftMonitorHandler(repoRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		snap := InspectDriftMonitorStatus(repoRoot)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}

// IntegrationScoreProbe captures one live HTTP `/v1/score` verification before and after hot-reload.
type IntegrationScoreProbe struct {
	ProbeName          string  `json:"probe_name"`
	TransactionID      string  `json:"transaction_id"`
	BeforeVersion      string  `json:"before_version"`
	BeforeSHA256Prefix string  `json:"before_sha256_prefix"`
	BeforeRiskScore    float64 `json:"before_risk_score"`
	BeforeDecision     string  `json:"before_decision"`
	BeforeInferenceMs  float64 `json:"before_inference_ms"`
	AfterVersion       string  `json:"after_version"`
	AfterSHA256Prefix  string  `json:"after_sha256_prefix"`
	AfterRiskScore     float64 `json:"after_risk_score"`
	AfterDecision      string  `json:"after_decision"`
	AfterInferenceMs   float64 `json:"after_inference_ms"`
	SHA256Switched     bool    `json:"sha256_switched"`
	WithinSLA12Ms      bool    `json:"within_sla_12ms"`
}

// IntegrationStageTiming captures elapsed latency and audit status for one E2E loop phase.
type IntegrationStageTiming struct {
	StageID    string  `json:"stage_id"`
	StageName  string  `json:"stage_name"`
	Status     string  `json:"status"`
	DurationMs float64 `json:"duration_ms"`
	Summary    string  `json:"summary"`
}

// IntegrationLoopSnapshot captures complete honest Day 69 Retrain -> Register -> Deploy -> Score telemetry.
type IntegrationLoopSnapshot struct {
	Day                            int                      `json:"day"`
	DagID                          string                   `json:"dag_id"`
	Schedule                       string                   `json:"schedule"`
	RunID                          string                   `json:"run_id,omitempty"`
	Status                         string                   `json:"status"`
	GeneratedAtUTC                 string                   `json:"generated_at_utc,omitempty"`
	UpdatedAtUTC                   string                   `json:"updated_at_utc"`
	ReportPresent                  bool                     `json:"report_present"`
	DagFilePresent                 bool                     `json:"dag_file_present"`
	TotalLoopMs                    float64                  `json:"total_loop_ms"`
	NewModelReachedScoringService  bool                     `json:"new_model_reached_scoring_service"`
	ZeroDowntimeVerified           bool                     `json:"zero_downtime_verified"`
	RollbackRestoreVerified        bool                     `json:"rollback_restore_verified"`
	DriftRetrainingRecommended     bool                     `json:"drift_retraining_recommended"`
	DriftMaxPSI                    float64                  `json:"drift_max_psi"`
	RetrainVerifiedLabelsUsed      int                      `json:"retrain_verified_labels_used"`
	RetrainCandidatePRAUC          float64                  `json:"retrain_candidate_pr_auc"`
	RetrainCandidateECE            float64                  `json:"retrain_candidate_ece"`
	ONNXParityMaxDiff              float64                  `json:"onnx_parity_max_diff"`
	MLflowRegisteredModel          string                   `json:"mlflow_registered_model,omitempty"`
	MLflowChampionVersion          int                      `json:"mlflow_champion_version"`
	MLflowPromotedVersion          int                      `json:"mlflow_promoted_version"`
	MLflowGateReason               string                   `json:"mlflow_gate_reason,omitempty"`
	BaselineONNXSHA256             string                   `json:"baseline_onnx_sha256,omitempty"`
	PromotedONNXSHA256             string                   `json:"promoted_onnx_sha256,omitempty"`
	LiveBeforeVersion              string                   `json:"live_before_version,omitempty"`
	LiveAfterVersion               string                   `json:"live_after_version,omitempty"`
	LiveAfterSHA256Prefix          string                   `json:"live_after_sha256_prefix,omitempty"`
	LiveReloadCount                int                      `json:"live_reload_count"`
	LiveSwapMs                     float64                  `json:"live_swap_ms"`
	RollbackVerifiedVersion        string                   `json:"rollback_verified_version,omitempty"`
	RestoredFinalVersion           string                   `json:"restored_final_version,omitempty"`
	ScoringProbes                  []IntegrationScoreProbe  `json:"scoring_probes"`
	StageTimings                   []IntegrationStageTiming `json:"stage_timings"`
	TopoOrder                      []string                 `json:"topo_order"`
	Tasks                          []TaskNode               `json:"tasks"`
	Edges                          [][]string               `json:"edges"`
	OutcomeCertified               string                   `json:"outcome_certified,omitempty"`
}

// InspectIntegrationStatus reads the genuine Day 69 E2E integration receipt cleanly (`Zero Mock Data`).
func InspectIntegrationStatus(repoRoot string) IntegrationLoopSnapshot {
	// Resolve exact expected host paths relative to repository root cleanly:
	dagPath := filepath.Join(repoRoot, "services", "mlops", "airflow", "dags", "day69_novaris_mlops_integration_dag.py")
	reportPath := filepath.Join(repoRoot, "services", "mlops", "reports", "day69_mlops_integration_report.json")

	// Probe whether Day 69 Airflow integration DAG exists on disk before loading receipt JSON:
	_, dagErr := os.Stat(dagPath)
	// Pre-initialize slices so `encoding/json` serializes `[]` instead of `null` cleanly:
	snap := IntegrationLoopSnapshot{
		Day:            69,
		DagID:          "novaris_day69_e2e_mlops_loop",
		Schedule:       "30 3 * * *",
		Status:         "UNRUN",
		UpdatedAtUTC:   time.Now().UTC().Format(time.RFC3339),
		ReportPresent:  false,
		DagFilePresent: dagErr == nil,
		ScoringProbes:  []IntegrationScoreProbe{},
		StageTimings:   []IntegrationStageTiming{},
		TopoOrder:      []string{},
		Tasks:          []TaskNode{},
		Edges:          [][]string{},
	}

	raw, err := os.ReadFile(reportPath)
	if err != nil {
		// Fail honestly with `UNRUN` when integration loop has never run on this machine:
		return snap
	}

	var parsed IntegrationLoopSnapshot
	if uErr := json.Unmarshal(raw, &parsed); uErr != nil {
		// Degrade safely on partial/corrupted JSON rather than throwing HTTP 500 to UI clients:
		return snap
	}
	// Always recompute disk presence flags live instead of blindly trusting cached JSON:
	parsed.DagFilePresent = dagErr == nil
	parsed.ReportPresent = true
	if parsed.Schedule == "" {
		parsed.Schedule = "30 3 * * *"
	}
	// Guard every nested array so frontend `.map()` & `.filter()` never hit null pointer errors:
	if parsed.ScoringProbes == nil {
		parsed.ScoringProbes = []IntegrationScoreProbe{}
	}
	if parsed.StageTimings == nil {
		parsed.StageTimings = []IntegrationStageTiming{}
	}
	if parsed.TopoOrder == nil {
		parsed.TopoOrder = []string{}
	}
	if parsed.Tasks == nil {
		parsed.Tasks = []TaskNode{}
	}
	if parsed.Edges == nil {
		parsed.Edges = [][]string{}
	}
	return parsed
}

// NewIntegrationHandler exposes read-only Day 69 E2E closed-loop integration telemetry over HTTP GET.
func NewIntegrationHandler(repoRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Reject mutating writes cleanly so public browser polling routes remain strictly read-only:
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		snap := InspectIntegrationStatus(repoRoot)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(snap)
	}
}
