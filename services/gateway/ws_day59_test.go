// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL ENGINE (Phase 5, Day 59)
// FILE: services/gateway/ws_day59_test.go
// PURPOSE: End-to-End Verification of Gateway /ws Broadcast on Live /v1/payments
// ==============================================================================
//
// 📚 WHY TEST `/v1/payments` AND `/ws` TOGETHER IN ONE REAL GATEWAY MUX?
//    Unit testing `internal/ws` alone proves RFC 6455 frame serialization works,
//    but does NOT prove that our 5-layer defense-in-depth HTTP middleware chain
//    (JWT -> RateLimit -> HMAC -> Idempotency -> Settlement) leaves HTTP Hijack
//    intact or emits `LiveTelemetryEvent` broadcasts when real checkouts pass!
//
//    This integration test therefore:
//    1. Connects a real TCP RFC 6455 WebSocket client to `SetupServerMux`'s `/ws`.
//    2. Verifies unsolicited `ws.hello` handshake confirmation arrives first.
//    3. Fires an authenticated JWT+HMAC+Idempotency `POST /v1/payments` request.
//    4. Asserts the open WebSocket receives the live settled event (`is_probe: false`)
//       immediately without polling, followed by `POST /v1/ws/probe?scenario=review`
//       (`is_probe: true`) and accurate `GET /v1/ws/status` hub metrics!
// ==============================================================================

package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

func dialGatewayWS(t *testing.T, serverURL string) (net.Conn, *bufio.Reader) {
	t.Helper()
	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	conn, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		t.Fatalf("dial tcp: %v", err)
	}
	var rawKey [16]byte
	_, _ = rand.Read(rawKey[:])
	secKey := base64.StdEncoding.EncodeToString(rawKey[:])

	req := "GET /ws HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + secKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		_ = conn.Close()
		t.Fatalf("write handshake: %v", err)
	}
	rdr := bufio.NewReader(conn)
	resp, err := http.ReadResponse(rdr, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		t.Fatalf("read handshake response: %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		t.Fatalf("expected HTTP 101, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Sec-WebSocket-Accept") != ws.ComputeAcceptKey(secKey) {
		_ = conn.Close()
		t.Fatalf("unexpected Sec-WebSocket-Accept")
	}
	return conn, rdr
}

func TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes(t *testing.T) {
	prevHub := GetWebSocketHub()
	prevScorer := GetFraudScorer()
	prevProd := GetEventProducer()
	prevOutbox := GetOutboxRepository()
	prevVT := GetVelocityTracker()

	hub := ws.NewHub()
	SetWebSocketHub(hub)
	SetFraudScorer(nil)
	SetEventProducer(nil)
	SetOutboxRepository(nil)
	SetVelocityTracker(nil)
	defer func() {
		SetWebSocketHub(prevHub)
		SetFraudScorer(prevScorer)
		SetEventProducer(prevProd)
		SetOutboxRepository(prevOutbox)
		SetVelocityTracker(prevVT)
		hub.Close()
	}()

	harness := newTestServerHarness(t, 50.0, 10.0)
	defer harness.Server.Close()

	// 1. Connect WebSocket client cleanly through Gateway's SetupServerMux:
	conn, rdr := dialGatewayWS(t, harness.Server.URL)
	defer conn.Close()

	helloFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("expected initial ws.hello frame: %v", err)
	}
	var ctrl ws.ControlMessage
	if err := json.Unmarshal(helloFrame.Payload, &ctrl); err != nil || ctrl.Kind != "ws.hello" {
		t.Fatalf("expected ws.hello control frame, got err=%v payload=%s", err, string(helloFrame.Payload))
	}

	// 2. Execute real authenticated 5-layer POST /v1/payments request using shared test harness:
	bodyBytes := []byte(`{"amount_cents":75900,"recipient":"c0000000-0000-0000-0000-000000000002"}`)
	payReq := buildFullStackRequest(t, harness.Server.URL, "merchant_day59_live", "day59-live-ws-test-001", bodyBytes, 0, false)

	payResp, err := harness.Client.Do(payReq)
	if err != nil {
		t.Fatalf("POST /v1/payments failed: %v", err)
	}
	defer payResp.Body.Close()
	if payResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(payResp.Body)
		t.Fatalf("expected 200 OK from /v1/payments, got %d: %s", payResp.StatusCode, string(raw))
	}

	// 3. Assert connected WebSocket client IMMEDIATELY receives pushed payment event:
	txFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("reading live payment broadcast frame: %v", err)
	}
	var liveEvt ws.LiveTelemetryEvent
	if err := json.Unmarshal(txFrame.Payload, &liveEvt); err != nil {
		t.Fatalf("unmarshal live payment broadcast: %v", err)
	}
	if liveEvt.MerchantID != "merchant_day59_live" || liveEvt.AmountCents != 75900 || liveEvt.IsProbe {
		t.Fatalf("unexpected live payment WebSocket event: %+v", liveEvt)
	}

	// 4. Verify POST /v1/ws/probe?scenario=review broadcasts tagged probe event & GET /v1/ws/status reflects counts:
	probeResp, err := http.Post(harness.Server.URL+"/v1/ws/probe?scenario=review", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /v1/ws/probe failed: %v", err)
	}
	defer probeResp.Body.Close()
	if probeResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /v1/ws/probe, got %d", probeResp.StatusCode)
	}

	probeFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("reading probe WebSocket frame: %v", err)
	}
	var probeEvt ws.LiveTelemetryEvent
	if err := json.Unmarshal(probeFrame.Payload, &probeEvt); err != nil {
		t.Fatalf("unmarshal probe event: %v", err)
	}
	if !probeEvt.IsProbe || probeEvt.FraudDecision != "REVIEW" {
		t.Fatalf("expected REVIEW probe event, got %+v", probeEvt)
	}

	statusResp, err := http.Get(harness.Server.URL + "/v1/ws/status")
	if err != nil {
		t.Fatalf("GET /v1/ws/status failed: %v", err)
	}
	defer statusResp.Body.Close()
	var stats ws.HubStats
	if err := json.NewDecoder(statusResp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode /v1/ws/status: %v", err)
	}
	if stats.ActiveClients != 1 || stats.TotalBroadcasts < 2 {
		t.Fatalf("unexpected WS Hub stats: %+v", stats)
	}
}

func TestDay60_GatewayOpsMetricsSnapshotAndBurstProbe(t *testing.T) {
	prevHub := GetWebSocketHub()
	hub := ws.NewHub()
	SetWebSocketHub(hub)
	defer func() {
		SetWebSocketHub(prevHub)
		hub.Close()
	}()

	harness := newTestServerHarness(t, 50.0, 10.0)
	defer harness.Server.Close()

	conn, rdr := dialGatewayWS(t, harness.Server.URL)
	defer conn.Close()

	// Drain initial ws.hello packet:
	if _, err := ws.ReadFrame(rdr, false); err != nil {
		t.Fatalf("reading ws.hello: %v", err)
	}

	resp, err := http.Post(harness.Server.URL+"/v1/ws/probe?scenario=burst&count=6", "application/json", nil)
	if err != nil {
		t.Fatalf("POST burst probe failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on burst probe, got %d", resp.StatusCode)
	}

	for i := 0; i < 6; i++ {
		if _, err := ws.ReadFrame(rdr, false); err != nil {
			t.Fatalf("reading burst frame %d: %v", i, err)
		}
	}

	metricsResp, err := http.Get(harness.Server.URL + "/v1/ops/metrics")
	if err != nil {
		t.Fatalf("GET /v1/ops/metrics failed: %v", err)
	}
	defer metricsResp.Body.Close()
	if metricsResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on /v1/ops/metrics, got %d", metricsResp.StatusCode)
	}
	var snap ws.OpsMetricsSnapshot
	if err := json.NewDecoder(metricsResp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode OpsMetricsSnapshot: %v", err)
	}
	if snap.TotalEvents != 6 || snap.P99Ms <= 0 || snap.SLABudgetMs != 12.0 || len(snap.Series) != 30 {
		t.Fatalf("unexpected OpsMetricsSnapshot: %+v", snap)
	}
}
