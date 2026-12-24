// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–59)
// FILE: frontend/tests/setup.ts
// PURPOSE: Vitest + React Testing Library Matchers, Cleanup & Safe WS Default Stub
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

// Safe inert WebSocket stub for JSDOM component tests (`App.test.tsx`, `ui.test.tsx`)
// preventing unintended TCP dial errors when testing layout/theme components.
// Dedicated WebSocket specs (`websocket.test.tsx`) override `globalThis.WebSocket` directly.
class SilentTestWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readyState = SilentTestWebSocket.CONNECTING;
  url: string;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
  }

  send(_data: string): void {}

  close(): void {
    this.readyState = SilentTestWebSocket.CLOSED;
  }
}

Object.defineProperty(globalThis, 'WebSocket', {
  writable: true,
  configurable: true,
  value: SilentTestWebSocket,
});

// Unmount JSDOM React roots cleanly after every test case so sibling specs
// never leak DOM elements or event listeners across runs:
afterEach(() => {
  cleanup();
});
