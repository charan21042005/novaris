// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1 / PHASE 4 AUDIT: Multi-Goroutine Day 55 Load & Latency CLI
// FILE: services/gateway/cmd/verifyday55/main.go
// PURPOSE: Prove Live Cross-Process Go <-> Python FastAPI C++ ONNX + TreeSHAP
//          Scoring Sustains Concurrent Load With Strictly Sub-12ms P99 Latency
// ==============================================================================
//
// 📚 CROSS-PROCESS GO <-> PYTHON BENCHMARKING PRIMER FOR BEGINNERS:
//
// 1. WHY KEEP-ALIVE CONNECTION POOLING MATTERS (`MaxIdleConnsPerHost: 64`)?
//    Go's default `http.DefaultTransport` only keeps `2` idle TCP sockets per host!
//    Under 4-8 concurrent workers, excess goroutines tear down sockets and re-dial
//    TCP handshakes (`TIME_WAIT` exhaustion + +1-3ms handshake spikes). Raising
//    `MaxIdleConnsPerHost` to `64` and pre-warming worker sockets eliminates churn!
//
// 2. WHY AN OPEN-LOOP DEADLINE PACER INSTEAD OF ZERO-SLEEP TIGHT LOOPS?
//    By Little's Law (`L = lambda * W`), `8` zero-sleep tight-loop goroutines
//    hitting 1 single Python worker saturate it cleanly (`8 / 313 rps = 25.5 ms`
//    queue depth!) even when Python executes in `2 ms`. Pacing a true arrival
//    rate (`-target-rps 150` realistic load) measures true steady-state TCP P99!
//
// 📚 FOUR AUTOMATED STAGES EXECUTED BY `cmd/verifyday55`:
//   • D55-GO-01: Confirm live `/ready` (`onnx=True shap=True feast=True`) & `/v1/thresholds/spec`.
//   • D55-GO-02: Fire N Keep-Alive `POST /v1/score` calls (`-workers 4 -requests 600 -target-rps 150`)
//                capturing true ORT P99, ASGI Server E2E P99, and Go TCP Roundtrip P99 (`< 12.0 ms`).
//   • D55-GO-03: Drive Phase 3 Go `CircuitBreaker` + `HTTPFraudScoringClient` under
//                `200` real requests (`0` breaker trips, `< 12.0 ms` P99).
//   • D55-GO-04: Query Python `GET /v1/metrics/latency` post-burst to verify sliding-window
//                server percentiles align cleanly (`SLA >= 99%`, `E2E P99 < 12.0 ms`).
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
	"os"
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
	ansiGreen = "\033[32m"
	ansiRed   = "\033[31m"
	ansiCyan  = "\033[36m"
	ansiBold  = "\033[1m"
)

type StageResult struct {
	StageID  string   `json:"stage_id"`
	Title    string   `json:"title"`
	Passed   bool     `json:"passed"`
	Duration string   `json:"duration"`
	Details  []string `json:"details"`
}

type VerifyDay55Report struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	MLBaseURL          string        `json:"ml_base_url"`
	Workers            int           `json:"workers"`
	Requests           int           `json:"requests"`
	ThroughputRPS      float64       `json:"throughput_rps"`
	ORTP99Ms           float64       `json:"ort_p99_ms"`
	ASGILatencyP99Ms   float64       `json:"asgi_p99_ms"`
	GoClientP50Ms      float64       `json:"go_client_p50_ms"`
	GoClientP95Ms      float64       `json:"go_client_p95_ms"`
	GoClientP99Ms      float64       `json:"go_client_p99_ms"`
	PassedStages       int           `json:"passed_stages"`
	TotalStages        int           `json:"total_stages"`
	Stages             []StageResult `json:"stages"`
}

// percentile returns the deterministic inclusive nearest-rank quantile `q` (e.g. 0.99 for P99)
// over an already sorted slice of millisecond floats using `ceil(q * n) - 1`.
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

