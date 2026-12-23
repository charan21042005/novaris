<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🖥️ NOVARIS Frontend Automation Scripts (`scripts/frontend/`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_58_VERIFIED_(Tailwind_%2B_Shadcn)-00E5FF?style=flat-square&logo=tailwindcss&logoColor=white" alt="Phase 5 Day 58" />
  <img src="https://img.shields.io/badge/Platforms-Windows_PS5.1_%2B_Linux_Bash-00ADD8?style=flat-square&logo=powershell&logoColor=white" alt="Platforms" />
</p>

</div>

End-to-end Windows PowerShell and Bash verification runners for **Phase 5 Week 9 (`frontend/` — React 19 + TypeScript + Vite Operations Dashboard)**.

## Contents

- [`verify_day57_react.ps1`](./verify_day57_react.ps1) & [`verify_day57_react.sh`](./verify_day57_react.sh) — Executes strict TypeScript compiler check (`tsc -b --noEmit`), `Vitest` + React Testing Library specs, Vite production build (`dist/`), and live Vite ESM dev server probes (`:15173`).
- [`verify_day58_ui.ps1`](./verify_day58_ui.ps1) & [`verify_day58_ui.sh`](./verify_day58_ui.sh) — Validates Shadcn `components.json`, TypeScript strict checks, `10/10` Vitest specs, compiled Tailwind v4 CSS utilities inside `dist/assets/*.css`, & live Vite ESM delivery of dual-theme tokens, Shadcn `Button`, and `SidebarNav`.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
