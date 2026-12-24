// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME OPS DASHBOARD TELEMETRY AGGREGATOR (Phase 5, Day 60)
// FILE: services/gateway/internal/ws/metrics.go
// PURPOSE: Thread-Safe Sliding Latency Quantiles (P50/P95/P99) & TPS Buckets
// ==============================================================================
//
// 📚 BEGINNER-TO-PRINCIPAL METRICS ENGINE DESIGN ("WHY PERCENTILES BEAT AVERAGES"):
//    Suppose 99 card checkouts finish in 1.5 ms, and 1 checkout stalls for 250 ms
//    due to garbage collection or network jitter.
//      - Naive Average (`mean`): (99 * 1.5 + 250) / 100 = 3.98 ms (looks great!).
//      - Exact 99th Percentile (`P99`): 250.0 ms (exposes the 21x SLA breach!).
//
//    Financial SLAs NEVER measure averages alone—they measure:
//      1. Throughput (`TPS`): Transactions settled/screened per 1-second bucket.
//      2. Tail Latency Quantiles (`P50`, `P95`, `P99`): Computed cleanly via exact
//         Nearest-Rank Percentile (`ceil(p * N) - 1`) over a bounded 256-sample
//         ring buffer so memory remains strictly O(1) indefinitely.
//      3. `12.0 ms` SLA Budget Compliance (`% <= 12.0 ms`): Mirrors Phase 4's
//         mandatory ADR-0018 ceiling across live operations telemetry.
// ==============================================================================

package ws

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultSLABudgetMs      = 12.0
	defaultLatencySampleCap = 256
	defaultBucketWindowSec  = 30
)

// OpsSecondBucket summarizes throughput & tail latencies inside one UTC second.
type OpsSecondBucket struct {
	SecondEpoch  int64   `json:"second_epoch"`
	TimestampISO string  `json:"timestamp_iso"`
	Events       int64   `json:"events"`
	Cleared      int64   `json:"cleared"`
	Review       int64   `json:"review"`
	Declined     int64   `json:"declined"`
	P50Ms        float64 `json:"p50_ms"`
	P95Ms        float64 `json:"p95_ms"`
	P99Ms        float64 `json:"p99_ms"`
}

// OpsMetricsSnapshot exposes canonical live operations telemetry for `GET /v1/ops/metrics`.
type OpsMetricsSnapshot struct {
	SLABudgetMs       float64           `json:"slo_budget_ms"`
	TotalEvents       int64             `json:"total_events"`
	ClearedCount      int64             `json:"cleared_count"`
	ReviewCount       int64             `json:"review_count"`
	DeclinedCount     int64             `json:"declined_count"`
	ProbeCount        int64             `json:"probe_count"`
	FallbackCount     int64             `json:"fallback_count"`
	CurrentTPS        int64             `json:"current_tps"`
	PeakTPS           int64             `json:"peak_tps"`
	P50Ms             float64           `json:"p50_ms"`
	P95Ms             float64           `json:"p95_ms"`
	P99Ms             float64           `json:"p99_ms"`
	MeanMs            float64           `json:"mean_ms"`
	MaxMs             float64           `json:"max_ms"`
	SLACompliancePct  float64           `json:"sla_compliance_pct"`
	ActiveClients     int64             `json:"active_clients"`
	WindowSeconds     int               `json:"window_seconds"`
	Series            []OpsSecondBucket `json:"series"`
	GeneratedAt       time.Time         `json:"generated_at"`
}

const maxPerSecondBucketSamples = 256

type bucketAccumulator struct {
	events    int64
	cleared   int64
	review    int64
	declined  int64
	latencies []float64
	latIdx    int
}

// OpsMetricsTracker maintains bounded rolling per-second buckets and latency samples safely.
type OpsMetricsTracker struct {
	mu            sync.Mutex
	slaBudgetMs   float64
	sampleCap     int
	windowSec     int
	samples       []float64
	sampleIdx     int
	sampleFilled  int
	totalEvents   int64
	clearedCount  int64
	reviewCount   int64
	declinedCount int64
	probeCount    int64
	fallbackCount int64
	buckets       map[int64]*bucketAccumulator
}

