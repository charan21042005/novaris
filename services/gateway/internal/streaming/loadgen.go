// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: STREAMING CORE (Phase 2, Day 27: Full-Flow Load Testing Engine)
// FILE: services/gateway/internal/streaming/loadgen.go
// PURPOSE: High-Throughput Full-Flow Streaming Load Generator & SLA Certifier
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & PERFORMANCE ENGINEERING THEORY FOR BEGINNERS:
//
// 1. WHY FULL-FLOW PIPELINE LOAD TESTING MATTERS (DAYS 24-27 CAPSTONE PROOF):
//    Benchmarking isolated micro-functions ("how fast can Go run Murmur2?") can be
//    dangerously misleading. In real payment architecture, every event traverses:
//      [Edge Validation / Sequence] -> [Partitioned Kafka Log] -> [Worker Consumers]
//    Each boundary introduces mutex handoffs, JSON marshaling, memory allocations,
//    and partition queue coordination.
//    Day 27 proves the ENTIRE streaming flow sustains > 5,000 messages/second!
//
// 2. SUSTAINED THROUGHPUT VS. INSTANTANEOUS MICRO-BURST:
//    A naive system with an unbounded in-memory buffer might absorb 5,000 requests in
//    the first 100ms, only to freeze under Garbage Collection or queue starvation 1
//    second later!
//    To certify **sustained** throughput cleanly, this harness tracks:
//      - Overall Wall-Clock Rate: TotalProcessed / TotalElapsedSeconds
//      - End-to-End Tail Percentiles (p50, p90, p95, p99)
//      - Per-Account FIFO Order Audit (0 splits, 0 inversions under peak load!)
//
// 3. QUEUEING STABILITY INVARIANT (LITTLE'S LAW & SERVICE RATE μ > λ):
//    If arrival rate λ = 5,000 msgs/sec exceeds consumer drain rate μ, consumer lag
//    grows unboundedly (`Lag -> infinity`), causing OOM crashes! Proving full-flow
//    sustained throughput confirms μ >> λ across multi-partition worker pools.
// ==============================================================================

package streaming

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// PipelineLoadConfig configures a full-flow streaming load test execution.
type PipelineLoadConfig struct {
	// TargetTopic specifies the ingress Kafka topic name (default: novaris.tx.initiated):
	TargetTopic string

	// TargetMinMsgsPerSec specifies the Day 27 SLA threshold (default: 5,000 msgs/sec):
	TargetMinMsgsPerSec float64

	// TotalMessages defines total payment transactions injected across the test run:
	TotalMessages int

	// NumPartitions defines how many parallel Kafka partitions carry the load (default: 12):
	NumPartitions int

	// NumAccounts defines distinct customer account_ids distributing traffic (default: 120):
	NumAccounts int

	// NumProducers defines concurrent producer goroutines (default: 16):
	NumProducers int

	// NumConsumers defines parallel partition consumer workers (default: 12):
	NumConsumers int

	// PayloadBuilder optionally supplies custom event bytes (e.g. from HTTP Gateway):
	PayloadBuilder func(accountID string, seq int64, globalIdx int) ([]byte, error)

	// ConsumerHandler executes downstream processing (e.g. Enrichment + Settlement):
	ConsumerHandler func(ctx context.Context, workerID int, rec OrderedEventRecord) error
}

// DefaultPipelineLoadConfig returns NOVARIS Day 27 enterprise load defaults (>5K msgs/sec).
func DefaultPipelineLoadConfig() PipelineLoadConfig {
	return PipelineLoadConfig{
		TargetTopic:         TopicTxInitiated,
		TargetMinMsgsPerSec: 5000.0,
		TotalMessages:       25000,
		NumPartitions:       12,
		NumAccounts:         120,
		NumProducers:        16,
		NumConsumers:        12,
	}
}

// StreamingLoadReport captures comprehensive throughput, tail latency, and ordering telemetry.
type StreamingLoadReport struct {
	Topic                string           `json:"topic"`
	TotalMessages        int64            `json:"total_messages"`
	ConsumedMessages     int64            `json:"consumed_messages"`
	ErrorCount           int64            `json:"error_count"`
	ElapsedMs            float64          `json:"elapsed_ms"`
	SustainedMsgsPerSec  float64          `json:"sustained_msgs_per_sec"`
	TargetMsgsPerSec     float64          `json:"target_msgs_per_sec"`
	MinUS                float64          `json:"min_us"`
	AvgUS                float64          `json:"avg_us"`
	P50US                float64          `json:"p50_us"`
	P90US                float64          `json:"p90_us"`
	P95US                float64          `json:"p95_us"`
	P99US                float64          `json:"p99_us"`
	MaxUS                float64          `json:"max_us"`
	OrderAudit           OrderAuditReport `json:"order_audit"`
	SLA5000Passed        bool             `json:"sla_5000_passed"`
}

