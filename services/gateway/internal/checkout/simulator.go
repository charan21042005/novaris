// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: MERCHANT CHECKOUT SIMULATOR DOMAIN (Phase 5, Day 63)
// FILE: services/gateway/internal/checkout/simulator.go
// PURPOSE: Safe Validation, Merchant Presets & 5-Layer Security Pipeline Receipts
//          Backing `POST /v1/checkout/simulate` Without Exposing Secrets to Chrome
// ==============================================================================
//
// 📚 DAY 63 BEGINNER CS ARCHITECTURE ("WHY SERVER-SIDE BFF SIGNING?"):
//
// NOVARIS's `/v1/payments` endpoint sits behind five strict production security
// layers (`JWT -> Token-Bucket RateLimiter -> HMAC-SHA256 -> Idempotency -> OCC`).
// If browser React code computed raw JWTs or `HMAC-SHA256` signatures directly,
// ANY curious visitor pressing F12 DevTools could copy the server signing secret!
//
// Instead, Day 63 introduces a thin server-side Merchant Checkout Simulator route
// (`POST /v1/checkout/simulate`) inside the Go Gateway:
//   1. Browser submits a clean JSON checkout order (`amount_cents`, `device_trust`,
//      optional `idempotency_key`, and `processing_mode`).
//   2. Go validates strict financial constraints (positive safe integer cents,
//      supported currency `USD`, allowed `device_trust` enum).
//   3. Go signs a REAL JWT Bearer token + HMAC-SHA256 timestamped signature inside
//      server memory and executes the request THROUGH the exact `/v1/payments`
//      5-layer middleware chain — proving zero mocks, genuine rate limits, real
//      idempotency deduplication, ONNX/Rule fraud verdicts, OCC ledger writes, and
//      live WebSocket / SHAP Triage propagation!
// ==============================================================================

package checkout

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// MaxSimulationAmountCents guards against accidental float/overflow inputs ($500,000.00).
	MaxSimulationAmountCents int64 = 50_000_000

	// DefaultMerchantID identifies the interactive demo storefront inside JWT & WS telemetry.
	DefaultMerchantID = "merchant_novaris_demo"

	// DefaultRecipientAccountID targets the canonical beta ledger account UUID from Phase 1 seeds.
	DefaultRecipientAccountID = "c0000000-0000-0000-0000-000000000002"
)

var (
	// ErrInvalidAmount signals non-positive or out-of-range cent values from checkout forms.
	ErrInvalidAmount = errors.New("checkout: amount_cents must be between 1 and 50000000")

	// ErrInvalidCurrency signals unsupported settlement currencies (Week 9 validates USD).
	ErrInvalidCurrency = errors.New("checkout: currency must be USD")

	// ErrInvalidDeviceTrust guards `device_trust` enums forwarded cleanly to Fraud-ML.
	ErrInvalidDeviceTrust = errors.New("checkout: device_trust must be trusted, new_device, or untrusted")
)

// PresetScenario describes a curated merchant cart item tuned to exercise all 3 NOVARIS bands.
type PresetScenario struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	MerchantID      string `json:"merchant_id"`
	ItemTitle       string `json:"item_title"`
	AmountCents     int64  `json:"amount_cents"`
	Currency        string `json:"currency"`
	DeviceTrust     string `json:"device_trust"`
	ExpectedBand    string `json:"expected_band"`
	EducationalNote string `json:"educational_note"`
}

