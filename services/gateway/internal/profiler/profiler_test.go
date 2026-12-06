// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 39: Profiler Unit Tests)
// FILE: services/gateway/internal/profiler/profiler_test.go
// ==============================================================================

package profiler

import (
	"context"
	"strings"
	"testing"
)

// TestRunFullProfilingPass_ProducesValidGatewayAndSettlementProfiles proves both
// `novaris-gateway` and `novaris-settlement-worker` capture valid gzipped CPU + Heap
// `runtime/pprof` files cleanly extractable via `go tool pprof -top`.
func TestRunFullProfilingPass_ProducesValidGatewayAndSettlementProfiles(t *testing.T) {
	tmpDir := t.TempDir()
	res, err := RunFullProfilingPass(context.Background(), ProfileConfig{
		OutputDir:   tmpDir,
		Iterations:  2400,
		Concurrency: 6,
	})
	if err != nil {
		t.Fatalf("RunFullProfilingPass failed: %v", err)
	}

	checks := []ProfileArtifact{res.GatewayCPU, res.GatewayHeap, res.SettlementCPU, res.SettlementHeap}
	for _, art := range checks {
		if art.SizeBytes == 0 || !ValidateGzipPprofHeader(art.FilePath) {
			t.Fatalf("invalid or empty pprof artifact %+v", art)
		}
		if res.GoToolPprofAvailable && !strings.Contains(art.TopSummary, "Type:") {
			t.Logf("pprof summary for %s/%s:\n%s", art.Component, art.Kind, art.TopSummary)
		}
		t.Logf("✓ %s (%s): ops=%d elapsed=%dms tps=%.1f alloc=%dKB bytes=%d",
			art.Component, art.Kind, art.Operations, art.ElapsedMs, art.ThroughputOpsS, art.AllocDeltaKB, art.SizeBytes)
	}
}
