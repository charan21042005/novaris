<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔍 NOVARIS Week 9 Frontend Core Audit CLI (`/services/gateway/cmd/week9audit`)
### Automated 6-Stage Day 62 Buffer & Retro Practice Certifier (`Days 57–61 + Zero-Refresh WS Fan-Out + ADR-0019`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_62_Week_9_Review_VERIFIED-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 62" />
  <img src="https://img.shields.io/badge/Stages-6%2F6_Automated_Checks-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="6/6 Stages" />
  <img src="https://img.shields.io/badge/Certificate-WEEK__9__FRONTEND__CORE__FUNCTIONAL-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Certificate" />
  <img src="https://img.shields.io/badge/ADR-ADR--0019_Accepted-7C4DFF?style=flat-square&logo=markdown&logoColor=white" alt="ADR-0019" />
  <img src="https://img.shields.io/badge/Protocol-Pure__Go_RFC_6455_WS-FF6D00?style=flat-square&logo=webrtc&logoColor=white" alt="RFC 6455" />
</p>

---

</div>

## 📌 CLI Overview

[`services/gateway/cmd/week9audit`](../README.md) automates **Day 62 (`Buffer & Review — Catch up, review Week 9 -> Frontend core functional`)** across **6 verification stages**:

| Stage ID | Day Scope | Verified Invariant |
| :--- | :---: | :--- |
| **`W9-01`** | **Days 57–61** | Confirms all 10 core React 19 / TypeScript 7 / Tailwind v4 / ECharts / SHAP Triage source modules cleanly exist |
| **`W9-02`** | **Day 59** | Opens real TCP RFC 6455 `/ws` handshake (`HTTP 101`), consumes unsolicited `ws.hello`, and verifies `client.ping -> server.pong` echo |
| **`W9-03`** | **Day 60** | Broadcasts `12` live telemetry probes and validates `Nearest-Rank P50 <= P95 <= P99` + `12.0 ms` SLA compliance |
| **`W9-04`** | **Day 61** | Verifies `CLEARED` wait-free bypass, `REVIEW` capture with descending `\|phi_j\|` ranking, `phi_0 + sum(phi_j) == z` conservation, & sticky `CONFIRMED_FRAUD` verdict preservation |
| **`W9-05`** | **Day 62** | Delivers `90/90` live telemetry frames simultaneously across `3` concurrent browser tabs with zero dropped messages |
| **`W9-06`** | **Day 62** | Validates permanent acceptance of [`docs/adr/0019-week9-frontend-core-architecture-and-review-signoff.md`](../../../../docs/adr/0019-week9-frontend-core-architecture-and-review-signoff.md) |

---

## ⚡ Quick Execution & Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Run formatted Week 9 review audit:
go run ./cmd/week9audit

# 2. Export machine-readable JSON certificate (`WEEK_9_FRONTEND_CORE_FUNCTIONAL`):
go run ./cmd/week9audit -json

# 3. Run automated Go package test:
go test -v -count=1 ./cmd/week9audit
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Gateway CLI Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