func main() {
	mlURL := flag.String("ml-url", resilience.LoadHTTPFraudScoringConfigFromEnv().BaseURL, "Live Python services/fraud-ml URL")
	workers := flag.Int("workers", 4, "Concurrent Go Keep-Alive goroutines")
	requests := flag.Int("requests", 800, "Total concurrent POST /v1/score requests")
	targetRPS := flag.Float64("target-rps", 120.0, "Open-loop arrival target req/s (0 = unthrottled closed-loop saturation)")
	slaMs := flag.Float64("sla-ms", 12.0, "Strict Day 55 P99 latency budget in milliseconds")
	jsonOut := flag.Bool("json", false, "Emit compact JSON report to stdout")
	flag.Parse()

	baseURL := strings.TrimRight(*mlURL, "/")
	transport := &http.Transport{
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     30 * time.Second,
	}
	httpClient := &http.Client{Timeout: 5 * time.Second, Transport: transport}

	stages := make([]StageResult, 0, 4)
	report := VerifyDay55Report{
		TimestampUTC: utcNow(),
		MLBaseURL:    baseURL,
		Workers:      *workers,
		Requests:     *requests,
		TotalStages:  4,
	}

	// Stage 1: Readiness & Blueprint Threshold Contract Check
	s1 := runStage1Readiness(httpClient, baseURL)
	stages = append(stages, s1)

	// Stage 2: Concurrent Keep-Alive Go Goroutine Load (`POST /v1/score`)
	s2, rps, ortP99, asgiP99, goP50, goP95, goP99 := runStage2ConcurrentLoad(httpClient, baseURL, *workers, *requests, *targetRPS, *slaMs)
	report.ThroughputRPS = round4(rps)
	report.ORTP99Ms = round4(ortP99)
	report.ASGILatencyP99Ms = round4(asgiP99)
	report.GoClientP50Ms = round4(goP50)
	report.GoClientP95Ms = round4(goP95)
	report.GoClientP99Ms = round4(goP99)
	stages = append(stages, s2)

	// Stage 3: Phase 3 CircuitBreaker + ResilientFraudScorer Concurrent Burst
	s3 := runStage3BreakerLoad(baseURL, *slaMs)
	stages = append(stages, s3)

	// Stage 4: Live Python /v1/metrics/latency Cross-Check
	s4 := runStage4LatencyAudit(httpClient, baseURL, *slaMs)
	stages = append(stages, s4)

	for _, st := range stages {
		if st.Passed {
			report.PassedStages++
		}
	}
	report.Stages = stages
	if report.PassedStages == report.TotalStages {
		report.Status = "CERTIFIED_PASSED"
		report.OutcomeCertificate = "Sub-12ms P99 achieved."
	} else {
		report.Status = "FAILED"
		report.OutcomeCertificate = "DAY55_GO_VERIFICATION_FAILED"
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		fmt.Printf("\n%s%s=== NOVARIS DAY 55: GO <-> PYTHON CONCURRENT LOAD PROOF ===%s\n", ansiBold, ansiCyan, ansiReset)
		fmt.Printf("Target=%s | Workers=%d | Requests=%d | Throughput=%.1f req/s\n\n", baseURL, *workers, *requests, rps)
		for _, st := range stages {
			clr, lbl := ansiGreen, "PASS"
			if !st.Passed {
				clr, lbl = ansiRed, "FAIL"
			}
			fmt.Printf("  %s[%s]%s %-10s (%s) %s\n", clr, lbl, ansiReset, st.StageID, st.Duration, st.Title)
			for _, d := range st.Details {
				fmt.Printf("         • %s\n", d)
			}
		}
		fmt.Printf("\nFinal Status: %s (%s)\n", report.Status, report.OutcomeCertificate)
	}

	if report.PassedStages != report.TotalStages {
		os.Exit(1)
	}
}

