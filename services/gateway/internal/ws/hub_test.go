// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL ENGINE (Phase 5, Day 59)
// FILE: services/gateway/internal/ws/hub_test.go
// PURPOSE: Race-Safe Tests for RFC 6455 Handshake, Framing, Multi-Client Fan-Out & Duplication-Free Push
// ==============================================================================

package ws

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func dialTestWebSocket(t *testing.T, wsBaseURL string) (net.Conn, *bufio.Reader, string) {
	t.Helper()

	u, err := url.Parse(wsBaseURL)
	if err != nil {
		t.Fatalf("invalid test URL %q: %v", wsBaseURL, err)
	}

	conn, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		t.Fatalf("dial tcp %s: %v", u.Host, err)
	}

	var keyRaw [16]byte
	_, _ = rand.Read(keyRaw[:])
	secKey := base64.StdEncoding.EncodeToString(keyRaw[:])

	path := u.RequestURI()
	if path == "" {
		path = "/"
	}

	req := "GET " + path + " HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + secKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"

	if _, err := io.WriteString(conn, req); err != nil {
		_ = conn.Close()
		t.Fatalf("write handshake: %v", err)
	}

	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		t.Fatalf("read upgrade response: %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		t.Fatalf("expected 101 Switching Protocols, got %d", resp.StatusCode)
	}

	expectedAccept := ComputeAcceptKey(secKey)
	if got := resp.Header.Get("Sec-WebSocket-Accept"); got != expectedAccept {
		_ = conn.Close()
		t.Fatalf("Sec-WebSocket-Accept mismatch: got %q, want %q", got, expectedAccept)
	}

	return conn, reader, expectedAccept
}

func TestComputeAcceptKey_RFC6455GoldenVector(t *testing.T) {
	// Official RFC 6455 Section 1.3 handshake verification vector:
	const sampleKey = "dGhlIHNhbXBsZSBub25jZQ=="
	const expected = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="

	if got := ComputeAcceptKey(sampleKey); got != expected {
		t.Fatalf("RFC 6455 golden vector failed: got %q, want %q", got, expected)
	}
}

func TestFrameCodec_MaskedAndExtendedLengths(t *testing.T) {
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	longPayload := bytes.Repeat([]byte("NOVARIS_WS_"), 30) // 330 bytes -> triggers 16-bit length header (126)

	wire := EncodeMaskedClientFrame(OpcodeText, longPayload, mask)
	decoded, err := ReadFrame(bytes.NewReader(wire), true)
	if err != nil {
		t.Fatalf("ReadFrame failed: %v", err)
	}
	if !decoded.FIN || decoded.Opcode != OpcodeText || !decoded.Masked {
		t.Fatalf("unexpected frame header: %+v", decoded)
	}
	if !bytes.Equal(decoded.Payload, longPayload) {
		t.Fatalf("payload mismatch: len %d vs %d", len(decoded.Payload), len(longPayload))
	}

	// Verify strict server rejection of unmasked client frame (RFC 6455 Section 5.1):
	unmasked := EncodeServerFrame(OpcodeText, []byte("unmasked"))
	if _, err := ReadFrame(bytes.NewReader(unmasked), true); err == nil {
		t.Fatalf("expected ErrUnmaskedClientFrame for unmasked wire bytes")
	}
}

