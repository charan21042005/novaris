// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: WEEK 9 FRONTEND CORE REVIEW & AUDIT CLI (Phase 5, Day 62)
// FILE: services/gateway/cmd/week9audit/main.go
// USAGE: go run ./services/gateway/cmd/week9audit [-json]
// ==============================================================================
//
// 📚 DAY 62 WEEK 9 RETRO PRACTICE & BUFFER VERIFIER (BEGINNER'S CS GUIDE):
//
// Over Days 57–61 (Week 9), NOVARIS transformed its invisible backend ledger, Kafka
// streaming backbone, and sub-12ms Fraud AI ONNX+TreeSHAP engine into a live,
// zero-refresh human command cockpit:
//   [Stage W9-01] Day 57–58: React 19 + TypeScript 7 + TailwindCSS v4 + Shadcn UI Shell
//   [Stage W9-02] Day 59: Pure-Go RFC 6455 Upgrade, `ws.hello` & Bidirectional Ping RTT
//   [Stage W9-03] Day 60: `OpsMetricsTracker` Nearest-Rank `P50/P95/P99` & 12ms SLA Check
//   [Stage W9-04] Day 61: Flagged `REVIEW`/`DECLINED` `QueueStore`, SHAP Additivity & Verdict
//   [Stage W9-05] Day 62 (`Explain` + `Do`): 100-Frame Zero-Drop Live Fan-Out Stress Check
//   [Stage W9-06] `ADR-0019` & Week 9 Artifacts Verification -> `WEEK_9_FRONTEND_CORE_FUNCTIONAL`
// ==============================================================================

package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/triage"
	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiRed    = "\033[31m"
)

