<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🖥️ NOVARIS Frontend Automation Scripts (`scripts/frontend/`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_57_VERIFIED_(React_19_%2B_Vite)-00E5FF?style=flat-square&logo=react&logoColor=white" alt="Phase 5 Day 57" />
  <img src="https://img.shields.io/badge/Platforms-Windows_PS5.1_%2B_Linux_Bash-00ADD8?style=flat-square&logo=powershell&logoColor=white" alt="Platforms" />
</p>

</div>

End-to-end Windows PowerShell and Bash verification runners for **Phase 5 Week 9 (`frontend/` — React 19 + TypeScript + Vite Operations Dashboard)**.

## Contents

- [`verify_day57_react.ps1`](./verify_day57_react.ps1) & [`verify_day57_react.sh`](./verify_day57_react.sh) — Executes strict TypeScript compiler check (`tsc -b --noEmit`), `Vitest` + React Testing Library specs (`5/5`), Vite production build (`dist/`), and boots a live Vite ESM dev server (`127.0.0.1:15173`) proving real HTTP `200` delivery of `/`, `/@vite/client`, `/src/main.tsx`, and `/src/App.tsx`.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
