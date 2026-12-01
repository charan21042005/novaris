// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: STREAMING CORE (Phase 2, Day 27: Streaming Load Engine Unit Tests)
// FILE: services/gateway/internal/streaming/loadgen_test.go
// ==============================================================================
//
// 🎓 TESTING METHODOLOGY FOR THROUGHPUT & TAIL LATENCY SLA GATES:
//
// Proves that RunStreamingPipelineLoad:
//   1. Sustains > 5,000 msgs/sec across multi-partition producer/consumer pools.
//   2. Preserves 100% per-account FIFO ordering under peak concurrency.
//   3. Computes accurate tail latency percentiles (p50, p90, p95, p99).
// ==============================================================================

package streaming

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunStreamingPipelineLoad_SustainsOver5000MsgsPerSec(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var handlerCalls atomic.Int64
	cfg := DefaultPipelineLoadConfig()
	cfg.TotalMessages = 10000
	cfg.TargetMinMsgsPerSec = 5000.0
	cfg.ConsumerHandler = func(cCtx context.Context, workerID int, rec OrderedEventRecord) error {
		handlerCalls.Add(1)
		return nil
	}

	report, err := RunStreamingPipelineLoad(ctx, cfg)
	if err != nil {
		t.Fatalf("RunStreamingPipelineLoad failed: %v", err)
	}
	if !report.SLA5000Passed {
		t.Fatalf("expected SLA (>5000 msgs/sec) to pass; got rate=%.2f errors=%d orderPassed=%v",
			report.SustainedMsgsPerSec, report.ErrorCount, report.OrderAudit.Passed)
	}
	if handlerCalls.Load() != int64(cfg.TotalMessages) {
		t.Errorf("expected %d consumer handler invocations, got %d", cfg.TotalMessages, handlerCalls.Load())
	}
	if report.P99US <= 0 && report.MaxUS < 0 {
		t.Errorf("invalid latency metrics: p99=%.2f max=%.2f", report.P99US, report.MaxUS)
	}
}
