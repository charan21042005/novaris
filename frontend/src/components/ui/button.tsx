// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/components/ui/button.tsx
// PURPOSE: Owned Shadcn UI Button Primitive (`cva` Variants + Radix Slot)
// ==============================================================================
//
// 📚 REACT 19 + RADIX SLOT ARCHITECTURE:
//    1. `class-variance-authority` (`cva`): Generates compile-time typed variants
//       (`default`, `secondary`, `outline`, `ghost`, `cyan`, `destructive`) so invalid
//       props (`variant="neon"`) fail TypeScript check immediately.
//    2. `@radix-ui/react-slot` (`asChild`): Lets `<Button asChild><a href="...">`
//       render a true semantic `<a>` link wearing Button styles cleanly without nesting
//       illegal clickable tags (`<button><a>...</a></button>`).
// ==============================================================================

import { Slot } from '@radix-ui/react-slot';
import { cva, type VariantProps } from 'class-variance-authority';
import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

export const buttonVariants = cva(
  [
    'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg text-sm font-semibold',
    'transition-all duration-150 cursor-pointer select-none',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
    'disabled:pointer-events-none disabled:opacity-50',
    '[&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0',
  ].join(' '),
  {
    variants: {
      variant: {
        default:
          'bg-primary text-primary-foreground shadow-sm hover:bg-primary/90 active:scale-[0.99]',
        secondary:
          'bg-secondary text-secondary-foreground border border-border hover:bg-secondary/80',
        outline:
          'border border-border bg-card/60 text-foreground hover:border-primary/50 hover:bg-accent/50',
        ghost: 'text-muted-foreground hover:bg-accent/50 hover:text-foreground',
        cyan: 'border border-cyan-400/40 bg-cyan-500/12 text-cyan-300 hover:bg-cyan-500/22 dark:text-cyan-200',
        destructive:
          'bg-destructive text-destructive-foreground shadow-sm hover:bg-destructive/90',
      },
      size: {
        default: 'h-9 px-4 py-2',
        sm: 'h-8 rounded-md px-3 text-xs',
        lg: 'h-10 rounded-lg px-6',
        icon: 'h-9 w-9',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
);

export interface ButtonProps
  extends ComponentProps<'button'>,
    VariantProps<typeof buttonVariants> {
  readonly asChild?: boolean;
}

/**
 * Accessible Shadcn UI Button built with React 19 native prop forwarding.
 */
export function Button({
  className,
  variant,
  size,
  asChild = false,
  type = 'button',
  ...props
}: ButtonProps) {
  const Comp = asChild ? Slot : 'button';

  return (
    <Comp
      data-slot="button"
      type={asChild ? undefined : type}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  );
}
