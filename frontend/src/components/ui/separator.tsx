// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/components/ui/separator.tsx
// PURPOSE: Accessible Hairline Structural Divider Primitive
// ==============================================================================
//
// 📚 WAI-ARIA SEPARATOR SEMANTICS:
//    Screen readers inspect `role="separator"` paired with `aria-orientation`
//    (`horizontal` vs `vertical`) rather than guessing whether an empty `<div>`
//    is decorative spacing or an actual logical boundary between sidebar header
//    controls and primary console route navigation.
// ==============================================================================

import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

export interface SeparatorProps extends ComponentProps<'div'> {
  readonly orientation?: 'horizontal' | 'vertical';
}

export function Separator({
  className,
  orientation = 'horizontal',
  ...props
}: SeparatorProps) {
  return (
    <div
      role="separator"
      aria-orientation={orientation}
      data-slot="separator"
      className={cn(
        'shrink-0 bg-border/80',
        orientation === 'horizontal' ? 'h-px w-full' : 'h-full w-px',
        className,
      )}
      {...props}
    />
  );
}
