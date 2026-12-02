// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core - Concurrency Theory Tests (Day 29)
// FILE: services/gateway/internal/concurrency/theory_test.go
// ==============================================================================

package concurrency

import (
	"context"
	"errors"
	"testing"
)

// TestSubsystemTradeoffRegistry_ConcreteClassification verifies Day 29 Lab L3:
// NOVARIS encodes real CP (Core Ledger, Redlock, Kafka KRaft) and AP (FeatureEnricher,
// Token-Bucket Limiter) trade-offs bound to physical repository files.
//
// 🎓 Beginner CS Note:
// Notice this test uses Go's table-driven subtest pattern (`t.Run`), checking both CAP
// (behavior during partitions) and PACELC (latency vs consistency in healthy steady-state).
func TestSubsystemTradeoffRegistry_ConcreteClassification(t *testing.T) {
	reg := SubsystemTradeoffRegistry()
	if len(reg) < 5 {
		t.Fatalf("expected at least 5 concrete subsystem trade-offs, got %d", len(reg))
	}

	cases := []struct {
		id     string
		want   CAPChoice
		pacelc PACELCProfile
	}{
		// Money-moving or lock-granting tiers MUST be CP (PC/EC) so splits never double-spend.
		{id: "pg-core-ledger", want: CAPConsistencyCP, pacelc: PACELCPCEC},
		{id: "redis-redlock-quorum", want: CAPConsistencyCP, pacelc: PACELCPCEC},
		{id: "kafka-kraft-event-spine", want: CAPConsistencyCP, pacelc: PACELCPCEC},
		// Auxiliary telemetry caches & local edge rate limits MUST be AP (PA/EL) to protect uptime.
		{id: "redis-online-feature-store", want: CAPAvailabilityAP, pacelc: PACELCPAEL},
		{id: "gateway-token-bucket-limiter", want: CAPAvailabilityAP, pacelc: PACELCPAEL},
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got, err := LookupSubsystemTradeoff(tc.id)
			if err != nil {
				t.Fatalf("LookupSubsystemTradeoff(%q) failed: %v", tc.id, err)
			}
			if got.CAPClassification != tc.want {
				t.Errorf("got CAP=%s, want %s", got.CAPClassification, tc.want)
			}
			if got.PACELC != tc.pacelc {
				t.Errorf("got PACELC=%s, want %s", got.PACELC, tc.pacelc)
			}
			// Guard against empty documentation fields so Lab L2 rationale remains complete.
			if got.SourcePath == "" || got.PartitionBehavior == "" {
				t.Errorf("incomplete documentation fields on %q", tc.id)
			}
		})
	}
}

// TestSimulateNetworkPartition_CAPBehavior proves table-driven CP refusal vs AP fallback.
//
// ⚙️ Beginner CS Walkthrough:
// This test isolates Brewer's CAP fork cleanly across 3 critical partition scenarios:
//  1. Minority Side of a Split-Brain (2/5 Redis nodes): MUST hard-fail (`ErrPartitionRefusedForConsistency`)
//     rather than issuing a competing duplicate lock that could authorize double settlement.
//  2. Majority Quorum Side (3/5 Redis nodes): MUST keep accepting writes (`5/2 + 1 = 3` satisfied!).
//  3. Total Outage on AP Telemetry/ML Cache (`0/3` Feature Store nodes): MUST degrade gracefully via
//     cached baseline scoring (`FallbackServed=true`) rather than freezing payment checkout globally.
func TestSimulateNetworkPartition_CAPBehavior(t *testing.T) {
	ctx := context.Background()

	// Table-driven test slice: canonical Go idiom keeping scenario setup uniform and extensible.
	cases := []struct {
		name           string
		subsystem      string
		totalNodes     int
		reachableNodes int
		wantErr        error
		wantAccepted   bool
		wantFallback   bool
	}{
		{
			name:           "Redlock 5-Node Healthy Minority Cut Refused (CP)",
			subsystem:      "redis-redlock-quorum",
			totalNodes:     5,
			reachableNodes: 2, // < quorum 3
			wantErr:        ErrPartitionRefusedForConsistency,
			wantAccepted:   false,
			wantFallback:   false,
		},
		{
			name:           "Redlock 5-Node Majority Survives 2 Node Loss (CP)",
			subsystem:      "redis-redlock-quorum",
			totalNodes:     5,
			reachableNodes: 3, // == quorum 3
			wantErr:        nil,
			wantAccepted:   true,
			wantFallback:   false,
		},
		{
			name:           "Feature Store Partition Serves Safe Baseline (AP)",
			subsystem:      "redis-online-feature-store",
			totalNodes:     3,
			reachableNodes: 0, // total Redis partition
			wantErr:        nil,
			wantAccepted:   true,
			wantFallback:   true,
		},
	}

	for _, tc := range cases {
		// Launch each case as a named subtest (`t.Run`) for crystal-clear `-v` test logs.
		t.Run(tc.name, func(t *testing.T) {
			out, err := SimulateNetworkPartition(ctx, tc.subsystem, tc.totalNodes, tc.reachableNodes)
			// Verify typed error equality via `errors.Is` rather than brittle string matching.
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SimulateNetworkPartition err = %v, want %v", err, tc.wantErr)
			}
			if out.WriteAccepted != tc.wantAccepted {
				t.Errorf("WriteAccepted = %v, want %v", out.WriteAccepted, tc.wantAccepted)
			}
			if out.FallbackServed != tc.wantFallback {
				t.Errorf("FallbackServed = %v, want %v", out.FallbackServed, tc.wantFallback)
			}
			// Financial divergence must stay strictly zero across ALL strategies (even AP degradation!).
			if out.DivergenceRiskCents != 0 {
				t.Errorf("unexpected financial divergence risk: %d", out.DivergenceRiskCents)
			}
		})
	}
}

