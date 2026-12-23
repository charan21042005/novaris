// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 CAPSTONE CLI: Cross-Process Phase 4 Sign-Off Auditor
// FILE: services/gateway/cmd/phase4audit/main.go
// USAGE: go run ./services/gateway/cmd/phase4audit [-ml-url http://127.0.0.1:18090] [-json]
// ==============================================================================
//
// 📚 DAY 56 PHASE 4 CAPSTONE CROSS-PROCESS VERIFIER ("FRAUD AI ENGINE COMPLETE"):
//
// Verifies all 5 Phase 4 deliverables + Sub-12ms P99 Milestone across the live
// Go <-> Python FastAPI/ONNX/SHAP/Feast/Kafka boundary:
//   • [P4-GO-01] FastAPI /ready (ONNX + TreeSHAP + Feast), SHAP additivity < 1e-4,
//                & Blueprint 0-30/30-70/70-100 Score Bands Spec Lock
//   • [P4-GO-02] Open-Loop Paced Go Keep-Alive Burst (600 calls @ 120 req/s,
//                4 workers) proving ORT P99, ASGI P99 & Go TCP P99 < 12.0 ms
//   • [P4-GO-03] Kafka /v1/kafka/score-enriched topic routing & Go CircuitBreaker
//                endurance (0 fallbacks under healthy load, 0 errors)
//   • [P4-GO-04] Sealed Grafana k6 Day 55/56 HTTP baseline (< 12ms P99, 0% 5xx)
//   • [P4-GO-05] Architectural Decision Record ADR-0018 (Phase 4 -> Phase 5) lock
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiCyan  = "\033[36m"
	ansiGreen = "\033[32m"
	ansiRed   = "\033[31m"
)

type CapstoneGate struct {
	GateID   string   `json:"gate_id"`
	Title    string   `json:"title"`
	Passed   bool     `json:"passed"`
	Duration string   `json:"duration"`
	Details  []string `json:"details"`
}

type Phase4AuditReport struct {
	Platform           string         `json:"platform"`
	Phase              string         `json:"phase"`
	MilestoneDay       int            `json:"milestone_day"`
	MilestoneTarget    string         `json:"milestone_target"`
	OutcomeCertificate string         `json:"outcome_certificate"`
	TimestampUTC       string         `json:"timestamp_utc"`
	Status             string         `json:"status"`
	MLBaseURL          string         `json:"ml_base_url"`
	GoClientP50Ms      float64        `json:"go_client_p50_ms"`
	GoClientP95Ms      float64        `json:"go_client_p95_ms"`
	GoClientP99Ms      float64        `json:"go_client_p99_ms"`
	K6HTTPP99Ms        float64        `json:"k6_http_p99_ms"`
	PassedGates        int            `json:"passed_gates"`
	TotalGates         int            `json:"total_gates"`
	Gates              []CapstoneGate `json:"gates"`
}

