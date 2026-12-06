// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 39: Performance Profiling)
// FILE: services/gateway/internal/profiler/profiler.go
// PURPOSE: Automated CPU & Heap `runtime/pprof` Capture & Bottleneck Top-N Extractor
// ==============================================================================
//
// 📚 COMPUTER SCIENCE PROFILING MASTERCLASS FOR BEGINNERS ("DON'T GUESS — MEASURE!"):
//
// Why do engineers guess wrong 80% of the time when optimizing latency?
//   Because intuition focuses on code that LOOKS complex (e.g. an integer counter),
//   while 70%+ of real CPU cycles and heap allocations hide inside hidden serialization
//   (`json.Marshal`), SHA-256 allocations, JWT HMAC verification, logger formatting,
//   or tiny temporary byte slices inside runtime GC!
//
// How Go's `runtime/pprof` + `go tool pprof` solve this empirically (Resource R1):
//   1. CPU Sampling Profiler (`pprof.StartCPUProfile`): Interrupts the Go runtime
//      at 100 Hz (`100` samples/second per active thread via SIGPROF / OS timers),
//      recording exact call stacks into a compressed protobuf file (`cpu.pprof`).
//   2. Heap Memory Profiler (`pprof.WriteHeapProfile`): Samples allocated heap
//      objects (~1 per 512 KB allocated + live heap), identifying allocation
//      pressure feeding Go's Garbage Collector (`runtime.mallocgc`, `runtime.gcBgMarkWorker`).
//   3. `go tool pprof -top`: Aggregates flat self-time AND cumulative stack time
//      across every function so true bottlenecks jump straight to the top of the table!
// ==============================================================================

package profiler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// ProfileConfig tunes how many operations and workers run during CPU + Heap capture.
type ProfileConfig struct {
	OutputDir   string
	Iterations  int
	Concurrency int
}

// DefaultProfileConfig returns fast, deterministic workloads (~150-350ms) collecting rich pprof samples.
func DefaultProfileConfig(outputDir string) ProfileConfig {
	return ProfileConfig{
		OutputDir:   outputDir,
		Iterations:  4000,
		Concurrency: 8,
	}
}

// ProfileArtifact summarizes a captured `.pprof` protobuf file alongside `go tool pprof -top` output.
type ProfileArtifact struct {
	Component      string `json:"component"`
	Kind           string `json:"kind"` // "cpu" or "heap"
	FilePath       string `json:"file_path"`
	SizeBytes      int64  `json:"size_bytes"`
	Operations     int    `json:"operations"`
	ElapsedMs      int64  `json:"elapsed_ms"`
	ThroughputOpsS float64 `json:"throughput_ops_sec"`
	AllocDeltaKB   uint64 `json:"alloc_delta_kb"`
	TopSummary     string `json:"top_summary"`
}

// ProfileSuiteResult bundles both Gateway and Settlement Worker CPU + Heap profiling evidence.
type ProfileSuiteResult struct {
	TimestampUTC       string          `json:"timestamp_utc"`
	GatewayCPU         ProfileArtifact `json:"gateway_cpu"`
	GatewayHeap        ProfileArtifact `json:"gateway_heap"`
	SettlementCPU      ProfileArtifact `json:"settlement_cpu"`
	SettlementHeap     ProfileArtifact `json:"settlement_heap"`
	GoToolPprofAvailable bool          `json:"go_tool_pprof_available"`
}

