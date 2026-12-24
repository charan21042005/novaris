// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET BROADCAST HUB (Phase 5, Day 59)
// FILE: services/gateway/internal/ws/hub.go
// PURPOSE: Concurrent Fan-Out Subscriber Hub & Typed Telemetry Push Engine
// ==============================================================================
//
// 📚 CONCURRENCY & BACKPRESSURE DESIGN ("WHY A DEDICATED HUB + PER-CLIENT PUMP?"):
//    Suppose 100 Chrome analysts are connected over `/ws` while Go Gateway processes
//    5,000 payments/sec. If `paymentsHandler` wrote directly to each TCP `net.Conn`
//    inline inside HTTP settlement, ONE slow mobile laptop with stalled TCP ACK
//    buffers would block the payment settlement goroutine across ALL merchants!
//
//    To eliminate head-of-line blocking:
//    1. Single Hub Event Loop (`Hub.run`): Owns the subscriber map (`map[*Client]bool`)
//       with zero lock contention during fan-out.
//    2. Bounded Non-Blocking Per-Client Queue (`send chan outboundMessage`, cap=64):
//       `select { case c.send <- msg: default: drop & evict slow consumer }` keeps
//       `/v1/payments` sub-millisecond even when a browser tab goes stale.
//    3. Dedicated `writePump` & `readPump` per Client:
//       - `writePump` is the EXCLUSIVE writer to `c.conn` (zero concurrent TCP writes!),
//         interleaving text broadcasts cleanly with `25s` RFC 6455 keep-alive Pings.
//       - `readPump` decodes full-duplex browser commands (`client.ping -> server.pong`,
//         `client.emit_probe -> live broadcast`) and honors `OpcodePing` / `OpcodeClose`.
// ==============================================================================

package ws

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	defaultWriteWait      = 5 * time.Second
	defaultPongWait       = 60 * time.Second
	defaultPingPeriod     = 25 * time.Second
	defaultClientSendCap  = 64
	defaultBroadcastCap   = 256
)

