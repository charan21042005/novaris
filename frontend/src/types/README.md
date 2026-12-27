<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS Frontend Domain Types (`/frontend/src/types`)
### Zero-Runtime Immutable TypeScript Union & Interface Contracts Enforced by `tsc -b --noEmit` (`Day 57+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_63_VERIFIED_(Types)-00E5FF?style=flat-square&logo=typescript&logoColor=white" alt="Day 63" />
  <img src="https://img.shields.io/badge/TypeScript-7.1.2_Strict_%7C_Erasable-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TS 7.1" />
  <img src="https://img.shields.io/badge/Bundle_Overhead-0_Bytes_(Compile--Time_Erased)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Zero Overhead" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/types`](../README.md) defines compile-time state unions and `readonly` data contracts across the Day 57 blank shell. Because `erasableSyntaxOnly` and `verbatimModuleSyntax` are enabled in [`tsconfig.app.json`](../../tsconfig.app.json), every exported type erases completely (`0` runtime JS bytes).

---

## 📂 Type Modules Index

| File | Exported Types | Purpose | Link |
| :--- | :--- | :--- | :---: |
| **`shell.ts`** | `ShellViewMode`, `ShellDensity`, `ModuleSlotStatus`, `Phase5ModuleDescriptor`, `ShellEnvironmentConfig`, `VirtualDomProbeState` | Closes shell tab identifiers, density modes, Week 9 slot rollout statuses, frozen runtime env config, and interactive Virtual DOM probe state shapes | [`shell.ts`](./shell.ts) |
| **`telemetry.ts`** | `WsConnectionState`, `LiveTelemetryEvent`, `RawGatewayTelemetryFrame`, `OpsDashboardMetrics`, `OpsBucketPoint`, `LatencyHistogramBin` | Days 59–60 strict TypeScript wire contracts bridging Go Gateway `/ws` + `/v1/ops/metrics` cleanly to Apache ECharts & React 19 UI components | [`telemetry.ts`](./telemetry.ts) |
| **`checkout.ts`** | `CheckoutDeviceTrust`, `CheckoutProcessingMode`, `CheckoutScenarioPreset`, `CheckoutFormState`, `CheckoutPipelineStage`, `CheckoutSimulationResult` | Day 63 strict immutable merchant storefront order payloads, 5-layer defense receipts & idempotency replay descriptors | [`checkout.ts`](./checkout.ts) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Domain Types • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
