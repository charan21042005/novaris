// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: MERCHANT CHECKOUT SIMULATOR WORKBENCH (Phase 5, Day 63)
// FILE: frontend/src/components/CheckoutSimulatorPane.tsx
// PURPOSE: Interactive Merchant Checkout UX Dispatching Real Authenticated Payments
//          Through Go Gateway (:8080) -> Fraud-ML ONNX/Fallback -> WS -> SHAP UI
// ==============================================================================
//
// 📚 DAY 63 REACT CONCEPTS ("Responding to Events" — Zero Mock Data):
//    1. Event Handlers (`onClick`, `onChange`, `onSubmit`):
//       Every scenario button, trust selector, idempotency control, and Pay Now
//       submission flows declaratively through explicit React handlers (`e.preventDefault()`)
//       updating controlled immutable state cleanly with zero direct DOM mutation.
//    2. Zero Browser Secret Exposure:
//       The browser sends ONLY clean order fields (`amount_cents`, `device_trust`,
//       `idempotency_key`) to `/api/gateway/v1/checkout/simulate`. Go signs HS256 JWT
//       and HMAC-SHA256 strictly on the server before invoking `/v1/payments`.
//    3. Zero-Refresh Correlation Across Week 9 Views:
//       Because `App.tsx` owns `useNovarisWebSocket`, every checkout submitted here
//       immediately echoes back over `/ws` (`stream.events`) and populates both
//       `Live Ops Telemetry` charts & `Analyst SHAP Triage` without reloading!
// ==============================================================================

import { type FormEvent, useEffect, useMemo, useState } from 'react';
import {
  Activity,
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  CreditCard,
  Fingerprint,
  KeyRound,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  useCheckoutPresetsQuery,
  useCheckoutSimulationMutation,
} from '@/hooks/useNovarisQueries';
import {
  formatCentsUsd,
  generateCheckoutIdempotencyKey,
  parseUsdInputToCents,
  validateCheckoutForm,
} from '@/lib/checkoutSimulator';
import type { LiveTelemetryEvent, UseNovarisWebSocketResult } from '@/types/telemetry';
import type {
  CheckoutDeviceTrust,
  CheckoutFormState,
  CheckoutProcessingMode,
  CheckoutScenarioPreset,
  CheckoutSimulationResult,
} from '@/types/checkout';
import type { ShellEnvironmentConfig, ShellViewMode } from '@/types/shell';

interface CheckoutSimulatorPaneProps {
  readonly env: ShellEnvironmentConfig;
  readonly stream: UseNovarisWebSocketResult;
  readonly onNavigate: (view: ShellViewMode) => void;
}

const MAX_CHECKOUT_HISTORY = 12;

function decisionBadgeVariant(decision: string): 'emerald' | 'amber' | 'destructive' | 'outline' {
  const upper = decision.toUpperCase();
  if (upper === 'CLEARED') return 'emerald';
  if (upper === 'REVIEW') return 'amber';
  if (upper === 'DECLINED') return 'destructive';
  return 'outline';
}

function stageBadgeVariant(
  status: 'PASSED' | 'REPLAYED' | 'BLOCKED' | 'FLAGGED',
): 'emerald' | 'cyan' | 'amber' | 'destructive' {
  if (status === 'PASSED') return 'emerald';
  if (status === 'REPLAYED') return 'cyan';
  if (status === 'FLAGGED') return 'amber';
  return 'destructive';
}

/**
 * Interactive Day 63 Merchant Storefront & 5-Layer Payment Receipt Inspector.
 */
