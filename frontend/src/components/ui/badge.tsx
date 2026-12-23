// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/components/ui/badge.tsx
// PURPOSE: Semantic FinTech Status Pill Primitive (`cva` Variant Mapping)
// ==============================================================================

import { cva, type VariantProps } from 'class-variance-authority';
import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

export const badgeVariants = cva(
  'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-semibold tracking-wide transition-colors',
  {
    variants: {
      variant: {
        default: 'border-primary/30 bg-primary/15 text-primary',
        emerald:
          'border-emerald-500/40 bg-emerald-500/12 text-emerald-600 dark:text-emerald-300',
        cyan: 'border-cyan-500/40 bg-cyan-500/12 text-cyan-700 dark:text-cyan-300',
        amber: 'border-amber-500/40 bg-amber-500/12 text-amber-700 dark:text-amber-300',
        violet: 'border-violet-500/40 bg-violet-500/12 text-violet-700 dark:text-violet-300',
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
