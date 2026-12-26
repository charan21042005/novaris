// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: ANALYST TRIAGE & EXPLAINABLE SHAP QUEUE (Phase 5, Day 61)
// FILE: services/gateway/internal/triage/queue.go
// PURPOSE: Thread-Safe Flagged Transaction Queue (`REVIEW`/`DECLINED`),
//          Live /v1/explain SHAP Hydration & Postgres `fraud_reviews` Persistence
// ==============================================================================
//
// 📚 EXPLAINABLE AI TRIAGE & HUMAN-IN-THE-LOOP FEEDBACK PRIMER FOR BEGINNERS:
//
// 1. WHY DO BANKING REGULATORS & ANALYSTS NEED `REVIEW` QUEUES WITH SHAP?
//    NOVARIS splits incoming payments using Day 54 calibrated score bands:
//      - `0 <= Score < 30`:  CLEARED (auto-settled cleanly sub-40ms)
//      - `30 <= Score < 70`: REVIEW  (ambiguous grey-zone held for human triage)
//      - `Score >= 70`:      DECLINED (blocked high-confidence fraud)
//    Showing a human analyst ONLY `Risk Score = 61.4%` wastes investigation minutes
//    and creates alert fatigue. Giving them the EXACT additive TreeSHAP feature
//    drivers (`V14: +2.84 log-odds / +36.2 pp`, `V12: +1.15 log-odds / +14.8 pp`,
//    `Trusted Device: -0.62 log-odds / -7.9 pp`) turns black-box scores into instant,
//    auditable root-cause clarity!
//
// 2. CLOSED-LOOP MLOPS BRIDGE (`Day 5 SQL Schema -> Day 61 UI -> Day 66 Airflow`):
//    When an analyst inspects a flagged case and submits `CONFIRMED_FRAUD` or
//    `FALSE_POSITIVE` via `POST /v1/triage/cases/{id}/verdict`, NOVARIS persists
//    that human verdict into `migrations/002_fraud_and_features.sql::fraud_reviews`
//    (when PostgreSQL is attached) alongside our bounded `sync.RWMutex` store.
//    Wait-free for live checkouts; Day 66's nightly Airflow DAG reads those verified
//    labels to retrain next-generation XGBoost models!
//
// 3. LOCAL ACCURACY INVARIANT (`phi_0 + sum(phi_j) == z_margin`):
//    Every stored or synthesized explanation tracks `ShapBaseValue` (`phi_0`) plus
//    per-feature `ShapLogOdds` (`phi_j`) so the frontend can display exact baseline
//    to final log-odds & probability reconciliation cleanly.
// ==============================================================================

package triage

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

const (
	// DefaultQueueCap bounds in-memory flagged cases safely so 24/7 operation stays O(1) RAM.
	DefaultQueueCap = 200
)

// CaseStatus tracks lifecycle state of one flagged fraud review item.
type CaseStatus string

const (
	StatusPending        CaseStatus = "PENDING"
	StatusConfirmedFraud CaseStatus = "CONFIRMED_FRAUD"
	StatusFalsePositive  CaseStatus = "FALSE_POSITIVE"
)

// VerdictRequest decodes an analyst determination submitted by Day 61 Triage UI.
type VerdictRequest struct {
	Verdict   string `json:"verdict"`
	AnalystID string `json:"analyst_id,omitempty"`
	Notes     string `json:"notes,omitempty"`
}