// StageReport captures deterministic verification telemetry for one Week 9 pillar.
// Each stage maps straight onto a curriculum milestone (Days 57 -> 62) so a failing
// gate immediately pinpoints which layer (UI files, RFC 6455, ECharts metrics, SHAP, or ADR) regressed.
type StageReport struct {
	StageID  string `json:"stage_id"`
	DayRef   string `json:"day_ref"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// Week9AuditReport summarizes the consolidated Day 62 certification certificate.
// Exported identically in terminal ANSI color mode or `-json` CI pipeline mode.
type Week9AuditReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageReport `json:"stages"`
}

func main() {
	// Support `-json` so CI runners or automated docs scripts parse stage telemetry cleanly.
	jsonOut := flag.Bool("json", false, "Emit machine-readable JSON Week 9 certification output")
	flag.Parse()

	report := RunWeek9Audit(context.Background())

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printTerminalReport(report)
	}

	// Non-zero exit enforces strict pass/fail semantics when invoked inside verify_day62 scripts.
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunWeek9Audit executes all 6 automated Week 9 verification gates hermetically.
// Hermetic design: runs without external Postgres/Kafka/Fraud-ML processes by using
// real Go loopback sockets (`httptest`), pure-Go RFC 6455 framing, and `QueueStore`.
func RunWeek9Audit(ctx context.Context) Week9AuditReport {
	stages := []StageReport{
		runStageFrontendFiles(),
		runStageLiveRFC6455HandshakeAndPing(),
		runStageOpsMetricsQuantiles(),
		runStageFlaggedTriageSHAPAndVerdict(ctx),
		runStageMultiClientBurstFanOut(),
		runStageADR0019SignOffArtifact(),
	}

	passed := 0
	for _, st := range stages {
		if st.Passed {
			passed++
		}
	}
	failed := len(stages) - passed
	status := "PASSED"
	cert := "WEEK_9_FRONTEND_CORE_FUNCTIONAL"
	if failed > 0 {
		status = "FAILED"
		cert = "WEEK_9_AUDIT_INCOMPLETE"
	}

	return Week9AuditReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: cert,
		Status:             status,
		TotalStages:        len(stages),
		PassedStages:       passed,
		FailedStages:       failed,
		Stages:             stages,
	}
}

// resolveRepoRoot locates the NOVARIS monorepo root reliably whether the CLI
// runs inside `novaris/`, `services/gateway/`, or deep inside `go test ./cmd/week9audit`.
func resolveRepoRoot() string {
	// Walk upward cleanly until both `frontend/package.json` and `docs/adr` resolve.
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	cur := wd
	for i := 0; i < 6; i++ {
		if _, e := os.Stat(filepath.Join(cur, "frontend", "package.json")); e == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return wd
}

// runStageFrontendFiles executes Stage W9-01: verifies all 10 core TypeScript, React 19,
// Apache ECharts, and Analyst Triage modules from Days 57–61 are physically present on disk.
func runStageFrontendFiles() StageReport {
	t0 := time.Now()
	root := resolveRepoRoot()
	// Exact Week 9 runtime modules backing Blank Shell, WS Hook, Ops Charts, and SHAP Triage:
	required := []string{
		"frontend/package.json",
		"frontend/src/App.tsx",
		"frontend/src/hooks/useNovarisWebSocket.ts",
		"frontend/src/lib/opsMetrics.ts",
		"frontend/src/lib/shapTriage.ts",
		"frontend/src/components/charts/EChartCanvas.tsx",
		"frontend/src/components/charts/OpsChartsDeck.tsx",
		"frontend/src/components/charts/ShapDriversChart.tsx",
		"frontend/src/components/LiveOpsFeedPane.tsx",
		"frontend/src/components/AnalystTriagePane.tsx",
	}
	for _, rel := range required {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return StageReport{
				StageID:  "W9-01",
				DayRef:   "Days 57–61",
				Title:    "React 19 + TS + Tailwind + ECharts + SHAP Source Presence",
				Passed:   false,
				Duration: time.Since(t0).String(),
				Details:  fmt.Sprintf("Missing required artifact %s: %v", rel, err),
			}
		}
	}
	return StageReport{
		StageID:  "W9-01",
		DayRef:   "Days 57–61",
		Title:    "React 19 + TS + Tailwind + ECharts + SHAP Source Presence",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("Verified %d core TypeScript/React/ECharts UI source modules under %s", len(required), filepath.Join(root, "frontend")),
	}
}

// dialWS opens a real raw TCP socket to the test Gateway HTTP server and performs a
// zero-dependency RFC 6455 HTTP/1.1 Upgrade handshake, proving Sec-WebSocket-Accept parity.
func dialWS(serverURL string) (net.Conn, *bufio.Reader, error) {
	u, err := url.Parse(serverURL)
	if err != nil {
		return nil, nil, err
	}
	conn, err := net.DialTimeout("tcp", u.Host, 2*time.Second)
	if err != nil {
		return nil, nil, err
	}
	// RFC 6455 §4.1 requires a fresh 16-byte cryptographic nonce base64-encoded per dial:
	var rawKey [16]byte
	_, _ = rand.Read(rawKey[:])
	secKey := base64.StdEncoding.EncodeToString(rawKey[:])

	// Construct explicit RFC 6455 HTTP/1.1 Upgrade headers (version 13):
	req := "GET /ws HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + secKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	// Read raw HTTP response header and verify 101 Switching Protocols + SHA-1 accept signature:
	rdr := bufio.NewReader(conn)
	resp, err := http.ReadResponse(rdr, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols || resp.Header.Get("Sec-WebSocket-Accept") != ws.ComputeAcceptKey(secKey) {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("unexpected RFC 6455 handshake status %d", resp.StatusCode)
	}
	return conn, rdr, nil
}

// runStageLiveRFC6455HandshakeAndPing executes Stage W9-02 (Day 59): upgrades a real WebSocket
// connection, reads unsolicited `ws.hello`, sends masked `client.ping`, and verifies `server.pong` RTT echo.
func runStageLiveRFC6455HandshakeAndPing() StageReport {
	t0 := time.Now()
	hub := ws.NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	conn, rdr, err := dialWS(srv.URL)
	if err != nil {
		return StageReport{StageID: "W9-02", DayRef: "Day 59", Title: "RFC 6455 Handshake, Hello & Ping RTT", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	defer conn.Close()

	// 1. Read unsolicited `ws.hello` greeting pushed on HTTP 101 switch:
	helloFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		return StageReport{StageID: "W9-02", DayRef: "Day 59", Title: "RFC 6455 Handshake, Hello & Ping RTT", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	var hello ws.ControlMessage
	if err := json.Unmarshal(helloFrame.Payload, &hello); err != nil || hello.Kind != "ws.hello" {
		return StageReport{StageID: "W9-02", DayRef: "Day 59", Title: "RFC 6455 Handshake, Hello & Ping RTT", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("expected ws.hello, got %+v", hello)}
	}

	// 2. Dispatch masked client->server `client.ping` control frame cleanly:
	sentMs := time.Now().UnixMilli()
	pingJSON, _ := json.Marshal(ws.ClientCommand{Action: "client.ping", ClientSentAt: sentMs})
	masked := ws.EncodeMaskedClientFrame(ws.OpcodeText, pingJSON, [4]byte{0x12, 0x34, 0x56, 0x78})
	if _, err := conn.Write(masked); err != nil {
		return StageReport{StageID: "W9-02", DayRef: "Day 59", Title: "RFC 6455 Handshake, Hello & Ping RTT", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}

	pongFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		return StageReport{StageID: "W9-02", DayRef: "Day 59", Title: "RFC 6455 Handshake, Hello & Ping RTT", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	var pong ws.ControlMessage
	if err := json.Unmarshal(pongFrame.Payload, &pong); err != nil || pong.Kind != "server.pong" || pong.EchoClientSentAt != sentMs {
		return StageReport{StageID: "W9-02", DayRef: "Day 59", Title: "RFC 6455 Handshake, Hello & Ping RTT", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("unexpected pong frame: %+v", pong)}
	}

	return StageReport{
		StageID:  "W9-02",
		DayRef:   "Day 59",
		Title:    "RFC 6455 Handshake, Hello & Ping RTT",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("HTTP 101 verified -> ws.hello (session=%s) -> server.pong echoed sentAt=%d cleanly", hello.SessionID[:8], sentMs),
	}
}

// runStageOpsMetricsQuantiles executes Stage W9-03 (Day 60): streams a 12-event telemetry burst
// through `ws.Hub` into `OpsMetricsTracker` and asserts Nearest-Rank monotonicity (`P50 <= P95 <= P99`) + 12ms SLA.
func runStageOpsMetricsQuantiles() StageReport {
	t0 := time.Now()
	hub := ws.NewHub()
	defer hub.Close()

	// Record 12 probe events across CLEARED/REVIEW/DECLINED and sub-12ms varied latencies:
	burst := ws.BuildProbeBurstEvents(12, "WEEK9_AUDIT")
	for _, ev := range burst {
		hub.BroadcastEvent(ev)
	}

	// Verify ring aggregation invariant matching Day 60 ECharts (`P50 <= P95 <= P99` & >= 99% <= 12.0 ms SLA):
	snap := hub.MetricsSnapshot()
	if snap.TotalEvents != 12 || snap.P50Ms <= 0 || snap.P50Ms > snap.P95Ms || snap.P95Ms > snap.P99Ms || snap.SLACompliancePct < 99.0 {
		return StageReport{
			StageID:  "W9-03",
			DayRef:   "Day 60",
			Title:    "OpsMetricsTracker Quantiles (P50<=P95<=P99) & 12ms SLA",
			Passed:   false,
			Duration: time.Since(t0).String(),
			Details:  fmt.Sprintf("Unexpected quantiles: %+v", snap),
		}
	}

	return StageReport{
		StageID:  "W9-03",
		DayRef:   "Day 60",
		Title:    "OpsMetricsTracker Quantiles (P50<=P95<=P99) & 12ms SLA",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("12 burst events aggregated: P50=%.2fms <= P95=%.2fms <= P99=%.2fms (SLA %.1f%% <= %.1fms)", snap.P50Ms, snap.P95Ms, snap.P99Ms, snap.SLACompliancePct, snap.SLABudgetMs),
	}
}

// runStageFlaggedTriageSHAPAndVerdict executes Stage W9-04 (Day 61): hooks `QueueStore` onto
// `ws.Hub.SetOnFlaggedEvent`, proves wait-free `CLEARED` bypass, validates `|phi_j|` ordering + exact
// Shapley additivity (`phi_0 + sum(phi_j) == z`), saves `CONFIRMED_FRAUD`, and asserts sticky verdict immunity.
func runStageFlaggedTriageSHAPAndVerdict(ctx context.Context) StageReport {
	t0 := time.Now()
	hub := ws.NewHub()
	defer hub.Close()

	store := triage.NewQueueStore(50, "")
	// Wire Day 61 synchronous flagged-only hook cleanly into ws.Hub:
	hub.SetOnFlaggedEvent(func(evt ws.LiveTelemetryEvent) {
		var score float64
		if evt.FraudRiskScore != nil {
			score = *evt.FraudRiskScore
		}
		store.RecordFlagged(triage.FlaggedCase{
			TransactionID:       evt.TransactionID,
			MerchantID:          evt.MerchantID,
			PayerID:             evt.PayerID,
			PayeeID:             evt.PayeeID,
			AmountCents:         evt.AmountCents,
			Currency:            evt.Currency,
			RiskScore:           score,
			Decision:            evt.FraudDecision,
			FraudSource:         evt.FraudSource,
			BreakerState:        evt.BreakerState,
			InferenceMs:         evt.InferenceMs,
			GatewayMs:           evt.GatewayMs,
			ShapBaseValue:       evt.ShapBaseValue,
			ShapBaselineRiskPct: evt.ShapBaselineRiskPct,
			ExplanationFactors:  evt.ExplanationFactors,
			ExplanationSummary:  evt.ExplanationSummary,
			IsProbe:             evt.IsProbe,
			CreatedAt:           evt.Timestamp,
		})
	})

	// 1. Emit 1 CLEARED event (must stay OUT of QueueStore) + 1 REVIEW SHAP event:
	clearedEvt := ws.BuildProbeEvent("cleared", "WEEK9_AUDIT")
	reviewEvt := ws.BuildProbeEvent("review", "WEEK9_AUDIT")
	hub.BroadcastEvent(clearedEvt)
	hub.BroadcastEvent(reviewEvt)

	list := store.List("PENDING", "ALL")
	if list.TotalCases != 1 || list.ReviewBandCount != 1 || list.Cases[0].TransactionID != reviewEvt.TransactionID {
		return StageReport{StageID: "W9-04", DayRef: "Day 61", Title: "Flagged Queue, |SHAP| Order & Verdict Persistence", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("Unexpected queue capture: %+v", list)}
	}

	c, err := store.Get(ctx, reviewEvt.TransactionID)
	if err != nil || len(c.ExplanationFactors) < 4 {
		return StageReport{StageID: "W9-04", DayRef: "Day 61", Title: "Flagged Queue, |SHAP| Order & Verdict Persistence", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("Missing SHAP drivers: %v", err)}
	}
	// Verify |ShapLogOdds| descending rank AND phi_0 + sum(phi_j) Local Accuracy additivity:
	sumPhi := 0.0
	for idx, f := range c.ExplanationFactors {
		sumPhi += f.ShapLogOdds
		if idx > 0 && math.Abs(f.ShapLogOdds) > math.Abs(c.ExplanationFactors[idx-1].ShapLogOdds)+1e-9 {
			return StageReport{StageID: "W9-04", DayRef: "Day 61", Title: "Flagged Queue, |SHAP| Order & Verdict Persistence", Passed: false, Duration: time.Since(t0).String(), Details: "SHAP factors out of |phi_j| descending rank"}
		}
	}
	if math.Abs((c.ShapBaseValue+sumPhi)-c.ShapTotalLogOdds) > 1e-5 {
		return StageReport{StageID: "W9-04", DayRef: "Day 61", Title: "Flagged Queue, |SHAP| Order & Verdict Persistence", Passed: false, Duration: time.Since(t0).String(), Details: "Shapley Local Accuracy conservation failed"}
	}

	// 2. Persist CONFIRMED_FRAUD verdict cleanly and ensure stale WS replay preserves it:
	saved, err := store.SubmitVerdict(ctx, nil, c.TransactionID, triage.VerdictRequest{
		Verdict:   "CONFIRMED_FRAUD",
		AnalystID: "week9audit-verifier",
		Notes:     "Verified end-to-end Week 9 SHAP triage replay invariant.",
	})
	if err != nil || saved.Status != triage.StatusConfirmedFraud {
		return StageReport{StageID: "W9-04", DayRef: "Day 61", Title: "Flagged Queue, |SHAP| Order & Verdict Persistence", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("SubmitVerdict failed: %v", err)}
	}
	hub.BroadcastEvent(reviewEvt) // Re-broadcast stale pending frame
	rechecked, _ := store.Get(ctx, c.TransactionID)
	if rechecked.Status != triage.StatusConfirmedFraud {
		return StageReport{StageID: "W9-04", DayRef: "Day 61", Title: "Flagged Queue, |SHAP| Order & Verdict Persistence", Passed: false, Duration: time.Since(t0).String(), Details: "Stale WS replay overwrote saved CONFIRMED_FRAUD status!"}
	}

	return StageReport{
		StageID:  "W9-04",
		DayRef:   "Day 61",
		Title:    "Flagged Queue, |SHAP| Order & Verdict Persistence",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("CLEARED bypassed; tx=%s captured with %d |phi_j| ranked drivers (z=%.3f) & sticky %s verdict preserved", c.TransactionID, len(c.ExplanationFactors), c.ShapTotalLogOdds, rechecked.Status),
	}
}

// runStageMultiClientBurstFanOut executes Stage W9-05 (Day 62 Do): opens 3 simultaneous
// WebSocket browser tabs, waits for initial greetings, broadcasts 30 mixed frames, and
// confirms 90/90 zero-drop real-time fan-out without refreshing or polling.
func runStageMultiClientBurstFanOut() StageReport {
	t0 := time.Now()
	hub := ws.NewHub()
	defer hub.Close()
	srv := httptest.NewServer(hub)
	defer srv.Close()

	// Connect 3 concurrent dashboard tabs receiving 30 live pushes (90 delivered frames total):
	const clientsCount = 3
	const eventCount = 30

	type rxClient struct {
		conn net.Conn
		rdr  *bufio.Reader
	}
	clients := make([]rxClient, 0, clientsCount)
	for i := 0; i < clientsCount; i++ {
		c, r, err := dialWS(srv.URL)
		if err != nil {
			for _, open := range clients {
				_ = open.conn.Close()
			}
			return StageReport{StageID: "W9-05", DayRef: "Day 62", Title: "Multi-Tab Live Zero-Refresh Fan-Out", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
		}
		// Consume initial ws.hello before counting tx frames (deterministic barrier so zero early broadcasts miss):
		if _, err := ws.ReadFrame(r, false); err != nil {
			_ = c.Close()
			return StageReport{StageID: "W9-05", DayRef: "Day 62", Title: "Multi-Tab Live Zero-Refresh Fan-Out", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
		}
		clients = append(clients, rxClient{conn: c, rdr: r})
	}
	defer func() {
		for _, cl := range clients {
			_ = cl.conn.Close()
		}
	}()

	// Launch one reader goroutine per simulated browser tab collecting its exact 30 frames:
	var wg sync.WaitGroup
	errs := make(chan error, clientsCount)
	for idx, cl := range clients {
		wg.Add(1)
		go func(id int, rx rxClient) {
			defer wg.Done()
			for j := 0; j < eventCount; j++ {
				fr, err := ws.ReadFrame(rx.rdr, false)
				if err != nil {
					errs <- fmt.Errorf("tab-%d frame %d read err: %w", id, j, err)
					return
				}
				var ev ws.LiveTelemetryEvent
				if err := json.Unmarshal(fr.Payload, &ev); err != nil || ev.Kind != "tx.event" {
					errs <- fmt.Errorf("tab-%d invalid frame payload", id)
					return
				}
			}
		}(idx, cl)
	}

	// Emit 30 mixed CLEARED + REVIEW transactions synchronously into ws.Hub:
	for j := 0; j < eventCount; j++ {
		scenario := "cleared"
		if j%5 == 0 {
			scenario = "review"
		}
		hub.BroadcastEvent(ws.BuildProbeEvent(scenario, "WEEK9_FANOUT"))
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return StageReport{StageID: "W9-05", DayRef: "Day 62", Title: "Multi-Tab Live Zero-Refresh Fan-Out", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
		}
	}

	return StageReport{
		StageID:  "W9-05",
		DayRef:   "Day 62",
		Title:    "Multi-Tab Live Zero-Refresh Fan-Out",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("%d/%d WebSocket telemetry frames delivered cleanly across %d concurrent tabs (0 drops)", clientsCount*eventCount, clientsCount*eventCount, clientsCount),
	}
}

// runStageADR0019SignOffArtifact executes Stage W9-06: ensures permanent Week 9 Architecture Decision Record
// (`docs/adr/0019-week9-frontend-core-architecture-and-review-signoff.md`) exists with non-stub documentation.
func runStageADR0019SignOffArtifact() StageReport {
	t0 := time.Now()
	root := resolveRepoRoot()
	adrPath := filepath.Join(root, "docs", "adr", "0019-week9-frontend-core-architecture-and-review-signoff.md")
	info, err := os.Stat(adrPath)
	if err != nil || info.Size() < 1500 {
		return StageReport{StageID: "W9-06", DayRef: "Day 62", Title: "ADR-0019 Architectural Review Spec", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("Missing/short ADR-0019: err=%v", err)}
	}
	return StageReport{
		StageID:  "W9-06",
		DayRef:   "Day 62",
		Title:    "ADR-0019 Architectural Review Spec",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("Verified ADR-0019 documented cleanly (%d bytes)", info.Size()),
	}
}

// printTerminalReport renders a human-readable ANSI certificate summarizing all 6 Week 9 gates.
func printTerminalReport(r Week9AuditReport) {
	fmt.Println(ansiBold + ansiCyan + "================================================================================" + ansiReset)
	fmt.Println(ansiBold + ansiCyan + " NOVARIS DAY 62 • WEEK 9 FRONTEND CORE REVIEW & ZERO-REFRESH AUDIT" + ansiReset)
	fmt.Println(ansiBold + ansiCyan + "================================================================================" + ansiReset)
	for _, st := range r.Stages {
		badge := ansiGreen + "PASS" + ansiReset
		if !st.Passed {
			badge = ansiRed + "FAIL" + ansiReset
		}
		fmt.Printf("[%s] %-7s (%-10s) %-46s %s\n       -> %s\n", badge, st.StageID, st.DayRef, st.Title, st.Duration, st.Details)
	}
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Printf("Passed: %d/%d | Status: %s | Certificate: %s%s%s\n", r.PassedStages, r.TotalStages, r.Status, ansiGreen, r.OutcomeCertificate, ansiReset)
	fmt.Println(ansiBold + ansiCyan + "================================================================================" + ansiReset)
}
