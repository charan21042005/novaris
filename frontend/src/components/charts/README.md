<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📊 NOVARIS Apache ECharts Canvas Deck (`/frontend/src/components/charts`)
### Tree-Shaken HTML5 Canvas Time-Series, Quantile Latency & Verdict Charts (`Day 60+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_61_VERIFIED_(Apache_ECharts_%2B_SHAP)-00E5FF?style=flat-square&logo=apacheecharts&logoColor=white" alt="Day 61" />
  <img src="https://img.shields.io/badge/Renderer-Tree--Shaken_echarts%2Fcore_Canvas-E43961?style=flat-square&logo=apacheecharts&logoColor=white" alt="ECharts Core" />
  <img src="https://img.shields.io/badge/React-19.3.1_ResizeObserver_Sync-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Vitest-23%2F23_Specs_PASSED-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 23/23" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/components/charts`](../README.md) houses NOVARIS's modular **Apache ECharts (`echarts/core`)** React 19 components transforming Day 59's bounded WebSocket transaction stream (`MAX_STREAM_EVENTS = 100`) into instant, theme-aware financial telemetry visuals.

---

## 📂 Chart Modules Index

| File | Exports | Role in Operations Console | Link |
| :--- | :--- | :--- | :---: |
| **`EChartCanvas.tsx`** | `EChartCanvas`, `NovarisChartOption` | Tree-shaken `echarts/core` canvas lifecycle host (`BarChart`, `LineChart`, `PieChart`, `MarkLine`, `CanvasRenderer`), `ResizeObserver` responsiveness, clean `dispose()`, & JSDOM fallback | [`EChartCanvas.tsx`](./EChartCanvas.tsx) |
| **`OpsChartsDeck.tsx`** | `OpsChartsDeck` | 6 `tabular-nums` KPI cards + 4 live ECharts panels (`30s TPS Stacked Bar+Spline`, `P50/P95/P99 vs 12.0ms SLA MarkLine`, `6-Bin Latency Histogram`, `Verdict Composition Donut`) | [`OpsChartsDeck.tsx`](./OpsChartsDeck.tsx) |
| **`ShapDriversChart.tsx`** | `ShapDriversChart` | Day 61 horizontal diverging TreeSHAP feature attribution bar chart (`echarts/core`, zero extra vendor chunk, toggles `Log-Odds phi_j` vs `Prob Delta pp`) | [`ShapDriversChart.tsx`](./ShapDriversChart.tsx) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Apache ECharts Components • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