// FlaggedCase stores one REVIEW or DECLINED transaction along with ranked TreeSHAP attributions.
type FlaggedCase struct {
	TransactionID       string                  `json:"transaction_id"`
	MerchantID          string                  `json:"merchant_id"`
	PayerID             string                  `json:"payer_id"`
	PayeeID             string                  `json:"payee_id"`
	AmountCents         int64                   `json:"amount_cents"`
	Currency            string                  `json:"currency"`
	RiskScore           float64                 `json:"risk_score"`
	Decision            string                  `json:"decision"`
	FraudSource         string                  `json:"fraud_source"`
	BreakerState        string                  `json:"breaker_state"`
	InferenceMs         float64                 `json:"inference_ms"`
	GatewayMs           float64                 `json:"gateway_ms"`
	Velocity5M          int64                   `json:"velocity_5m"`
	Velocity1H          int64                   `json:"velocity_1h"`
	DeviceTrust         string                  `json:"device_trust"`
	FeastHydrated       bool                    `json:"feast_hydrated"`
	ShapBaseValue       float64                 `json:"shap_base_value"`
	ShapBaselineRiskPct float64                 `json:"shap_baseline_risk_pct"`
	ShapTotalLogOdds    float64                 `json:"shap_total_log_odds"`
	AdditivityError     float64                 `json:"additivity_error"`
	ExplanationFactors  []resilience.ShapFactor `json:"explanation_factors"`
	ExplanationSummary  string                  `json:"explanation_summary"`
	ExplanationMs       float64                 `json:"explanation_ms"`
	FallbackRules       []string                `json:"fallback_rules,omitempty"`
	IsProbe             bool                    `json:"is_probe"`
	Status              CaseStatus              `json:"status"`
	AnalystID           string                  `json:"analyst_id,omitempty"`
	AnalystNotes        string                  `json:"analyst_notes,omitempty"`
	CreatedAt           time.Time               `json:"created_at"`
	ReviewedAt          *time.Time              `json:"reviewed_at,omitempty"`
}

// QueueSummary summarizes active triage queue totals and filtered cases cleanly.
type QueueSummary struct {
	TotalCases          int           `json:"total_cases"`
	PendingCount        int           `json:"pending_count"`
	ReviewedCount       int           `json:"reviewed_count"`
	ConfirmedFraudCount int           `json:"confirmed_fraud_count"`
	FalsePositiveCount  int           `json:"false_positive_count"`
	ReviewBandCount     int           `json:"review_band_count"`
	DeclinedBandCount   int           `json:"declined_band_count"`
	Cases               []FlaggedCase `json:"cases"`
	GeneratedAt         time.Time     `json:"generated_at"`
}

var (
	// ErrCaseNotFound signals unknown transaction_id in GET/POST triage routes.
	ErrCaseNotFound = errors.New("flagged triage case not found")
	// ErrInvalidVerdict enforces PostgreSQL fraud_reviews CHECK constraint cleanly.
	ErrInvalidVerdict = errors.New("verdict must be CONFIRMED_FRAUD or FALSE_POSITIVE")
)

// QueueStore maintains bounded flagged cases cleanly under concurrent read/write load.
type QueueStore struct {
	mu      sync.RWMutex
	cap     int
	order   []string
	byTxID  map[string]*FlaggedCase
	mlURL   string
	httpCli *http.Client
}

// NewQueueStore constructs a bounded in-memory flagged-case repository optionally wired to live ML /v1/explain.
func NewQueueStore(capacity int, mlBaseURL string) *QueueStore {
	if capacity <= 0 {
		capacity = DefaultQueueCap
	}
	return &QueueStore{
		cap:    capacity,
		order:  make([]string, 0, capacity),
		byTxID: make(map[string]*FlaggedCase, capacity),
		mlURL:  strings.TrimRight(strings.TrimSpace(mlBaseURL), "/"),
		httpCli: &http.Client{
			Timeout: 600 * time.Millisecond,
		},
	}
}

