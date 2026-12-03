// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 33: Load Baselines)
// FILE: services/gateway/internal/loadbaseline/baseline.go
// PURPOSE: Repeatable Full-Transaction-Flow Load Harness, Tail-Latency Statistics
//          (P50/P90/P95/P99), Baseline Snapshot Persistence & Regression Gate
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE — WHY CAPTURE REPRODUCIBLE BASELINES?
//
// Writing an ad-hoc script that prints `"Looks fast!"` once is NOT engineering.
// Suppose next week on Day 37 or Phase 4 (when Python Fraud ML inference is added),
// checkout P95 latency quietly jumps from `2.1 ms` to `48.0 ms`. Without a saved,
// machine-readable Day 33 baseline snapshot (`JSON` + `Markdown`), nobody notices the
// silent performance regression until Black Friday traffic crashes production!
//
// Day 33 establishes three fundamental performance-engineering guarantees:
//   1. Multi-Step Full Transaction Flow (`MeasureFullTransactionFlow`):
//        Measures ALL steps of a live user checkout journey end-to-end:
//          Step A: `GET /healthz` (pre-flight liveness verification)
//          Step B: `POST /v1/payments` (JWT + HMAC-SHA256 + Rate Limit + Idempotency + Event/Settlement)
//          Step C: `POST /v1/payments` Replay (reuses exact Idempotency-Key -> verifies deduplication)
//          Step D: `GET /v1/features/velocity` (verifies sliding-window cache state coherence)
//   2. Honest Tail Latency Math (`ComputeLatencyPercentiles`):
//        Averages hide slow outliers. Financial SLAs govern P95 and P99 percentiles
//        via deterministic sorted-rank interpolation (`min`, `avg`, `p50`, `p90`, `p95`, `p99`, `max`).
//   3. Regression Drift Gate (`CompareBaselines`):
//        Compares any candidate run against a saved Day 33 baseline JSON file and fails
//        CI cleanly if P95 latency regresses beyond an explicit tolerance budget or if
//        any HTTP 500 server crashes occur.
// ==============================================================================

package loadbaseline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
)

// Profile constants identify repeatable workload intensities matching `loadtests/lib/novaris_auth.js`.
const (
	ProfileSmoke    = "smoke"
	ProfileBaseline = "baseline"
	ProfileStress   = "stress"
)

// FlowRunConfig configures a repeatable Go full-transaction-flow load capture against any HTTP target.
type FlowRunConfig struct {
	BaseURL          string        `json:"base_url"`
	Profile          string        `json:"profile"`
	ProcessingMode   string        `json:"processing_mode"` // "event-driven" or "direct-call"
	Workers          int           `json:"workers"`
	TotalFlows       int           `json:"total_flows"`
	AccountPool      int           `json:"account_pool"`
	HotWallet        bool          `json:"hot_wallet"`
	ReplayEveryN     int           `json:"replay_every_n"` // e.g. 10 = verify replay on every 10th flow
	RequestTimeout   time.Duration `json:"request_timeout"`
	P95BudgetMs      float64       `json:"p95_budget_ms"`
	P99BudgetMs      float64       `json:"p99_budget_ms"`
	MinThroughputRPS float64       `json:"min_throughput_rps"`
}

// DefaultBaselineConfig returns deterministic baseline sizing suitable for CI & workstation captures.
func DefaultBaselineConfig(baseURL string) FlowRunConfig {
	return FlowRunConfig{
		BaseURL:          baseURL,
		Profile:          ProfileBaseline,
		ProcessingMode:   "event-driven",
		Workers:          12,
		TotalFlows:       600,
		AccountPool:      50,
		HotWallet:        false,
		ReplayEveryN:     10,
		RequestTimeout:   5 * time.Second,
		P95BudgetMs:      100.0,
		P99BudgetMs:      250.0,
		MinThroughputRPS: 100.0,
	}
}

// normalized sanitizes caller config with safe non-zero floors before spawning worker goroutines.
func (c FlowRunConfig) normalized() FlowRunConfig {
	if c.Workers <= 0 {
		c.Workers = 8
	}
	if c.TotalFlows <= 0 {
		c.TotalFlows = 200
	}
	if c.AccountPool <= 0 {
		c.AccountPool = 25
	}
	if c.ProcessingMode == "" {
		c.ProcessingMode = "event-driven"
	}
	if c.RequestTimeout <= 0 {
		c.RequestTimeout = 5 * time.Second
	}
	if c.Profile == "" {
		c.Profile = ProfileBaseline
	}
	if c.P95BudgetMs <= 0 {
		c.P95BudgetMs = 250.0
	}
	if c.P99BudgetMs <= 0 {
		c.P99BudgetMs = 500.0
	}
	return c
}

