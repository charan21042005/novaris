// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/components/ui/badge.tsx
// PURPOSE: Semantic FinTech Status Pill Primitive (`cva` Variant Mapping)
// ==============================================================================
//
// 📚 WHY STATIC VARIANT MAPS MATTER FOR BOTH TYPESCRIPT & TAILWIND v4:
//    Notice we never interpolate dynamic strings like `bg-${color}-500/12` inside
//    JSX. Tailwind CSS v4's Rust Oxide scanner extracts static unbroken utility
//    tokens directly from TypeScript source files during build. Keeping every
//    status tone (`emerald` CLEARED, `amber` REVIEW, `destructive` DECLINED,
//    `cyan` Telemetry) explicitly enumerated here guarantees BOTH:
//      1. Compile-time TypeScript autocomplete & invalid-tone blocking (`VariantProps`).
//      2. 100% deterministic CSS generation across dark Obsidian & Daylight themes!
// ==============================================================================

import { cva, type VariantProps } from 'class-variance-authority';
import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

export const badgeVariants = cva(
  // Base classes shared identically across every semantic status pill:
  'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-semibold tracking-wide transition-colors',
  {
    variants: {
      variant: {
        default: 'border-primary/30 bg-primary/15 text-primary',
        // Safe settled / live operational indicators (auto-clear band `<30`):
        emerald:
          'border-emerald-500/40 bg-emerald-500/12 text-emerald-600 dark:text-emerald-300',
        // Active infrastructure / Vite / Day milestone chips:
        cyan: 'border-cyan-500/40 bg-cyan-500/12 text-cyan-700 dark:text-cyan-300',
        // Manual triage review band `[30, 70)` / upcoming next milestone:
        amber: 'border-amber-500/40 bg-amber-500/12 text-amber-700 dark:text-amber-300',
        // ML / Radix / TreeSHAP subsystem indicators:
        violet: 'border-violet-500/40 bg-violet-500/12 text-violet-700 dark:text-violet-300',
        // Hard block / declined fraud band `[70, 100]`:
        destructive: 'border-rose-500/40 bg-rose-500/12 text-rose-700 dark:text-rose-300',
        secondary: 'border-border bg-secondary/70 text-secondary-foreground',
        outline: 'border-border bg-transparent text-muted-foreground',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  },
);

export interface BadgeProps
  extends ComponentProps<'span'>,
    VariantProps<typeof badgeVariants> {}

/**
 * Compact semantic indicator pill used for live runtime, Day milestones, and fraud bands.
 */
export function Badge({ className, variant, ...props }: BadgeProps) {
  return (
    <span
      data-slot="badge"
      className={cn(badgeVariants({ variant }), className)}
      {...props}
    />
  );
}