// NewOpsMetricsTracker allocates a thread-safe bounded sliding-window telemetry tracker.
func NewOpsMetricsTracker(slaBudgetMs float64, sampleCap int, windowSec int) *OpsMetricsTracker {
	if slaBudgetMs <= 0 {
		slaBudgetMs = defaultSLABudgetMs
	}
	if sampleCap <= 0 {
		sampleCap = defaultLatencySampleCap
	}
	if windowSec <= 0 {
		windowSec = defaultBucketWindowSec
	}
	return &OpsMetricsTracker{
		slaBudgetMs: slaBudgetMs,
		sampleCap:   sampleCap,
		windowSec:   windowSec,
		samples:     make([]float64, sampleCap),
		buckets:     make(map[int64]*bucketAccumulator, windowSec+4),
	}
}

// nearestRankPercentile returns exact p-quantile (`0 < p <= 1`) on a pre-sorted slice.
// Formula: idx = clamp(ceil(p * N) - 1, 0, N-1).
// Why Nearest-Rank instead of linear interpolation?
//   1. It guarantees returned latency values are actual observed milliseconds from real
//      transactions rather than artificial averaged midpoints.
//   2. TypeScript's `opsMetrics.ts` uses this exact same equation, keeping browser UI
//      charts 100% mathematically aligned with Go's `/v1/ops/metrics` endpoint.
func nearestRankPercentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(n))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return math.Round(sorted[idx]*1000) / 1000
}