export function CheckoutSimulatorPane({
  env,
  stream,
  onNavigate,
}: CheckoutSimulatorPaneProps) {
  // Day 64 Full Wiring: fetch store presets strictly from Go Gateway `GET /v1/checkout/presets`
  // via TanStack Query — zero hardcoded client-side preset arrays anywhere in UI code!
  const presetsQuery = useCheckoutPresetsQuery(env);
  const simulateMutation = useCheckoutSimulationMutation(env);
  const serverPresets = presetsQuery.data ?? [];

  // Controlled React form state initialized cleanly with editable defaults:
  const [form, setForm] = useState<CheckoutFormState>(() => ({
    merchantId: 'merchant_novaris_cafe',
    itemTitle: 'Espresso Machine Calibration Kit',
    amountDollars: '48.50',
    deviceTrust: 'trusted',
    processingMode: 'direct-call',
    idempotencyKey: generateCheckoutIdempotencyKey(),
  }));

  const [selectedPresetId, setSelectedPresetId] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [history, setHistory] = useState<ReadonlyArray<CheckoutSimulationResult>>([]);
  const [activeReceipt, setActiveReceipt] = useState<CheckoutSimulationResult | null>(null);

  const submitting = simulateMutation.isPending;

  // Hydrate first server preset metadata once Go `/v1/checkout/presets` completes cleanly:
  useEffect(() => {
    if (!selectedPresetId && serverPresets.length > 0) {
      const first = serverPresets[0];
      if (first) {
        setSelectedPresetId(first.id);
      }
    }
  }, [selectedPresetId, serverPresets]);

  // Compute safe integer cents preview synchronously so operators see zero float ambiguity:
  const liveCentsPreview = useMemo(() => parseUsdInputToCents(form.amountDollars), [form.amountDollars]);

  // Verify live zero-refresh correlation between REST checkout receipt & persistent WS stream:
  const wsConfirmedTx = useMemo(() => {
    if (!activeReceipt) return false;
    return stream.events.some((evt: LiveTelemetryEvent) => evt.transactionId === activeReceipt.transactionId);
  }, [activeReceipt, stream.events]);

  // Handler 1 (`Responding to Events` -> Preset `onClick`):
  // Overwrites controlled form fields immutably via functional state updater `(prev) => ({ ... })`
  // AND mints a fresh `Idempotency-Key` so selecting another scenario never collides on an old key!
  function handleApplyPreset(preset: CheckoutScenarioPreset): void {
    setSelectedPresetId(preset.id);
    setFormError(null);
    setForm((prev) => ({
      ...prev,
      merchantId: preset.merchantId,
      itemTitle: preset.itemTitle,
      amountDollars: (preset.amountCents / 100).toFixed(2),
      deviceTrust: preset.deviceTrust,
      idempotencyKey: generateCheckoutIdempotencyKey(),
    }));
  }

  // Handler 2 (`onClick` explicit `type="button"` inside `<form>`):
  // NOTE: All secondary buttons inside `<form>` MUST set `type="button"` per HTML5 spec —
  // otherwise clicking Rotate Key or Trust pills would default to `type="submit"` and double-charge!
  function handleRotateIdempotencyKey(): void {
    setForm((prev) => ({ ...prev, idempotencyKey: generateCheckoutIdempotencyKey() }));
  }

  // Handler 3 (`onSubmit` with `ev.preventDefault()`):
  // Dispatches checkout cleanly via TanStack Query `useMutation`, automatically invalidating
  // live Ops Metrics, Triage Queue, and System Health caches upon completion!
  async function handleSubmitCheckout(ev: FormEvent<HTMLFormElement>): Promise<void> {
    ev.preventDefault();
    setFormError(null);

    const validation = validateCheckoutForm(form);
    if (!validation.valid || validation.amountCents === null) {
      setFormError(validation.error ?? 'Invalid checkout payload.');
      return;
    }

    try {
      const normalized = await simulateMutation.mutateAsync({
        merchantId: form.merchantId,
        itemTitle: form.itemTitle,
        amountCents: validation.amountCents,
        deviceTrust: form.deviceTrust,
        processingMode: form.processingMode,
        idempotencyKey: form.idempotencyKey,
      });
      setActiveReceipt(normalized);
      setHistory((prev) => [normalized, ...prev].slice(0, MAX_CHECKOUT_HISTORY));
    } catch (err) {
      setFormError(
        err instanceof Error
          ? `${err.message} (Verify Go Gateway is active or proxy is reachable.)`
          : 'Checkout Gateway submission failed.',
      );
    }
  }

  // Keep Analyst Triage uncluttered: hide `Inspect SHAP Triage` shortcut cleanly on CLEARED orders
  // while surfacing it prominently on calibrated `REVIEW [30,70)` and `DECLINED >=70` alerts:
  const activePresetMeta = serverPresets.find((p) => p.id === selectedPresetId);
  const canInspectTriage =
    activeReceipt !== null &&
    (activeReceipt.fraudDecision === 'REVIEW' || activeReceipt.fraudDecision === 'DECLINED');

  return (
    <div className="flex flex-col gap-5" data-testid="checkout-simulator-pane">
      {/* Hero Banner */}
      <Card className="border-primary/30 shadow-lg">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="cyan">
                <CreditCard className="h-3 w-3" />
                DAY 63 • MERCHANT CHECKOUT SIMULATOR
              </Badge>
              <Badge variant="emerald">5-Layer Gateway Pipeline • Zero Browser Secrets</Badge>
              <Badge variant={stream.connectionState === 'connected' ? 'emerald' : 'amber'}>
                {stream.connectionState === 'connected'
                  ? `WS Linked (${stream.totalEventsReceived} live events)`
                  : 'WS Standby'}
              </Badge>
            </div>
            <span className="font-mono text-xs text-muted-foreground">
              Endpoint: POST {env.gatewayBaseUrl}/v1/checkout/simulate
            </span>
          </div>
          <CardTitle className="mt-2 text-xl sm:text-2xl">
            Interactive Merchant Storefront &amp; End-to-End Settlement Simulator
          </CardTitle>
          <CardDescription>
            Submit genuine USD merchant checkouts signed server-side via HS256 JWT &amp; HMAC-SHA256,
            exercising Rate Limiting, SHA-256 Idempotency, Fraud AI scoring, OCC/Kafka settlement,
            live ECharts streaming, &amp; Analyst SHAP Triage with zero mock results.
          </CardDescription>
        </CardHeader>

        {/* Live Server Scenario Presets (`GET /v1/checkout/presets` via TanStack Query — Zero Mocks!) */}
        <CardContent>
          <div className="mb-2.5 flex flex-wrap items-center justify-between gap-2">
            <p className="font-mono text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              1. Choose a Live Server Payment Scenario (`GET /v1/checkout/presets`)
            </p>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => void presetsQuery.refetch()}
              disabled={presetsQuery.isFetching}
              data-testid="checkout-refresh-presets-btn"
            >
              <RefreshCw className={presetsQuery.isFetching ? 'h-3 w-3 animate-spin' : 'h-3 w-3'} />
              Sync Presets
            </Button>
          </div>
          {presetsQuery.isLoading ? (
            <div
              className="rounded-xl border border-dashed border-border bg-muted/25 p-4 font-mono text-xs text-muted-foreground"
              data-testid="checkout-presets-loading"
            >
              Fetching live store scenarios from Go Gateway `/v1/checkout/presets`...
            </div>
          ) : presetsQuery.isError ? (
            <div
              role="alert"
              className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-4 py-3 text-xs text-amber-300"
              data-testid="checkout-presets-error"
            >
              <span>
                Backend presets unavailable (`{presetsQuery.error instanceof Error ? presetsQuery.error.message : 'unreachable'}`). Start Go Gateway `:8080` or customize fields manually below (Zero Mock Fallback).
              </span>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2 xl:grid-cols-4">
              {serverPresets.map((preset) => {
                const selected = selectedPresetId === preset.id;
                return (
                  <button
                    key={preset.id}
                    type="button"
                    onClick={() => handleApplyPreset(preset)}
                    data-testid={`checkout-preset-${preset.id}`}
                    className={
                      selected
                        ? 'cursor-pointer rounded-xl border border-primary/70 bg-primary/12 p-3 text-left transition-all ring-1 ring-primary/35'
                        : 'cursor-pointer rounded-xl border border-border bg-muted/35 p-3 text-left transition-all hover:border-primary/40 hover:bg-muted/60'
                    }
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-xs font-bold text-foreground">{preset.label}</span>
                      <Badge variant={decisionBadgeVariant(preset.expectedBand)}>
                        {preset.expectedBand}
                      </Badge>
                    </div>
                    <p className="mt-1 line-clamp-1 text-xs font-medium text-foreground/85">
                      {preset.itemTitle}
                    </p>
                    <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                      device: {preset.deviceTrust}
                    </p>
                  </button>
                );
              })}
            </div>
          )}
          {activePresetMeta && (
            <p className="mt-2.5 rounded-lg border border-border/70 bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
              <Sparkles className="mr-1.5 inline h-3.5 w-3.5 text-primary" />
              {activePresetMeta.educationalNote}
            </p>
          )}
        </CardContent>
      </Card>

      {/* Main Split Grid: Payment Form (Left) <-> 5-Layer Live Security Receipt (Right) */}
      <div className="grid grid-cols-1 gap-5 xl:grid-cols-12">
        {/* Left Pane: Controlled Payment Builder */}
        <Card className="xl:col-span-5 border-border">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Fingerprint className="h-4 w-4 text-primary" />
              2. Merchant Checkout Payload Builder
            </CardTitle>
            <CardDescription>
              Controlled React form converting exact USD input into float-safe integer cents.
            </CardDescription>
          </CardHeader>

          <CardContent>
            <form
              onSubmit={handleSubmitCheckout}
              className="flex flex-col gap-4"
              data-testid="checkout-submit-form"
            >
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="checkout-merchant-input"
                    className="font-mono text-xs font-semibold text-muted-foreground"
                  >
                    Merchant ID
                  </label>
                  <input
                    id="checkout-merchant-input"
                    data-testid="checkout-merchant-input"
                    type="text"
                    value={form.merchantId}
                    onChange={(e) => setForm((p) => ({ ...p, merchantId: e.target.value }))}
                    className="rounded-lg border border-border bg-background px-3 py-2 font-mono text-xs text-foreground focus:border-primary focus:outline-none"
                  />
                </div>

                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="checkout-amount-input"
                    className="font-mono text-xs font-semibold text-muted-foreground"
                  >
                    Amount (USD) •{' '}
                    <span className="text-primary tabular-nums">
                      {liveCentsPreview !== null ? `${liveCentsPreview} cents` : 'invalid'}
                    </span>
                  </label>
                  <input
                    id="checkout-amount-input"
                    data-testid="checkout-amount-input"
                    type="text"
                    inputMode="decimal"
                    value={form.amountDollars}
                    onChange={(e) => setForm((p) => ({ ...p, amountDollars: e.target.value }))}
                    className="rounded-lg border border-border bg-background px-3 py-2 font-mono text-sm font-semibold text-foreground tabular-nums focus:border-primary focus:outline-none"
                  />
                </div>
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="checkout-item-input"
                  className="font-mono text-xs font-semibold text-muted-foreground"
                >
                  Order / Item Title
                </label>
                <input
                  id="checkout-item-input"
                  data-testid="checkout-item-input"
                  type="text"
                  value={form.itemTitle}
                  onChange={(e) => setForm((p) => ({ ...p, itemTitle: e.target.value }))}
                  className="rounded-lg border border-border bg-background px-3 py-2 text-xs text-foreground focus:border-primary focus:outline-none"
                />
              </div>

              {/* Device Trust Selector (`trusted` | `new_device` | `untrusted`) */}
              <div className="flex flex-col gap-1.5">
                <span className="font-mono text-xs font-semibold text-muted-foreground">
                  Hardware &amp; Browser Trust Posture (`device_trust`)
                </span>
                <div className="grid grid-cols-3 gap-2">
                  {(['trusted', 'new_device', 'untrusted'] as CheckoutDeviceTrust[]).map(
                    (trust) => {
                      const active = form.deviceTrust === trust;
                      return (
                        <button
                          key={trust}
                          type="button"
                          onClick={() => setForm((p) => ({ ...p, deviceTrust: trust }))}
                          data-testid={`checkout-trust-${trust}`}
                          className={
                            active
                              ? 'cursor-pointer rounded-lg border border-primary bg-primary/15 px-2.5 py-2 font-mono text-xs font-bold text-foreground'
                              : 'cursor-pointer rounded-lg border border-border bg-muted/40 px-2.5 py-2 font-mono text-xs text-muted-foreground hover:text-foreground'
                          }
                        >
                          {trust}
                        </button>
                      );
                    },
                  )}
                </div>
              </div>

              {/* Execution Architecture Selector (`direct-call` OCC vs `event-driven` Kafka) */}
              <div className="flex flex-col gap-1.5">
                <span className="font-mono text-xs font-semibold text-muted-foreground">
                  Settlement Pipeline Mode (`X-Novaris-Mode`)
                </span>
                <div className="grid grid-cols-2 gap-2">
                  {(
                    [
                      { id: 'direct-call', label: 'Direct OCC Ledger' },
                      { id: 'event-driven', label: 'Kafka Event-Driven' },
                    ] as const
                  ).map((modeObj) => {
                    const active = form.processingMode === modeObj.id;
                    return (
                      <button
                        key={modeObj.id}
                        type="button"
                        onClick={() =>
                          setForm((p) => ({
                            ...p,
                            processingMode: modeObj.id as CheckoutProcessingMode,
                          }))
                        }
                        data-testid={`checkout-mode-${modeObj.id}`}
                        className={
                          active
                            ? 'cursor-pointer rounded-lg border border-primary bg-primary/15 px-3 py-2 text-xs font-bold text-foreground'
                            : 'cursor-pointer rounded-lg border border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground hover:text-foreground'
                        }
                      >
                        {modeObj.label}
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* Layer 4 SHA-256 Idempotency-Key Control */}
              <div className="flex flex-col gap-1.5">
                <div className="flex items-center justify-between gap-2">
                  <label
                    htmlFor="checkout-idemp-input"
                    className="font-mono text-xs font-semibold text-muted-foreground"
                  >
                    Idempotency-Key (Replay Dedup Guard)
                  </label>
                  <button
                    type="button"
                    onClick={handleRotateIdempotencyKey}
                    data-testid="checkout-new-idemp-btn"
                    className="inline-flex cursor-pointer items-center gap-1 font-mono text-[11px] font-semibold text-primary hover:underline"
                  >
                    <RefreshCw className="h-3 w-3" />
                    Rotate Key
                  </button>
                </div>
                <input
                  id="checkout-idemp-input"
                  data-testid="checkout-idemp-input"
                  type="text"
                  value={form.idempotencyKey}
                  onChange={(e) => setForm((p) => ({ ...p, idempotencyKey: e.target.value }))}
                  className="rounded-lg border border-border bg-background px-3 py-2 font-mono text-xs text-foreground focus:border-primary focus:outline-none"
                />
                <span className="text-[11px] text-muted-foreground">
                  Tip: Click <strong>Pay Now</strong> twice with the same key to verify real{' '}
                  <code>Idempotent-Replayed: true</code> deduplication!
                </span>
              </div>

              {formError && (
                <div
                  role="alert"
                  data-testid="checkout-error-banner"
                  className="rounded-lg border border-rose-500/40 bg-rose-500/10 px-3 py-2 text-xs text-rose-400"
                >
                  <AlertTriangle className="mr-1.5 inline h-3.5 w-3.5" />
                  {formError}
                </div>
              )}

              <Button
                type="submit"
                disabled={submitting}
                aria-busy={submitting}
                data-testid="checkout-pay-btn"
                className="mt-1 w-full py-2.5 text-sm font-bold"
              >
                <KeyRound className="h-4 w-4" />
                {submitting ? 'Executing 5-Layer Gateway Pipeline...' : 'Pay Now (Execute Live Checkout)'}
              </Button>
            </form>
          </CardContent>
        </Card>

        {/* Right Pane: Live Execution Telemetry & 5-Layer Security Inspection */}
        <Card className="xl:col-span-7 border-border flex flex-col justify-between">
          <CardHeader>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <CardTitle className="flex items-center gap-2 text-base">
                <ShieldCheck className="h-4 w-4 text-emerald-400" />
                3. Live 5-Layer Security &amp; AI Defense Receipt
              </CardTitle>
              {activeReceipt && (
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant={decisionBadgeVariant(activeReceipt.fraudDecision)} data-testid="receipt-decision-badge">
                    {activeReceipt.fraudDecision}
                  </Badge>
                  {activeReceipt.idempotentReplayed && (
                    <Badge variant="cyan" data-testid="receipt-replayed-badge">
                      Idempotent-Replayed: true
                    </Badge>
                  )}
                  {wsConfirmedTx && (
                    <Badge variant="emerald" data-testid="receipt-ws-confirmed-badge">
                      WS Broadcast Confirmed
                    </Badge>
                  )}
                </div>
              )}
            </div>
            <CardDescription>
              Displays real middleware telemetry returned cleanly by Go Gateway without mocks.
            </CardDescription>
          </CardHeader>

          <CardContent className="flex-1">
            {!activeReceipt ? (
              <div
                className="flex h-64 flex-col items-center justify-center rounded-xl border border-dashed border-border bg-muted/25 p-6 text-center"
                data-testid="checkout-empty-receipt"
              >
                <CreditCard className="h-9 w-9 text-muted-foreground/70" />
                <p className="mt-3 text-sm font-semibold text-foreground">
                  Zero Mock Receipts Rendered
                </p>
                <p className="mt-1 max-w-md text-xs text-muted-foreground">
                  Select a store scenario or enter a custom USD amount and click{' '}
                  <strong>Pay Now</strong> to watch JWT + RateLimit + HMAC + Idempotency + Fraud
                  AI + OCC/Kafka execute live!
                </p>
              </div>
            ) : (
              <div className="flex flex-col gap-4" data-testid="checkout-active-receipt">
                {/* Summary Strip */}
                <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                  <div className="rounded-lg border border-border bg-muted/35 p-2.5">
                    <span className="font-mono text-[10px] uppercase text-muted-foreground">
                      Order Amount
                    </span>
                    <p className="mt-0.5 font-mono text-sm font-bold text-foreground tabular-nums">
                      {formatCentsUsd(activeReceipt.amountCents)}
                    </p>
                  </div>
                  <div className="rounded-lg border border-border bg-muted/35 p-2.5">
                    <span className="font-mono text-[10px] uppercase text-muted-foreground">
                      HTTP / Fraud Risk
                    </span>
                    <p className="mt-0.5 font-mono text-sm font-bold text-foreground tabular-nums">
                      {activeReceipt.httpStatus} •{' '}
                      {activeReceipt.fraudRiskScore !== null
                        ? `${activeReceipt.fraudRiskScore.toFixed(1)}%`
                        : 'CLEARED'}
                    </p>
                  </div>
                  <div className="rounded-lg border border-border bg-muted/35 p-2.5">
                    <span className="font-mono text-[10px] uppercase text-muted-foreground">
                      Breaker / Gateway
                    </span>
                    <p className="mt-0.5 font-mono text-sm font-bold text-foreground tabular-nums">
                      {activeReceipt.breakerState || 'CLOSED'} • {activeReceipt.gatewayMs.toFixed(2)}ms
                    </p>
                  </div>
                  <div className="rounded-lg border border-border bg-muted/35 p-2.5">
                    <span className="font-mono text-[10px] uppercase text-muted-foreground">
                      Transaction ID
                    </span>
                    <p
                      className="mt-0.5 truncate font-mono text-xs font-semibold text-primary"
                      data-testid="receipt-tx-id"
                    >
                      {activeReceipt.transactionId}
                    </p>
                  </div>
                </div>

                {/* Executed 5-Layer Middleware Inspection */}
                <div className="flex flex-col gap-2">
                  {activeReceipt.pipelineStages.map((stage) => (
                    <div
                      key={stage.layer}
                      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/25 px-3 py-2"
                    >
                      <div className="flex items-center gap-2">
                        {stage.status === 'BLOCKED' ? (
                          <ShieldAlert className="h-4 w-4 text-rose-400" />
                        ) : (
                          <CheckCircle2 className="h-4 w-4 text-emerald-400" />
                        )}
                        <span className="text-xs font-semibold text-foreground">{stage.layer}</span>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-mono text-[11px] text-muted-foreground">
                          {stage.summary}
                        </span>
                        <Badge variant={stageBadgeVariant(stage.status)}>{stage.status}</Badge>
                      </div>
                    </div>
                  ))}
                </div>

                {/* Cross-View Bridge Buttons (`Zero Page Refresh`) */}
                <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-primary/25 bg-primary/8 px-3.5 py-2.5">
                  <span className="text-xs text-muted-foreground">{activeReceipt.message}</span>
                  <div className="flex flex-wrap items-center gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => onNavigate('telemetry')}
                      data-testid="checkout-jump-telemetry-btn"
                    >
                      <Activity className="h-3.5 w-3.5" />
                      View in Live Ops Charts
                    </Button>
                    {canInspectTriage && (
                      <Button
                        size="sm"
                        onClick={() => onNavigate('triage')}
                        data-testid="checkout-jump-triage-btn"
                      >
                        Inspect SHAP Triage
                        <ArrowRight className="h-3.5 w-3.5" />
                      </Button>
                    )}
                  </div>
                </div>
              </div>
            )}
          </CardContent>

          <CardFooter className="justify-between border-t border-border/70 pt-3">
            <span className="font-mono text-xs text-muted-foreground">
              Session Dispatches: {history.length} / {MAX_CHECKOUT_HISTORY} (Bounded O(1) UI Ring)
            </span>
            <span className="font-mono text-xs text-muted-foreground">
              Secret Keys: Isolated Strictly Inside Go Gateway
            </span>
          </CardFooter>
        </Card>
      </div>

      {/* Session Merchant Order Ledger (`Zero Mock Data`) */}
      {history.length > 0 && (
        <Card className="border-border" data-testid="checkout-session-history">
          <CardHeader className="pb-3">
            <CardTitle className="text-sm font-bold">
              Recent Storefront Checkout Executions (`{history.length}`)
            </CardTitle>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <table className="w-full text-left font-mono text-xs">
              <thead>
                <tr className="border-b border-border text-muted-foreground">
                  <th className="py-2 pr-3">Transaction ID</th>
                  <th className="py-2 pr-3">Order Title</th>
                  <th className="py-2 pr-3">Amount</th>
                  <th className="py-2 pr-3">Trust / Mode</th>
                  <th className="py-2 pr-3">Verdict</th>
                  <th className="py-2">Replay Guard</th>
                </tr>
              </thead>
              <tbody>
                {history.map((item, idx) => (
                  <tr
                    key={`${item.transactionId}-${idx}`}
                    className="border-b border-border/50 text-foreground"
                  >
                    <td className="py-2 pr-3 text-primary">{item.transactionId.slice(0, 14)}</td>
                    <td className="py-2 pr-3 font-sans">{item.itemTitle}</td>
                    <td className="py-2 pr-3 font-semibold tabular-nums">
                      {formatCentsUsd(item.amountCents)}
                    </td>
                    <td className="py-2 pr-3 text-muted-foreground">
                      {item.deviceTrust} • {item.processingMode}
                    </td>
                    <td className="py-2 pr-3">
                      <Badge variant={decisionBadgeVariant(item.fraudDecision)}>
                        {item.fraudDecision}
                      </Badge>
                    </td>
                    <td className="py-2">
                      {item.idempotentReplayed ? 'REPLAYED (200 Cache)' : 'FRESH WRITE'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