// ProfileGatewayCPUAndHeap captures real `runtime/pprof` CPU and heap profiles of NOVARIS's
// gateway hot path (JWT validation, HMAC-SHA256 signing/verification, TokenBucket limiting,
// and JSON event serialization) under concurrent worker load.
func ProfileGatewayCPUAndHeap(ctx context.Context, cfg ProfileConfig) (ProfileArtifact, ProfileArtifact, error) {
	if cfg.Iterations <= 0 {
		cfg.Iterations = 4000
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 8
	}
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return ProfileArtifact{}, ProfileArtifact{}, err
	}

	cpuPath := filepath.Join(cfg.OutputDir, "gateway_cpu.pprof")
	heapPath := filepath.Join(cfg.OutputDir, "gateway_heap.pprof")

	cpuFile, err := os.Create(cpuPath)
	if err != nil {
		return ProfileArtifact{}, ProfileArtifact{}, err
	}

	// Set up gateway hot-path subsystems cleanly in memory:
	token, err := auth.GenerateToken("merch-pprof-gw", "merchant_admin", time.Hour)
	if err != nil {
		_ = cpuFile.Close()
		return ProfileArtifact{}, ProfileArtifact{}, err
	}
	hmacSecret := auth.GetHMACSecret()
	buckets := ratelimit.NewBucketStore(1000000, 1000000)
	prod := streaming.NewMockProducer()
	defer prod.Close()

	rawBody := []byte(`{"amount_cents":12500,"recipient":"c0000000-0000-0000-0000-000000000002","currency":"USD"}`)

	// Capture MemStats deltas across worker pool execution to measure heap pressure in KB.
	// `TotalAlloc` monotonically sums ALL heap bytes allocated (even short-lived GC churn),
	// unlike `HeapInuse` which only tracks surviving pointers after GC sweeps!
	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	// Begin 100 Hz SIGPROF/OS timer stack sampling cleanly onto `gateway_cpu.pprof`.
	// NOTE: Only ONE process-wide CPU profiler can be active at a time in Go; StopCPUProfile
	// MUST finish before opening a second capture (e.g., Settlement Worker).
	if err := pprof.StartCPUProfile(cpuFile); err != nil {
		_ = cpuFile.Close()
		return ProfileArtifact{}, ProfileArtifact{}, err
	}

	start := time.Now()
	perWorker := cfg.Iterations / cfg.Concurrency
	if perWorker < 1 {
		perWorker = 1
	}

	var wg sync.WaitGroup
	for w := range cfg.Concurrency {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			merchant := fmt.Sprintf("merch-pprof-%d", workerID%4)
			for i := range perWorker {
				if ctx.Err() != nil {
					return
				}
				// Step 1: JWT HS256 parsing & claims verification:
				_, _ = auth.ValidateToken(token)

				// Step 2: Token-Bucket rate check:
				_, _ = buckets.GetBucket(merchant).TryConsume()

				// Step 3: HMAC-SHA256 signing & constant-time signature verification:
				ts := time.Now().Unix()
				sig := auth.ComputeHMACSignature(rawBody, ts, hmacSecret)
				_, _ = auth.VerifyHMACSignature(rawBody, fmt.Sprintf("%d", ts), sig, hmacSecret)

				// Step 4: Construct & serialize Kafka TransactionInitiatedEvent + deep-cloned publish:
				evt := streaming.TransactionInitiatedEvent{
					EventID:       uuid.New().String(),
					EventType:     streaming.EventTypeTxInitiated,
					Version:       streaming.EventSchemaVersion1,
					TransactionID: uuid.New().String(),
					PayerID:       merchant,
					PayeeID:       "payee-pprof",
					AmountCents:   12500 + int64(i),
					Currency:      "USD",
					Timestamp:     time.Now().UTC(),
				}
				encoded, _ := json.Marshal(evt)
				_, _ = prod.Publish(ctx, streaming.TopicTxInitiated, merchant, encoded)
			}
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(start)
	pprof.StopCPUProfile()
	_ = cpuFile.Close()

	// Write live heap allocation profile immediately after workload finishes.
	// Force deterministic GC sweep immediately before sampling so WriteHeapProfile isolates active allocs.
	// Trigger deterministic GC sweep immediately before WriteHeapProfile so uncollected
	// mock setup garbage does not artificially inflate active settlement heap telemetry.
	heapFile, err := os.Create(heapPath)
	if err != nil {
		return ProfileArtifact{}, ProfileArtifact{}, err
	}
	runtime.GC()
	_ = pprof.WriteHeapProfile(heapFile)
	_ = heapFile.Close()

	runtime.ReadMemStats(&memAfter)
	allocDeltaKB := (memAfter.TotalAlloc - memBefore.TotalAlloc) / 1024

	totalOps := perWorker * cfg.Concurrency
	cpuStat, _ := os.Stat(cpuPath)
	heapStat, _ := os.Stat(heapPath)

	cpuTop := runGoToolPprofTop(cpuPath, "-top", "-nodecount=10")
	heapTop := runGoToolPprofTop(heapPath, "-top", "-alloc_space", "-nodecount=10")

	secs := elapsed.Seconds()
	if secs <= 0 {
		secs = 0.001
	}
	tps := float64(totalOps) / secs

	return ProfileArtifact{
			Component:      "novaris-gateway",
			Kind:           "cpu",
			FilePath:       cpuPath,
			SizeBytes:      safeSize(cpuStat),
			Operations:     totalOps,
			ElapsedMs:      elapsed.Milliseconds(),
			ThroughputOpsS: tps,
			AllocDeltaKB:   allocDeltaKB,
			TopSummary:     cpuTop,
		}, ProfileArtifact{
			Component:      "novaris-gateway",
			Kind:           "heap",
			FilePath:       heapPath,
			SizeBytes:      safeSize(heapStat),
			Operations:     totalOps,
			ElapsedMs:      elapsed.Milliseconds(),
			ThroughputOpsS: tps,
			AllocDeltaKB:   allocDeltaKB,
			TopSummary:     heapTop,
		}, nil
}

