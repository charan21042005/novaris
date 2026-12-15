<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎯 NOVARIS • `cmd/verifyday54` (Day 54 Blueprint Thresholds Verifier)
### Live 5-Stage Cross-Process CLI Proving Python `services/fraud-ml` Enforces Exact NOVARIS Blueprint `0-30 / 30-70 / 70-100` Decision Bands Across REST, ONNX Runtime, TreeSHAP & SQL Schema Parity

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_54_of_84_(Threshold_Calibration)-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 54" />
  <img src="https://img.shields.io/badge/Bands-0--30_CLEARED_%7C_30--70_REVIEW_%7C_70--100_DECLINED-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Blueprint Bands" />
  <img src="https://img.shields.io/badge/Stages-5%2F5_CERTIFIED__PASSED-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="5/5 Stages" />
  <img src="https://img.shields.io/badge/Outcome-Score_bands_tuned_to_blueprint_spec.-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> [!IMPORTANT]
> **Curriculum Alignment (`Day 54 L2 & L3`):** Certifies live over TCP HTTP that Python `services/fraud-ml` classifies `[0, 30) -> CLEARED`, `[30, 70) -> REVIEW`, and `[70, 100] -> DECLINED` in full alignment with Day 5 PostgreSQL [`migrations/002_fraud_and_features.sql`](../../../../migrations/002_fraud_and_features.sql) (`(Risk Score 30 - 70) -> fraud_reviews`)!

## 🧭 End-to-End Verification Topology

```mermaid
flowchart LR
    CLI["cmd/verifyday54\n(Go 1.22+ HTTP Client)"] -->|"D54-TB-01: GET /v1/thresholds/spec"| Py["Live Python FastAPI\n(:8090 / :18090 C++ ONNX)"]
    CLI -->|"D54-TB-02: POST /v1/thresholds/evaluate\n(0, 29.99, 30, 69.99, 70, 100)"| Py
    CLI -->|"D54-TB-03: POST /v1/score + X-Score-Bands"| Py
    CLI -->|"D54-TB-04: POST /v1/explain + SQL Check"| SQL["migrations/002_fraud_and_features.sql\n(Risk Score 30 - 70 -> fraud_reviews)"]
    CLI -->|"D54-TB-05: 25x eval + 15x ONNX (<12ms P99)"| Py
```

---

## 📌 Verification Stages (`D54-TB-01 .. 05`)

| Stage ID | Verification Check | Success Criteria |
| :---: | :--- | :--- |
| **`D54-TB-01`** | Query `GET /v1/thresholds/spec` over live HTTP | `spec_id=novaris-blueprint-0-30-70-100`, `approve=30.0`, `decline=70.0`, `matches_blueprint=true` |
| **`D54-TB-02`** | Probe `POST /v1/thresholds/evaluate` on exact half-open boundaries (`score` & `prob`) | `29.99 -> CLEARED`, `30.00 -> REVIEW`, `69.99 -> REVIEW`, `70.00 -> DECLINED` (`10/10`) |
| **`D54-TB-03`** | Call live ONNX `POST /v1/score` (`X-Score-Bands` HTTP header check) | `X-Score-Bands: 0-30/30-70/70-100`, benign `<30 CLEARED`, `fraud541 >=70 DECLINED` |
| **`D54-TB-04`** | Verify `POST /v1/explain` + Day 5 SQL schema parity (`002_fraud_and_features.sql`) | SHAP factors populated + `>=70 DECLINED` + SQL `(Risk Score 30 - 70) -> fraud_reviews` matched |
| **`D54-TB-05`** | Keep-alive SLA benchmark (`25x /v1/thresholds/evaluate` + `15x /v1/score`) | Both live HTTP `P99 < 12.0 ms` |

---

## 🚀 Flags & Usage

```powershell
# Terminal 1 — Start live Python Fraud-ML server (from services/fraud-ml/)
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level warning

# Terminal 2 — Execute 5-Stage Go Verifier live against Python (from repo root)
go run ./services/gateway/cmd/verifyday54 -ml-url http://127.0.0.1:8090
go run ./services/gateway/cmd/verifyday54 -ml-url http://127.0.0.1:8090 -json
```

```bash
# Automated single-command cross-platform CI runner (auto-boots Uvicorn & cleans up):
bash ./scripts/fraud_ml/verify_day54_thresholds.sh
```

<div align="center">

---

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 54 Threshold Calibration • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
