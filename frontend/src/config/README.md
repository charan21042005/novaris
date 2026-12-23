<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚙️ NOVARIS Frontend Environment & Slot Registry (`/frontend/src/config`)
### Frozen Vite Environment Reader & Curriculum-Aligned Week 9 Capability Descriptors (`Day 57+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_57_VERIFIED_(Config)-00E5FF?style=flat-square&logo=vite&logoColor=white" alt="Day 57" />
  <img src="https://img.shields.io/badge/Immutability-Object.freeze()_Enforced-00E676?style=flat-square&logo=typescript&logoColor=white" alt="Immutable" />
  <img src="https://img.shields.io/badge/Proxy_Defaults-%2Fapi%2Fgateway_%7C_%2Fapi%2Ffraud_%7C_%2Fws-7C4DFF?style=flat-square&logo=nginx&logoColor=white" alt="Proxies" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/config`](../README.md) provides a single frozen runtime configuration entrypoint so components never scatter `import.meta.env` lookups or hardcoded `localhost:8080` hostnames across UI files.

---

## 📂 Config Files Index

| File | Exported Symbols | Behavior & Invariants | Link |
| :--- | :--- | :--- | :---: |
| **`environment.ts`** | `getShellEnvironmentConfig()`, `PHASE5_CAPABILITY_SLOTS` | Reads React runtime version (`react@19.3.1`), trims optional `VITE_*` overrides cleanly with same-origin defaults (`/api/gateway`, `/api/fraud`, `/ws`), enforces `Object.freeze(...)`, and defines the `6` progressive Week 9 capability slot cards (`Days 57–64`) | [`environment.ts`](./environment.ts) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Configuration • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
