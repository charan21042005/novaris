<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🖥️ NOVARIS Frontend Automation Scripts (`scripts/frontend/`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_64_VERIFIED_(Full_TanStack_Wiring_%2B_0_Mocks)-00E5FF?style=flat-square&logo=reactquery&logoColor=white" alt="Phase 5 Day 64" />
  <img src="https://img.shields.io/badge/Platforms-Windows_PS5.1_%2B_Linux_Bash-00ADD8?style=flat-square&logo=powershell&logoColor=white" alt="Platforms" />
</p>

</div>

End-to-end Windows PowerShell and Bash verification runners for **Phase 5 Week 9 (`frontend/` — React 19 + TypeScript + Vite Operations Dashboard)**.

## Contents

- [`verify_day57_react.ps1`](./verify_day57_react.ps1) & [`verify_day57_react.sh`](./verify_day57_react.sh) — Executes strict TypeScript compiler check (`tsc -b --noEmit`), `Vitest` + React Testing Library specs, Vite production build (`dist/`), and live Vite ESM dev server probes (`:15173`).
- [`verify_day58_ui.ps1`](./verify_day58_ui.ps1) & [`verify_day58_ui.sh`](./verify_day58_ui.sh) — Validates Shadcn `components.json`, TypeScript strict checks, `15/15` Vitest specs, compiled Tailwind v4 CSS utilities inside `dist/assets/*.css`, & live Vite ESM delivery of dual-theme tokens, Shadcn `Button`, and `SidebarNav`.
- [`verify_day59_websocket.ps1`](./verify_day59_websocket.ps1) & [`verify_day59_websocket.sh`](./verify_day59_websocket.sh) — Executes Go RFC 6455 `internal/ws` + Gateway `/v1/payments -> /ws` tests, TypeScript + Vitest (`19/19`) + production build, boots real Go Gateway (`:18080`) + Vite `/ws` reverse proxy (`:15173`), and runs live proxied WebSocket handshake, `client.ping -> server.pong` RTT, & unsolicited `POST /v1/ws/probe` push assertions (`DAY_59_WEBSOCKET_LIVE_VERIFIED`).
- [`verify_day60_echarts.ps1`](./verify_day60_echarts.ps1) & [`verify_day60_echarts.sh`](./verify_day60_echarts.sh) — Verifies Go `OpsMetricsTracker` + `/v1/ops/metrics`, `19/19` Vitest quantile/chart specs, tree-shaken `echarts-vendor` Vite build, & live 12x WebSocket burst telemetry (`DAY_60_ECHARTS_DASHBOARD_VERIFIED`).
- [`verify_day61_triage_shap.ps1`](./verify_day61_triage_shap.ps1) & [`verify_day61_triage_shap.sh`](./verify_day61_triage_shap.sh) — Verifies Go `internal/triage` + Gateway `TestDay59|TestDay60|TestDay61`, `23/23` Vitest SHAP triage/ECharts specs, Vite production build, & live Gateway -> Vite proxied `POST /v1/triage/probe` -> `/queue` -> `/cases/{id}` -> `CONFIRMED_FRAUD` verdict (`DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED`).
- [`verify_day62_week9_review.ps1`](./verify_day62_week9_review.ps1) & [`verify_day62_week9_review.sh`](./verify_day62_week9_review.sh) — Executes Go `cmd/week9audit` (`6/6` -> `WEEK_9_FRONTEND_CORE_FUNCTIONAL`), `Vitest` specs (`week9audit.test.tsx` Fiber/WS proofs), Vite build, & live zero-refresh burst + SHAP verdict verification (`DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL`).
- [`verify_day63_checkout.ps1`](./verify_day63_checkout.ps1) & [`verify_day63_checkout.sh`](./verify_day63_checkout.sh) — Verifies Go `internal/checkout` + `TestDay63`, `35/35` Vitest specs, Vite build, boots Go Gateway (`:18080`) + Vite proxy (`:15173`), & executes live `CLEARED`, Idempotent Replay, `422` Tamper, `REVIEW`, and `403 DECLINED` checkouts verifying live WS push & Analyst Triage queueing (`DAY_63_CHECKOUT_SIMULATOR_VERIFIED`).
- [`verify_day64_full_wiring.ps1`](./verify_day64_full_wiring.ps1) & [`verify_day64_full_wiring.sh`](./verify_day64_full_wiring.sh) — Scans `frontend/src` confirming `0` hardcoded mock fixtures remain, runs Go `TestDay64` + `35/35` Vitest + Vite build, & exercises live `/healthz`, `/resilience/status`, `/ws/status`, `/checkout/presets`, `/checkout/simulate`, `/ops/metrics`, & `/triage` verdicts over `:18080 <-> :15173` (`DAY_64_FULL_WIRING_VERIFIED`).

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day61_triage_shap.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day62_week9_review.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day63_checkout.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day64_full_wiring.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Automation Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
