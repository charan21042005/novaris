<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛠️ NOVARIS Frontend Utility Helpers (`/frontend/src/lib`)
### Shadcn UI Class Merging Engine (`cn()`) & Telemetry Quantile Math (`Day 58–60`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_63_VERIFIED_(Utilities_%2B_Metrics_%2B_SHAP_%2B_Checkout)-00E5FF?style=flat-square&logo=tailwindcss&logoColor=white" alt="Day 63" />
  <img src="https://img.shields.io/badge/Dependencies-clsx_2.1.1_%2B_tailwind--merge_3.7.3-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white" alt="cn deps" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/lib`](../README.md) contains foundational zero-side-effect helpers consumed cleanly by Shadcn UI primitives (`components/ui/*`) and responsive layout containers.

| File | Exported Symbols | Role | Link |
| :--- | :--- | :--- | :---: |
| **`utils.ts`** | `cn(...inputs: ClassValue[])` | Combines conditional class arrays cleanly (`clsx`) and deduplicates conflicting Tailwind utility groups (`twMerge`), guaranteeing deterministic prop override precedence | [`utils.ts`](./utils.ts) |
| **`opsMetrics.ts`** | `buildOpsDashboardMetrics`, `computeNearestRankPercentile`, `computeChronologicalEwma`, `effectiveEventLatencyMs` | Transforms bounded WebSocket ring events cleanly into `30s` TPS buckets, nearest-rank `P50/P95/P99` quantiles, `12.0ms` SLA compliance %, EWMA (`alpha=0.25`), & 6 histogram bins | [`opsMetrics.ts`](./opsMetrics.ts) |
| **`shapTriage.ts`** | `normalizeTriageCase`, `telemetryEventToTriageCase`, `computeShapAdditivityBreakdown`, `mergeStreamAndApiTriageCases`, `formatTriageUsd` | Normalizes snake/camel Gateway triage JSON, enforces descending `\|phi_j\|` ranking, computes exact `phi_0 + sum(phi_j)` reconciliation, & merges live WS frames without overwriting human verdicts | [`shapTriage.ts`](./shapTriage.ts) |
| **`checkoutSimulator.ts`** | `DEFAULT_CHECKOUT_PRESETS`, `parseUsdInputToCents`, `formatCentsUsd`, `generateCheckoutIdempotencyKey`, `validateCheckoutForm`, `normalizeSimulationResponse` | Day 63 float-safe dollar-to-cents conversion (`1..50M`), client form validation, preset catalog, & 5-layer Go Gateway receipt mapping | [`checkoutSimulator.ts`](./checkoutSimulator.ts) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