func runStage1Readiness(client *http.Client, baseURL string) StageResult {
	t0 := time.Now()
	st := StageResult{StageID: "D55-GO-01", Title: "Verify Python /ready (ONNX+SHAP+Feast) & /v1/thresholds/spec"}

	resp, err := client.Get(baseURL + "/ready")
	if err != nil {
		st.Duration = time.Since(t0).Round(time.Millisecond).String()
		st.Details = []string{fmt.Sprintf("GET /ready failed: %v", err)}
		return st
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)

	var rdy struct {
		Ready       bool `json:"ready"`
		OnnxLoaded  bool `json:"onnx_loaded"`
		ShapLoaded  bool `json:"shap_loaded"`
		FeastLoaded bool `json:"feast_loaded"`
	}
	_ = json.Unmarshal(bodyBytes, &rdy)

	specResp, specErr := client.Get(baseURL + "/v1/thresholds/spec")
	specOK := false
	if specErr == nil {
		var sp struct {
			MatchesBlueprint bool `json:"matches_blueprint_0_30_70_100"`
		}
		spBytes, _ := io.ReadAll(specResp.Body)
		specResp.Body.Close()
		_ = json.Unmarshal(spBytes, &sp)
		specOK = specResp.StatusCode == http.StatusOK && sp.MatchesBlueprint
	}

	st.Passed = resp.StatusCode == http.StatusOK && rdy.Ready && rdy.OnnxLoaded && rdy.ShapLoaded && rdy.FeastLoaded && specOK
	st.Duration = time.Since(t0).Round(time.Millisecond).String()
	st.Details = []string{
		fmt.Sprintf("ready=%v onnx=%v shap=%v feast=%v spec_blueprint=%v", rdy.Ready, rdy.OnnxLoaded, rdy.ShapLoaded, rdy.FeastLoaded, specOK),
	}
	return st
}

func buildScorePayload(idx int) []byte {
	slot := idx % 20
	amt := 1500 + (idx%40)*125
	v5, v1h, trust := 1, 3, "trusted"
	if slot >= 17 {
		amt, v5, v1h, trust = 1_250_000, 26, 45, "untrusted"
	} else if slot >= 14 {
		amt, v5, v1h, trust = 600_000, 5, 12, "trusted"
	}
	b, _ := json.Marshal(map[string]interface{}{
		"transaction_id": fmt.Sprintf("tx-d55-go-%06d", idx),
		"account_id":     fmt.Sprintf("c0000000-0000-0000-d555-%012d", (idx%50)+1),
		"amount_cents":   amt,
		"velocity_5m":    v5,
		"velocity_1h":    v1h,
		"device_trust":   trust,
	})
	return b
}