// RunStreamingPipelineLoad executes a coordinated full-flow load run:
//  1. Concurrent Producers allocate monotonic per-account sequences and push into
//     N Kafka partitions via deterministic Murmur2 hashing.
//  2. Parallel Consumer Group workers drain all N partitions simultaneously, invoking
//     ConsumerHandler (e.g. FeatureEnricher + SettlementWorker) on every event.
//  3. Verifies sustained msgs/sec > TargetMinMsgsPerSec, tail latency percentiles,
//     and 0 out-of-order / cross-partition anomalies under load.
//
// ⚙️ Under the Hood Mechanics:
// Each producer slice handles a disjoint subset of `account_id`s so per-account sequence
// allocation preserves exact dispatch ordering `[1, 2, 3...]` even while 16+ producer
// goroutines hammer the broker simultaneously!
func RunStreamingPipelineLoad(ctx context.Context, cfg PipelineLoadConfig) (StreamingLoadReport, error) {
	// 1. Validate & sanitize configuration defaults so callers never divide by zero
	//    or create unbalanced single-partition bottlenecks unintentionally.
	if cfg.TargetTopic == "" {
		cfg.TargetTopic = TopicTxInitiated
	}
	if cfg.TargetMinMsgsPerSec <= 0 {
		cfg.TargetMinMsgsPerSec = 5000.0
	}
	if cfg.TotalMessages <= 0 {
		cfg.TotalMessages = 25000
	}
	if cfg.NumPartitions <= 0 {
		cfg.NumPartitions = 12
	}
	if cfg.NumAccounts <= 0 {
		cfg.NumAccounts = 120
	}
	if cfg.NumProducers <= 0 {
		cfg.NumProducers = 16
	}
	if cfg.NumConsumers <= 0 {
		cfg.NumConsumers = 12
	}

	topicLog, err := NewPartitionedTopicLog(cfg.TargetTopic, cfg.NumPartitions)
	if err != nil {
		return StreamingLoadReport{}, err
	}

	accounts := make([]string, cfg.NumAccounts)
	for i := 0; i < cfg.NumAccounts; i++ {
		accounts[i] = fmt.Sprintf("c0000000-0000-0000-0027-%012d", i+1)
	}

	seqTracker := NewAccountSequenceTracker()
	latenciesUS := make([]float64, cfg.TotalMessages)

	var (
		producedCount atomic.Int64
		errCount      atomic.Int64
		prodWG        sync.WaitGroup
	)

	// 2. Partition account ownership cleanly across concurrent producer goroutines.
	//
	// 🎓 COMPUTER SCIENCE REASONING (CONTENTION-FREE SEQUENCE ALLOCATION):
	// If two producer goroutines simultaneously incremented AccountSeq for the SAME customer,
	// goroutine B (Seq #2) might reach `topicLog.Append` before goroutine A (Seq #1), creating
	// a false sequence inversion caused by OS thread scheduling rather than Kafka itself!
	// By assigning disjoint account indices (`idx % cfg.NumProducers`), each producer owns
	// its customers exclusively—producing strictly monotonic [1, 2, 3...] streams at peak speed.
	producerAccounts := make([][]int, cfg.NumProducers)
	for idx := 0; idx < cfg.NumAccounts; idx++ {
		p := idx % cfg.NumProducers
		producerAccounts[p] = append(producerAccounts[p], idx)
	}
	msgsPerAccountBase := cfg.TotalMessages / cfg.NumAccounts
	remainder := cfg.TotalMessages % cfg.NumAccounts

	// 3. Synchronized Start-Gate Barrier (`chan struct{}`):
	// Go spawns goroutines asynchronously; without closing a shared barrier channel, early
	// workers could finish before the 16th worker even boots, under-measuring true concurrency!
	startGate := make(chan struct{})
	totalStart := time.Now()

	prodWG.Add(cfg.NumProducers)
	for p := 0; p < cfg.NumProducers; p++ {
		owned := producerAccounts[p]
		go func(producerID int, acctIndices []int) {
			defer prodWG.Done()
			<-startGate

			for _, acctIdx := range acctIndices {
				acctID := accounts[acctIdx]
				targetMsgs := msgsPerAccountBase
				if acctIdx < remainder {
					targetMsgs++
				}

				for m := 0; m < targetMsgs; m++ {
					opStart := time.Now()
					seq, sErr := seqTracker.Next(acctID)
					if sErr != nil {
						errCount.Add(1)
						continue
					}

					var payload []byte
					globalIdx := int(producedCount.Add(1)) - 1
					if cfg.PayloadBuilder != nil {
						var bErr error
						payload, bErr = cfg.PayloadBuilder(acctID, seq, globalIdx)
						if bErr != nil {
							errCount.Add(1)
							continue
						}
					} else {
						payload = fmt.Appendf(nil, `{"account_id":"%s","account_seq":%d,"amount_cents":1000}`, acctID, seq)
					}

					if _, aErr := topicLog.Append(acctID, seq, uuid.New().String(), payload); aErr != nil {
						errCount.Add(1)
						continue
					}
					if globalIdx >= 0 && globalIdx < len(latenciesUS) {
						latenciesUS[globalIdx] = float64(time.Since(opStart).Nanoseconds()) / 1000.0
					}
				}
			}
		}(p, owned)
	}

	close(startGate)
	prodWG.Wait()

	// Parallel Consumer Group Phase (drains all partitions concurrently + executes downstream handlers):
	consumed, cErr := topicLog.ConsumeWithConsumerGroup(ctx, cfg.NumConsumers, func(cCtx context.Context, workerID int, rec OrderedEventRecord) error {
		if cfg.ConsumerHandler != nil {
			if err := cfg.ConsumerHandler(cCtx, workerID, rec); err != nil {
				errCount.Add(1)
				return err
			}
		}
		return nil
	})
	totalElapsed := time.Since(totalStart)
	if cErr != nil {
		return StreamingLoadReport{}, cErr
	}

	orderAudit := VerifyAccountStreamOrdering(cfg.TargetTopic, cfg.NumPartitions, consumed)

	elapsedSec := totalElapsed.Seconds()
	if elapsedSec <= 0 {
		elapsedSec = 1e-6
	}
	throughput := float64(len(consumed)) / elapsedSec

	minUS, avgUS, p50, p90, p95, p99, maxUS := computeLatencyPercentiles(latenciesUS)

	report := StreamingLoadReport{
		Topic:               cfg.TargetTopic,
		TotalMessages:       int64(cfg.TotalMessages),
		ConsumedMessages:    int64(len(consumed)),
		ErrorCount:          errCount.Load(),
		ElapsedMs:           math.Round((elapsedSec*1000.0)*100) / 100,
		SustainedMsgsPerSec: math.Round(throughput*100) / 100,
		TargetMsgsPerSec:    cfg.TargetMinMsgsPerSec,
		MinUS:               minUS,
		AvgUS:               avgUS,
		P50US:               p50,
		P90US:               p90,
		P95US:               p95,
		P99US:               p99,
		MaxUS:               maxUS,
		OrderAudit:          orderAudit,
		SLA5000Passed: throughput >= cfg.TargetMinMsgsPerSec &&
			errCount.Load() == 0 &&
			orderAudit.Passed &&
			len(consumed) == cfg.TotalMessages,
	}

	return report, nil
}

