<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧱 NOVARIS Owned Shadcn UI Primitives (`/frontend/src/components/ui`)
### Type-Safe `cva` Variants, Accessible Radix UI Primitives & Tailwind v4 Tokens (`Day 58+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_58_VERIFIED_(Shadcn_UI)-00E5FF?style=flat-square&logo=radixui&logoColor=white" alt="Day 58" />
  <img src="https://img.shields.io/badge/Primitives-Button_%7C_Badge_%7C_Card_%7C_Tabs_%7C_Separator-7C4DFF?style=flat-square&logo=react&logoColor=white" alt="Primitives" />
  <img src="https://img.shields.io/badge/Styling-TailwindCSS_v4_%2B_CVA-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white" alt="Tailwind v4" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/components/ui`](../README.md) contains owned, accessible UI primitives following Shadcn UI's copy-owned component model. Every component reads semantic CSS variables (`bg-card`, `text-foreground`, `border-border`, `bg-primary`) directly from [`tokens.css`](../../styles/tokens.css), adapting automatically between Dark Obsidian and Daylight modes.

| File | Exported Primitives | Backing Stack | Link |
| :--- | :--- | :--- | :---: |
| **`button.tsx`** | `Button`, `buttonVariants` | `class-variance-authority` + `@radix-ui/react-slot` (`asChild`) | [`button.tsx`](./button.tsx) |
| **`badge.tsx`** | `Badge`, `badgeVariants` | `cva` semantic status tones (`emerald`, `cyan`, `amber`, `violet`, `destructive`) | [`badge.tsx`](./badge.tsx) |
| **`card.tsx`** | `Card`, `CardHeader`, `CardTitle`, `CardDescription`, `CardContent`, `CardFooter` | Compound surface container family | [`card.tsx`](./card.tsx) |
| **`tabs.tsx`** | `Tabs`, `TabsList`, `TabsTrigger`, `TabsContent` | `@radix-ui/react-tabs` (full WAI-ARIA keyboard nav) | [`tabs.tsx`](./tabs.tsx) |
| **`separator.tsx`** | `Separator` | Accessible `role="separator"` horizontal/vertical hairline | [`separator.tsx`](./separator.tsx) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