// LatencyPercentiles records quantile turnaround measurements in milliseconds.
type LatencyPercentiles struct {
	SampleCount int     `json:"sample_count"`
	MinMs       float64 `json:"min_ms"`
	AvgMs       float64 `json:"avg_ms"`
	P50Ms       float64 `json:"p50_ms"`
	P90Ms       float64 `json:"p90_ms"`
	P95Ms       float64 `json:"p95_ms"`
	P99Ms       float64 `json:"p99_ms"`
	MaxMs       float64 `json:"max_ms"`
}

// ThroughputMetrics summarizes request dispatch volume and completion rate.
type ThroughputMetrics struct {
	ElapsedMs           float64 `json:"elapsed_ms"`
	TotalHTTPRequests   int64   `json:"total_http_requests"`
	HTTPRequestsPerSec  float64 `json:"http_requests_per_sec"`
	CompletedFlows      int64   `json:"completed_flows"`
	FlowsPerSec         float64 `json:"flows_per_sec"`
	PaymentsSettled     int64   `json:"payments_settled"`
	ReplaysVerified     int64   `json:"replays_verified"`
	VelocityVerified    int64   `json:"velocity_verified"`
	RateLimited429Count int64   `json:"rate_limited_429_count"`
	OCCConflict409Count int64   `json:"occ_conflict_409_count"`
	Server5xxErrors     int64   `json:"server_5xx_errors"`
	TransportErrors     int64   `json:"transport_errors"`
}

// SLAGateVerdict captures automated threshold evaluation on captured metrics.
type SLAGateVerdict struct {
	Passed             bool    `json:"passed"`
	ZeroServerCrashes  bool    `json:"zero_server_crashes"`
	ZeroNetworkDrops   bool    `json:"zero_network_drops"`
	P95WithinBudget    bool    `json:"p95_within_budget"`
	P99WithinBudget    bool    `json:"p99_within_budget"`
	ThroughputMetFloor bool    `json:"throughput_met_floor"`
	FailureReason      string  `json:"failure_reason,omitempty"`
	ObservedP95Budget  float64 `json:"p95_budget_ms"`
	ObservedP99Budget  float64 `json:"p99_budget_ms"`
	MinThroughputRPS   float64 `json:"min_throughput_rps"`
}

// BaselineReport is the canonical serializable Day 33 performance baseline snapshot.
type BaselineReport struct {
	SchemaVersion   string             `json:"schema_version"`
	CapturedAtUTC   string             `json:"captured_at_utc"`
	Outcome         string             `json:"outcome"`
	Config          FlowRunConfig      `json:"config"`
	Throughput      ThroughputMetrics  `json:"throughput"`
	FullFlowLatency LatencyPercentiles `json:"full_flow_latency"`
	PaymentLatency  LatencyPercentiles `json:"payment_post_latency"`
	ReplayLatency   LatencyPercentiles `json:"idempotent_replay_latency"`
	VelocityLatency LatencyPercentiles `json:"velocity_query_latency"`
	SLAGate         SLAGateVerdict     `json:"sla_gate"`
}

// RegressionComparison summarizes a regression audit comparing a new run vs a saved baseline.
type RegressionComparison struct {
	Passed             bool    `json:"passed"`
	BaselineP95Ms      float64 `json:"baseline_p95_ms"`
	CandidateP95Ms     float64 `json:"candidate_p95_ms"`
	P95DeltaPct        float64 `json:"p95_delta_pct"`
	BaselineHTTPPerSec float64 `json:"baseline_http_rps"`
	CandidateHTTPPerSec float64 `json:"candidate_http_rps"`
	RPSDeltaPct        float64 `json:"rps_delta_pct"`
	MaxAllowedP95Pct   float64 `json:"max_allowed_p95_regression_pct"`
	Summary            string  `json:"summary"`
}