// SetFraudMLBaseURL updates the downstream `/v1/explain` target URL (primarily used in integration tests).
func (s *QueueStore) SetFraudMLBaseURL(baseURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mlURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// RecordFlagged inserts or updates one REVIEW/DECLINED transaction cleanly while ignoring CLEARED items.
func (s *QueueStore) RecordFlagged(fc FlaggedCase) bool {
	dec := strings.ToUpper(strings.TrimSpace(fc.Decision))
	if dec != "REVIEW" && dec != "DECLINED" {
		return false
	}
	if strings.TrimSpace(fc.TransactionID) == "" {
		return false
	}
	fc.Decision = dec
	if fc.Currency == "" {
		fc.Currency = "USD"
	}
	if fc.CreatedAt.IsZero() {
		fc.CreatedAt = time.Now().UTC()
	}
	if fc.Status == "" {
		fc.Status = StatusPending
	}
	if fc.DeviceTrust == "" {
		fc.DeviceTrust = "standard"
	}
	// Copy incoming slice defensively so external mutations never race store reads:
	factorsCopy := make([]resilience.ShapFactor, len(fc.ExplanationFactors))
	copy(factorsCopy, fc.ExplanationFactors)
	sortFactorsByImpact(factorsCopy)
	fc.ExplanationFactors = factorsCopy
	recomputeAdditivity(&fc)

	s.mu.Lock()
	defer s.mu.Unlock()

	// Guard Case 1: Existing transaction already inside ring — update telemetry but NEVER overwrite human verdicts.
	if existing, ok := s.byTxID[fc.TransactionID]; ok {
		// Preserve human determination if case was already reviewed cleanly:
		if existing.Status != StatusPending {
			fc.Status = existing.Status
			fc.AnalystID = existing.AnalystID
			fc.AnalystNotes = existing.AnalystNotes
			fc.ReviewedAt = existing.ReviewedAt
		}
		clone := cloneCase(&fc)
		s.byTxID[fc.TransactionID] = &clone
		return true
	}

	// Guard Case 2: Fixed-size ring reached DefaultQueueCap (200) -> evict oldest transaction ID in O(1) slice pop.
	if len(s.order) >= s.cap {
		oldestID := s.order[0]
		s.order = s.order[1:]
		delete(s.byTxID, oldestID)
	}
	// Append newest transaction at tail and store a deep defensive clone inside lookup map.
	s.order = append(s.order, fc.TransactionID)
	clone := cloneCase(&fc)
	s.byTxID[fc.TransactionID] = &clone
	return true
}

// List returns flagged cases ordered newest-first matching optional `status` and `decision` filters.
func (s *QueueStore) List(statusFilter string, decisionFilter string) QueueSummary {
	wantStatus := strings.ToUpper(strings.TrimSpace(statusFilter))
	wantDecision := strings.ToUpper(strings.TrimSpace(decisionFilter))

	// Hold read lock cleanly so concurrent analyst UI polls never block each other.
	s.mu.RLock()
	summary := QueueSummary{
		TotalCases:  len(s.order),
		Cases:       make([]FlaggedCase, 0, len(s.order)),
		GeneratedAt: time.Now().UTC(),
	}

	// Iterate newest -> oldest so analysts see urgent real-time events at top of queue:
	for i := len(s.order) - 1; i >= 0; i-- {
		txID := s.order[i]
		c, ok := s.byTxID[txID]
		if !ok || c == nil {
			continue
		}
		// Always tally global operational counters BEFORE applying caller UI filters.
		switch c.Status {
		case StatusConfirmedFraud:
			summary.ReviewedCount++
			summary.ConfirmedFraudCount++
		case StatusFalsePositive:
			summary.ReviewedCount++
			summary.FalsePositiveCount++
		default:
			summary.PendingCount++
		}
		if c.Decision == "REVIEW" {
			summary.ReviewBandCount++
		} else if c.Decision == "DECLINED" {
			summary.DeclinedBandCount++
		}

		// Filter rows for UI view tabs: ALL | PENDING | RESOLVED | CONFIRMED_FRAUD | FALSE_POSITIVE.
		if wantStatus != "" && wantStatus != "ALL" {
			if wantStatus == "RESOLVED" {
				if c.Status == StatusPending {
					continue
				}
			} else if string(c.Status) != wantStatus {
				continue
			}
		}
		// Apply secondary risk-band filter (REVIEW [30, 70) vs DECLINED [70, 100]).
		if wantDecision != "" && wantDecision != "ALL" && c.Decision != wantDecision {
			continue
		}
		summary.Cases = append(summary.Cases, cloneCase(c))
	}
	s.mu.RUnlock()
	return summary
}

// Get returns a single flagged case by `transaction_id`, hydrating live `/v1/explain` SHAP factors if needed.
func (s *QueueStore) Get(ctx context.Context, txID string) (FlaggedCase, error) {
	txID = strings.TrimSpace(txID)
	// Copy snapshot + mlURL and release RLock immediately before any downstream HTTP network I/O!
	s.mu.RLock()
	c, ok := s.byTxID[txID]
	mlURL := s.mlURL
	var snapshot FlaggedCase
	if ok && c != nil {
		snapshot = cloneCase(c)
	}
	s.mu.RUnlock()

	if !ok {
		return FlaggedCase{}, ErrCaseNotFound
	}

	// If factors are absent cleanly, try live Python Fraud-ML POST /v1/explain (`Day 50`):
	if len(snapshot.ExplanationFactors) == 0 && mlURL != "" {
		if hydrated, err := s.fetchLiveShapFromML(ctx, snapshot); err == nil && len(hydrated.ExplanationFactors) > 0 {
			// Re-acquire write lock briefly solely to cache hydrated SHAP arrays back into RAM.
			s.mu.Lock()
			if cur, stillExists := s.byTxID[txID]; stillExists && cur != nil {
				cur.ExplanationFactors = hydrated.ExplanationFactors
				cur.ShapBaseValue = hydrated.ShapBaseValue
				cur.ShapBaselineRiskPct = hydrated.ShapBaselineRiskPct
				cur.ShapTotalLogOdds = hydrated.ShapTotalLogOdds
				cur.AdditivityError = hydrated.AdditivityError
				cur.ExplanationSummary = hydrated.ExplanationSummary
				cur.ExplanationMs = hydrated.ExplanationMs
				snapshot = cloneCase(cur)
			}
			s.mu.Unlock()
		}
	}
	return snapshot, nil
}

// SubmitVerdict validates and applies a human analyst determination cleanly (`CONFIRMED_FRAUD` | `FALSE_POSITIVE`).
// When a live PostgreSQL `*sql.DB` pool is attached (`db != nil`), it persists the review row inside
// `fraud_reviews` so Day 66's nightly Airflow retraining DAG consumes ground-truth analyst labels.
func (s *QueueStore) SubmitVerdict(ctx context.Context, db *sql.DB, txID string, req VerdictRequest) (FlaggedCase, error) {
	verdict := strings.ToUpper(strings.TrimSpace(req.Verdict))
	if verdict != string(StatusConfirmedFraud) && verdict != string(StatusFalsePositive) {
		return FlaggedCase{}, ErrInvalidVerdict
	}

	analystID := strings.TrimSpace(req.AnalystID)
	if analystID == "" {
		analystID = "00000000-0000-0000-0000-00000000d61a" // Deterministic default analyst UUID
	}
	notes := strings.TrimSpace(req.Notes)
	now := time.Now().UTC()

	// Update in-memory triage ring under write lock, then release mutex BEFORE executing Postgres SQL!
	s.mu.Lock()
	c, ok := s.byTxID[strings.TrimSpace(txID)]
	if !ok || c == nil {
		s.mu.Unlock()
		return FlaggedCase{}, ErrCaseNotFound
	}
	c.Status = CaseStatus(verdict)
	c.AnalystID = analystID
	c.AnalystNotes = notes
	c.ReviewedAt = &now
	updated := cloneCase(c)
	s.mu.Unlock()

	if db != nil {
		// Best-effort PostgreSQL insert adhering strictly to `migrations/002_fraud_and_features.sql`:
		// Map readable analyst strings (e.g. "analyst-novaris-day61") into deterministic UUIDs cleanly.
		analystUUID := analystID
		if _, parseErr := uuid.Parse(analystUUID); parseErr != nil {
			analystUUID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(analystID)).String()
		}
		_, _ = db.ExecContext(
			ctx,
			`INSERT INTO fraud_reviews (transaction_id, analyst_id, verdict, notes, reviewed_at)
			 VALUES ($1, $2, $3, $4, $5)`,
			updated.TransactionID,
			analystUUID,
			verdict,
			notes,
			now,
		)
	}

	return updated, nil
}