func TestHub_LiveUpgradeHelloAndMultiClientBroadcast(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	connA, readerA, _ := dialTestWebSocket(t, srv.URL)
	defer connA.Close()
	connB, readerB, _ := dialTestWebSocket(t, srv.URL)
	defer connB.Close()

	// Both clients MUST immediately receive unsolicited `ws.hello` server push frames:
	for idx, rdr := range []*bufio.Reader{readerA, readerB} {
		f, err := ReadFrame(rdr, false)
		if err != nil {
			t.Fatalf("client %d reading ws.hello: %v", idx, err)
		}
		var ctrl ControlMessage
		if err := json.Unmarshal(f.Payload, &ctrl); err != nil {
			t.Fatalf("client %d unmarshal ws.hello: %v", idx, err)
		}
		if ctrl.Kind != "ws.hello" {
			t.Fatalf("client %d expected ws.hello, got %q", idx, ctrl.Kind)
		}
	}

	// Broadcast one settled payment event from backend -> verify instant fan-out to BOTH clients:
	risk := 11.4
	pushed := hub.BroadcastEvent(LiveTelemetryEvent{
		EventType:      "novaris.tx.settled",
		TransactionID:  "tx-day59-alpha",
		MerchantID:     "merchant_alpha",
		PayerID:        "c0000000-0000-0000-0000-000000000001",
		PayeeID:        "c0000000-0000-0000-0000-000000000002",
		AmountCents:    42500,
		Status:         "settled",
		FraudRiskScore: &risk,
		FraudDecision:  "CLEARED",
		FraudSource:    "ONNX_V1",
		BreakerState:   "CLOSED",
		InferenceMs:    3.12,
		Message:        "Payment settled and pushed live without HTTP polling.",
	})
	if pushed.Sequence == 0 {
		t.Fatalf("expected positive monotonic sequence number")
	}

	for idx, rdr := range []*bufio.Reader{readerA, readerB} {
		frame, err := ReadFrame(rdr, false)
		if err != nil {
			t.Fatalf("client %d failed receiving broadcast: %v", idx, err)
		}
		var evt LiveTelemetryEvent
		if err := json.Unmarshal(frame.Payload, &evt); err != nil {
			t.Fatalf("client %d invalid broadcast JSON: %v", idx, err)
		}
		if evt.TransactionID != "tx-day59-alpha" || evt.AmountCents != 42500 || evt.FraudDecision != "CLEARED" {
			t.Fatalf("client %d received unexpected event: %+v", idx, evt)
		}
	}

	stats := hub.Stats()
	if stats.ActiveClients != 2 || stats.TotalBroadcasts != 1 {
		t.Fatalf("unexpected Hub stats: %+v", stats)
	}
}

func TestHub_FullDuplexClientPingAndProbeBroadcast(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	conn, reader, _ := dialTestWebSocket(t, srv.URL)
	defer conn.Close()

	// Drain initial ws.hello greeting frame:
	if _, err := ReadFrame(reader, false); err != nil {
		t.Fatalf("reading ws.hello: %v", err)
	}

	// 1. Client sends masked full-duplex ping command -> expects echoed `server.pong`:
	pingBytes, _ := json.Marshal(ClientCommand{
		Action:       "client.ping",
		ClientSentAt: 987654321,
	})
	if _, err := conn.Write(EncodeMaskedClientFrame(OpcodeText, pingBytes, [4]byte{1, 2, 3, 4})); err != nil {
		t.Fatalf("write client.ping: %v", err)
	}

	pongFrame, err := ReadFrame(reader, false)
	if err != nil {
		t.Fatalf("read server.pong: %v", err)
	}
	var pong ControlMessage
	if err := json.Unmarshal(pongFrame.Payload, &pong); err != nil {
		t.Fatalf("unmarshal server.pong: %v", err)
	}
	if pong.Kind != "server.pong" || pong.EchoClientSentAt != 987654321 {
		t.Fatalf("unexpected pong payload: %+v", pong)
	}

	// 2. Client triggers explicit backend probe (`client.emit_probe`) -> receives declined probe push:
	probeCmd, _ := json.Marshal(ClientCommand{
		Action:   "client.emit_probe",
		Scenario: "declined",
	})
	if _, err := conn.Write(EncodeMaskedClientFrame(OpcodeText, probeCmd, [4]byte{5, 6, 7, 8})); err != nil {
		t.Fatalf("write client.emit_probe: %v", err)
	}

	probeFrame, err := ReadFrame(reader, false)
	if err != nil {
		t.Fatalf("read probe broadcast: %v", err)
	}
	var probeEvt LiveTelemetryEvent
	if err := json.Unmarshal(probeFrame.Payload, &probeEvt); err != nil {
		t.Fatalf("unmarshal probe event: %v", err)
	}
	if !probeEvt.IsProbe || probeEvt.FraudDecision != "DECLINED" || !strings.HasPrefix(probeEvt.TransactionID, "probe-") {
		t.Fatalf("unexpected probe event: %+v", probeEvt)
	}
}

func TestHub_RejectsPlainHTTPRequestsCleanly(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUpgradeRequired {
		t.Fatalf("expected 426 Upgrade Required for non-WS HTTP request, got %d", resp.StatusCode)
	}
}