// LiveTelemetryEvent defines the immutable JSON event contract pushed from Go Gateway
// to every subscribed React Operations Dashboard tab in real time (`zero refresh`).
type LiveTelemetryEvent struct {
	Kind            string    `json:"kind"` // Always "tx.event" for stream rows
	EventID         string    `json:"event_id"`
	EventType       string    `json:"event_type"`
	Sequence        uint64    `json:"sequence"`
	TransactionID   string    `json:"transaction_id"`
	MerchantID      string    `json:"merchant_id"`
	PayerID         string    `json:"payer_id"`
	PayeeID         string    `json:"payee_id"`
	AmountCents     int64     `json:"amount_cents"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	FraudRiskScore  *float64  `json:"fraud_risk_score,omitempty"`
	FraudDecision   string    `json:"fraud_decision,omitempty"`
	FraudSource     string    `json:"fraud_source,omitempty"`
	BreakerState    string    `json:"breaker_state,omitempty"`
	InferenceMs     float64   `json:"inference_ms,omitempty"`
	GatewayMs       float64   `json:"gateway_ms,omitempty"`
	IsProbe         bool      `json:"is_probe"`
	Message         string    `json:"message"`
	Timestamp       time.Time `json:"timestamp"`
}

// ControlMessage carries full-duplex session greetings (`ws.hello`) and RTT pongs (`server.pong`).
type ControlMessage struct {
	Kind             string    `json:"kind"` // "ws.hello" | "server.pong"
	SessionID        string    `json:"session_id"`
	ConnectedClients int64     `json:"connected_clients"`
	Sequence         uint64    `json:"sequence"`
	EchoClientSentAt int64     `json:"echo_client_sent_at,omitempty"`
	Protocol         string    `json:"protocol"`
	HeartbeatMs      int64     `json:"heartbeat_ms"`
	ServerTimestamp  time.Time `json:"server_timestamp"`
}

// ClientCommand decodes bidirectional browser -> Go WebSocket JSON frames.
type ClientCommand struct {
	Action       string `json:"action"` // "client.ping" | "client.emit_probe" | "client.emit_burst"
	ClientSentAt int64  `json:"client_sent_at,omitempty"`
	Scenario     string `json:"scenario,omitempty"` // Optional probe flavor: "cleared" | "review" | "declined"
	Count        int    `json:"count,omitempty"`    // Optional burst count for Day 60 ECharts live spike probes
}

// HubStats exposes operational WebSocket health telemetry for `/v1/ws/status`.
type HubStats struct {
	Protocol        string `json:"protocol"`
	ActiveClients   int64  `json:"active_clients"`
	TotalBroadcasts uint64 `json:"total_broadcasts"`
	CurrentSequence uint64 `json:"current_sequence"`
	Running         bool   `json:"running"`
}

type outboundMessage struct {
	opcode  Opcode
	payload []byte
}

// Client owns one active hijacked WebSocket connection.
type Client struct {
	id   string
	hub  *Hub
	conn net.Conn
	brw  *bufio.ReadWriter
	send chan outboundMessage

	closeOnce sync.Once
}

// Hub coordinates all live dashboard WebSocket subscribers cleanly.
type Hub struct {
	register        chan *Client
	unregister      chan *Client
	broadcast       chan []byte
	done            chan struct{}
	closeOnce       sync.Once
	clients         map[*Client]bool
	activeClients   atomic.Int64
	totalBroadcasts atomic.Uint64
	sequenceCounter atomic.Uint64
	pingInterval    time.Duration
	metrics         *OpsMetricsTracker
}

// NewHub constructs and starts a non-blocking WebSocket broadcast Hub.
func NewHub() *Hub {
	h := &Hub{
		register:     make(chan *Client, 32),
		unregister:   make(chan *Client, 32),
		broadcast:    make(chan []byte, defaultBroadcastCap),
		done:         make(chan struct{}),
		clients:      make(map[*Client]bool),
		pingInterval: defaultPingPeriod,
		metrics:      NewOpsMetricsTracker(defaultSLABudgetMs, defaultLatencySampleCap, defaultBucketWindowSec),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	for {
		select {
		case <-h.done:
			for client := range h.clients {
				close(client.send)
				_ = client.conn.Close()
				delete(h.clients, client)
			}
			h.activeClients.Store(0)
			return

		case client := <-h.register:
			h.clients[client] = true
			h.activeClients.Store(int64(len(h.clients)))

			// Immediately push full-duplex `ws.hello` greeting frame onto the client
			// proving server->browser push without awaiting any second HTTP request:
			hello := ControlMessage{
				Kind:             "ws.hello",
				SessionID:        client.id,
				ConnectedClients: int64(len(h.clients)),
				Sequence:         h.sequenceCounter.Load(),
				Protocol:         "RFC 6455 Full-Duplex",
				HeartbeatMs:      h.pingInterval.Milliseconds(),
				ServerTimestamp:  time.Now().UTC(),
			}
			if raw, err := json.Marshal(hello); err == nil {
				select {
				case client.send <- outboundMessage{opcode: OpcodeText, payload: raw}:
				default:
				}
			}

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				h.activeClients.Store(int64(len(h.clients)))
			}

		case raw := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- outboundMessage{opcode: OpcodeText, payload: raw}:
				default:
					// Slow or wedged consumer: drop client cleanly to protect gateway P99!
					delete(h.clients, client)
					close(client.send)
					_ = client.conn.Close()
					h.activeClients.Store(int64(len(h.clients)))
				}
			}
		}
	}
}

func (h *Hub) clientsSafe() map[*Client]bool {
	return h.clients
}

// BroadcastEvent enriches metadata defaults (`Sequence`, `EventID`, `Timestamp`) and
// publishes a `LiveTelemetryEvent` across all active WebSocket tabs without blocking callers.
func (h *Hub) BroadcastEvent(evt LiveTelemetryEvent) LiveTelemetryEvent {
	evt.Kind = "tx.event"
	if evt.Sequence == 0 {
		evt.Sequence = h.sequenceCounter.Add(1)
	}
	if evt.Currency == "" {
		evt.Currency = "USD"
	}
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now().UTC()
	}

	if h.metrics != nil {
		observedLatency := evt.InferenceMs
		if observedLatency <= 0 {
			observedLatency = evt.GatewayMs
		}
		isFallback := strings.Contains(strings.ToLower(evt.FraudSource), "fallback") || evt.BreakerState == "OPEN"
		h.metrics.Record(evt.Timestamp, observedLatency, evt.FraudDecision, evt.Status, evt.IsProbe, isFallback)
	}

	// Fast-path: when zero WebSocket browsers are attached, skip UUID + JSON marshaling
	// so steady-state /v1/payments throughput remains unaffected while /v1/ops/metrics stays hot.
	if h.activeClients.Load() == 0 {
		return evt
	}

	if evt.EventID == "" {
		evt.EventID = uuid.New().String()
	}

	raw, err := json.Marshal(evt)
	if err != nil {
		return evt
	}

	select {
	case <-h.done:
		return evt
	default:
	}

	select {
	case h.broadcast <- raw:
		h.totalBroadcasts.Add(1)
	default:
		log.Printf("[WS_HUB_WARN] Broadcast queue saturated (%d); dropping oldest overflow message", defaultBroadcastCap)
	}
	return evt
}

// BuildProbeEvent creates an explicitly tagged operator probe transaction (`is_probe: true`)
// for Day 59 live full-duplex stream verification across dark/light browser tabs.
func BuildProbeEvent(scenario string, sourceTag string) LiveTelemetryEvent {
	score := 14.2
	decision := "CLEARED"
	status := "settled"
	amount := int64(18500) // $185.00
	msg := "Backend WebSocket probe settled cleanly and broadcast live to connected dashboards."

	switch strings.ToLower(strings.TrimSpace(scenario)) {
	case "review":
		score = 54.6
		decision = "REVIEW"
		status = "initiated"
		amount = int64(249000) // $2,490.00
		msg = "Backend WebSocket probe flagged borderline score [30, 70) for Day 61 analyst triage."
	case "declined":
		score = 92.4
		decision = "DECLINED"
		status = "declined"
		amount = int64(890000) // $8,900.00
		msg = "Backend WebSocket probe blocked high-risk signature before double-entry ledger write."
	}

	if sourceTag == "" {
		sourceTag = "WS_PROBE"
	}

	return LiveTelemetryEvent{
		EventType:      "novaris.tx.probe",
		TransactionID:  "probe-" + uuid.New().String()[:8],
		MerchantID:     "merchant_ws_probe",
		PayerID:        "c0000000-0000-0000-0000-000000000001",
		PayeeID:        "c0000000-0000-0000-0000-000000000002",
		AmountCents:    amount,
		Currency:       "USD",
		Status:         status,
		FraudRiskScore: &score,
		FraudDecision:  decision,
		FraudSource:    sourceTag,
		BreakerState:   "CLOSED",
		InferenceMs:    2.14,
		GatewayMs:      2.85,
		IsProbe:        true,
		Message:        msg,
		Timestamp:      time.Now().UTC(),
	}
}

// BuildProbeBurstEvents constructs N explicitly tagged diagnostic probes (`is_probe: true`)
// spanning CLEARED / REVIEW / DECLINED decisions and sub-12ms varied latencies for Day 60 live charting.
func BuildProbeBurstEvents(count int, sourceTag string) []LiveTelemetryEvent {
	if count <= 0 {
		count = 8
	}
	if count > 25 {
		count = 25
	}
	if sourceTag == "" {
		sourceTag = "WS_PROBE_BURST"
	}
	scenarios := []string{"cleared", "cleared", "review", "cleared", "declined", "cleared", "review", "cleared"}
	latencies := []float64{1.42, 2.38, 5.15, 3.04, 11.40, 1.88, 7.62, 4.19}

	events := make([]LiveTelemetryEvent, 0, count)
	for i := 0; i < count; i++ {
		evt := BuildProbeEvent(scenarios[i%len(scenarios)], sourceTag)
		evt.InferenceMs = latencies[i%len(latencies)]
		evt.GatewayMs = evt.InferenceMs + 0.65
		events = append(events, evt)
	}
	return events
}

// MetricsSnapshot returns an immutable Day 60 throughput & percentile latency summary cleanly.
func (h *Hub) MetricsSnapshot() OpsMetricsSnapshot {
	if h.metrics == nil {
		return NewOpsMetricsTracker(defaultSLABudgetMs, defaultLatencySampleCap, defaultBucketWindowSec).Snapshot(time.Now().UTC(), h.ClientCount())
	}
	return h.metrics.Snapshot(time.Now().UTC(), h.ClientCount())
}

// ClientCount returns the instantaneous connected WebSocket client count.
func (h *Hub) ClientCount() int64 {
	return h.activeClients.Load()
}

// Stats returns a thread-safe operational summary of the WebSocket Hub.
func (h *Hub) Stats() HubStats {
	running := true
	select {
	case <-h.done:
		running = false
	default:
	}
	return HubStats{
		Protocol:        "RFC 6455",
		ActiveClients:   h.activeClients.Load(),
		TotalBroadcasts: h.totalBroadcasts.Load(),
		CurrentSequence: h.sequenceCounter.Load(),
		Running:         running,
	}
}

// Close gracefully terminates the Hub loop and closes all connected client sockets.
func (h *Hub) Close() {
	h.closeOnce.Do(func() {
		close(h.done)
	})
}

// ServeHTTP upgrades an incoming HTTP/1.1 request onto a full-duplex WebSocket stream.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case <-h.done:
		http.Error(w, `{"error":"ws_hub_closed"}`, http.StatusServiceUnavailable)
		return
	default:
	}

	conn, brw, err := UpgradeHTTP(w, r)
	if err != nil {
		return
	}

	client := &Client{
		id:   "ws-" + uuid.New().String()[:8],
		hub:  h,
		conn: conn,
		brw:  brw,
		send: make(chan outboundMessage, defaultClientSendCap),
	}

	select {
	case h.register <- client:
	case <-h.done:
		_ = conn.Close()
		return
	}

	go client.writePump()
	go client.readPump()
}

func (c *Client) closeConnection() {
	c.closeOnce.Do(func() {
		select {
		case c.hub.unregister <- c:
		case <-c.hub.done:
		}
		_ = c.conn.Close()
	})
}

func (c *Client) readPump() {
	defer c.closeConnection()

	var fragmentedPayload []byte
	var fragmentedOpcode Opcode

	for {
		_ = c.conn.SetReadDeadline(time.Now().Add(defaultPongWait))
		frame, err := ReadFrame(c.brw, true)
		if err != nil {
			if err != io.EOF && !strings.Contains(err.Error(), "use of closed network connection") {
				// Graceful close errors do not need noisy logs; unexpected errors are informational.
				_ = c.sendControl(OpcodeClose, nil)
			}
			return
		}

		switch frame.Opcode {
		case OpcodeClose:
			_ = c.sendControl(OpcodeClose, frame.Payload)
			return

		case OpcodePing:
			_ = c.sendControl(OpcodePong, frame.Payload)

		case OpcodePong:
			// Keep-alive verified cleanly; loop refreshes read deadline automatically.

		case OpcodeText, OpcodeBinary:
			if !frame.FIN {
				fragmentedOpcode = frame.Opcode
				fragmentedPayload = append([]byte(nil), frame.Payload...)
				continue
			}
			if frame.Opcode == OpcodeText {
				c.handleTextCommand(frame.Payload)
			}

		case OpcodeContinuation:
			fragmentedPayload = append(fragmentedPayload, frame.Payload...)
			if len(fragmentedPayload) > MaxFramePayloadBytes {
				return
			}
			if frame.FIN {
				if fragmentedOpcode == OpcodeText {
					c.handleTextCommand(fragmentedPayload)
				}
				fragmentedPayload = nil
				fragmentedOpcode = 0
			}
		}
	}
}

func (c *Client) sendControl(op Opcode, payload []byte) error {
	select {
	case c.send <- outboundMessage{opcode: op, payload: payload}:
		return nil
	case <-c.hub.done:
		return fmt.Errorf("hub closed")
	default:
		return fmt.Errorf("client outbound buffer saturated")
	}
}

func (c *Client) handleTextCommand(raw []byte) {
	var cmd ClientCommand
	if err := json.Unmarshal(raw, &cmd); err != nil {
		return
	}

	switch cmd.Action {
	case "client.ping":
		pong := ControlMessage{
			Kind:             "server.pong",
			SessionID:        c.id,
			ConnectedClients: c.hub.ClientCount(),
			Sequence:         c.hub.sequenceCounter.Load(),
			EchoClientSentAt: cmd.ClientSentAt,
			Protocol:         "RFC 6455 Full-Duplex",
			HeartbeatMs:      c.hub.pingInterval.Milliseconds(),
			ServerTimestamp:  time.Now().UTC(),
		}
		if encoded, err := json.Marshal(pong); err == nil {
			_ = c.sendControl(OpcodeText, encoded)
		}

	case "client.emit_probe":
		c.hub.BroadcastEvent(BuildProbeEvent(cmd.Scenario, "WS_CLIENT_PROBE"))

	case "client.emit_burst":
		for _, evt := range BuildProbeBurstEvents(cmd.Count, "WS_CLIENT_BURST") {
			c.hub.BroadcastEvent(evt)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(c.hub.pingInterval)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(defaultWriteWait))
			if !ok {
				_ = WriteServerFrame(c.brw, OpcodeClose, nil)
				return
			}
			if err := WriteServerFrame(c.brw, msg.opcode, msg.payload); err != nil {
				return
			}
			if msg.opcode == OpcodeClose {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(defaultWriteWait))
			if err := WriteServerFrame(c.brw, OpcodePing, []byte("novaris-keepalive")); err != nil {
				return
			}
		}
	}
}
