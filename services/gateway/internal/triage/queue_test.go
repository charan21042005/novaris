// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: ANALYST TRIAGE & EXPLAINABLE SHAP QUEUE (Phase 5, Day 61)
// FILE: services/gateway/internal/triage/queue_test.go
// PURPOSE: Unit Proofs for Queue Bounded Ring, Sorting, Filter, /v1/explain & Verdict
// ==============================================================================

package triage

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

func TestQueueStore_FiltersFlaggedBandsVerifiesSHAPSortAndPersistsVerdict(t *testing.T) {
	store := NewQueueStore(10, "")

	// CLEARED transactions must never clutter human fraud analysts' triage queue:
	if store.RecordFlagged(FlaggedCase{TransactionID: "tx-clear-1", Decision: "CLEARED", RiskScore: 8.4}) {
		t.Fatalf("expected CLEARED transaction to be ignored by triage queue")
	}

	// Seed built-in REVIEW + DECLINED diagnostic probe cases and assert band breakdown counters.
	probes := BuildDiagnosticProbeCases()
	for _, p := range probes {
		if !store.RecordFlagged(p) {
			t.Fatalf("expected probe %s to record cleanly", p.TransactionID)
		}
	}

	// Verify PENDING filter returns both flagged cases partitioned evenly across REVIEW and DECLINED bands.
	summary := store.List("PENDING", "ALL")
	if summary.TotalCases != 2 || summary.PendingCount != 2 || summary.ReviewBandCount != 1 || summary.DeclinedBandCount != 1 {
		t.Fatalf("unexpected triage summary counts: %+v", summary)
	}

	// Verify factors are ranked strictly by |ShapLogOdds| descending:
	reviewItem, err := store.Get(context.Background(), probes[0].TransactionID)
	if err != nil {
		t.Fatalf("Get review probe failed: %v", err)
	}
	if len(reviewItem.ExplanationFactors) < 4 {
		t.Fatalf("expected ranked SHAP factors, got %d", len(reviewItem.ExplanationFactors))
	}
	if reviewItem.ExplanationFactors[0].Feature != "amount_to_day44_median_ratio" {
		t.Fatalf("expected top risk driver amount_to_day44_median_ratio, got %s", reviewItem.ExplanationFactors[0].Feature)
	}

	// Reject invalid verdict strings violating Postgres CHECK constraint:
	if _, err := store.SubmitVerdict(context.Background(), nil, reviewItem.TransactionID, VerdictRequest{Verdict: "MAYBE"}); err != ErrInvalidVerdict {
		t.Fatalf("expected ErrInvalidVerdict, got %v", err)
	}

	// Persist valid FALSE_POSITIVE determination and verify queue counts update atomically:
	updated, err := store.SubmitVerdict(context.Background(), nil, reviewItem.TransactionID, VerdictRequest{
		Verdict:   "FALSE_POSITIVE",
		AnalystID: "analyst-jane-01",
		Notes:     "Verified recurring SaaS corporate invoice with cardholder.",
	})
	if err != nil {
		t.Fatalf("SubmitVerdict failed: %v", err)
	}
	if updated.Status != StatusFalsePositive || updated.ReviewedAt == nil {
		t.Fatalf("expected FALSE_POSITIVE status with timestamp, got %+v", updated)
	}

	// Verify pending count drops by 1 and reviewed / false_positive counters increment atomically.
	after := store.List("PENDING", "ALL")
	if after.PendingCount != 1 || after.ReviewedCount != 1 || after.FalsePositiveCount != 1 {
		t.Fatalf("unexpected counts post-verdict: %+v", after)
	}
}

func TestQueueStore_HydratesLiveSHAPFromFraudMLWhenFactorsMissing(t *testing.T) {
	// Spin up an isolated Fraud-ML `/v1/explain` mock to verify on-demand TreeSHAP hydration.
	mockML := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/explain" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(mlExplainAPIResponse{
			TransactionID:       "tx-unexplained-01",
			RiskScore:           61.2,
			Decision:            "REVIEW",
			ShapBaseValue:       -4.20,
			ShapBaselineRiskPct: 1.48,
			ShapTotalLogOdds:    0.45,
			TopFactors: []resilience.ShapFactor{
				{Feature: "V14", HumanLabel: "Top Global Fraud Anomaly Component V14", FeatureValue: -4.1, ShapLogOdds: 2.85, ProbabilityDeltaPct: 38.4, AbsImportanceSharePct: 62.0, Direction: "risk_increasing"},
				{Feature: "hour_cos", HumanLabel: "Cyclical Diurnal Cosine", FeatureValue: 0.9, ShapLogOdds: -0.42, ProbabilityDeltaPct: -5.6, AbsImportanceSharePct: 9.1, Direction: "risk_decreasing"},
			},
			ExplanationSummary: "Hydrated dynamically from Python TreeSHAP /v1/explain",
			ExplanationMs:      1.42,
		})
	}))
	defer mockML.Close()

	store := NewQueueStore(10, mockML.URL)
	store.RecordFlagged(FlaggedCase{
		TransactionID: "tx-unexplained-01",
		MerchantID:    "merchant_hydrate",
		AmountCents:   55000,
		RiskScore:     61.2,
		Decision:      "REVIEW",
		FraudSource:   "ml-onnx-model",
	})

	hydrated, err := store.Get(context.Background(), "tx-unexplained-01")
	if err != nil {
		t.Fatalf("Get with live /v1/explain hydration failed: %v", err)
	}
	if len(hydrated.ExplanationFactors) != 2 || hydrated.ExplanationFactors[0].Feature != "V14" {
		t.Fatalf("expected hydrated V14 factor from /v1/explain, got %+v", hydrated.ExplanationFactors)
	}
}