// ComputeLatencyPercentiles calculates exact sorted quantiles (`min`, `avg`, `p50`, `p90`, `p95`, `p99`, `max`).
// Copying before sorting avoids mutating caller-owned slices under concurrent reporters.
func ComputeLatencyPercentiles(samplesMs []float64) LatencyPercentiles {
	n := len(samplesMs)
	if n == 0 {
		return LatencyPercentiles{}
	}

	sorted := make([]float64, n)
	copy(sorted, samplesMs)
	sort.Float64s(sorted)

	var sum float64
	for _, v := range sorted {
		sum += v
	}

	return LatencyPercentiles{
		SampleCount: n,
		MinMs:       round3(sorted[0]),
		AvgMs:       round3(sum / float64(n)),
		P50Ms:       round3(quantile(sorted, 0.50)),
		P90Ms:       round3(quantile(sorted, 0.90)),
		P95Ms:       round3(quantile(sorted, 0.95)),
		P99Ms:       round3(quantile(sorted, 0.99)),
		MaxMs:       round3(sorted[n-1]),
	}
}

// quantile computes the linear-interpolated percentile cleanly across small and large slices.
//
// CS Beginner Note ("Why Interpolate Instead of Rounding Down?"):
// On smaller slices (e.g., 40 sampled idempotent replays), naive `sorted[int(q*n)]` jumps abruptly
// between adjacent elements. Linear interpolation blends the two nearest ranked values smoothly
// (`lo*(1-frac) + hi*frac`), matching numpy/pandas default quantile behavior!
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 || q <= 0 {
		return sorted[0]
	}
	if q >= 1 {
		return sorted[len(sorted)-1]
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// round3 rounds millisecond telemetry deterministically to 3 decimal places (microsecond precision)
// so saved JSON & Markdown baseline tables stay compact and human-readable across commits.
func round3(v float64) float64 {
	return math.Round(v*1000.0) / 1000.0
}

type flowSample struct {
	flowMs     float64
	postMs     float64
	replayMs   float64
	hasReplay  bool
	velMs      float64
	hasVel     bool
	httpCalls  int64
	settled    bool
	replayOK   bool
	velOK      bool
	status429  bool
	status409  bool
	status5xx  bool
	transportErr bool
}

// MeasureFullTransactionFlow executes a repeatable pre-flight `/healthz` probe followed by
// `Workers` parallel workers dispatching `TotalFlows` complete multi-step checkout flows:
//  1. Signed `POST /v1/payments`
//  2. Sampled Idempotent Replay check (reusing the exact same `Idempotency-Key`)
//  3. `GET /v1/features/velocity` live sliding-window query
func MeasureFullTransactionFlow(ctx context.Context, cfg FlowRunConfig) (BaselineReport, error) {
	cfg = cfg.normalized()
	if cfg.BaseURL == "" {
		return BaselineReport{}, errors.New("loadbaseline: BaseURL cannot be empty")
	}

	client := &http.Client{
		Timeout: cfg.RequestTimeout,
		Transport: &http.Transport{
			MaxIdleConns:        cfg.Workers * 4,
			MaxIdleConnsPerHost: cfg.Workers * 4,
			IdleConnTimeout:     60 * time.Second,
		},
	}
	defer client.CloseIdleConnections()

	// Step 0: Pre-flight /healthz readiness check before emitting load:
	healthReq, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.BaseURL+"/healthz", nil)
	if err != nil {
		return BaselineReport{}, fmt.Errorf("loadbaseline: invalid healthz URL: %w", err)
	}
	healthResp, err := client.Do(healthReq)
	if err != nil {
		return BaselineReport{}, fmt.Errorf("loadbaseline: gateway pre-flight /healthz failed: %w", err)
	}
	_, _ = io.Copy(io.Discard, healthResp.Body)
	healthResp.Body.Close()
	if healthResp.StatusCode != http.StatusOK {
		return BaselineReport{}, fmt.Errorf("loadbaseline: /healthz returned HTTP %d", healthResp.StatusCode)
	}

	// Pre-mint valid JWT tokens per tenant so worker pools measure HTTP + crypto verification cleanly:
	poolSize := cfg.AccountPool
	if cfg.HotWallet {
		poolSize = 1
	}
	accountIDs := make([]string, poolSize)
	tokens := make([]string, poolSize)
	for i := 0; i < poolSize; i++ {
		if cfg.HotWallet {
			accountIDs[i] = "c0000000-0000-0000-0000-000000000001"
		} else {
			accountIDs[i] = fmt.Sprintf("c0000000-0000-0000-0033-%012d", i+1)
		}
		tok, err := auth.GenerateToken(accountIDs[i], "merchant_admin", time.Hour)
		if err != nil {
			return BaselineReport{}, fmt.Errorf("loadbaseline: GenerateToken failed: %w", err)
		}
		tokens[i] = tok
	}

	jobs := make(chan int, cfg.TotalFlows)
	for i := 0; i < cfg.TotalFlows; i++ {
		jobs <- i
	}
	close(jobs)

	samples := make(chan flowSample, cfg.TotalFlows)
	hmacSecret := auth.GetHMACSecret()
	recipientID := "c0000000-0000-0000-0000-000000000002"

	// Synchronize all worker goroutines behind a start gate so workers begin cleanly together:
	startGate := make(chan struct{})
	var wg sync.WaitGroup
	var completed atomic.Int64

	for w := 0; w < cfg.Workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			<-startGate

			for iterIdx := range jobs {
				if ctx.Err() != nil {
					samples <- flowSample{transportErr: true}
					continue
				}

				flowStart := time.Now()
				acctIdx := (iterIdx + workerID) % poolSize
				senderID := accountIDs[acctIdx]
				token := tokens[acctIdx]
				idempKey := fmt.Sprintf("d33-%s-%d-%d", cfg.Profile, time.Now().UnixNano(), iterIdx)

				rawBody, _ := json.Marshal(map[string]interface{}{
					"amount_cents": 1500 + ((iterIdx % 20) * 100),
					"recipient":    recipientID,
					"currency":     "USD",
				})

				ts := time.Now().Unix()
				sig := auth.ComputeHMACSignature(rawBody, ts, hmacSecret)

				postReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/v1/payments", bytes.NewReader(rawBody))
				postReq.Header.Set("Content-Type", "application/json")
				postReq.Header.Set("Authorization", "Bearer "+token)
				postReq.Header.Set("Idempotency-Key", idempKey)
				postReq.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
				postReq.Header.Set("X-Novaris-Signature", sig)
				if cfg.ProcessingMode != "" {
					postReq.Header.Set("X-Novaris-Mode", cfg.ProcessingMode)
				}

				var s flowSample
				postStart := time.Now()
				postResp, postErr := client.Do(postReq)
				s.postMs = float64(time.Since(postStart).Nanoseconds()) / 1e6
				s.httpCalls++

				if postErr != nil {
					s.transportErr = true
					s.flowMs = float64(time.Since(flowStart).Nanoseconds()) / 1e6
					samples <- s
					completed.Add(1)
					continue
				}

				bodyBytes, _ := io.ReadAll(postResp.Body)
				postResp.Body.Close()

				if postResp.StatusCode >= 500 {
					s.status5xx = true
				} else if postResp.StatusCode == http.StatusTooManyRequests {
					s.status429 = true
				} else if postResp.StatusCode == http.StatusConflict {
					s.status409 = true
				} else if postResp.StatusCode == http.StatusOK {
					s.settled = true
				}

				var primaryPayResp struct {
					TransactionID string `json:"transaction_id"`
				}
				_ = json.Unmarshal(bodyBytes, &primaryPayResp)

				// Step B: Deterministic Idempotent Replay verification on sampled settled flows.
				// We re-sign with a fresh timestamp while reusing the EXACT original `Idempotency-Key` and JSON body
				// so Layer 3 accepts freshness and Layer 4 MUST return `Idempotent-Replayed: true` + identical TxID.
				if s.settled && primaryPayResp.TransactionID != "" && cfg.ReplayEveryN > 0 && iterIdx%cfg.ReplayEveryN == 0 {
					rTS := time.Now().Unix()
					rSig := auth.ComputeHMACSignature(rawBody, rTS, hmacSecret)
					repReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/v1/payments", bytes.NewReader(rawBody))
					repReq.Header.Set("Content-Type", "application/json")
					repReq.Header.Set("Authorization", "Bearer "+token)
					repReq.Header.Set("Idempotency-Key", idempKey)
					repReq.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(rTS, 10))
					repReq.Header.Set("X-Novaris-Signature", rSig)
					if cfg.ProcessingMode != "" {
						repReq.Header.Set("X-Novaris-Mode", cfg.ProcessingMode)
					}

					rStart := time.Now()
					repResp, repErr := client.Do(repReq)
					s.replayMs = float64(time.Since(rStart).Nanoseconds()) / 1e6
					s.hasReplay = true
					s.httpCalls++

					if repErr != nil {
						s.transportErr = true
					} else {
						repBytes, _ := io.ReadAll(repResp.Body)
						repResp.Body.Close()
						if repResp.StatusCode >= 500 {
							s.status5xx = true
						} else if repResp.StatusCode == http.StatusOK && repResp.Header.Get("Idempotent-Replayed") == "true" {
							var replayParsed struct {
								TransactionID string `json:"transaction_id"`
							}
							_ = json.Unmarshal(repBytes, &replayParsed)
							if replayParsed.TransactionID == primaryPayResp.TransactionID {
								s.replayOK = true
							}
						}
					}
				}

				// Step C: Poll sliding-window Velocity Features endpoint cleanly.
				// Draining `io.Copy(io.Discard, velResp.Body)` before `Close()` is vital in Go HTTP load tests:
				// Go only returns a TCP socket to the keep-alive pool if its response body was read to EOF!
				if s.settled {
					velURL := fmt.Sprintf("%s/v1/features/velocity?account_id=%s&window=5m", cfg.BaseURL, senderID)
					velReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, velURL, nil)
					vStart := time.Now()
					velResp, velErr := client.Do(velReq)
					s.velMs = float64(time.Since(vStart).Nanoseconds()) / 1e6
					s.hasVel = true
					s.httpCalls++

					if velErr != nil {
						s.transportErr = true
					} else {
						_, _ = io.Copy(io.Discard, velResp.Body)
						velResp.Body.Close()
						if velResp.StatusCode >= 500 {
							s.status5xx = true
						} else if velResp.StatusCode == http.StatusOK {
							s.velOK = true
						}
					}
				}

				s.flowMs = float64(time.Since(flowStart).Nanoseconds()) / 1e6
				samples <- s
				completed.Add(1)
			}
		}(w)
	}

	suiteStart := time.Now()
	close(startGate)
	wg.Wait()
	elapsed := time.Since(suiteStart)
	close(samples)

	flowLatencies := make([]float64, 0, cfg.TotalFlows)
	postLatencies := make([]float64, 0, cfg.TotalFlows)
	replayLatencies := make([]float64, 0, cfg.TotalFlows/4)
	velLatencies := make([]float64, 0, cfg.TotalFlows)

	var tm ThroughputMetrics
	tm.ElapsedMs = round3(float64(elapsed.Nanoseconds()) / 1e6)
	tm.CompletedFlows = completed.Load()

	for s := range samples {
		tm.TotalHTTPRequests += s.httpCalls
		flowLatencies = append(flowLatencies, s.flowMs)
		postLatencies = append(postLatencies, s.postMs)
		if s.hasReplay {
			replayLatencies = append(replayLatencies, s.replayMs)
		}
		if s.hasVel {
			velLatencies = append(velLatencies, s.velMs)
		}
		if s.settled {
			tm.PaymentsSettled++
		}
		if s.replayOK {
			tm.ReplaysVerified++
		}
		if s.velOK {
			tm.VelocityVerified++
		}
		if s.status429 {
			tm.RateLimited429Count++
		}
		if s.status409 {
			tm.OCCConflict409Count++
		}
		if s.status5xx {
			tm.Server5xxErrors++
		}
		if s.transportErr {
			tm.TransportErrors++
		}
	}

	if elapsed.Seconds() > 0 {
		tm.HTTPRequestsPerSec = round3(float64(tm.TotalHTTPRequests) / elapsed.Seconds())
		tm.FlowsPerSec = round3(float64(tm.CompletedFlows) / elapsed.Seconds())
	}

	fullStats := ComputeLatencyPercentiles(flowLatencies)
	postStats := ComputeLatencyPercentiles(postLatencies)
	replayStats := ComputeLatencyPercentiles(replayLatencies)
	velStats := ComputeLatencyPercentiles(velLatencies)

	gate := SLAGateVerdict{
		ZeroServerCrashes:  tm.Server5xxErrors == 0,
		ZeroNetworkDrops:   tm.TransportErrors == 0,
		P95WithinBudget:    fullStats.P95Ms <= cfg.P95BudgetMs,
		P99WithinBudget:    fullStats.P99Ms <= cfg.P99BudgetMs,
		ThroughputMetFloor: tm.HTTPRequestsPerSec >= cfg.MinThroughputRPS,
		ObservedP95Budget:  cfg.P95BudgetMs,
		ObservedP99Budget:  cfg.P99BudgetMs,
		MinThroughputRPS:   cfg.MinThroughputRPS,
	}
	gate.Passed = gate.ZeroServerCrashes && gate.ZeroNetworkDrops && gate.P95WithinBudget && gate.P99WithinBudget && gate.ThroughputMetFloor
	if !gate.Passed {
		gate.FailureReason = fmt.Sprintf("5xx=%d drops=%d p95=%.2fms(limit=%.2f) p99=%.2fms(limit=%.2f) rps=%.1f(min=%.1f)",
			tm.Server5xxErrors, tm.TransportErrors, fullStats.P95Ms, cfg.P95BudgetMs, fullStats.P99Ms, cfg.P99BudgetMs, tm.HTTPRequestsPerSec, cfg.MinThroughputRPS)
	}

	return BaselineReport{
		SchemaVersion:   "novaris_day33_go_baseline_v1",
		CapturedAtUTC:   time.Now().UTC().Format(time.RFC3339),
		Outcome:         "Baseline latency/throughput captured.",
		Config:          cfg,
		Throughput:      tm,
		FullFlowLatency: fullStats,
		PaymentLatency:  postStats,
		ReplayLatency:   replayStats,
		VelocityLatency: velStats,
		SLAGate:         gate,
	}, nil
}

