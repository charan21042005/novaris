<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# NOVARIS Fraud AI Automation Scripts (`scripts/fraud_ml/`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Days_43--44_Verified-00E5FF?style=flat-square&logo=fastapi&logoColor=white" alt="Day 44" />
</p>

</div>

End-to-end Windows PowerShell and Bash verification runners for **Phase 4 (`Fraud AI Engine — services/fraud-ml`)**.

## Contents

- [`verify_day43_fastapi.ps1`](./verify_day43_fastapi.ps1) — Runs `pytest`, boots live `uvicorn app.main:app` on `127.0.0.1:18090`, verifies `GET /`, `GET /healthz`, `GET /ready`, `GET /openapi.json`, `POST /v1/score` (`CLEARED` & `DECLINED`), and HTTP `422` validation blocking.
- [`verify_day43_fastapi.sh`](./verify_day43_fastapi.sh) — Linux / macOS / WSL2 equivalent verification runner.
- [`verify_day44_eda.ps1`](./verify_day44_eda.ps1) & [`verify_day44_eda.sh`](./verify_day44_eda.sh) — Runs full `pytest` (`12/12`), executes `python -m app.cli_eda`, audits `< 1%` class imbalance & Accuracy Paradox metrics, and writes `services/fraud-ml/reports/day44_eda_*.{json,md}`.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day44_eda.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Scripts • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
