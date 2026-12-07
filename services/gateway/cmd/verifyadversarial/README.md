<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifyadversarial` — Day 34 Double-Spend Attack Defense Verifier

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

> **Phase 3 — Concurrency Safety, Day 34:** `Adversarial Testing`  
> **Outcome:** *`Double-spend impossible under load.`*

</div>

## Usage

```powershell
# Run 5-stage human-readable adversarial attack simulation audit
go run ./services/gateway/cmd/verifyadversarial

# Emit machine-readable JSON certificate
go run ./services/gateway/cmd/verifyadversarial -json

# Run CI regression test suite
go test -v -count=1 ./services/gateway/cmd/verifyadversarial/...
```
---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture & Diagnostic Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