// SimulationRequest defines the browser-submitted merchant checkout order payload.
type SimulationRequest struct {
	MerchantID     string `json:"merchant_id"`
	ItemTitle      string `json:"item_title"`
	AmountCents    int64  `json:"amount_cents"`
	Currency       string `json:"currency"`
	Recipient      string `json:"recipient"`
	DeviceTrust    string `json:"device_trust"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	ProcessingMode string `json:"processing_mode,omitempty"` // "direct-call" (default) | "event-driven"
}

// PipelineStageStatus exposes non-secret telemetry for each middleware layer executed on checkout.
type PipelineStageStatus struct {
	Layer   string `json:"layer"`
	Status  string `json:"status"` // "PASSED" | "REPLAYED" | "BLOCKED" | "FLAGGED"
	Summary string `json:"summary"`
}

// ValidatedRequest normalizes defaults after passing business validation checks.
type ValidatedRequest struct {
	MerchantID     string
	ItemTitle      string
	AmountCents    int64
	Currency       string
	Recipient      string
	DeviceTrust    string
	IdempotencyKey string
	ProcessingMode string
}

// MerchantPresets returns four deterministic demo orders spanning CLEARED, REVIEW, and DECLINED.
func MerchantPresets() []PresetScenario {
	return []PresetScenario{
		{
			ID:              "coffee-cleared",
			Label:           "Express Retail ($48.50)",
			MerchantID:      "merchant_novaris_cafe",
			ItemTitle:       "Espresso Machine Calibration Kit",
			AmountCents:     4850,
			Currency:        "USD",
			DeviceTrust:     "trusted",
			ExpectedBand:    "CLEARED",
			EducationalNote: "Low-dollar trusted hardware checkout; settles atomically in milliseconds with zero triage noise.",
		},
		{
			ID:              "workstation-review",
			Label:           "Pro Workstation ($6,250.00)",
			MerchantID:      "merchant_novaris_hardware",
			ItemTitle:       "NOVARIS Studio GPU Workstation",
			AmountCents:     625000,
			Currency:        "USD",
			DeviceTrust:     "new_device",
			ExpectedBand:    "REVIEW",
			EducationalNote: "High-value spend on a fresh device; clears Auth provisionally while routing live SHAP drivers to Analyst Triage.",
		},
		{
			ID:              "fx-untrusted-review",
			Label:           "FX Remittance ($2,490.00)",
			MerchantID:      "merchant_fx_novaris",
			ItemTitle:       "Cross-Border B2B Invoice #6302",
			AmountCents:     249000,
			Currency:        "USD",
			DeviceTrust:     "untrusted",
			ExpectedBand:    "REVIEW",
			EducationalNote: "Untrusted fingerprint above $1,000 triggers calibrated [30, 70) queue investigation.",
		},
		{
			ID:              "whale-declined",
			Label:           "High-Risk Wire ($28,500.00)",
			MerchantID:      "merchant_luxury_vault",
			ItemTitle:       "High-Value Bearer Precious Bullion Order",
			AmountCents:     2850000,
			Currency:        "USD",
			DeviceTrust:     "untrusted",
			ExpectedBand:    "DECLINED",
			EducationalNote: "Extreme amount + untrusted terminal blocks BEFORE ledger settlement (HTTP 403) and alerts Ops + SHAP UI.",
		},
	}
}

// ValidateAndNormalizeRequest enforces Day 63 checkout constraints before Gateway signing runs.
//
// Why validate cleanly inside `internal/checkout` BEFORE minting JWT/HMAC tokens?
//   1. Domain First (Fail-Fast Hygiene): Bad payloads (`0` cents, `"EUR"`, unknown trust)
//      never waste CPU minting cryptographic tokens or acquiring rate-limit buckets.
//   2. Canonical String Normalization: Uppercases `"usd"` -> `"USD"` and lowercases
//      `"NEW_DEVICE "` -> `"new_device"` so React and curl callers behave identically.
//   3. Integer Subunit Guard (`int64`): Amounts stay strictly inside `[1, 50_000_000]`
//      cents (`$0.01 .. $500,000.00`), preventing negative transfers or int64 wraparound.
func ValidateAndNormalizeRequest(req SimulationRequest) (ValidatedRequest, error) {
	// Reject non-positive values (`0`, negatives) and runaway > $500k demo orders:
	if req.AmountCents <= 0 || req.AmountCents > MaxSimulationAmountCents {
		return ValidatedRequest{}, ErrInvalidAmount
	}

	// Empty currency defaults safely to `"USD"`; non-USD currencies fail loudly cleanly:
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "USD"
	}
	if currency != "USD" {
		return ValidatedRequest{}, ErrInvalidCurrency
	}

	// Restrict `device_trust` strictly to the 3 feature values calibrated in Phase 4:
	deviceTrust := strings.ToLower(strings.TrimSpace(req.DeviceTrust))
	if deviceTrust == "" {
		deviceTrust = "trusted"
	}
	switch deviceTrust {
	case "trusted", "new_device", "untrusted":
	default:
		return ValidatedRequest{}, ErrInvalidDeviceTrust
	}

	// Populate friendly storefront & canonical Phase 1 beta account defaults when omitted:
	merchantID := strings.TrimSpace(req.MerchantID)
	if merchantID == "" {
		merchantID = DefaultMerchantID
	}
	itemTitle := strings.TrimSpace(req.ItemTitle)
	if itemTitle == "" {
		itemTitle = "NOVARIS Demo Checkout Order"
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		recipient = DefaultRecipientAccountID
	}

	// Restrict processing pipeline mode strictly to `"direct-call"` (OCC) or `"event-driven"` (Kafka):
	mode := strings.ToLower(strings.TrimSpace(req.ProcessingMode))
	if mode != "event-driven" {
		mode = "direct-call"
	}

	return ValidatedRequest{
		MerchantID:     merchantID,
		ItemTitle:      itemTitle,
		AmountCents:    req.AmountCents,
		Currency:       currency,
		Recipient:      recipient,
		DeviceTrust:    deviceTrust,
		IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
		ProcessingMode: mode,
	}, nil
}

// MaskHMACSignature reveals only a safe non-reconstructible hex prefix in checkout receipts.
// Showing `first12...last4` gives engineers visual proof that Layer 3 HMAC-SHA256 executed on
// the real canonical payload without ever transmitting enough hex bits for brute-force analysis.
func MaskHMACSignature(fullHexSig string) string {
	if len(fullHexSig) <= 12 {
		return fullHexSig
	}
	return fullHexSig[:12] + "..." + fullHexSig[len(fullHexSig)-4:]
}

// BuildPipelineStages translates Gateway HTTP execution outcome into 5 transparent UI audit steps.
//
// Each layer mirrors the exact execution order of `SetupServerMux`'s protected `/v1/payments` stack:
//   Layer 1 -> HS256 JWT Bearer Auth (`internal/auth/jwt.go`)
//   Layer 2 -> Continuous Lazy Token-Bucket Rate Limiter (`internal/ratelimit`)
//   Layer 3 -> Canonical HMAC-SHA256 + ±300s Timestamp Anti-Replay (`internal/auth/hmac.go`)
//   Layer 4 -> Request-Body SHA-256 Idempotency Deduplication (`idempotency.go`)
//   Layer 5 -> CircuitBreaker-Protected Fraud AI + OCC Ledger or Kafka (`resilience` + `streaming`)
func BuildPipelineStages(
	httpStatus int,
	idempotentReplayed bool,
	fraudDecision string,
	hmacPrefix string,
	processingMode string,
) []PipelineStageStatus {
	// Layer 2 short-circuits with HTTP 429 when burst credits (`C=10, R=2/s`) drop below 1.0:
	rateStatus := "PASSED"
	rateSummary := "Per-merchant token bucket quota verified cleanly."
	if httpStatus == 429 {
		rateStatus = "BLOCKED"
		rateSummary = "HTTP 429 Too Many Requests: token bucket burst limit exhausted."
	}

	// Layer 4 distinguishes fresh commit, safe `Idempotent-Replayed` retry, and `422` payload tamper:
	idempStatus := "PASSED"
	idempSummary := "Fresh SHA-256 request fingerprint committed safely."
	if idempotentReplayed {
		idempStatus = "REPLAYED"
		idempSummary = "Idempotent-Replayed: true — exact cached ledger receipt returned without double-charging!"
	} else if httpStatus == 422 {
		idempStatus = "BLOCKED"
		idempSummary = "HTTP 422 Unprocessable Entity: Idempotency-Key reused with altered payload bytes!"
	} else if httpStatus == 429 {
		idempStatus = "BLOCKED"
		idempSummary = "Skipped cleanly after fail-fast RateLimit rejection."
	}

	// Layer 5 translates calibrated Fraud verdicts (`CLEARED`, `REVIEW`, `DECLINED`) & blocks:
	decisionStatus := "PASSED"
	if strings.EqualFold(fraudDecision, "DECLINED") || httpStatus == 403 {
		decisionStatus = "BLOCKED"
	} else if strings.EqualFold(fraudDecision, "REVIEW") {
		decisionStatus = "FLAGGED"
	} else if httpStatus >= 400 {
		decisionStatus = "BLOCKED"
	}

	// Expose whether Settlement Core executed direct OCC SQL or decoupled Kafka emission:
	ledgerLabel := "Direct OCC Ledger Commit"
	if processingMode == "event-driven" {
		ledgerLabel = "Kafka novaris.tx.initiated Dispatch"
	}
	if decisionStatus == "BLOCKED" {
		ledgerLabel = "Ledger Write Aborted (Pre-Settlement Block)"
	}

	return []PipelineStageStatus{
		{Layer: "1. JWT Bearer Auth (HS256)", Status: "PASSED", Summary: "Server-signed RFC 7519 merchant_admin identity verified cleanly."},
		{Layer: "2. Token-Bucket Rate Limiter", Status: rateStatus, Summary: rateSummary},
		{Layer: "3. HMAC-SHA256 + Anti-Replay", Status: "PASSED", Summary: fmt.Sprintf("Body signed with X-Novaris-Timestamp & signature %s.", hmacPrefix)},
		{Layer: "4. SHA-256 Idempotency Guard", Status: idempStatus, Summary: idempSummary},
		{Layer: "5. Fraud AI + Settlement Core", Status: decisionStatus, Summary: fmt.Sprintf("Decision=%s -> %s", nonEmptyDecision(fraudDecision, httpStatus), ledgerLabel)},
	}
}

func nonEmptyDecision(decision string, httpStatus int) string {
	if strings.TrimSpace(decision) != "" {
		return decision
	}
	if httpStatus >= 400 {
		return fmt.Sprintf("HTTP_%d", httpStatus)
	}
	return "CLEARED"
}