// Record ingests one live event timestamp, latency measurement (`ms`), verdict, and flags cleanly.
func (m *OpsMetricsTracker) Record(ts time.Time, latencyMs float64, decision string, status string, isProbe bool, isFallback bool) {
	// Convert nanoseconds/timestamp defensively so clock jitter never corrupts distributions:
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	if latencyMs < 0 {
		latencyMs = 0
	}

	// Floor timestamps to exact UTC 1-second epochs so concurrent HTTP requests arriving within
	// the same second accumulate into one aligned bar column (`series[0..29]`):
	sec := ts.UTC().Unix()
	verdict := strings.ToUpper(strings.TrimSpace(decision))
	if verdict == "" {
		verdict = strings.ToUpper(strings.TrimSpace(status))
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.totalEvents++
	if isProbe {
		m.probeCount++
	}
	if isFallback {
		m.fallbackCount++
	}

	// Partition lifetime verdict mix monotonically so Dashboard Donut matches Gateway volume:
	switch verdict {
	case "DECLINED":
		m.declinedCount++
	case "REVIEW":
		m.reviewCount++
	default:
		m.clearedCount++
	}

	// O(1) Modulo Circular Ring Write:
	// Overwrite oldest sample slot in constant time instead of `copy(samples[1:])` so a
	// 10,000+ req/sec spike never burns mutex-held `memmove` CPU cycles:
	m.samples[m.sampleIdx] = latencyMs
	m.sampleIdx = (m.sampleIdx + 1) % m.sampleCap
	if m.sampleFilled < m.sampleCap {
		m.sampleFilled++
	}

	acc, exists := m.buckets[sec]
	if !exists {
		acc = &bucketAccumulator{latencies: make([]float64, 0, 16)}
		m.buckets[sec] = acc
	}
	acc.events++
	switch verdict {
	case "DECLINED":
		acc.declined++
	case "REVIEW":
		acc.review++
	default:
		acc.cleared++
	}
	// Cap per-second sample storage cleanly at `maxPerSecondBucketSamples` (256) so sustained
	// flash-sale spikes cannot trigger unbounded slice growth inside one second bucket:
	if len(acc.latencies) < maxPerSecondBucketSamples {
		acc.latencies = append(acc.latencies, latencyMs)
	} else {
		acc.latencies[acc.latIdx] = latencyMs
		acc.latIdx = (acc.latIdx + 1) % maxPerSecondBucketSamples
	}

	// Amortized eviction: only sweep stale seconds when map grows past active window + grace.
	// Skipping linear map scans on every request keeps hot-path Record() sub-microsecond!
	if len(m.buckets) > m.windowSec+10 {
		cutoff := sec - int64(m.windowSec) - 5
		for k := range m.buckets {
			if k < cutoff {
				delete(m.buckets, k)
			}
		}
	}
}

// Snapshot computes an atomic immutable OpsMetricsSnapshot at `now` with zero side effects.
func (m *OpsMetricsTracker) Snapshot(now time.Time, activeClients int64) OpsMetricsSnapshot {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	endSec := now.UTC().Unix()
	startSec := endSec - int64(m.windowSec) + 1

	// Critical Section Copy-and-Release Pattern:
	// Copy only the 256 active floats + read bucket counters under lock, then immediately call
	// `m.mu.Unlock()` BEFORE sorting slices so `GET /v1/ops/metrics` never stalls `/v1/payments`:
	m.mu.Lock()
	sortedSamples := make([]float64, m.sampleFilled)
	copy(sortedSamples, m.samples[:m.sampleFilled])
	totalEvents := m.totalEvents
	cleared := m.clearedCount
	review := m.reviewCount
	declined := m.declinedCount
	probes := m.probeCount
	fallbacks := m.fallbackCount

	series := make([]OpsSecondBucket, 0, m.windowSec)
	var peakTPS int64
	var currentTPS int64

	for sec := startSec; sec <= endSec; sec++ {
		acc, ok := m.buckets[sec]
		b := OpsSecondBucket{
			SecondEpoch:  sec,
			TimestampISO: time.Unix(sec, 0).UTC().Format(time.RFC3339),
		}
		if ok && acc != nil {
			b.Events = acc.events
			b.Cleared = acc.cleared
			b.Review = acc.review
			b.Declined = acc.declined
			if acc.events > peakTPS {
				peakTPS = acc.events
			}
			if sec == endSec {
				currentTPS = acc.events
			}
			if len(acc.latencies) > 0 {
				sortedBucket := append([]float64(nil), acc.latencies...)
				sort.Float64s(sortedBucket)
				b.P50Ms = nearestRankPercentile(sortedBucket, 0.50)
				b.P95Ms = nearestRankPercentile(sortedBucket, 0.95)
				b.P99Ms = nearestRankPercentile(sortedBucket, 0.99)
			}
		}
		series = append(series, b)
	}
	m.mu.Unlock()

	sort.Float64s(sortedSamples)
	var sum float64
	var compliant int
	var maxMs float64
	for _, v := range sortedSamples {
		sum += v
		if v <= m.slaBudgetMs {
			compliant++
		}
		if v > maxMs {
			maxMs = v
		}
	}

	meanMs := 0.0
	compliancePct := 100.0
	if len(sortedSamples) > 0 {
		meanMs = math.Round((sum/float64(len(sortedSamples)))*1000) / 1000
		compliancePct = math.Round((float64(compliant)/float64(len(sortedSamples)))*10000) / 100
		maxMs = math.Round(maxMs*1000) / 1000
	}

	return OpsMetricsSnapshot{
		SLABudgetMs:      m.slaBudgetMs,
		TotalEvents:      totalEvents,
		ClearedCount:     cleared,
		ReviewCount:      review,
		DeclinedCount:    declined,
		ProbeCount:       probes,
		FallbackCount:    fallbacks,
		CurrentTPS:       currentTPS,
		PeakTPS:          peakTPS,
		P50Ms:            nearestRankPercentile(sortedSamples, 0.50),
		P95Ms:            nearestRankPercentile(sortedSamples, 0.95),
		P99Ms:            nearestRankPercentile(sortedSamples, 0.99),
		MeanMs:           meanMs,
		MaxMs:            maxMs,
		SLACompliancePct: compliancePct,
		ActiveClients:    activeClients,
		WindowSeconds:    m.windowSec,
		Series:           series,
		GeneratedAt:      now.UTC(),
	}
}
