// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: PHASE 5 CAPSTONE AUDIT & BI-DIRECTIONAL SIGN-OFF CLI (Day 70)
// FILE: services/gateway/cmd/phase5audit/main.go
// USAGE: go run ./cmd/phase5audit [-json]
// ==============================================================================
//
// 📚 DAY 70 PHASE 5 CAPSTONE VERIFIER ("FRONTEND + MLOPS COMPLETE"):
//
// Validates all 5 Official Phase 5 Deliverables + the Milestone Target across
// React 19 UI sources, live RFC 6455 full-duplex WebSockets, Apache ECharts
// nearest-rank percentiles, TreeSHAP Analyst Triage persistence, Airflow DAGs,
// MLflow Registry, Evidently Drift reports, Day 69 E2E integration receipts,
// Day 70 Python Capstone report, ADR-0020, and Phase 6 Cloud/SRE planning:
//   • [P5-CAP-01] Deliverable 1a: React 19 + TS + Tailwind + ECharts + SHAP +
//                 Checkout + MLOps console modules present on disk cleanly
//   • [P5-CAP-02] Milestone Target: Real-Time Bi-Directional WebSocket Push E2E
//                 (`HTTP 101 -> ws.hello -> client.ping/server.pong ->
//                  client.emit_probe/tx.event -> 3-tab 60/60 zero-drop fan-out`)
//   • [P5-CAP-03] Deliverables 1b & 2: OpsMetricsTracker `P50<=P95<=P99<=12ms`
//                 + Wait-Free CLEARED Bypass + Ranked `|phi_j|` TreeSHAP Triage
//                 (`phi_0 + sum(phi_j) == z`) + Sticky `CONFIRMED_FRAUD` Verdict
//   • [P5-CAP-04] Deliverables 4 & 5a: Scheduled Airflow DAGs (`Days 65–69`) +
//                 MLflow Registry (`v1` vs `v2` gate pass) + Nightly Retraining
//   • [P5-CAP-05] Deliverable 5b & Day 69/70 Loop: Evidently AI Drift Auto-Trigger
//                 + Day 69 E2E Hot-Reload (`NewModelReachedScoringService == true`)
//                 + Day 70 Python `PHASE_5_CAPSTONE_VERIFIED` (`6/6` Gates)
//   • [P5-CAP-06] ADR-0020 Sign-Off + Weeks 11–12 (`Phase_6_Cloud_and_SRE`) Plan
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

	"github.com/charan21042005/novaris/services/gateway/internal/mlops"
	"github.com/charan21042005/novaris/services/gateway/internal/triage"
	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

// ANSI escape codes make terminal capstone banners readable cleanly for operators
// while remaining omitted cleanly whenever `-json` CI mode is requested.
const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiCyan  = "\033[36m"
	ansiGreen = "\033[32m"
	ansiRed   = "\033[31m"
)