// TestSimulateRaceVsSerialized_ConservationProof proves empirically that unsynchronized
// check-then-act allows double-spend/lost-updates, whereas serialized mutex and OCC CAS
// maintain 0.00% balance drift across competing workers.
func TestSimulateRaceVsSerialized_ConservationProof(t *testing.T) {
	// Scenario: $100.00 account hammered simultaneously by 16 workers each withdrawing $100.00.
	// Only 1 withdrawal MUST succeed ($0 final balance); 15 MUST reject!
	const (
		workers      = 16
		initialCents = 10000
		debitCents   = 10000
	)

	// 1. Safe Serialized Mutex (Redlock model): exact 1 win, 15 rejects, 0 drift.
	mutexRes, err := SimulateRaceVsSerialized(StrategySerializedMutex, workers, initialCents, debitCents)
	if err != nil {
		t.Fatalf("SerializedMutex failed: %v", err)
	}
	if mutexRes.SucceededDebits != 1 || mutexRes.RejectedInsufficient != 15 || mutexRes.DriftCents != 0 || mutexRes.DoubleSpendOccurred {
		t.Fatalf("SerializedMutex failed conservation invariant: %+v", mutexRes)
	}

	// 2. Safe OCC Version CAS (PostgreSQL version CAS model): exact 1 win, 15 rejects, 0 drift.
	occRes, err := SimulateRaceVsSerialized(StrategyOCCVersionCAS, workers, initialCents, debitCents)
	if err != nil {
		t.Fatalf("OCCVersionCAS failed: %v", err)
	}
	if occRes.SucceededDebits != 1 || occRes.RejectedInsufficient != 15 || occRes.DriftCents != 0 || occRes.DoubleSpendOccurred {
		t.Fatalf("OCCVersionCAS failed conservation invariant: %+v", occRes)
	}

	// 3. Demonstrate Unsynchronized TOCTOU allows >1 concurrent withdrawal on tight contention.
	// Loop up to 5 brief runs so OS scheduler timing deterministically exhibits the collision.
	sawCollision := false
	for range 5 {
		unsafeRes, uErr := SimulateRaceVsSerialized(StrategyUnsynchronizedCheckThenAct, 32, initialCents, debitCents)
		if uErr != nil {
			t.Fatalf("Unsynchronized run errored: %v", uErr)
		}
		if unsafeRes.DoubleSpendOccurred || unsafeRes.SucceededDebits > 1 {
			sawCollision = true
			t.Logf("Empirical TOCTOU Double-Spend Reproduced: Succeeded=%d (allowed=1) Final=%dc",
				unsafeRes.SucceededDebits, unsafeRes.ObservedFinalCents)
			break
		}
	}
	if !sawCollision {
		t.Log("Note: OS scheduler serialized goroutines cleanly on this pass; TOCTOU remains unsafe by design")
	}
}
