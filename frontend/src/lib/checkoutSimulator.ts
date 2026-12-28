// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: MERCHANT CHECKOUT SIMULATOR PURE DOMAIN LOGIC (Phase 5, Day 63)
// FILE: frontend/src/lib/checkoutSimulator.ts
// PURPOSE: Dollar <-> Integer Cent Conversion, Form Validation, Preset Catalog &
//          Wire Receipt Normalizers (Eliminating IEEE-754 Float Drift Cleanly)
// ==============================================================================
//
// 📚 WHY CONVERT DOLLARS -> SAFE INTEGER CENTS AT FORM BOUNDARIES?
//    In JavaScript, `0.1 + 0.2 === 0.30000000000000004` due to binary IEEE-754
//    floating-point rounding. Financial UX converts typed currency strings like
//    `"2490.00"` cleanly via `Math.round(parsed * 100)` once inside `parseUsdInputToCents`,
//    validating exact safe bounds (`1 .. 50_000_000` cents) BEFORE issuing HTTP requests!
// ==============================================================================

import type {
  CheckoutDeviceTrust,
  CheckoutFormState,
  CheckoutPipelineStage,
  CheckoutProcessingMode,
  CheckoutScenarioPreset,
  CheckoutSimulationResult,
} from '@/types/checkout';

/** Maximum per-checkout demo cap matching Gateway `internal/checkout` ($500,000.00). */
export const MAX_CHECKOUT_CENTS = 50_000_000;

/**
 * Normalizes live `GET /v1/checkout/presets` payloads served by Go Gateway `internal/checkout`
 * cleanly into immutable TypeScript `CheckoutScenarioPreset[]` objects (`Zero Mock Data`).
 */
export function normalizeCheckoutPresets(raw: unknown): ReadonlyArray<CheckoutScenarioPreset> {
  const payload =
    typeof raw === 'object' && raw !== null ? (raw as Record<string, unknown>) : {};
  const listRaw = Array.isArray(payload.presets) ? payload.presets : [];
  return listRaw
    .map((entry) => {
      const p = typeof entry === 'object' && entry !== null ? (entry as Record<string, unknown>) : {};
      const bandRaw = String(p.expected_band ?? 'CLEARED').toUpperCase();
      const expectedBand: CheckoutScenarioPreset['expectedBand'] =
        bandRaw === 'DECLINED' ? 'DECLINED' : bandRaw === 'REVIEW' ? 'REVIEW' : 'CLEARED';
      const trustRaw = String(p.device_trust ?? 'trusted').toLowerCase();
      const deviceTrust: CheckoutDeviceTrust =
        trustRaw === 'untrusted' ? 'untrusted' : trustRaw === 'new_device' ? 'new_device' : 'trusted';
      return {
        id: String(p.id ?? ''),
        label: String(p.label ?? ''),
        merchantId: String(p.merchant_id ?? 'merchant_novaris_demo'),
        itemTitle: String(p.item_title ?? 'NOVARIS Demo Checkout Order'),
        amountCents: Number(p.amount_cents ?? 0),
        currency: 'USD' as const,
        deviceTrust,
        expectedBand,
        educationalNote: String(p.educational_note ?? ''),
      };
    })
    .filter((item) => item.id.length > 0 && item.amountCents > 0);
}

/**
 * Generates a clean traceable Idempotency-Key per checkout form attempt (`chk-<ts>-<rand>`).
 * Keeping a fixed key across retries exercises Layer 4 `Idempotent-Replayed: true`; rotating
 * via **Rotate Key** mints a brand-new payment attempt cleanly!
 */
export function generateCheckoutIdempotencyKey(): string {
  const randomTail = Math.random().toString(36).slice(2, 8);
  return `chk-${Date.now().toString(36)}-${randomTail}`;
}

/**
 * Converts user USD input (`"$6,250.00"` or `"48.50"`) into exact integer cents (`625000` / `4850`).
 *
 * Step-by-step financial hygiene guards:
 *   1. Strip display punctuation (`$`, commas `,`, spaces) without mutating decimal digits.
 *   2. Reject negatives, scientific notation (`1e4`), or >2 fractional digits via `/^\d+(\.\d{1,2})?$/`.
 *   3. Multiply by `100` and apply `Math.round` (avoiding `Math.floor(19.99 * 100) === 1998`!).
 *   4. Guarantee `Number.isSafeInteger(cents)` inside `[1, MAX_CHECKOUT_CENTS]`.
 */