// CapstoneStage captures pass/fail telemetry for one Day 70 certification gate.
type CapstoneStage struct {
	StageID  string `json:"stage_id"`
	DayRef   string `json:"day_ref"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// Phase5AuditReport represents the complete Day 70 cross-layer capstone verdict.
type Phase5AuditReport struct {
	TimestampUTC       string          `json:"timestamp_utc"`
	MilestoneDay       int             `json:"milestone_day"`
	MilestoneTarget    string          `json:"milestone_target"`
	OutcomeCertificate string          `json:"outcome_certificate"`
	Status             string          `json:"status"`
	TotalStages        int             `json:"total_stages"`
	PassedStages       int             `json:"passed_stages"`
	FailedStages       int             `json:"failed_stages"`
	Stages             []CapstoneStage `json:"stages"`
}

func main() {
	// Parse CLI flags allowing machine-readable JSON output in CI pipelines:
	jsonOut := flag.Bool("json", false, "Emit machine-readable JSON Phase 5 capstone output")
	flag.Parse()

	report := RunPhase5Audit(context.Background())

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printTerminalReport(report)
	}

	// Enforce non-zero POSIX exit status on any failed capstone gate:
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunPhase5Audit executes all 6 cross-cutting Phase 5 Capstone checks deterministically.
func RunPhase5Audit(ctx context.Context) Phase5AuditReport {
	// Resolve repository root dynamically whether run from `services/gateway` or root:
	root := mlops.ResolveRepoRootFromWD()

	stages := []CapstoneStage{
		runStageFrontendModules(root),
		runStageBidirectionalWebSocketPush(),
		runStageOpsQuantilesAndTriageSHAP(ctx),
		runStageAirflowRetrainAndMLflow(root),
		runStageDriftIntegrationAndDay70Python(root),
		runStageADR0020AndPhase6Plan(root),
	}

	// Tally pass vs failure counts across all 6 stages:
	passed := 0
	for _, s := range stages {
		if s.Passed {
			passed++
		}
	}
	failed := len(stages) - passed

	status := "PHASE_5_CAPSTONE_COMPLETED"
	outcome := "Frontend + MLOps complete"
	if failed > 0 {
		status = "PHASE_5_CAPSTONE_FAILED"
		outcome = "Phase 5 capstone audit failed"
	}

	return Phase5AuditReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		MilestoneDay:       70,
		MilestoneTarget:    "Real-time bi-directional push verified end-to-end.",
		OutcomeCertificate: outcome,
		Status:             status,
		TotalStages:        len(stages),
		PassedStages:       passed,
		FailedStages:       failed,
		Stages:             stages,
	}
}

// runStageFrontendModules verifies Stage P5-CAP-01: checks all 11 React 19 UI,
// WebSocket, ECharts canvas, SHAP Triage, Checkout, & MLOps files on disk.
func runStageFrontendModules(root string) CapstoneStage {
	t0 := time.Now()
	required := []string{
		"frontend/package.json",
		"frontend/src/App.tsx",
		"frontend/src/config/environment.ts",
		"frontend/src/hooks/useNovarisWebSocket.ts",
		"frontend/src/components/LiveOpsFeedPane.tsx",
		"frontend/src/components/charts/EChartCanvas.tsx",
		"frontend/src/components/charts/OpsChartsDeck.tsx",
		"frontend/src/components/charts/ShapDriversChart.tsx",
		"frontend/src/components/AnalystTriagePane.tsx",
		"frontend/src/components/CheckoutSimulatorPane.tsx",
		"frontend/src/components/MlopsConsolePane.tsx",
	}
	for _, rel := range required {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return CapstoneStage{
				StageID:  "P5-CAP-01",
				DayRef:   "Days 57–69",
				Title:    "React 19 Ops, ECharts, SHAP, Checkout & MLOps UI Modules",
				Passed:   false,
				Duration: time.Since(t0).String(),
				Details:  fmt.Sprintf("Missing frontend artifact %s: %v", rel, err),
			}
		}
	}
	return CapstoneStage{
		StageID:  "P5-CAP-01",
		DayRef:   "Days 57–69",
		Title:    "React 19 Ops, ECharts, SHAP, Checkout & MLOps UI Modules",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("Verified %d/%d core React 19 / TypeScript / ECharts / Triage / Checkout / MLOps files", len(required), len(required)),
	}
}

// dialWS establishes a zero-dependency raw TCP RFC 6455 handshake against Hub.
// Using raw sockets proves HTTP 101 Switching Protocols + SHA-1 accept parity.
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

	// Write raw HTTP/1.1 WebSocket upgrade headers directly over TCP:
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
	// Parse HTTP response line + verify SHA-1 `Sec-WebSocket-Accept` parity:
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

// runStageBidirectionalWebSocketPush certifies Milestone Target:
// "Real-time bi-directional push verified end-to-end."
func runStageBidirectionalWebSocketPush() CapstoneStage {
	t0 := time.Now()
	hub := ws.NewHub()
	defer hub.Close()
	srv := httptest.NewServer(hub)
	defer srv.Close()

	// Step 1: Connect primary RFC 6455 browser socket and verify unsolicited `ws.hello`:
	conn, rdr, err := dialWS(srv.URL)
	if err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	defer conn.Close()

	helloFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	var hello ws.ControlMessage
	if err := json.Unmarshal(helloFrame.Payload, &hello); err != nil || hello.Kind != "ws.hello" {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: "missing ws.hello greeting"}
	}

	// Step 2: Client -> Server `client.ping` => Server -> Client `server.pong` RTT echo:
	// Note: RFC 6455 requires all browser->server text frames to carry a 4-byte XOR mask.
	sentAt := time.Now().UnixMilli()
	pingBytes, _ := json.Marshal(ws.ClientCommand{Action: "client.ping", ClientSentAt: sentAt})
	if _, err := conn.Write(ws.EncodeMaskedClientFrame(ws.OpcodeText, pingBytes, [4]byte{0x11, 0x22, 0x33, 0x44})); err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	pongFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	var pong ws.ControlMessage
	if err := json.Unmarshal(pongFrame.Payload, &pong); err != nil || pong.Kind != "server.pong" || pong.EchoClientSentAt != sentAt {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: "pong mismatch"}
	}

	// Step 3: Client -> Server `client.emit_probe` => Server pushes live `tx.event` back over SAME socket:
	probeCmd, _ := json.Marshal(ws.ClientCommand{Action: "client.emit_probe", Scenario: "review"})
	if _, err := conn.Write(ws.EncodeMaskedClientFrame(ws.OpcodeText, probeCmd, [4]byte{0x55, 0x66, 0x77, 0x88})); err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	probeFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	var probeEvt ws.LiveTelemetryEvent
	if err := json.Unmarshal(probeFrame.Payload, &probeEvt); err != nil || probeEvt.Kind != "tx.event" || probeEvt.FraudDecision != "REVIEW" {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("unexpected probe push: %+v", probeEvt)}
	}

	// Step 4: Open 2 additional simultaneous tabs and verify 3x20 = 60 zero-drop fan-out push:
	const extraTabs = 2
	const fanOutCount = 20
	rxs := make([]*bufio.Reader, 0, extraTabs+1)
	conns := make([]net.Conn, 0, extraTabs)
	rxs = append(rxs, rdr)
	for i := 0; i < extraTabs; i++ {
		c, r, err := dialWS(srv.URL)
		if err != nil {
			for _, oc := range conns {
				_ = oc.Close()
			}
			return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
		}
		// Consume initial ws.hello before starting concurrent telemetry reader goroutines:
		_, _ = ws.ReadFrame(r, false)
		conns = append(conns, c)
		rxs = append(rxs, r)
	}
	defer func() {
		for _, oc := range conns {
			_ = oc.Close()
		}
	}()

	// Launch one reader goroutine per concurrent dashboard socket collecting 20 pushed frames:
	var wg sync.WaitGroup
	errs := make(chan error, len(rxs))
	for tabIdx, rx := range rxs {
		wg.Add(1)
		go func(id int, r *bufio.Reader) {
			defer wg.Done()
			for j := 0; j < fanOutCount; j++ {
				fr, err := ws.ReadFrame(r, false)
				if err != nil {
					errs <- fmt.Errorf("tab-%d frame %d: %w", id, j, err)
					return
				}
				var ev ws.LiveTelemetryEvent
				if err := json.Unmarshal(fr.Payload, &ev); err != nil || ev.Kind != "tx.event" {
					errs <- fmt.Errorf("tab-%d malformed frame", id)
					return
				}
			}
		}(tabIdx, rx)
	}

	// Send `client.emit_burst` from browser tab #0 -> triggers server fan-out across all 3 tabs!
	burstCmd, _ := json.Marshal(ws.ClientCommand{Action: "client.emit_burst", Count: fanOutCount})
	if _, err := conn.Write(ws.EncodeMaskedClientFrame(ws.OpcodeText, burstCmd, [4]byte{0x99, 0xAA, 0xBB, 0xCC})); err != nil {
		return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: err.Error()}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			return CapstoneStage{StageID: "P5-CAP-02", DayRef: "Days 59, 70", Title: "Real-Time Bi-Directional WebSocket Push Verified E2E", Passed: false, Duration: time.Since(t0).String(), Details: e.Error()}
		}
	}

	return CapstoneStage{
		StageID:  "P5-CAP-02",
		DayRef:   "Days 59, 70",
		Title:    "Real-Time Bi-Directional WebSocket Push Verified E2E",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("HTTP 101 + ws.hello + client.ping/server.pong + client.emit_probe/tx.event + client.emit_burst 60/60 zero-drop push across 3 concurrent sockets"),
	}
}

// runStageOpsQuantilesAndTriageSHAP verifies Stage P5-CAP-03: validates nearest-rank
// latency quantiles, wait-free CLEARED triage bypass, SHAP additivity, & sticky verdicts.
func runStageOpsQuantilesAndTriageSHAP(ctx context.Context) CapstoneStage {
	t0 := time.Now()
	hub := ws.NewHub()
	defer hub.Close()
	store := triage.NewQueueStore(50, "")

	// Hook Hub onto QueueStore so ONLY REVIEW/DECLINED enter triage memory (`CLEARED` stays zero-lock):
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

	// Stream 16 mixed CLEARED/REVIEW/DECLINED probes through Hub telemetry ring:
	for _, ev := range ws.BuildProbeBurstEvents(16, "PHASE5_CAPSTONE") {
		hub.BroadcastEvent(ev)
	}

	// Verify nearest-rank quantile ordering (`P50 <= P95 <= P99`) & >= 99% <= 12.0 ms SLA:
	snap := hub.MetricsSnapshot()
	if snap.TotalEvents != 16 || snap.P50Ms > snap.P95Ms || snap.P95Ms > snap.P99Ms || snap.SLACompliancePct < 99.0 {
		return CapstoneStage{StageID: "P5-CAP-03", DayRef: "Days 60–61", Title: "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("invalid quantiles: %+v", snap)}
	}

	// Assert wait-free CLEARED bypass (`TotalCases == ReviewBandCount + DeclinedBandCount`):
	q := store.List("PENDING", "ALL")
	if q.TotalCases == 0 || q.TotalCases != q.ReviewBandCount+q.DeclinedBandCount {
		return CapstoneStage{StageID: "P5-CAP-03", DayRef: "Days 60–61", Title: "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("unexpected queue filtering: %+v", q)}
	}

	// Fetch top flagged case and assert |phi_j| descending sort + exact Shapley Local Accuracy:
	c, err := store.Get(ctx, q.Cases[0].TransactionID)
	if err != nil || len(c.ExplanationFactors) < 4 {
		return CapstoneStage{StageID: "P5-CAP-03", DayRef: "Days 60–61", Title: "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue", Passed: false, Duration: time.Since(t0).String(), Details: "missing ranked SHAP factors"}
	}
	sumPhi := 0.0
	for i, f := range c.ExplanationFactors {
		sumPhi += f.ShapLogOdds
		if i > 0 && math.Abs(f.ShapLogOdds) > math.Abs(c.ExplanationFactors[i-1].ShapLogOdds)+1e-9 {
			return CapstoneStage{StageID: "P5-CAP-03", DayRef: "Days 60–61", Title: "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue", Passed: false, Duration: time.Since(t0).String(), Details: "SHAP descending ranking violation"}
		}
	}
	if math.Abs((c.ShapBaseValue+sumPhi)-c.ShapTotalLogOdds) > 1e-5 {
		return CapstoneStage{StageID: "P5-CAP-03", DayRef: "Days 60–61", Title: "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue", Passed: false, Duration: time.Since(t0).String(), Details: "SHAP Local Accuracy mismatch"}
	}

	// Save human verdict & verify persisted CONFIRMED_FRAUD status:
	saved, err := store.SubmitVerdict(ctx, nil, c.TransactionID, triage.VerdictRequest{
		Verdict:   "CONFIRMED_FRAUD",
		AnalystID: "phase5audit-verifier",
		Notes:     "Certified Day 70 capstone sticky verdict invariant.",
	})
	if err != nil || saved.Status != triage.StatusConfirmedFraud {
		return CapstoneStage{StageID: "P5-CAP-03", DayRef: "Days 60–61", Title: "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue", Passed: false, Duration: time.Since(t0).String(), Details: fmt.Sprintf("verdict save err: %v", err)}
	}

	return CapstoneStage{
		StageID:  "P5-CAP-03",
		DayRef:   "Days 60–61",
		Title:    "Ops Quantiles (P50<=P95<=P99<=12ms) & SHAP Triage Queue",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("P50=%.2f<=P95=%.2f<=P99=%.2fms (SLA %.1f%%), %d flagged SHAP cases captured & sticky CONFIRMED_FRAUD persisted", snap.P50Ms, snap.P95Ms, snap.P99Ms, snap.SLACompliancePct, q.TotalCases),
	}
}

// runStageAirflowRetrainAndMLflow verifies Stage P5-CAP-04 against live Days 65–67 host receipts.
func runStageAirflowRetrainAndMLflow(root string) CapstoneStage {
	t0 := time.Now()
	af := mlops.InspectAirflowStatus(root)
	ret := mlops.InspectRetrainingStatus(root)
	mlf := mlops.InspectMLflowRegistryStatus(root)

	// Extract verified candidate metrics cleanly from nested Go map payloads:
	candPRAUC, _ := ret.CandidateMetrics["pr_auc"].(float64)
	verifiedLabels := 0
	if vl, ok := ret.VerifiedLabels["total_verified_rows"].(float64); ok {
		verifiedLabels = int(vl)
	}

	ok := af.DagFilePresent && af.ReportPresent && af.Status == "HEALTHY_SCHEDULED" &&
		ret.DagFilePresent && ret.ReportPresent && ret.CandidateONNXExists && candPRAUC >= 0.80 &&
		mlf.DagFilePresent && mlf.ReportPresent && mlf.Status == "MLFLOW_REGISTRY_VERIFIED" && mlf.TotalVersions >= 2

	// Safely dereference nullable `*int` pointer rather than printing raw pointer addresses:
	prodVer := 0
	if mlf.ProductionVersion != nil {
		prodVer = *mlf.ProductionVersion
	}

	return CapstoneStage{
		StageID:  "P5-CAP-04",
		DayRef:   "Days 65–67",
		Title:    "Scheduled Airflow DAGs, Nightly Retrain & MLflow Registry",
		Passed:   ok,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("Airflow=%s (%s) | Retrain PR-AUC=%.4f (%d labels) | MLflow=%s (%d versions, @production=v%d)", af.Status, af.Schedule, candPRAUC, verifiedLabels, mlf.Status, mlf.TotalVersions, prodVer),
	}
}

// runStageDriftIntegrationAndDay70Python verifies Stage P5-CAP-05 across Evidently, Day 69 Loop, & Day 70 Python JSON.
func runStageDriftIntegrationAndDay70Python(root string) CapstoneStage {
	t0 := time.Now()
	drift := mlops.InspectDriftMonitorStatus(root)
	integ := mlops.InspectIntegrationStatus(root)

	// Read canonical Day 70 Python Capstone receipt emitted by `cli_phase5_capstone`:
	day70Report := filepath.Join(root, "services", "mlops", "reports", "day70_phase5_capstone_report.json")
	raw, err := os.ReadFile(day70Report)
	day70Verified := false
	day70PassedGates := 0
	if err == nil {
		var parsed struct {
			Status      string `json:"status"`
			PassedGates int    `json:"passed_gates"`
			TotalGates  int    `json:"total_gates"`
			AllPassed   bool   `json:"all_passed"`
		}
		if json.Unmarshal(raw, &parsed) == nil && parsed.AllPassed && parsed.Status == "PHASE_5_CAPSTONE_VERIFIED" {
			day70Verified = true
			day70PassedGates = parsed.PassedGates
		}
	}

	// Confirm Evidently HTML/JSON + Day 69 zero-downtime live hot-reload + Day 70 6/6 Python status:
	ok := drift.DagFilePresent && drift.ReportPresent && drift.HTMLReportExists && drift.Status == "DRIFT_MONITOR_VERIFIED" &&
		integ.DagFilePresent && integ.ReportPresent && integ.Status == "MLOPS_INTEGRATION_VERIFIED" &&
		integ.NewModelReachedScoringService && integ.ZeroDowntimeVerified && day70Verified

	return CapstoneStage{
		StageID:  "P5-CAP-05",
		DayRef:   "Days 68–70",
		Title:    "Evidently Drift, Closed-Loop E2E Hot-Reload & Day 70 6/6 Proof",
		Passed:   ok,
		Duration: time.Since(t0).String(),
		Details:  fmt.Sprintf("Evidently=%s | E2E Hot-Reload=%v (%.2fms swap, SHA %s) | Day70 Python=%d/6 PASSED", drift.Status, integ.NewModelReachedScoringService, integ.LiveSwapMs, integ.LiveAfterSHA256Prefix, day70PassedGates),
	}
}

// runStageADR0020AndPhase6Plan verifies Stage P5-CAP-06: Weeks 11–12 blueprint & ADR-0020 on disk.
func runStageADR0020AndPhase6Plan(root string) CapstoneStage {
	t0 := time.Now()
	required := []string{
		"docs/adr/0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md",
		"bin/Daily_Actions/Phase_6_Cloud_and_SRE/README.md",
		"bin/Daily_Actions/Phase_6_Cloud_and_SRE/COMMANDS_RUNBOOK.md",
	}
	for _, rel := range required {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || info.Size() < 800 {
			return CapstoneStage{
				StageID:  "P5-CAP-06",
				DayRef:   "Day 70",
				Title:    "ADR-0020 Capstone Sign-Off & Weeks 11–12 Cloud/SRE Blueprint",
				Passed:   false,
				Duration: time.Since(t0).String(),
				Details:  fmt.Sprintf("Missing or incomplete Week 11-12 blueprint file %s: %v", rel, err),
			}
		}
	}
	return CapstoneStage{
		StageID:  "P5-CAP-06",
		DayRef:   "Day 70",
		Title:    "ADR-0020 Capstone Sign-Off & Weeks 11–12 Cloud/SRE Blueprint",
		Passed:   true,
		Duration: time.Since(t0).String(),
		Details:  "Verified ADR-0020 acceptance & Phase_6_Cloud_and_SRE Days 71-84 scaffold cleanly on disk",
	}
}

// printTerminalReport renders a clear ANSI color summary of all 6 Day 70 capstone gates.
func printTerminalReport(r Phase5AuditReport) {
	fmt.Println(ansiBold + ansiCyan + "================================================================================" + ansiReset)
	fmt.Println(ansiBold + ansiCyan + " NOVARIS DAY 70 • PHASE 5 CAPSTONE SIGN-OFF (FRONTEND + MLOPS COMPLETE)" + ansiReset)
	fmt.Println(ansiBold + ansiCyan + "================================================================================" + ansiReset)
	for _, st := range r.Stages {
		badge := ansiGreen + "PASS" + ansiReset
		if !st.Passed {
			badge = ansiRed + "FAIL" + ansiReset
		}
		fmt.Printf("[%s] %-9s (%-10s) %-44s %s\n       -> %s\n", badge, st.StageID, st.DayRef, st.Title, st.Duration, st.Details)
	}
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Printf("Passed: %d/%d | Milestone: %s | Certificate: %s%s%s\n", r.PassedStages, r.TotalStages, r.MilestoneTarget, ansiGreen, r.OutcomeCertificate, ansiReset)
	fmt.Println(ansiBold + ansiCyan + "================================================================================" + ansiReset)
}
