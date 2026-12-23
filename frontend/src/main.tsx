// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/main.tsx
// PURPOSE: React 19 `createRoot` Browser Bootstrap & StrictMode Guard
// ==============================================================================
//
// 📚 WHY `StrictMode` IN REACT 19?
//    Wrapping `<App />` inside `<StrictMode>` tells React in development mode to
//    run extra purity checks on component renders and effects so accidental side
//    effects (like duplicate WebSocket connections on Day 59!) fail loudly
//    locally before reaching production banking operators.
// ==============================================================================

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
