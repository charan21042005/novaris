// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/tests/websocket.test.tsx
// PURPOSE: Automated Verification of Full-Duplex Push, Ring Buffer & Reconnect FSM
// ==============================================================================
//
// 📚 DETERMINISTIC BROWSER WEBSOCKET TESTING STRATEGY:
//    `MockLiveWebSocket` implements the browser's `WebSocket` constructor contract
//    inside JSDOM so Vitest can deterministically simulate:
//      - `onopen` + `ws.hello` server session negotiation
//      - Unsolicited server->browser `tx.event` pushes (`zero page refresh`)
//      - Outbound masked JSON frames (`client.ping`, `client.emit_probe`) & RTT
//      - Bounded `MAX_STREAM_EVENTS = 100` LIFO buffer truncation under burst
//      - Abnormal network drops + `vi.useFakeTimers()` exponential backoff retry!
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';
import { MAX_STREAM_EVENTS, resolveWebSocketEndpoint } from '@/hooks/useNovarisWebSocket';

class MockLiveWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  static instances: MockLiveWebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readonly sentPayloads: string[] = [];
  readyState: number = MockLiveWebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    MockLiveWebSocket.instances.push(this);
  }

  send(data: string): void {
    this.sentPayloads.push(data);
  }

  close(): void {
    this.readyState = MockLiveWebSocket.CLOSED;
  }

  triggerOpen(): void {
    this.readyState = MockLiveWebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  triggerMessage(payload: Record<string, unknown>): void {
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }

  triggerDrop(): void {
    this.readyState = MockLiveWebSocket.CLOSED;
    this.onerror?.(new Event('error'));
    this.onclose?.({ code: 1006, reason: 'network drop' } as CloseEvent);
  }
}

function requireSocketAt(index: number): MockLiveWebSocket {
  const sock = MockLiveWebSocket.instances[index];
  if (!sock) {
    throw new Error(`Expected MockLiveWebSocket instance at index ${index}`);
  }
  return sock;
}

const originalWebSocket = globalThis.WebSocket;