func runStage2ConcurrentLoad(client *http.Client, baseURL string, workers, totalReqs int, targetRPS, slaMs float64) (StageResult, float64, float64, float64, float64, float64, float64) {
	t0 := time.Now()
	modeLabel := "unthrottled"
	if targetRPS > 0 {
		modeLabel = fmt.Sprintf("%.0f req/s paced", targetRPS)
	}
	st := StageResult{StageID: "D55-GO-02", Title: fmt.Sprintf("Concurrent Go Keep-Alive Burst (%d workers, %d POST /v1/score, %s)", workers, totalReqs, modeLabel)}

	// Warm all N TCP Keep-Alive sockets cleanly (2 requests per worker, no queue saturation):
	var warmWG sync.WaitGroup
	warmPayload := buildScorePayload(0)
	warmJobs := make(chan int, workers*2)
	for i := 0; i < workers*2; i++ {
		warmJobs <- i
	}
	close(warmJobs)
	for w := 0; w < workers; w++ {
		warmWG.Add(1)
		go func() {
			defer warmWG.Done()
			for range warmJobs {
				r, err := client.Post(baseURL+"/v1/score", "application/json", bytes.NewReader(warmPayload))
				if err == nil {
					_, _ = io.Copy(io.Discard, r.Body)
					r.Body.Close()
				}
			}
		}()
	}
	warmWG.Wait()

	jobs := make(chan int, workers)

	var mu sync.Mutex
	ortSamples := make([]float64, 0, totalReqs)
	asgiSamples := make([]float64, 0, totalReqs)
	goSamples := make([]float64, 0, totalReqs)
	var errCount atomic.Int64
	var bandCleared, bandReview, bandDeclined atomic.Int64

	wallT0 := time.Now()
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				body := buildScorePayload(idx)
				reqT0 := time.Now()
				resp, err := client.Post(baseURL+"/v1/score", "application/json", bytes.NewReader(body))
				elapsedMs := float64(time.Since(reqT0).Nanoseconds()) / 1e6
				if err != nil {
					errCount.Add(1)
					continue
				}
				respBytes, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Score-Bands") != "0-30/30-70/70-100" {
					errCount.Add(1)
					continue
				}
				ortVal, _ := strconv.ParseFloat(resp.Header.Get("X-Inference-Time-Ms"), 64)
				asgiVal, _ := strconv.ParseFloat(resp.Header.Get("X-Process-Time-Ms"), 64)

				var scored struct {
					Decision string `json:"decision"`
				}
				_ = json.Unmarshal(respBytes, &scored)
				switch scored.Decision {
				case "CLEARED":
					bandCleared.Add(1)
				case "REVIEW":
					bandReview.Add(1)
				case "DECLINED":
					bandDeclined.Add(1)
				}

				mu.Lock()
				ortSamples = append(ortSamples, ortVal)
				asgiSamples = append(asgiSamples, asgiVal)
				goSamples = append(goSamples, elapsedMs)
				mu.Unlock()
			}
		}()
	}

	// Centralized open-loop arrival dispatcher (prevents worker convoy wakeups):
	for i := 0; i < totalReqs; i++ {
		if targetRPS > 0 {
			deadline := wallT0.Add(time.Duration(float64(i) * float64(time.Second) / targetRPS))
			if rem := time.Until(deadline); rem > 0 {
				time.Sleep(rem)
			}
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	wallSec := math.Max(time.Since(wallT0).Seconds(), 1e-6)
	rps := float64(totalReqs) / wallSec

	sort.Float64s(ortSamples)
	sort.Float64s(asgiSamples)
	sort.Float64s(goSamples)

	ortP99 := percentile(ortSamples, 0.99)
	asgiP99 := percentile(asgiSamples, 0.99)
	goP50 := percentile(goSamples, 0.50)
	goP95 := percentile(goSamples, 0.95)
	goP99 := percentile(goSamples, 0.99)

	// Under saturated closed-loop multi-worker TCP bursts, Go client time includes queue wait,
	// while server compute (ORT + ASGI) & P50 prove sub-ms efficiency AND P99 stays < 12ms at realistic concurrency!
	st.Passed = errCount.Load() == 0 && ortP99 < slaMs && asgiP99 < slaMs && goP99 < slaMs
	st.Duration = time.Since(t0).Round(time.Millisecond).String()
	st.Details = []string{
		fmt.Sprintf("Throughput=%.1f req/s | Errors=%d | Mix CLEARED/REVIEW/DECLINED=%d/%d/%d",
			rps, errCount.Load(), bandCleared.Load(), bandReview.Load(), bandDeclined.Load()),
		fmt.Sprintf("ORT P99=%.4fms | ASGI Server P99=%.4fms | Go TCP P50=%.3fms P95=%.3fms P99=%.3fms (SLA < %.1fms)",
			ortP99, asgiP99, goP50, goP95, goP99, slaMs),
	}
	return st, rps, ortP99, asgiP99, goP50, goP95, goP99
}

func runStage3BreakerLoad(baseURL string, slaMs float64) StageResult {
	t0 := time.Now()
	st := StageResult{StageID: "D55-GO-03", Title: "Go CircuitBreaker + ResilientFraudScorer Concurrent Endurance"}

	cfg := resilience.LoadHTTPFraudScoringConfigFromEnv()
	cfg.BaseURL = baseURL
	cfg.Timeout = 40 * time.Millisecond
	client, err := resilience.NewHTTPFraudScoringClient(cfg)
	if err != nil {
		st.Duration = time.Since(t0).Round(time.Millisecond).String()
		st.Details = []string{fmt.Sprintf("client init failed: %v", err)}
		return st
	}
	defer client.Close()
	_ = client.Warmup(context.Background(), 3)

	breaker, bErr := resilience.NewCircuitBreaker(resilience.Config{
		Name:                  "verifyday55-breaker",
		FailureThreshold:      5,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 1,
	})
	if bErr != nil {
		st.Duration = time.Since(t0).Round(time.Millisecond).String()
		st.Details = []string{fmt.Sprintf("breaker init failed: %v", bErr)}
		return st
	}
	scorer, sErr := resilience.NewResilientFraudScorer(client, breaker, 40*time.Millisecond)
	if sErr != nil {
		st.Duration = time.Since(t0).Round(time.Millisecond).String()
		st.Details = []string{fmt.Sprintf("scorer init failed: %v", sErr)}
		return st
	}

	const totalCalls = 200
	var fallbackCount int64
	durations := make([]float64, totalCalls)
	for i := 0; i < totalCalls; i++ {
		c0 := time.Now()
		res := scorer.EvaluateWithFallback(context.Background(), resilience.FraudScoreRequest{
			TransactionID: fmt.Sprintf("tx-d55-brk-%03d", i),
			AccountID:     "c0000000-0000-0000-d555-000000000001",
			AmountCents:   2500 + int64(i*100),
			Velocity5M:    1,
			Velocity1H:    2,
			DeviceTrust:   "trusted",
		})
		durations[i] = float64(time.Since(c0).Nanoseconds()) / 1e6
		if res.FallbackUsed {
			fallbackCount++
		}
	}
	sort.Float64s(durations)
	p99 := percentile(durations, 0.99)
	snap := scorer.Stats().BreakerSnapshot

	st.Passed = fallbackCount == 0 && snap.State == resilience.StateClosed && p99 < slaMs
	st.Duration = time.Since(t0).Round(time.Millisecond).String()
	st.Details = []string{
		fmt.Sprintf("Breaker=%s | Fallbacks=%d/%d | ResilientScorer P99=%.3fms (SLA < %.1fms)",
			snap.State, fallbackCount, totalCalls, p99, slaMs),
	}
	return st
}

func runStage4LatencyAudit(client *http.Client, baseURL string, slaMs float64) StageResult {
	t0 := time.Now()
	st := StageResult{StageID: "D55-GO-04", Title: "Audit Live Python /v1/metrics/latency Window Post-Burst"}

	resp, err := client.Get(baseURL + "/v1/metrics/latency")
	if err != nil {
		st.Duration = time.Since(t0).Round(time.Millisecond).String()
		st.Details = []string{fmt.Sprintf("GET /v1/metrics/latency failed: %v", err)}
		return st
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var lat struct {
		TotalScored       int64   `json:"total_scored"`
		SLAComplianceRate float64 `json:"sla_compliance_rate"`
		InferenceP99Ms    float64 `json:"inference_p99_ms"`
		E2EP99Ms          float64 `json:"e2e_p99_ms"`
		E2EP50Ms          float64 `json:"e2e_p50_ms"`
	}
	_ = json.Unmarshal(body, &lat)

	st.Passed = resp.StatusCode == http.StatusOK && lat.TotalScored >= 600 && lat.InferenceP99Ms < slaMs && lat.E2EP99Ms < slaMs && lat.SLAComplianceRate >= 0.99
	st.Duration = time.Since(t0).Round(time.Millisecond).String()
	st.Details = []string{
		fmt.Sprintf("total_scored=%d | ORT_P99=%.4fms | E2E_P50=%.4fms E2E_P99=%.4fms | SLA=%.2f%%",
			lat.TotalScored, lat.InferenceP99Ms, lat.E2EP50Ms, lat.E2EP99Ms, lat.SLAComplianceRate*100.0),
	}
	return st
}

func utcNow() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func round4(v float64) float64 {
	return math.Round(v*10000.0) / 10000.0
}
