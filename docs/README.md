<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📚 NOVARIS Architecture & Engineering Documentation (`/docs`)
### Immutable Architecture Decision Records (ADRs) & Distributed Concurrency Design Specifications

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_51_Feast_Verified-00E5FF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Standard-FinTech_ADR_%26_Design_Docs-7C4DFF?style=flat-square&logo=gitbook&logoColor=white" alt="Standard" />
</p>

---

</div>

## 📌 Directory Overview

The [`/docs`](../README.md) folder stores permanent architectural specifications and **Architecture Decision Records (ADRs)** governing NOVARIS's double-entry ledger, cryptographic gateway perimeter, Kafka KRaft streaming spine, Redlock/OCC concurrency engine, and real-time `< 12 ms` Adaptive Fraud AI runtime.

---

## 📂 Contents Index

| Path | Document / Vault | Focus & Engineering Guarantees | Link |
| :--- | :--- | :--- | :---: |
| **`adr/`** | **Architecture Decision Record Vault (`ADR-0001 .. ADR-0017+`)** | Complete chronological log of binding design choices, trade-offs, security invariants, & Phase 1–4 milestone blueprints | [`adr/README.md`](./adr/README.md) |
| **`ADR-002-concurrency-design-decisions.md`** | **Master Distributed Concurrency Architecture Spec** | Deep specification covering `CAP/PACELC`, 5-node Redlock quorum fencing, MVCC OCC vs mutex boundaries, & Day 32 CircuitBreaker safety | [`ADR-002-concurrency-design-decisions.md`](./ADR-002-concurrency-design-decisions.md) |

> 📖 **Related Vaults:** [Daily Engineering Action Logs & Runbooks](../bin/Daily_Actions/README.md) • [OpenAPI 3.0 Spec](../api/README.md) • [PostgreSQL Schema Migrations](../migrations/README.md)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Documentation Vault • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
