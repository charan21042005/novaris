<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ☁️🛡️ Phase 6: Cloud Infrastructure, Kubernetes, Observability & SRE
### Master Engineering Action Logs • Days 71 through 84 (Weeks 11–12)
#### Shipping & Hardening NOVARIS in Production: Multi-Stage Containers + Kubernetes + Terraform IaC + Prometheus/Grafana + OpenTelemetry Tracing + HPA Autoscaling + Chaos Verification + Final 84-Day Capstone Sign-Off

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(Streaming_Core)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3" />
  <img src="https://img.shields.io/badge/Phase_4_Capstone-COMPLETED_(Fraud_AI_Engine)-00E676?style=flat-square&logo=onnx&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Phase_5_Capstone-COMPLETED_(Frontend_%2B_MLOps)-00E676?style=flat-square&logo=react&logoColor=white" alt="Phase 5" />
  <img src="https://img.shields.io/badge/Phase-6_of_6:_Cloud_%26_SRE-00E5FF?style=flat-square&logo=kubernetes&logoColor=white" alt="Phase 6" />
  <img src="https://img.shields.io/badge/Milestones-Days_71_to_84_(Weeks_11--12)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Milestones" />
  <img src="https://img.shields.io/badge/Target-Zero_Downtime_K8s_%2B_Full_SRE_Sign--Off-00C853?style=flat-square&logo=prometheus&logoColor=white" alt="Target" />
  <img src="https://img.shields.io/badge/Status-READY_FOR_DAY_71-FFA000?style=flat-square&logo=clock&logoColor=white" alt="Status" />
</p>

---

</div>

## 📌 Phase 6 Overview: Production Cloud, Kubernetes & SRE Hardening

Across **Phases 1–5 (`Days 01–70`)**, NOVARIS engineered and certified its double-entry ledger, 5-layer Go Gateway, Kafka Outbox streaming core, Redlock/OCC concurrency safety, sub-`12 ms` ONNX + TreeSHAP Fraud AI Engine, live React 19 + WebSocket + ECharts Operations Dashboard, and closed-loop Airflow/MLflow/Evidently MLOps pipeline ([`ADR-0020`](../../../docs/adr/0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md)).

In **Phase 6 (`Weeks 11–12`, `Days 71–84`)**, we package, deploy, observe, auto-scale, chaos-test, and lock the entire platform for cloud-native production:

```mermaid
flowchart LR
    subgraph WEEK11["Week 11: Containers, Kubernetes, IaC & Observability (Days 71–77)"]
        D71["Day 71: Multi-Stage\nDistroless Containers"]
        D72["Day 72: Kubernetes\nManifests & Helm"]
        D73["Day 73: Terraform\nCloud IaC Provisioning"]
        D74["Day 74: Prometheus +\nGrafana Dashboards"]
        D75["Day 75: OpenTelemetry\nDistributed Tracing"]
        D76["Day 76: SLOs, SLIs &\nError Budget Alerts"]
        D77["Day 77: Buffer & Review\n(Week 11 K8s + OTel)"]
        D71 --> D72 --> D73 --> D74 --> D75 --> D76 --> D77
    end

    subgraph WEEK12["Week 12: Scaling, Chaos, CI/CD & Final Capstone (Days 78–84)"]
        D78["Day 78: K8s HPA &\nAutoscaling Load Test"]
        D79["Day 79: Cloud Chaos\nPod-Kill Recovery"]
        D80["Day 80: GitHub Actions\nCI/CD & Canary Deploy"]
        D81["Day 81: Zero-Trust mTLS\n& Secrets Audit"]
        D82["Day 82: Full 84-Day\nE2E Stress Certification"]
        D83["Day 83: SRE Runbooks &\nIncident Playbooks"]
        D84["Day 84: Final NOVARIS\nCapstone Sign-Off"]
        D78 --> D79 --> D80 --> D81 --> D82 --> D83 --> D84
    end

    WEEK11 ==> WEEK12
```

---

## 🗺️ Master Daily Action Log Roadmap (`Days 71–84`)

| Week | Day | Topic | Target Deliverable | Log Link | Status |
| :---: | :---: | :--- | :--- | :--- | :---: |
| **Week 11** | **Day 71** | **Multi-Stage Containers** | Hardened non-root images (`gateway`, `fraud-ml`, `frontend`) | `Day_71_Action_Log.md` | ⏳ *Planned* |
| **Week 11** | **Day 72** | **Kubernetes & Helm** | Deployments, Services, Probes, ConfigMaps & Overlays | `Day_72_Action_Log.md` | ⏳ *Planned* |
| **Week 11** | **Day 73** | **Terraform Cloud IaC** | Reproducible VPC, Managed Postgres, Kafka & Registry IaC | `Day_73_Action_Log.md` | ⏳ *Planned* |
| **Week 11** | **Day 74** | **Prometheus & Grafana** | Banking-bucket latency `/metrics` + live SRE boards | `Day_74_Action_Log.md` | ⏳ *Planned* |
| **Week 11** | **Day 75** | **OpenTelemetry Tracing** | W3C `traceparent` spans (`Gateway -> Kafka -> Fraud-ML`) | `Day_75_Action_Log.md` | ⏳ *Planned* |
| **Week 11** | **Day 76** | **SLOs & Alerting** | Error budgets, burn-rate alerts & breaker/drift pages | `Day_76_Action_Log.md` | ⏳ *Planned* |
| **Week 11** | **Day 77** | **Buffer & Review** | Week 11 K8s + Observability checkpoint sign-off | `Day_77_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 78** | **HPA & Autoscaling** | Horizontal Pod Autoscaling + PDB + surge soak proof | `Day_78_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 79** | **Cloud Chaos Engineering** | Pod kills & network partitions with zero ledger loss | `Day_79_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 80** | **CI/CD & Canary Rollout** | Automated build, scan, migration & progressive deploy | `Day_80_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 81** | **Security & Zero-Trust** | mTLS service boundaries, RBAC & secret hygiene audit | `Day_81_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 82** | **Full System Stress Run** | End-to-end 84-day regression + sustained SLA run | `Day_82_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 83** | **SRE Runbooks & Demo** | Incident response playbooks & architecture walkthrough | `Day_83_Action_Log.md` | ⏳ *Planned* |
| **Week 12** | **Day 84** | **Final Capstone Sign-Off** | Complete 84-day NOVARIS platform certification | `Day_84_Action_Log.md` | ⏳ *Planned* |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 6 Cloud & SRE Vault • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