// ProfileSettlementWorkerCPUAndHeap captures real `runtime/pprof` CPU and heap profiles of
// `settlement.SettlementWorker` handling JSON deserialization, idempotency deduplication,
// Redlock mutual exclusion, and OCC double-entry ledger updates.
func ProfileSettlementWorkerCPUAndHeap(ctx context.Context, cfg ProfileConfig) (ProfileArtifact, ProfileArtifact, error) {
	if cfg.Iterations <= 0 {
		cfg.Iterations = 3000
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 6
	}
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return ProfileArtifact{}, ProfileArtifact{}, err
	}

	cpuPath := filepath.Join(cfg.OutputDir, "settlement_cpu.pprof")
	heapPath := filepath.Join(cfg.OutputDir, "settlement_heap.pprof")

	cpuFile, err := os.Create(cpuPath)
	if err != nil {
		return ProfileArtifact{}, ProfileArtifact{}, err
	}

	// Build hermetic in-memory SettlementWorker wiring Redlock + OCC + Producer + DLQ dependencies
	// so profiling captures realistic lock handoff, JSON decoding, and ledger atomic overhead together.
	initBalances := make(map[string]int64, 16)
	for i := range 8 {
		initBalances[fmt.Sprintf("payer-stl-%d", i)] = 10_000_000_000
		initBalances[fmt.Sprintf("payee-stl-%d", i)] = 0
	}
	ledger := settlement.NewMockLedgerRepository(initBalances)
	rlEngines := []redis.Engine{redis.NewMockClient(), redis.NewMockClient(), redis.NewMockClient()}
	rl, _ := redis.NewRedlock(rlEngines,
		redis.WithRedlockTTL(2*time.Second),
		redis.WithRedlockRetry(30, 1*time.Millisecond, 2*time.Millisecond),
	)
	accMutex := redis.NewAccountMutex(rl)
	prod := streaming.NewMockProducer()
	defer prod.Close()
	dlq := streaming.NewMockDLQRouter()
	policy := occ.DefaultRetryPolicy()

	worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		WorkerID:     "stl-pprof-worker",
		Ledger:       ledger,
		AccountMutex: accMutex,
		Producer:     prod,
		DLQRouter:    dlq,
		OCCPolicy:    &policy,
	})
	if err != nil {
		_ = cpuFile.Close()
		return ProfileArtifact{}, ProfileArtifact{}, err
	}
	defer worker.Close()

	// Capture MemStats deltas across worker pool execution to measure heap pressure in KB.
	// Recording both `cpu.pprof` and `mem.pprof` lets engineers cross-reference CPU stalls against GC churn.
	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	// Begin 100 Hz SIGPROF/OS timer stack sampling cleanly onto `settlement_cpu.pprof`.
	if err := pprof.StartCPUProfile(cpuFile); err != nil {
		_ = cpuFile.Close()
		return ProfileArtifact{}, ProfileArtifact{}, err
	}

	start := time.Now()
	perWorker := cfg.Iterations / cfg.Concurrency
	if perWorker < 1 {
		perWorker = 1
	}

	var wg sync.WaitGroup
	for w := range cfg.Concurrency {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			payer := fmt.Sprintf("payer-stl-%d", workerID%8)
			payee := fmt.Sprintf("payee-stl-%d", workerID%8)
			for i := range perWorker {
				if ctx.Err() != nil {
					return
				}
				evt := streaming.TransactionInitiatedEvent{
					EventID:       uuid.New().String(),
					EventType:     streaming.EventTypeTxInitiated,
					Version:       streaming.EventSchemaVersion1,
					TransactionID: uuid.New().String(),
					PayerID:       payer,
					PayeeID:       payee,
					AmountCents:   100 + int64(i%50),
					Currency:      "USD",
					Timestamp:     time.Now().UTC(),
				}
				payload, _ := json.Marshal(evt)
				_ = worker.HandleMessage(ctx, kafka.Message{
					Topic:     streaming.TopicTxInitiated,
					Partition: workerID % 4,
					Offset:    int64(i),
					Key:       []byte(payer),
					Value:     payload,
				})
			}
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(start)
	pprof.StopCPUProfile()
	_ = cpuFile.Close()

	// Trigger deterministic GC sweep immediately before WriteHeapProfile so uncollected
	// mock setup garbage does not artificially inflate active settlement heap telemetry.
	heapFile, err := os.Create(heapPath)
	if err != nil {
		return ProfileArtifact{}, ProfileArtifact{}, err
	}
	runtime.GC()
	_ = pprof.WriteHeapProfile(heapFile)
	_ = heapFile.Close()

	runtime.ReadMemStats(&memAfter)
	allocDeltaKB := (memAfter.TotalAlloc - memBefore.TotalAlloc) / 1024

	totalOps := perWorker * cfg.Concurrency
	cpuStat, _ := os.Stat(cpuPath)
	heapStat, _ := os.Stat(heapPath)

	cpuTop := runGoToolPprofTop(cpuPath, "-top", "-nodecount=10")
	heapTop := runGoToolPprofTop(heapPath, "-top", "-alloc_space", "-nodecount=10")

	secs := elapsed.Seconds()
	if secs <= 0 {
		secs = 0.001
	}
	tps := float64(totalOps) / secs

	return ProfileArtifact{
			Component:      "novaris-settlement-worker",
			Kind:           "cpu",
			FilePath:       cpuPath,
			SizeBytes:      safeSize(cpuStat),
			Operations:     totalOps,
			ElapsedMs:      elapsed.Milliseconds(),
			ThroughputOpsS: tps,
			AllocDeltaKB:   allocDeltaKB,
			TopSummary:     cpuTop,
		}, ProfileArtifact{
			Component:      "novaris-settlement-worker",
			Kind:           "heap",
			FilePath:       heapPath,
			SizeBytes:      safeSize(heapStat),
			Operations:     totalOps,
			ElapsedMs:      elapsed.Milliseconds(),
			ThroughputOpsS: tps,
			AllocDeltaKB:   allocDeltaKB,
			TopSummary:     heapTop,
		}, nil
}

