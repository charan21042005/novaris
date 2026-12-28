<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 💳 NOVARIS Merchant Checkout Simulator Package (`/services/gateway/internal/checkout`)
### Day 63 Server-Side BFF Validation, Presets & 5-Layer Security Pipeline Receipt Builder

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_63_Checkout_Simulator-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 63" />
  <img src="https://img.shields.io/badge/Security-Zero_Secret_Browser_Exposure-00E676?style=flat-square&logo=securityscorecard&logoColor=white" alt="Zero Secret Exposure" />
  <img src="https://img.shields.io/badge/Pipeline-JWT_%2B_RateLimit_%2B_HMAC_%2B_Idemp_%2B_OCC-7C4DFF?style=flat-square&logo=databricks&logoColor=white" alt="5-Layer Pipeline" />
  <img src="https://img.shields.io/badge/Coverage-2%2F2_Unit_%2B_TestDay63_PASSED-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Unit Tests" />
  <img src="https://img.shields.io/badge/Subunit_Precision-int64_amount__cents_(USD)-FFA000?style=flat-square&logo=cashapp&logoColor=white" alt="Subunit Precision" />
  <img src="https://img.shields.io/badge/Presets-4_Calibrated_Risk_Bands-E43961?style=flat-square&logo=target&logoColor=white" alt="4 Presets" />
</p>

---

</div>

## 📌 Package Overview

[`services/gateway/internal/checkout`](../README.md) backs Day 63's interactive merchant checkout route (`POST /v1/checkout/simulate` & `GET /v1/checkout/presets`). Rather than embedding signing keys into browser JavaScript, the Go Gateway keeps secrets isolated server-side while executing every merchant checkout submission straight through NOVARIS's genuine protected `POST /v1/payments` middleware chain.

```mermaid
flowchart LR
    UI["React CheckoutSimulatorPane\n($48.50 / $6,250 / $28,500)"] -->|"POST /api/gateway/v1/checkout/simulate"| Val["ValidateAndNormalizeRequest\n(USD, 1..50M cents, device_trust)"]
    Val -->|"Sign Server-Side"| Sign["JWT HS256 + HMAC-SHA256\n+ Idempotency-Key"]
    Sign -->|"Full Middleware Pipeline"| Pay["POST /v1/payments\nRateLimit -> Fraud AI -> OCC/Kafka"]
    Pay -->|"Live Fan-Out"| WS["ws.Hub -> Ops ECharts + SHAP Triage"]
    Pay -->|"Masked Receipt"| UI
```

---

## 📂 Package Files Index

| File | Responsibility | Key Types & Functions | Link |
| :--- | :--- | :--- | :---: |
| **`simulator.go`** | Merchant checkout presets, strict input normalization, HMAC prefix masking, & 5-layer receipt stages | `MerchantPresets`, `ValidateAndNormalizeRequest`, `MaskHMACSignature`, `BuildPipelineStages` | [`simulator.go`](./simulator.go) |
| **`simulator_test.go`** | Unit tests guarding invalid cents/currency/device inputs, preset coverage (`CLEARED/REVIEW/DECLINED`), & replay receipts | `TestValidateAndNormalizeRequest_EnforcesBoundsAndDefaults`, `TestMerchantPresetsAndPipelineStages_CoverAllBandsAndReplayStates` | [`simulator_test.go`](./simulator_test.go) |

---

## 💳 Curated Storefront Scenarios (`MerchantPresets()`)

| Preset ID | Display Label | `amount_cents` | `device_trust` | Expected Verdict | Gateway / UI Outcome |
| :--- | :--- | :---: | :---: | :---: | :--- |
| **`coffee-cleared`** | `Express Retail ($48.50)` | `4850` | `trusted` | **`CLEARED`** (`<30%`) | `HTTP 200` • Settles cleanly; bypasses Analyst Triage |
| **`workstation-review`** | `Pro Workstation ($6,250.00)` | `625000` | `new_device` | **`REVIEW`** (`[30%,70%)`) | `HTTP 200` • Live WS push -> queued into SHAP Triage |
| **`fx-untrusted-review`** | `FX Remittance ($2,490.00)` | `249000` | `untrusted` | **`REVIEW`** (`[30%,70%)`) | `HTTP 200` • Untrusted `>=$1k` routes to Investigation Queue |
| **`whale-declined`** | `High-Risk Wire ($28,500.00)` | `2850000` | `untrusted` | **`DECLINED`** (`>=70%`) | **`HTTP 403`** • Ledger aborted pre-settlement + Triage alert |

---

## ⚡ Quick Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -count=1 ./internal/checkout
go test -v -count=1 -run "TestDay63" .
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Gateway Subsystems • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
