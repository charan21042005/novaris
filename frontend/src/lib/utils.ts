// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/lib/utils.ts
// PURPOSE: Canonical Shadcn UI `cn()` Class Merger (`clsx` + `tailwind-merge`)
// ==============================================================================
//
// 📚 WHY `cn()` INSTEAD OF PLAIN STRING CONCATENATION?
//    In plain template strings (`"px-4 bg-card " + className`), passing an override
//    class like `px-2` leaves BOTH `"px-4 px-2"` in HTML! Which one wins depends
//    purely on random CSS source order—NOT which prop was passed last!
//    `cn()` chains TWO specialized tools cleanly:
//      1. `clsx(...)`: resolves booleans, arrays, & conditionals (`isActive && "bg-primary"`).
//      2. `twMerge(...)`: parses Tailwind CSS utility semantics so `cn("px-4 py-2", "px-2")`
//         cleanly outputs `"py-2 px-2"`, deterministically letting overrides win!
// ==============================================================================

import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

/**
 * Merges conditional CSS classes and resolves conflicting Tailwind utilities cleanly.
 */
export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