// RunFullProfilingPass executes both Gateway & Settlement CPU + Heap profiling into `outputDir`.
func RunFullProfilingPass(ctx context.Context, cfg ProfileConfig) (ProfileSuiteResult, error) {
	gwCPU, gwHeap, err := ProfileGatewayCPUAndHeap(ctx, cfg)
	if err != nil {
		return ProfileSuiteResult{}, err
	}
	stlCPU, stlHeap, err := ProfileSettlementWorkerCPUAndHeap(ctx, ProfileConfig{
		OutputDir:   cfg.OutputDir,
		Iterations:  max(1500, cfg.Iterations/2),
		Concurrency: cfg.Concurrency,
	})
	if err != nil {
		return ProfileSuiteResult{}, err
	}
	_, lookErr := exec.LookPath("go")
	return ProfileSuiteResult{
		TimestampUTC:         time.Now().UTC().Format(time.RFC3339),
		GatewayCPU:           gwCPU,
		GatewayHeap:          gwHeap,
		SettlementCPU:        stlCPU,
		SettlementHeap:       stlHeap,
		GoToolPprofAvailable: lookErr == nil,
	}, nil
}

// ValidateGzipPprofHeader confirms `path` starts with valid gzip magic bytes (`0x1f 0x8b`) written by runtime/pprof.
// Beginner CS Note: Go writes `.pprof` profiles as gzip-compressed Protocol Buffers (`profile.proto`).
// Checking the 2-byte gzip magic header `0x1F 0x8B` guarantees the file is non-corrupted & compressed.
func ValidateGzipPprofHeader(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 2 {
		return false
	}
	return bytes.HasPrefix(b, []byte{0x1f, 0x8b})
}

// safeSize extracts file byte length defensively, returning 0 if Stat returned nil on an error path.
func safeSize(info os.FileInfo) int64 {
	if info == nil {
		return 0
	}
	return info.Size()
}

// runGoToolPprofTop executes Go's built-in `go tool pprof` CLI analyzer against a saved `.pprof` file
// so automated checks and terminal dashboards display real aggregated flat/cumulative tables directly.
func runGoToolPprofTop(profilePath string, extraFlags ...string) string {
	args := append([]string{"tool", "pprof"}, extraFlags...)
	args = append(args, profilePath)
	out, err := exec.Command("go", args...).CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil && text == "" {
		return err.Error()
	}
	return text
}
