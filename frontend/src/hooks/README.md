<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🪝 NOVARIS React Custom Hooks (`/frontend/src/hooks`)
### Native Browser WebSocket State Machine, Exponential Backoff Retry & Bounded Ring Buffer (`Day 59+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_64_VERIFIED_(TanStack_Query_%2B_WebSockets)-00E5FF?style=flat-square&logo=reactquery&logoColor=white" alt="Day 64" />
  <img src="https://img.shields.io/badge/React-19.3.1_Custom_Hooks-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Protocol-RFC_6455_%2B_TanStack_Query-00C853?style=flat-square&logo=javascript&logoColor=white" alt="Protocols" />
  <img src="https://img.shields.io/badge/Vitest-35%2F35_Specs_PASSED-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 35/35" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/hooks`](../README.md) encapsulates reusable stateful browser hooks cleanly separated from visual Shadcn UI components.

---

## 📂 Hook Modules Index

| File | Exports | Responsibility | Link |
| :--- | :--- | :--- | :---: |
| **`useNovarisWebSocket.ts`** | `useNovarisWebSocket`, `resolveWebSocketEndpoint`, `MAX_STREAM_EVENTS` | Connects native browser `WebSocket` to `/ws`, parses `ws.hello` / `server.pong` / `tx.event`, maintains bounded 100-row FIFO ring buffer, measures full-duplex RTT, dispatches `client.emit_probe` & Day 60 `client.emit_burst`, and retries with bounded exponential backoff on drops | [`useNovarisWebSocket.ts`](./useNovarisWebSocket.ts) |
| **`useNovarisQueries.ts`** | `useFullBackendStatusQuery`, `useOpsMetricsQuery`, `useCheckoutPresetsQuery`, `useCheckoutSimulationMutation`, `useTriageQueueQuery`, `useTriageCaseDetailQuery`, `useSeedTriageProbesMutation`, `useSubmitTriageVerdictMutation` | Declarative TanStack Query `useQuery`/`useMutation` hooks wiring every dashboard view to real Gateway & Fraud-ML APIs with cross-pane cache invalidation and zero mock data | [`useNovarisQueries.ts`](./useNovarisQueries.ts) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS React Custom Hooks • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