export function parseUsdInputToCents(rawDollars: string): number | null {
  const normalized = rawDollars.trim().replace(/[$,\s]/g, '');
  if (!/^\d+(\.\d{1,2})?$/.test(normalized)) {
    return null;
  }
  const parsed = Number(normalized);
  if (!Number.isFinite(parsed)) {
    return null;
  }
  const cents = Math.round(parsed * 100);
  if (!Number.isSafeInteger(cents) || cents <= 0 || cents > MAX_CHECKOUT_CENTS) {
    return null;
  }
  return cents;
}

/**
 * Formats integer ledger cents cleanly into US currency strings (`625000 -> "$6,250.00"`).
 * Division by `100` occurs STRICTLY here at display render time — never inside calculations!
 */
export function formatCentsUsd(amountCents: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amountCents / 100);
}

/**
 * Validates complete controlled checkout form state synchronously before issuing `fetch()`.
 * Gives instant beginner-clear errors without burning Gateway rate limits or network round-trips!
 */
export function validateCheckoutForm(form: CheckoutFormState): {
  readonly valid: boolean;
  readonly amountCents: number | null;
  readonly error: string | null;
} {
  if (!form.merchantId.trim()) {
    return { valid: false, amountCents: null, error: 'Merchant ID cannot be empty.' };
  }
  if (!form.itemTitle.trim()) {
    return { valid: false, amountCents: null, error: 'Order description is required.' };
  }
  const cents = parseUsdInputToCents(form.amountDollars);
  if (cents === null) {
    return {
      valid: false,
      amountCents: null,
      error: 'Enter a valid USD amount between $0.01 and $500,000.00 (up to 2 decimals).',
    };
  }
  if (!form.idempotencyKey.trim()) {
    return {
      valid: false,
      amountCents: cents,
      error: 'Idempotency-Key is required to guard against accidental double charges.',
    };
  }
  return { valid: true, amountCents: cents, error: null };
}

/** Normalizes Go Gateway JSON payload into immutable strict TypeScript receipt shapes. */
export function normalizeSimulationResponse(
  raw: Record<string, unknown>,
): CheckoutSimulationResult {
  const pay =
    typeof raw.payment === 'object' && raw.payment !== null
      ? (raw.payment as Record<string, unknown>)
      : {};
  const stagesRaw = Array.isArray(raw.pipeline_stages) ? raw.pipeline_stages : [];
  const pipelineStages: CheckoutPipelineStage[] = stagesRaw.map((s) => {
    const item = s as Record<string, unknown>;
    const st = String(item.status ?? 'PASSED').toUpperCase();
    return {
      layer: String(item.layer ?? ''),
      status:
        st === 'REPLAYED' || st === 'BLOCKED' || st === 'FLAGGED' ? st : 'PASSED',
      summary: String(item.summary ?? ''),
    };
  });

  const riskRaw = pay.fraud_risk_score;
  const riskScore = typeof riskRaw === 'number' && Number.isFinite(riskRaw) ? riskRaw : null;

  return {
    ok: Boolean(raw.ok),
    httpStatus: Number(raw.http_status ?? 200),
    transactionId: String(pay.transaction_id ?? raw.idempotency_key ?? 'pending-tx'),
    itemTitle: String(raw.item_title ?? 'NOVARIS Demo Checkout Order'),
    merchantId: String(raw.merchant_id ?? 'merchant_novaris_demo'),
    amountCents: Number(raw.amount_cents ?? pay.amount_cents ?? 0),
    currency: String(raw.currency ?? 'USD'),
    deviceTrust: (String(raw.device_trust ?? 'trusted') as CheckoutDeviceTrust),
    processingMode: (String(raw.processing_mode ?? 'direct-call') as CheckoutProcessingMode),
    idempotencyKey: String(raw.idempotency_key ?? ''),
    idempotentReplayed: Boolean(raw.idempotent_replayed),
    hmacSignatureMask: String(raw.hmac_signature_mask ?? ''),
    jwtIssuer: String(raw.jwt_issuer ?? 'novaris-gateway'),
    fraudDecision: String(raw.fraud_decision ?? pay.fraud_decision ?? 'CLEARED'),
    fraudRiskScore: riskScore,
    fraudSource: String(pay.fraud_source ?? 'gateway-pipeline'),
    breakerState: String(raw.breaker_state ?? pay.breaker_state ?? 'CLOSED'),
    gatewayMs: Number(raw.gateway_ms ?? 0),
    message: String(pay.message ?? raw.error ?? 'Transaction processed cleanly.'),
    pipelineStages,
    executedAt: String(raw.executed_at ?? new Date().toISOString()),
  };
}
