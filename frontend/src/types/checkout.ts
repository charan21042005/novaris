// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: MERCHANT CHECKOUT SIMULATOR TYPES (Phase 5, Day 63)
// FILE: frontend/src/types/checkout.ts
// PURPOSE: Strict Immutable Domain Types for Interactive Checkout Submissions,
//          5-Layer Gateway Defense Receipts & Live Telemetry Cross-Linking
// ==============================================================================
//
// 📚 TYPE SAFETY PRIMER FOR BEGINNERS:
//   1. Why mark every field `readonly`? React relies on object identity (`Object.is`)
//      to detect state changes. `readonly` guarantees TypeScript fails compilation if
//      any handler accidentally tries `receipt.amountCents = 0` or `.push()` in place.
//   2. Why represent amounts strictly as `amountCents: number` (whole integers) on wire
//      contracts while editing strings in `CheckoutFormState.amountDollars`? Because user
//      typing needs `"48."` intermediate strings, while settled financial APIs demand exact
//      whole integer subunits (`4850`) free of binary IEEE-754 float drift!
// ==============================================================================

/** Hardware trust posture sent cleanly to Gateway CircuitBreaker + Fraud-ML. */
export type CheckoutDeviceTrust = 'trusted' | 'new_device' | 'untrusted';

/** Execution mode choosing direct PostgreSQL OCC vs decoupled Kafka event stream. */
export type CheckoutProcessingMode = 'direct-call' | 'event-driven';

/** Curated demo storefront order preset exercising CLEARED, REVIEW, & DECLINED bands. */
export interface CheckoutScenarioPreset {
  readonly id: string;
  readonly label: string;
  readonly merchantId: string;
  readonly itemTitle: string;
  readonly amountCents: number;
  readonly currency: 'USD';
  readonly deviceTrust: CheckoutDeviceTrust;
  readonly expectedBand: 'CLEARED' | 'REVIEW' | 'DECLINED';
  readonly educationalNote: string;
}

/** Controlled React form state owned cleanly inside `<CheckoutSimulatorPane />`. */
export interface CheckoutFormState {
  readonly merchantId: string;
  readonly itemTitle: string;
  readonly amountDollars: string;
  readonly deviceTrust: CheckoutDeviceTrust;
  readonly processingMode: CheckoutProcessingMode;
  readonly idempotencyKey: string;
}

/** Non-secret security stage telemetry returned per Gateway middleware check. */
export interface CheckoutPipelineStage {
  readonly layer: string;
  readonly status: 'PASSED' | 'REPLAYED' | 'BLOCKED' | 'FLAGGED';
  readonly summary: string;
}

/** Full checkout receipt returned by `POST /api/gateway/v1/checkout/simulate`. */
export interface CheckoutSimulationResult {
  readonly ok: boolean;
  readonly httpStatus: number;
  readonly transactionId: string;
  readonly itemTitle: string;
  readonly merchantId: string;
  readonly amountCents: number;
  readonly currency: string;
  readonly deviceTrust: CheckoutDeviceTrust;
  readonly processingMode: CheckoutProcessingMode;
  readonly idempotencyKey: string;
  readonly idempotentReplayed: boolean;
  readonly hmacSignatureMask: string;
  readonly jwtIssuer: string;
  readonly fraudDecision: string;
  readonly fraudRiskScore: number | null;
  readonly fraudSource: string;
  readonly breakerState: string;
  readonly gatewayMs: number;
  readonly message: string;
  readonly pipelineStages: ReadonlyArray<CheckoutPipelineStage>;
  readonly executedAt: string;
}