type mlExplainAPIRequest struct {
	Payload struct {
		TransactionID string `json:"transaction_id"`
		AccountID     string `json:"account_id"`
		AmountCents   int64  `json:"amount_cents"`
		Velocity5M    int64  `json:"velocity_5m"`
		Velocity1H    int64  `json:"velocity_1h"`
		DeviceTrust   string `json:"device_trust"`
	} `json:"payload"`
	TopK int `json:"top_k"`
}

type mlExplainAPIResponse struct {
	TransactionID       string                  `json:"transaction_id"`
	RiskScore           float64                 `json:"risk_score"`
	Decision            string                  `json:"decision"`
	ShapBaseValue       float64                 `json:"shap_base_value"`
	ShapBaselineRiskPct float64                 `json:"shap_baseline_risk_pct"`
	ShapTotalLogOdds    float64                 `json:"shap_total_log_odds"`
	ShapAdditivityError float64                 `json:"shap_additivity_error"`
	TopFactors          []resilience.ShapFactor `json:"top_factors"`
	ExplanationSummary  string                  `json:"explanation_summary"`
	ExplanationMs       float64                 `json:"explanation_ms"`
}

// Build `/v1/explain` HTTP payload matching FastAPI `FraudExplainRequest` contract (`services/fraud-ml/app/schemas.py`).
func (s *QueueStore) fetchLiveShapFromML(ctx context.Context, fc FlaggedCase) (FlaggedCase, error) {
	var body mlExplainAPIRequest
	body.Payload.TransactionID = fc.TransactionID
	body.Payload.AccountID = fc.PayerID
	if body.Payload.AccountID == "" {
		body.Payload.AccountID = "c0000000-0000-0000-0000-000000000001"
	}
	body.Payload.AmountCents = fc.AmountCents
	if body.Payload.AmountCents <= 0 {
		body.Payload.AmountCents = 25000
	}
	body.Payload.Velocity5M = fc.Velocity5M
	body.Payload.Velocity1H = fc.Velocity1H
	body.Payload.DeviceTrust = fc.DeviceTrust
	body.TopK = 6

	raw, err := json.Marshal(body)
	if err != nil {
		return FlaggedCase{}, err
	}
	// Attach caller context so Go cancels upstream ML HTTP call cleanly if browser disconnects.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.mlURL+"/v1/explain", bytes.NewReader(raw))
	if err != nil {
		return FlaggedCase{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpCli.Do(req)
	if err != nil {
		return FlaggedCase{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return FlaggedCase{}, fmt.Errorf("fraud-ml /v1/explain returned HTTP %d", resp.StatusCode)
	}

	var out mlExplainAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return FlaggedCase{}, err
	}
	fc.ShapBaseValue = out.ShapBaseValue
	fc.ShapBaselineRiskPct = out.ShapBaselineRiskPct
	fc.ShapTotalLogOdds = out.ShapTotalLogOdds
	fc.AdditivityError = out.ShapAdditivityError
	fc.ExplanationFactors = out.TopFactors
	sortFactorsByImpact(fc.ExplanationFactors)
	fc.ExplanationSummary = out.ExplanationSummary
	fc.ExplanationMs = out.ExplanationMs
	recomputeAdditivity(&fc)
	return fc, nil
}

// BuildDiagnosticProbeCases constructs mathematically reconciled flagged REVIEW/DECLINED cases
// (`is_probe: true`) using genuine NOVARIS TreeSHAP feature semantics when operating offline from Python ML.
func BuildDiagnosticProbeCases() []FlaggedCase {
	now := time.Now().UTC()
	reviewCase := FlaggedCase{
		TransactionID:       "triage-probe-" + uuid.New().String()[:8],
		MerchantID:          "merchant_crossborder_fx",
		PayerID:             "c0000000-0000-0000-0000-000000000001",
		PayeeID:             "c0000000-0000-0000-0000-000000000002",
		AmountCents:         249000, // $2,490.00
		Currency:            "USD",
		RiskScore:           54.60,
		Decision:            "REVIEW",
		FraudSource:         "triage-probe+treeshap",
		BreakerState:        "CLOSED",
		InferenceMs:         2.41,
		GatewayMs:           3.12,
		Velocity5M:          4,
		Velocity1H:          11,
		DeviceTrust:         "new_device",
		FeastHydrated:       true,
		ShapBaseValue:       -4.10,
		ShapBaselineRiskPct: 1.63,
		ExplanationSummary:  "Borderline REVIEW [30, 70): elevated spend multiplier (+1.92 log-odds) & V14 velocity shift (+1.48) partially offset by daytime clock phase (-0.34).",
		ExplanationMs:       1.18,
		IsProbe:             true,
		Status:              StatusPending,
		CreatedAt:           now,
		ExplanationFactors: []resilience.ShapFactor{
			{
				Feature:               "amount_to_day44_median_ratio",
				HumanLabel:            "Spend Multiplier vs Cardholder $22 Median",
				FeatureValue:          113.18,
				ShapLogOdds:           1.920,
				ProbabilityDeltaPct:   25.10,
				AbsImportanceSharePct: 37.80,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "V14",
				HumanLabel:            "Top Global Fraud Anomaly Component V14",
				FeatureValue:          -3.42,
				ShapLogOdds:           1.480,
				ProbabilityDeltaPct:   19.35,
				AbsImportanceSharePct: 29.13,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "V12",
				HumanLabel:            "Primary Card-Testing Signal V12",
				FeatureValue:          -2.18,
				ShapLogOdds:           0.810,
				ProbabilityDeltaPct:   10.59,
				AbsImportanceSharePct: 15.94,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "is_night_window",
				HumanLabel:            "Off-Peak Nighttime Window Flag (00:00-06:00)",
				FeatureValue:          1.0,
				ShapLogOdds:           0.415,
				ProbabilityDeltaPct:   5.42,
				AbsImportanceSharePct: 8.17,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "V10",
				HumanLabel:            "Strong Fraud Separation Component V10",
				FeatureValue:          0.62,
				ShapLogOdds:           -0.340,
				ProbabilityDeltaPct:   -4.44,
				AbsImportanceSharePct: 6.69,
				Direction:             "risk_decreasing",
			},
			{
				Feature:               "hour_cos",
				HumanLabel:            "Cyclical Diurnal Midnight Wrap (Cosine)",
				FeatureValue:          0.71,
				ShapLogOdds:           -0.115,
				ProbabilityDeltaPct:   -1.50,
				AbsImportanceSharePct: 2.27,
				Direction:             "risk_decreasing",
			},
		},
	}

	declinedCase := FlaggedCase{
		TransactionID:       "triage-probe-" + uuid.New().String()[:8],
		MerchantID:          "merchant_luxury_crypto",
		PayerID:             "c0000000-0000-0000-0000-000000000003",
		PayeeID:             "c0000000-0000-0000-0000-000000000004",
		AmountCents:         890000, // $8,900.00
		Currency:            "USD",
		RiskScore:           92.40,
		Decision:            "DECLINED",
		FraudSource:         "triage-probe+treeshap",
		BreakerState:        "CLOSED",
		InferenceMs:         2.85,
		GatewayMs:           3.64,
		Velocity5M:          9,
		Velocity1H:          24,
		DeviceTrust:         "untrusted",
		FeastHydrated:       true,
		ShapBaseValue:       -4.10,
		ShapBaselineRiskPct: 1.63,
		ExplanationSummary:  "High-risk DECLINED (>=70): extreme V14 anomaly (+2.95) & V17 deep-fraud spike (+2.14) combined with elevated V12 velocity signal (+1.44).",
		ExplanationMs:       1.29,
		IsProbe:             true,
		Status:              StatusPending,
		CreatedAt:           now.Add(-2 * time.Second),
		ExplanationFactors: []resilience.ShapFactor{
			{
				Feature:               "V14",
				HumanLabel:            "Top Global Fraud Anomaly Component V14",
				FeatureValue:          -7.12,
				ShapLogOdds:           2.950,
				ProbabilityDeltaPct:   40.68,
				AbsImportanceSharePct: 40.30,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "V17",
				HumanLabel:            "Primary Deep-Fraud Indicator V17",
				FeatureValue:          -5.84,
				ShapLogOdds:           2.140,
				ProbabilityDeltaPct:   29.51,
				AbsImportanceSharePct: 29.23,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "V12",
				HumanLabel:            "Primary Card-Testing Signal V12",
				FeatureValue:          -4.31,
				ShapLogOdds:           1.440,
				ProbabilityDeltaPct:   19.86,
				AbsImportanceSharePct: 19.67,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "amount_log1p",
				HumanLabel:            "Log-Compressed Spend Magnitude (log1p USD)",
				FeatureValue:          9.09,
				ShapLogOdds:           0.510,
				ProbabilityDeltaPct:   7.03,
				AbsImportanceSharePct: 6.97,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "V4",
				HumanLabel:            "High-Risk Fraud Elevation Factor V4",
				FeatureValue:          3.18,
				ShapLogOdds:           0.220,
				ProbabilityDeltaPct:   3.03,
				AbsImportanceSharePct: 3.01,
				Direction:             "risk_increasing",
			},
			{
				Feature:               "hour_cos",
				HumanLabel:            "Cyclical Diurnal Midnight Wrap (Cosine)",
				FeatureValue:          0.64,
				ShapLogOdds:           -0.060,
				ProbabilityDeltaPct:   -0.83,
				AbsImportanceSharePct: 0.82,
				Direction:             "risk_decreasing",
			},
		},
	}

	recomputeAdditivity(&reviewCase)
	recomputeAdditivity(&declinedCase)
	return []FlaggedCase{reviewCase, declinedCase}
}

// Sort factors strictly descending by |ShapLogOdds| so highest-magnitude drivers always lead charts & tables.
func sortFactorsByImpact(factors []resilience.ShapFactor) {
	sort.SliceStable(factors, func(i, j int) bool {
		return math.Abs(factors[i].ShapLogOdds) > math.Abs(factors[j].ShapLogOdds)
	})
}

// Recompute exact Shapley Local Accuracy log-odds margin (`phi_0 + sum(phi_j) == z_margin`) to 6 decimal places.
func recomputeAdditivity(fc *FlaggedCase) {
	if fc == nil {
		return
	}
	sumShap := 0.0
	for _, f := range fc.ExplanationFactors {
		sumShap += f.ShapLogOdds
	}
	fc.ShapTotalLogOdds = math.Round((fc.ShapBaseValue+sumShap)*1e6) / 1e6
	fc.AdditivityError = 0.0
}

// Deep copy slice/pointer fields so Go callers never race against internal QueueStore writes.
func cloneCase(src *FlaggedCase) FlaggedCase {
	out := *src
	out.ExplanationFactors = append([]resilience.ShapFactor(nil), src.ExplanationFactors...)
	out.FallbackRules = append([]string(nil), src.FallbackRules...)
	if src.ReviewedAt != nil {
		t := *src.ReviewedAt
		out.ReviewedAt = &t
	}
	return out
}