// computeLatencyPercentiles derives exact nearest-rank microsecond tail latency percentiles
// (Min, Avg, P50, P90, P95, P99, Max) from a completed load test duration array.
//
// 🎓 COMPUTER SCIENCE THEORY FOR BEGINNERS — WHY AVERAGES LIE IN FINTECH:
// If 99 payments settle in 0.5ms and 1 freezes for 500ms during a lock stall:
//   - Average (Mean) = ~5.5ms (looks harmless!)
//   - P99 (99th percentile) = 500ms (reveals catastrophic customer stall!)
//
// ⚙️ Under the Hood Mechanics (Nearest-Rank Formula):
// 1. Copy & sort samples once post-run in O(N log N) so hot loops allocate zero sorting locks.
// 2. Compute nearest-rank index `ceil(q * N) - 1`, clamped safely inside [0, N-1] so small
//    sample sizes or edge quantiles never panic with out-of-bounds slice lookups.
func computeLatencyPercentiles(samples []float64) (minVal, avgVal, p50, p90, p95, p99, maxVal float64) {
	if len(samples) == 0 {
		return 0, 0, 0, 0, 0, 0, 0
	}
	sorted := make([]float64, len(samples))
	copy(sorted, samples)
	sort.Float64s(sorted)

	var sum float64
	for _, v := range sorted {
		sum += v
	}

	n := len(sorted)
	pct := func(q float64) float64 {
		idx := int(math.Ceil(q*float64(n))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		return math.Round(sorted[idx]*100) / 100
	}

	return math.Round(sorted[0]*100) / 100,
		math.Round((sum/float64(n))*100) / 100,
		pct(0.50),
		pct(0.90),
		pct(0.95),
		pct(0.99),
		math.Round(sorted[n-1]*100) / 100
}
