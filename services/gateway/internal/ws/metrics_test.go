// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME OPS DASHBOARD TELEMETRY AGGREGATOR (Phase 5, Day 60)
// FILE: services/gateway/internal/ws/metrics_test.go
// PURPOSE: Exact Unit Proofs for P50/P95/P99 Nearest-Rank Quantiles, SLA % & TPS
// ==============================================================================
//
// 📚 HOW THIS GOLDEN TEST CATCHES OFF-BY-ONE PERCENTILE ERRORS:
//    We feed 100 exact latencies (`0.1..9.5 ms` for items 1..95 + `14.0..18.0 ms`
//    for items 96..100). An average (`mean`) would falsely look fast (~4.8 ms),
//    whereas exact Nearest-Rank (`ceil(p * 100) - 1`) proves:
//      - `P50` (idx 49) = `5.0 ms`
//      - `P95` (idx 94) = `9.5 ms`
//      - `P99` (idx 98) = `17.0 ms` (exposing all SLA breaches above 12.0 ms!)
//      - `SLA`          = `95.0%` (`95 / 100` compliant events)
// ==============================================================================

package ws

import (
	"testing"
	"time"
)

func TestOpsMetricsTracker_ComputesExactPercentilesAndSLACompliance(t *testing.T) {
	tracker := NewOpsMetricsTracker(12.0, 256, 30)
	base := time.Date(2026, 12, 24, 14, 0, 0, 0, time.UTC)

	// Feed 100 latencies cleanly: 1..95 -> 1.0..9.5 ms (<= 12ms), 96..100 -> 14.0..18.0 ms (> 12ms)
	for i := 1; i <= 100; i++ {
		lat := float64(i) * 0.1
		dec := "CLEARED"
		if i > 95 {
			lat = float64(13 + (i - 95))
			dec = "DECLINED"
		} else if i > 80 {
			dec = "REVIEW"
		}
		tracker.Record(base.Add(time.Duration(i%3)*time.Second), lat, dec, "settled", false, false)
	}

	snap := tracker.Snapshot(base.Add(2*time.Second), 2)
	if snap.TotalEvents != 100 || snap.ClearedCount != 80 || snap.ReviewCount != 15 || snap.DeclinedCount != 5 {
		t.Fatalf("unexpected counts: %+v", snap)
	}
	if snap.SLACompliancePct != 95.0 {
		t.Fatalf("expected 95.0%% SLA compliance (<= 12.0 ms), got %.2f%%", snap.SLACompliancePct)
	}
	if snap.P50Ms != 5.0 {
		t.Fatalf("expected P50 = 5.0 ms, got %.3f", snap.P50Ms)
	}
	if snap.P95Ms != 9.5 {
		t.Fatalf("expected P95 = 9.5 ms, got %.3f", snap.P95Ms)
	}
	if snap.P99Ms != 17.0 {
		t.Fatalf("expected P99 = 17.0 ms, got %.3f", snap.P99Ms)
	}
	if len(snap.Series) != 30 {
		t.Fatalf("expected 30 per-second buckets, got %d", len(snap.Series))
	}
	if snap.PeakTPS == 0 || snap.ActiveClients != 2 {
		t.Fatalf("expected positive PeakTPS and 2 active clients, got peak=%d clients=%d", snap.PeakTPS, snap.ActiveClients)
	}
}