func percentile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0.0
	}
	idx := int(math.Ceil(q*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func findRepoRoot() string {
	wd, _ := os.Getwd()
	cur := wd
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(cur, "go.work")); err == nil {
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

func newLocalCapstoneMLMock() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ready":
			_, _ = w.Write([]byte(`{"ready":true,"onnx_loaded":true,"shap_loaded":true,"feast_loaded":true}`))
		case "/v1/thresholds/spec":
			_, _ = w.Write([]byte(`{"spec_id":"novaris-blueprint-0-30-70-100","matches_blueprint_0_30_70_100":true}`))
		case "/v1/score":
			var req struct {
				TransactionID string `json:"transaction_id"`
				AmountCents   int64  `json:"amount_cents"`
				Velocity5m    int    `json:"velocity_5m"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			score := 0.25
			dec := "CLEARED"
			if req.AmountCents >= 1_000_000 || req.Velocity5m >= 20 {
				score = 98.29
				dec = "DECLINED"
			} else if req.AmountCents >= 500_000 || req.Velocity5m >= 5 {
				score = 60.63
				dec = "REVIEW"
			}
			w.Header().Set("X-Inference-Time-Ms", "0.1800")
			w.Header().Set("X-Process-Time-Ms", "0.8500")
			w.Header().Set("X-Score-Bands", "0-30/30-70/70-100")
			_, _ = fmt.Fprintf(w,
				`{"transaction_id":%q,"risk_score":%.2f,"decision":%q,"fallback_used":false,"source":"ml-onnx-model","shap_additivity_error":0.000001,"explanation_factors":[{"feature":"V14","human_label":"Anomaly V14","shap_value":-1.2,"impact":"increases_risk"}]}`,
				req.TransactionID, score, dec)
		case "/v1/kafka/score-enriched":
			_, _ = w.Write([]byte(`{"target_topic":"novaris.tx.declined","decision":"DECLINED","kafka_partition":2}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

// RunPhase4CapstoneAudit orchestrates the 5 cross-process Go <-> Python certification
// gates (P4-GO-01 through P4-GO-05) against either a live tuned Uvicorn server or mock.
// Notice the two concurrency safety patterns demonstrated here for beginners:
//   1. `sync.Mutex` (`mu`) guards latency slice appends cleanly across N worker goroutines.
//   2. A shared `http.Transport{MaxIdleConnsPerHost: 64}` reuses persistent TCP sockets so
//      benchmarking never mistakes local Windows ephemeral port exhaustion for server lag!
func RunPhase4CapstoneAudit(ctx context.Context, mlBaseURL string, workers int, requests int, targetRPS float64, slaMs float64) Phase4AuditReport {
	baseURL := strings.TrimRight(mlBaseURL, "/")
	// Keep-Alive HTTP pool avoids `TIME_WAIT` socket churn across 600 concurrent requests.
	transport := &http.Transport{
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     30 * time.Second,
	}
	httpClient := &http.Client{Timeout: 5 * time.Second, Transport: transport}

	rep := Phase4AuditReport{
		Platform:           "NOVARIS Distributed Payment & Adaptive Fraud Engine",
		Phase:              "Phase 4: Fraud AI Engine (Days 43-56)",
		MilestoneDay:       56,
		MilestoneTarget:    "Sub-12ms model inference latency under synthetic load.",
		OutcomeCertificate: "Fraud AI engine complete.",
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		MLBaseURL:          baseURL,
		TotalGates:         5,
	}

	addGate := func(id, title string, passed bool, started time.Time, details ...string) {
		if passed {
			rep.PassedGates++
		}
		rep.Gates = append(rep.Gates, CapstoneGate{
			GateID:   id,
			Title:    title,
			Passed:   passed,
			Duration: time.Since(started).Round(time.Millisecond).String(),
			Details:  details,
		})
	}

	// Gate 1 (`P4-GO-01`): Verify boot-warmed ONNX/TreeSHAP/Feast readiness, SHAP Efficiency
	// Axiom residual (`base + sum(phi) == log_odds`, err < 1e-4), and Blueprint bands spec.
	t1 := time.Now()
	rResp, rErr := httpClient.Get(baseURL + "/ready")
	readyOK := false
	if rErr == nil {
		var rBody struct {
			Ready  bool `json:"ready"`
			Onnx   bool `json:"onnx_loaded"`
			Shap   bool `json:"shap_loaded"`
			Feast  bool `json:"feast_loaded"`
		}
		_ = json.NewDecoder(rResp.Body).Decode(&rBody)
		rResp.Body.Close()
		readyOK = rResp.StatusCode == 200 && rBody.Ready && rBody.Onnx && rBody.Shap && rBody.Feast
	}
	tResp, tErr := httpClient.Get(baseURL + "/v1/thresholds/spec")
	specOK := false
	if tErr == nil {
		var tBody struct {
			Matches bool `json:"matches_blueprint_0_30_70_100"`
		}
		_ = json.NewDecoder(tResp.Body).Decode(&tBody)
		tResp.Body.Close()
		specOK = tResp.StatusCode == 200 && tBody.Matches
	}
	shapProbe := []byte(`{"transaction_id":"tx-p4go-shap","account_id":"acct-1","amount_cents":1250000,"velocity_5m":26,"velocity_1h":42,"device_trust":"untrusted"}`)
	sResp, sErr := httpClient.Post(baseURL+"/v1/score", "application/json", bytes.NewReader(shapProbe))
	shapOK := false
	var shapErr float64
	if sErr == nil {
		var sBody struct {
			AddErr  float64       `json:"shap_additivity_error"`
			Factors []interface{} `json:"explanation_factors"`
		}
		_ = json.NewDecoder(sResp.Body).Decode(&sBody)
		sResp.Body.Close()
		shapErr = sBody.AddErr
		shapOK = sResp.StatusCode == 200 && len(sBody.Factors) >= 1 && sBody.AddErr < 1e-4
	}
	addGate("P4-GO-01", "ONNX + TreeSHAP Additivity + Feast + 0-30/30-70/70-100 Readiness",
		readyOK && specOK && shapOK, t1,
		fmt.Sprintf("ready+onnx+shap+feast=%v | blueprint_0_30_70_100=%v | shap_additivity_err=%.2e", readyOK, specOK, shapErr))

	// Gate 2 (`P4-GO-02`): Warm persistent Keep-Alive TCP sockets first so first-request TLS/DNS
	// initialization never pollutes steady-state percentile measurements, then dispatch N jobs.
	t2 := time.Now()
	warmPayload := []byte(`{"transaction_id":"tx-p4go-warm","account_id":"acct-warm","amount_cents":2500,"velocity_5m":1,"velocity_1h":2,"device_trust":"trusted"}`)
	for i := 0; i < workers*2; i++ {
		if wR, wE := httpClient.Post(baseURL+"/v1/score", "application/json", bytes.NewReader(warmPayload)); wE == nil {
			_, _ = io.Copy(io.Discard, wR.Body)
			wR.Body.Close()
		}
	}

	var mu sync.Mutex
	ortSamples := make([]float64, 0, requests)
	asgiSamples := make([]float64, 0, requests)
	clientSamples := make([]float64, 0, requests)
	var errCount atomic.Int64
	var interval time.Duration
	if targetRPS > 0 {
		interval = time.Duration(float64(time.Second) / targetRPS)
	}
	jobs := make(chan int, workers)
	startBurst := time.Now()
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(wid int) {
			defer wg.Done()
			for idx := range jobs {
				amt, v5 := 2500, 1
				trust := "trusted"
				if idx%10 == 9 {
					amt, v5, trust = 1_250_000, 26, "untrusted"
				} else if idx%10 >= 7 {
					amt, v5, trust = 600_000, 5, "new"
				}
				body := []byte(fmt.Sprintf(`{"transaction_id":"tx-p4go-%d","account_id":"acct-p4-%d","amount_cents":%d,"velocity_5m":%d,"velocity_1h":%d,"device_trust":%q}`,
					idx, wid, amt, v5, v5*2, trust))
				c0 := time.Now()
				r, e := httpClient.Post(baseURL+"/v1/score", "application/json", bytes.NewReader(body))
				cMs := float64(time.Since(c0).Nanoseconds()) / 1e6
				if e != nil {
					errCount.Add(1)
					continue
				}
				_, _ = io.Copy(io.Discard, r.Body)
				r.Body.Close()
				if r.StatusCode != 200 {
					errCount.Add(1)
					continue
				}
				ortVal, _ := strconv.ParseFloat(r.Header.Get("X-Inference-Time-Ms"), 64)
				asgiVal, _ := strconv.ParseFloat(r.Header.Get("X-Process-Time-Ms"), 64)
				mu.Lock()
				ortSamples = append(ortSamples, ortVal)
				asgiSamples = append(asgiSamples, asgiVal)
				clientSamples = append(clientSamples, cMs)
				mu.Unlock()
			}
		}(w)
	}
	// Centralized open-loop deadline pacer prevents worker clock-quantization convoys.
	for i := 0; i < requests; i++ {
		if interval > 0 {
			if wait := time.Until(startBurst.Add(time.Duration(i) * interval)); wait > 0 {
				time.Sleep(wait)
			}
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	burstSec := time.Since(startBurst).Seconds()
	sort.Float64s(ortSamples)
	sort.Float64s(asgiSamples)
	sort.Float64s(clientSamples)
	ortP99 := percentile(ortSamples, 0.99)
	asgiP99 := percentile(asgiSamples, 0.99)
	rep.GoClientP50Ms = math.Round(percentile(clientSamples, 0.50)*1000) / 1000
	rep.GoClientP95Ms = math.Round(percentile(clientSamples, 0.95)*1000) / 1000
	rep.GoClientP99Ms = math.Round(percentile(clientSamples, 0.99)*1000) / 1000
	gate2OK := errCount.Load() == 0 && len(clientSamples) == requests && ortP99 < slaMs && asgiP99 < slaMs && rep.GoClientP99Ms < slaMs
	addGate("P4-GO-02", "Cross-Process Keep-Alive Load Burst (< 12ms P99 SLA)",
		gate2OK, t2,
		fmt.Sprintf("%d reqs @ %.1f req/s | Errors=%d | ORT P99=%.4fms | ASGI P99=%.4fms | Go TCP P99=%.3fms",
			requests, float64(requests)/math.Max(burstSec, 0.001), errCount.Load(), ortP99, asgiP99, rep.GoClientP99Ms))

	// Gate 3 (`P4-GO-03`): Validate Kafka enriched scoring topic dispatch AND run 60 consecutive
	// Go `ResilientFraudScorer` invocations verifying CircuitBreaker remains cleanly CLOSED (0 fallbacks).
	t3 := time.Now()
	kBody := []byte(`{"event_id":"evt-p4go-3","event_type":"EnrichedTransactionEvent","transaction_id":"tx-p4go-kafka","payer_id":"payer-p4go","payee_id":"payee-1","amount_cents":1250000,"currency":"USD","merchant_id":"m1","account_seq":1,"features":{"payer_tx_count_5m":26,"payer_tx_count_1h":42,"payer_amount_1h_cents":2500000,"distinct_devices_24h":4,"ip_distance_km":9500,"geo_hop_risk":true,"feature_store_version":"feast_v1","enriched_at":"2026-12-23T08:00:00Z"}}`)
	kResp, kErr := httpClient.Post(baseURL+"/v1/kafka/score-enriched", "application/json", bytes.NewReader(kBody))
	kafkaTopic := ""
	if kErr == nil {
		var kOut struct {
			TargetTopic string `json:"target_topic"`
		}
		_ = json.NewDecoder(kResp.Body).Decode(&kOut)
		kResp.Body.Close()
		kafkaTopic = kOut.TargetTopic
	}
	cfg := resilience.LoadHTTPFraudScoringConfigFromEnv()
	cfg.BaseURL = baseURL
	cfg.Timeout = 40 * time.Millisecond
	resClient, cErr := resilience.NewHTTPFraudScoringClient(cfg)
	breaker, bErr := resilience.NewCircuitBreaker(resilience.Config{
		Name:                  "phase4audit-breaker",
		FailureThreshold:      5,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
	})
	fbCount := 0
	var scorer *resilience.ResilientFraudScorer
	if cErr == nil && bErr == nil {
		defer resClient.Close()
		var sErr2 error
		scorer, sErr2 = resilience.NewResilientFraudScorer(resClient, breaker, 40*time.Millisecond)
		if sErr2 == nil {
			for i := 0; i < 60; i++ {
				res := scorer.EvaluateWithFallback(ctx, resilience.FraudScoreRequest{
					TransactionID: fmt.Sprintf("tx-p4brk-%d", i),
					AccountID:     "acct-p4brk",
					AmountCents:   2500,
					Velocity5M:    1,
					Velocity1H:    2,
					DeviceTrust:   "trusted",
				})
				if res.FallbackUsed {
					fbCount++
				}
			}
		} else {
			fbCount = 60
		}
	} else {
		fbCount = 60
	}
	breakerClosed := breaker != nil && breaker.State() == resilience.StateClosed
	addGate("P4-GO-03", "Kafka Topic Routing + Go CircuitBreaker Healthy Endurance",
		kafkaTopic == "novaris.tx.declined" && fbCount == 0 && breakerClosed, t3,
		fmt.Sprintf("KafkaTarget=%s | BreakerClosed=%v | Fallbacks=%d/60", kafkaTopic, breakerClosed, fbCount))

	// Gate 4: Grafana k6 Sealed Sub-12ms Baseline Verification
	t4 := time.Now()
	repoRoot := findRepoRoot()
	k6Path := filepath.Join(repoRoot, "loadtests", "baselines", "k6_day55_fraud_ml_latest.json")
	k6Bytes, k6Err := os.ReadFile(k6Path)
	k6OK := false
	k6Reqs := 0
	if k6Err == nil {
		var k6Doc struct {
			LatencyMs struct {
				HTTPScoreP99 float64 `json:"http_score_p99"`
			} `json:"latency_ms"`
			Throughput struct {
				TotalHTTPRequests int `json:"total_http_requests"`
			} `json:"throughput"`
			Quality struct {
				Server5xxRate    float64 `json:"server_5xx_rate"`
				ThresholdsPassed bool    `json:"thresholds_passed"`
			} `json:"quality"`
		}
		if json.Unmarshal(k6Bytes, &k6Doc) == nil {
			rep.K6HTTPP99Ms = k6Doc.LatencyMs.HTTPScoreP99
			k6Reqs = k6Doc.Throughput.TotalHTTPRequests
			k6OK = k6Doc.Quality.ThresholdsPassed && k6Doc.Quality.Server5xxRate == 0 && k6Doc.LatencyMs.HTTPScoreP99 < slaMs
		}
	}
	addGate("P4-GO-04", "Grafana k6 Sub-12ms Baseline Seal (k6_day55_fraud_ml_latest.json)",
		k6OK, t4,
		fmt.Sprintf("k6Reqs=%d | HTTP_P99=%.4fms (< %.1fms) | k6_passed=%v", k6Reqs, rep.K6HTTPP99Ms, slaMs, k6OK))

	// Gate 5: Phase 4 Capstone ADR-0018 Sign-Off Presence
	t5 := time.Now()
	adrPath := filepath.Join(repoRoot, "docs", "adr", "0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md")
	adrBytes, adrErr := os.ReadFile(adrPath)
	adrOK := adrErr == nil && len(adrBytes) > 500
	addGate("P4-GO-05", "Phase 4 Capstone ADR-0018 Published & Verified",
		adrOK, t5,
		fmt.Sprintf("ADR=%s | exists=%v", filepath.Base(adrPath), adrOK))

	if rep.PassedGates == rep.TotalGates {
		rep.Status = "PHASE_4_CAPSTONE_COMPLETED"
	} else {
		rep.Status = "PHASE_4_CAPSTONE_FAILED"
	}
	return rep
}

func main() {
	mlURL := flag.String("ml-url", resilience.LoadHTTPFraudScoringConfigFromEnv().BaseURL, "Live Python services/fraud-ml URL")
	workers := flag.Int("workers", 4, "Concurrent Go Keep-Alive goroutines")
	requests := flag.Int("requests", 600, "Total concurrent POST /v1/score requests")
	targetRPS := flag.Float64("target-rps", 120.0, "Open-loop target req/s")
	slaMs := flag.Float64("sla-ms", 12.0, "Strict Sub-12ms P99 budget in milliseconds")
	jsonFlag := flag.Bool("json", false, "Emit JSON Phase 4 Capstone report")
	flag.Parse()

	rep := RunPhase4CapstoneAudit(context.Background(), *mlURL, *workers, *requests, *targetRPS, *slaMs)
	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else {
		fmt.Printf("\n%s%s========================================================================%s\n", ansiBold, ansiCyan, ansiReset)
		fmt.Printf("%s%s  NOVARIS PHASE 4 CAPSTONE CERTIFICATION — DAY 56 (%s)%s\n", ansiBold, ansiCyan, rep.Status, ansiReset)
		fmt.Printf("%s%s========================================================================%s\n", ansiBold, ansiCyan, ansiReset)
		for _, g := range rep.Gates {
			clr, tag := ansiGreen, "[PASS]"
			if !g.Passed {
				clr, tag = ansiRed, "[FAIL]"
			}
			fmt.Printf("%s%s%s %-10s (%s) — %s\n", clr, tag, ansiReset, g.GateID, g.Duration, g.Title)
			for _, d := range g.Details {
				fmt.Printf("       -> %s\n", d)
			}
		}
		fmt.Printf("\nTarget  : %s\nOutcome : %s (%d/%d Gates Passed)\n", rep.MilestoneTarget, rep.OutcomeCertificate, rep.PassedGates, rep.TotalGates)
	}
	if rep.PassedGates != rep.TotalGates {
		os.Exit(1)
	}
}