// SaveBaselineArtifacts writes deterministic JSON & Markdown baseline files into `dir`
// (creating parent folders automatically). Returning both absolute/relative written paths.
func SaveBaselineArtifacts(dir, prefix string, report BaselineReport) (string, string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", fmt.Errorf("loadbaseline: mkdir %s failed: %w", dir, err)
	}
	if prefix == "" {
		prefix = "go_baseline_latest"
	}

	jsonPath := filepath.Join(dir, prefix+".json")
	mdPath := filepath.Join(dir, prefix+"_summary.md")

	rawJSON, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", "", fmt.Errorf("loadbaseline: marshal report failed: %w", err)
	}
	if err := os.WriteFile(jsonPath, append(rawJSON, '\n'), 0o644); err != nil {
		return "", "", fmt.Errorf("loadbaseline: write JSON baseline failed: %w", err)
	}

	md := renderMarkdownSummary(report)
	if err := os.WriteFile(mdPath, []byte(md), 0o644); err != nil {
		return "", "", fmt.Errorf("loadbaseline: write MD baseline failed: %w", err)
	}

	return jsonPath, mdPath, nil
}

// LoadBaselineReport loads and parses a saved JSON baseline artifact cleanly from disk.
func LoadBaselineReport(path string) (BaselineReport, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return BaselineReport{}, fmt.Errorf("loadbaseline: read %s failed: %w", path, err)
	}
	var report BaselineReport
	if err := json.Unmarshal(raw, &report); err != nil {
		return BaselineReport{}, fmt.Errorf("loadbaseline: unmarshal %s failed: %w", path, err)
	}
	return report, nil
}

