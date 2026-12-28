<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛠️ NOVARIS Frontend Utility Helpers (`/frontend/src/lib`)
### Shadcn UI Class Merging Engine (`cn()`) & Telemetry Quantile Math (`Day 58–60`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_65_VERIFIED_(TanStack_%2B_Airflow_%2B_Metrics_%2B_SHAP)-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 65" />
  <img src="https://img.shields.io/badge/Dependencies-%40tanstack%2Freact--query_%2B_clsx_%2B_twMerge-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white" alt="lib deps" />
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
| **`checkoutSimulator.ts`** | `parseUsdInputToCents`, `formatCentsUsd`, `generateCheckoutIdempotencyKey`, `validateCheckoutForm`, `normalizeSimulationResponse`, `normalizeCheckoutPresets` | Day 63–64 float-safe dollar-to-cents conversion (`1..50M`), client form validation, live `GET /v1/checkout/presets` normalizer (zero mocks!), & 5-layer receipt mapping | [`checkoutSimulator.ts`](./checkoutSimulator.ts) |
| **`queryClient.ts`** | `createNovarisQueryClient`, `NOVARIS_QUERY_KEYS` | Day 64 isolated TanStack `QueryClient` factory (`staleTime=8s, gcTime=5m, retry=1`) & centralized hierarchical query key registry | [`queryClient.ts`](./queryClient.ts) |
| **`novarisApi.ts`** | `fetchFullBackendStatus`, `fetchServerOpsMetrics`, `fetchCheckoutPresets`, `submitCheckoutSimulation`, `fetchTriageQueueCases`, `fetchTriageCaseDetail`, `seedGatewayTriageProbes`, `persistTriageVerdict`, `fetchAirflowStatus` | Strictly typed live HTTP client adapters connecting Overview, Telemetry, Triage, Checkout, Blueprint & Day 65 Airflow MLOps views to Gateway `:8080` + Fraud-ML `:8090` with zero mock fallbacks | [`novarisApi.ts`](./novarisApi.ts) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Utility & TanStack API Layer • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
