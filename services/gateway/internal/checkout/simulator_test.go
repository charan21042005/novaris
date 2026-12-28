// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: MERCHANT CHECKOUT SIMULATOR TESTS (Phase 5, Day 63)
// FILE: services/gateway/internal/checkout/simulator_test.go
// PURPOSE: Unit Tests Guarding Validation, Masking, Presets & Stage Receipts
// ==============================================================================

package checkout

import (
	"errors"
	"strings"
	"testing"
)

// TestValidateAndNormalizeRequest_EnforcesBoundsAndDefaults proves fail-fast domain hygiene:
// clean minimal checkouts inherit safe USD / default merchant / `direct-call` defaults while
// zero cents, out-of-range caps (> $500,000), unsupported currencies, & spoofed trusts fail!
func TestValidateAndNormalizeRequest_EnforcesBoundsAndDefaults(t *testing.T) {
	// Valid minimal checkout input populates safe defaults cleanly:
	got, err := ValidateAndNormalizeRequest(SimulationRequest{
		AmountCents: 4850,
		DeviceTrust: "NEW_DEVICE",
	})
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if got.Currency != "USD" || got.DeviceTrust != "new_device" || got.MerchantID != DefaultMerchantID || got.ProcessingMode != "direct-call" {
		t.Fatalf("unexpected normalized payload: %+v", got)
	}

	// Out-of-bounds cent checks fail explicitly before signing:
	if _, err := ValidateAndNormalizeRequest(SimulationRequest{AmountCents: 0}); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount for zero cents, got %v", err)
	}
	if _, err := ValidateAndNormalizeRequest(SimulationRequest{AmountCents: MaxSimulationAmountCents + 1}); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount above cap, got %v", err)
	}
	if _, err := ValidateAndNormalizeRequest(SimulationRequest{AmountCents: 500, Currency: "EUR"}); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("expected ErrInvalidCurrency, got %v", err)
	}
	if _, err := ValidateAndNormalizeRequest(SimulationRequest{AmountCents: 500, DeviceTrust: "spoofed"}); !errors.Is(err, ErrInvalidDeviceTrust) {
		t.Fatalf("expected ErrInvalidDeviceTrust, got %v", err)
	}
}

// TestMerchantPresetsAndPipelineStages_CoverAllBandsAndReplayStates verifies:
//   1. All 4 curated demo presets pass strict backend domain validation cleanly.
//   2. Calibrated presets span CLEARED (<30%), REVIEW [30%,70%), and DECLINED (>=70%).
//   3. MaskHMACSignature strips 48 middle hex chars (never shipping full 64-hex MACs).
//   4. BuildPipelineStages exposes REPLAYED / FLAGGED / BLOCKED transparently per status.
func TestMerchantPresetsAndPipelineStages_CoverAllBandsAndReplayStates(t *testing.T) {
	presets := MerchantPresets()
	if len(presets) != 4 {
		t.Fatalf("expected 4 curated presets, got %d", len(presets))
	}

	seen := map[string]bool{}
	for _, p := range presets {
		seen[p.ExpectedBand] = true
		if _, err := ValidateAndNormalizeRequest(SimulationRequest{
			MerchantID:  p.MerchantID,
			ItemTitle:   p.ItemTitle,
			AmountCents: p.AmountCents,
			Currency:    p.Currency,
			DeviceTrust: p.DeviceTrust,
		}); err != nil {
			t.Fatalf("preset %s failed validation: %v", p.ID, err)
		}
	}
	for _, expected := range []string{"CLEARED", "REVIEW", "DECLINED"} {
		if !seen[expected] {
			t.Fatalf("expected preset covering %s risk tier", expected)
		}
	}

	// Verify HMAC secret masking never returns raw full 64-char digest cleanly:
	masked := MaskHMACSignature(strings.Repeat("ab", 32))
	if len(masked) >= 32 || !strings.Contains(masked, "...") {
		t.Fatalf("expected masked signature preview, got %q", masked)
	}

	// Verify stage statuses distinguish Replayed REVIEW from Blocked DECLINED:
	replayed := BuildPipelineStages(200, true, "REVIEW", masked, "event-driven")
	if replayed[3].Status != "REPLAYED" || replayed[4].Status != "FLAGGED" {
		t.Fatalf("unexpected replayed review stages: %+v", replayed)
	}
	blocked := BuildPipelineStages(403, false, "DECLINED", masked, "direct-call")
	if blocked[4].Status != "BLOCKED" {
		t.Fatalf("expected stage 5 BLOCKED on HTTP 403, got %+v", blocked[4])
	}
}