// CompareBaselines checks whether a candidate load run stayed within acceptable latency bounds
// relative to the saved Day 33 baseline (e.g. `maxP95RegressionPct = 20.0` allows +20% jitter).
func CompareBaselines(baseline, candidate BaselineReport, maxP95RegressionPct float64) RegressionComparison {
	if maxP95RegressionPct <= 0 {
		maxP95RegressionPct = 25.0
	}

	baseP95 := baseline.FullFlowLatency.P95Ms
	candP95 := candidate.FullFlowLatency.P95Ms
	var p95Delta float64
	if baseP95 > 0 {
		p95Delta = round3(((candP95 - baseP95) / baseP95) * 100.0)
	}

	baseRPS := baseline.Throughput.HTTPRequestsPerSec
	candRPS := candidate.Throughput.HTTPRequestsPerSec
	var rpsDelta float64
	if baseRPS > 0 {
		rpsDelta = round3(((candRPS - baseRPS) / baseRPS) * 100.0)
	}

	passed := candidate.Throughput.Server5xxErrors == 0 && p95Delta <= maxP95RegressionPct
	status := "WITHIN_BUDGET"
	if !passed {
		status = "REGRESSION_DETECTED"
	}

	return RegressionComparison{
		Passed:              passed,
		BaselineP95Ms:       baseP95,
		CandidateP95Ms:      candP95,
		P95DeltaPct:         p95Delta,
		BaselineHTTPPerSec:  baseRPS,
		CandidateHTTPPerSec: candRPS,
		RPSDeltaPct:         rpsDelta,
		MaxAllowedP95Pct:    maxP95RegressionPct,
		Summary: fmt.Sprintf("%s: P95 baseline=%.2fms -> candidate=%.2fms (delta=%+.1f%%, limit=+%.1f%%) | HTTP RPS=%.1f -> %.1f (%+.1f%%)",
			status, baseP95, candP95, p95Delta, maxP95RegressionPct, baseRPS, candRPS, rpsDelta),
	}
}