describe('NOVARIS Day 59 — Full-Duplex WebSocket Live Stream, Ping RTT & Reconnect', () => {
  beforeEach(() => {
    MockLiveWebSocket.instances = [];
    Object.defineProperty(globalThis, 'WebSocket', {
      writable: true,
      configurable: true,
      value: MockLiveWebSocket,
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    Object.defineProperty(globalThis, 'WebSocket', {
      writable: true,
      configurable: true,
      value: originalWebSocket,
    });
  });

  it('resolves relative Vite proxy /ws paths cleanly and passes through explicit ws:// URLs', () => {
    expect(resolveWebSocketEndpoint('ws://127.0.0.1:8080/ws')).toBe('ws://127.0.0.1:8080/ws');
    expect(resolveWebSocketEndpoint('wss://novaris.example/ws')).toBe('wss://novaris.example/ws');
    expect(resolveWebSocketEndpoint('/ws')).toMatch(/^wss?:\/\/.*\/ws$/);
  });

  it('renders pushed Go Gateway payment and fraud verdicts immediately with zero page refresh', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));

    expect(MockLiveWebSocket.instances).toHaveLength(1);
    const socket = requireSocketAt(0);

    act(() => {
      socket.triggerOpen();
      socket.triggerMessage({
        kind: 'ws.hello',
        session_id: 'ws-session-59',
        connected_clients: 2,
        sequence: 0,
        protocol: 'RFC 6455 Full-Duplex',
        heartbeat_ms: 25000,
      });
    });

    expect(screen.getByTestId('ws-connection-badge')).toHaveTextContent(
      /CONNECTED • FULL-DUPLEX PUSH ACTIVE/i,
    );
    expect(screen.getByTestId('ws-session-id')).toHaveTextContent('ws-session-59');
    expect(screen.getByTestId('ws-empty-stream-state')).toBeInTheDocument();

    act(() => {
      socket.triggerMessage({
        kind: 'tx.event',
        event_id: 'evt-1',
        event_type: 'novaris.tx.settled',
        sequence: 1,
        transaction_id: 'tx-live-1001',
        merchant_id: 'merchant_alpha',
        amount_cents: 42550,
        status: 'settled',
        fraud_risk_score: 8.4,
        fraud_decision: 'CLEARED',
        fraud_source: 'ml-onnx-model',
        is_probe: false,
        timestamp: '2026-12-24T06:00:00Z',
      });
      socket.triggerMessage({
        kind: 'tx.event',
        event_id: 'evt-2',
        event_type: 'novaris.tx.declined',
        sequence: 2,
        transaction_id: 'tx-live-1002',
        merchant_id: 'merchant_beta',
        amount_cents: 910000,
        status: 'declined',
        fraud_risk_score: 94.7,
        fraud_decision: 'DECLINED',
        fraud_source: 'ml-onnx-model',
        is_probe: false,
        timestamp: '2026-12-24T06:00:01Z',
      });
    });

    const rows = screen.getAllByTestId('ws-event-row');
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveTextContent('tx-live-1002');
    expect(rows[0]).toHaveTextContent('$9,100.00');
    expect(rows[0]).toHaveTextContent('DECLINED');
    expect(rows[1]).toHaveTextContent('tx-live-1001');
    expect(rows[1]).toHaveTextContent('$425.50');
    expect(screen.getByTestId('ws-total-events-count')).toHaveTextContent('2');
    expect(screen.getByTestId('header-ws-status-pill')).toHaveTextContent('WS LIVE • 2');
  });

  it('sends bidirectional client.ping & client.emit_probe frames and measures server.pong RTT', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    const socket = requireSocketAt(0);

    act(() => {
      socket.triggerOpen();
    });

    fireEvent.click(screen.getByTestId('ws-ping-btn'));
    expect(socket.sentPayloads).toHaveLength(1);
    const firstRaw = socket.sentPayloads[0];
    if (!firstRaw) throw new Error('Expected serialized client.ping payload');
    const pingCmd = JSON.parse(firstRaw) as { action: string; client_sent_at: number };
    expect(pingCmd.action).toBe('client.ping');

    act(() => {
      socket.triggerMessage({
        kind: 'server.pong',
        session_id: 'ws-session-59',
        connected_clients: 1,
        sequence: 5,
        echo_client_sent_at: pingCmd.client_sent_at,
      });
    });
    expect(screen.getByTestId('ws-rtt-readout')).toHaveTextContent(/\d+ ms/);

    fireEvent.click(screen.getByTestId('ws-probe-review-btn'));
    expect(socket.sentPayloads).toHaveLength(2);
    const secondRaw = socket.sentPayloads[1];
    if (!secondRaw) throw new Error('Expected serialized client.emit_probe payload');
    const probeCmd = JSON.parse(secondRaw) as { action: string; scenario: string };
    expect(probeCmd).toEqual({ action: 'client.emit_probe', scenario: 'review' });
  });

  it('caps DOM stream rows cleanly at MAX_STREAM_EVENTS (100) ring buffer limit', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    const socket = requireSocketAt(0);

    act(() => {
      socket.triggerOpen();
      for (let i = 1; i <= MAX_STREAM_EVENTS + 15; i += 1) {
        socket.triggerMessage({
          kind: 'tx.event',
          event_id: `evt-${i}`,
          sequence: i,
          transaction_id: `tx-ring-${i}`,
          merchant_id: 'merchant_ring',
          amount_cents: 1000,
          status: 'settled',
          fraud_decision: 'CLEARED',
          is_probe: false,
        });
      }
    });

    expect(screen.getAllByTestId('ws-event-row')).toHaveLength(MAX_STREAM_EVENTS);
    expect(screen.getByTestId('ws-total-events-count')).toHaveTextContent(
      String(MAX_STREAM_EVENTS + 15),
    );
  });

  it('automatically schedules bounded exponential backoff reconnect when socket drops', () => {
    vi.useFakeTimers();
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));

    const firstSocket = requireSocketAt(0);
    act(() => {
      firstSocket.triggerOpen();
      firstSocket.triggerDrop();
    });

    expect(screen.getByTestId('ws-connection-badge')).toHaveTextContent(
      /RECONNECTING \(BACKOFF ATTEMPT #1\)/i,
    );

    act(() => {
      vi.advanceTimersByTime(650);
    });

    expect(MockLiveWebSocket.instances).toHaveLength(2);
    const secondSocket = requireSocketAt(1);
    act(() => {
      secondSocket.triggerOpen();
    });
    expect(screen.getByTestId('ws-connection-badge')).toHaveTextContent(
      /CONNECTED • FULL-DUPLEX PUSH ACTIVE/i,
    );
  });
});
