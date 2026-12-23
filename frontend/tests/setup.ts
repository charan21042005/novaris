// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/tests/setup.ts
// PURPOSE: Vitest + React Testing Library Global Matchers & Cleanup Bootstrap
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

// Unmount JSDOM React roots cleanly after every test case so sibling specs
// never leak DOM elements or event listeners across runs:
afterEach(() => {
  cleanup();
});
