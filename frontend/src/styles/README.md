<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎨 NOVARIS FinTech Design Tokens & Shell CSS (`/frontend/src/styles`)
### Semantic CSS Custom Properties, Obsidian Canvas Theme, Glassmorphism Header & WCAG Motion Guards (`Day 57+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_57_VERIFIED_(Styles)-00E5FF?style=flat-square&logo=css3&logoColor=white" alt="Day 57" />
  <img src="https://img.shields.io/badge/Day_58_Ready-TailwindCSS_%2B_Shadcn_Bridge-FFB300?style=flat-square&logo=tailwindcss&logoColor=white" alt="Tailwind Ready" />
  <img src="https://img.shields.io/badge/Accessibility-prefers--reduced--motion-00E676?style=flat-square&logo=w3c&logoColor=white" alt="WCAG" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/styles`](../README.md) separates visual design primitives (`tokens.css`) from structural layout rules (`shell.css`) cleanly on Day 57 so **Day 58 (`TailwindCSS + Shadcn UI`)** maps directly onto `--nv-*` semantic variables without rewriting component color contracts.

---

## 📂 Stylesheet Files Index

| File | Scope | Key Tokens & Rules | Link |
| :--- | :--- | :--- | :---: |
| **`tokens.css`** | Global CSS Custom Properties & base reset | Defines `--nv-bg-canvas` (`#050914`), `--nv-bg-surface`, `--nv-accent-cyan` (`#00e5ff`), `--nv-accent-emerald` (`#00e676`), font stacks, shadows, `border-box` normalization & `@media (prefers-reduced-motion: reduce)` | [`tokens.css`](./tokens.css) |
| **`shell.css`** | Operations shell layout & responsive grids | Implements sticky glassmorphic header (`backdrop-filter: blur(16px)`), pulsing `nvPulse` status dot, ARIA tab highlight styling, `compact`/`comfortable` density spacing, capability slot cards & `980px`/`640px` breakpoints | [`shell.css`](./shell.css) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Stylesheets • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