func renderMarkdownSummary(r BaselineReport) string {
	return fmt.Sprintf(`# NOVARIS Day 33 — Captured Go Full-Transaction-Flow Baseline Report

- **Captured At (UTC):** `+"`%s`"+`
- **Profile:** `+"`%s`"+` (`+"`%s`"+`, Workers=`+"`%d`"+`, Flows=`+"`%d`"+`)
- **Outcome:** **%s** (`+"`SLAGate.Passed=%v`"+`)

## Throughput Snapshot
| Metric | Value |
| :--- | :---: |
| Total HTTP Requests Executed | `+"`%d`"+` |
| **HTTP Throughput (RPS)** | **%.2f req/s** |
| **Full-Flow Throughput** | **%.2f flows/s** |
| Payments Settled (`+"`200 OK`"+`) | `+"`%d`"+` |
| Idempotent Replays Verified (`+"`Idempotent-Replayed: true`"+`) | `+"`%d`"+` |
| Velocity Feature Queries (`+"`GET /v1/features/velocity`"+`) | `+"`%d`"+` |
| HTTP 5xx Server Crashes | `+"`%d`"+` |

## Latency Percentiles (Milliseconds)
| Operation | Min | Avg | P50 | P90 | P95 | P99 | Max |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **Full Transaction Flow** | %.3f | %.3f | %.3f | %.3f | **%.3f** | **%.3f** | %.3f |
| **POST /v1/payments** | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f |
| **Idempotent Replay** | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f |
| **GET /v1/features/velocity** | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f |
`,
		r.CapturedAtUTC,
		r.Config.Profile, r.Config.ProcessingMode, r.Config.Workers, r.Config.TotalFlows,
		r.Outcome, r.SLAGate.Passed,
		r.Throughput.TotalHTTPRequests,
		r.Throughput.HTTPRequestsPerSec,
		r.Throughput.FlowsPerSec,
		r.Throughput.PaymentsSettled,
		r.Throughput.ReplaysVerified,
		r.Throughput.VelocityVerified,
		r.Throughput.Server5xxErrors,
		r.FullFlowLatency.MinMs, r.FullFlowLatency.AvgMs, r.FullFlowLatency.P50Ms, r.FullFlowLatency.P90Ms, r.FullFlowLatency.P95Ms, r.FullFlowLatency.P99Ms, r.FullFlowLatency.MaxMs,
		r.PaymentLatency.MinMs, r.PaymentLatency.AvgMs, r.PaymentLatency.P50Ms, r.PaymentLatency.P90Ms, r.PaymentLatency.P95Ms, r.PaymentLatency.P99Ms, r.PaymentLatency.MaxMs,
		r.ReplayLatency.MinMs, r.ReplayLatency.AvgMs, r.ReplayLatency.P50Ms, r.ReplayLatency.P90Ms, r.ReplayLatency.P95Ms, r.ReplayLatency.P99Ms, r.ReplayLatency.MaxMs,
		r.VelocityLatency.MinMs, r.VelocityLatency.AvgMs, r.VelocityLatency.P50Ms, r.VelocityLatency.P90Ms, r.VelocityLatency.P95Ms, r.VelocityLatency.P99Ms, r.VelocityLatency.MaxMs,
	)
}
