// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// INTEGRATION SUITE: Phase 3, Day 29 — Distributed Systems Theory (CAP & Races)
// FILE: services/gateway/concurrency_day29_test.go
// RUN: go test -v -count=1 -run TestDay29_CAPTheoryAndConcurrencyModelMasterSuite ./services/gateway
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/concurrency"
	"github.com/charan21042005/novaris/services/gateway/internal/enrichment"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

// TestDay29_CAPTheoryAndConcurrencyModelMasterSuite integrates live NOVARIS
// subsystems (`internal/concurrency`, `internal/redis`, `internal/enrichment`,
// `internal/streaming`) to prove concretely—not just in prose—where NOVARIS picks
// CP (Consistency over Availability) vs. AP (Availability over Consistency), and how
// distributed serialization & OCC eliminate TOCTOU race conditions.
func TestDay29_CAPTheoryAndConcurrencyModelMasterSuite(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Subtest 1 (Lab L3): Concrete CAP Trade-Off Inventory across NOVARIS.
	t.Run("Subtest1_ConcreteCAPTradeoffRegistry_MatchesLiveArchitecture", func(t *testing.T) {
		reg := concurrency.SubsystemTradeoffRegistry()
		cpSeen, apSeen := 0, 0
		for _, item := range reg {
			switch item.CAPClassification {
			case concurrency.CAPConsistencyCP:
				cpSeen++
			case concurrency.CAPAvailabilityAP:
				apSeen++
			}
		}
		if cpSeen < 3 || apSeen < 2 {
			t.Fatalf("expected balanced CP (%d) and AP (%d) trade-off documentation", cpSeen, apSeen)
		}
		t.Logf("✓ Subtest 1 PASS: Registry tracks %d concrete subsystems (%d CP, %d AP)", len(reg), cpSeen, apSeen)
	})

	// Subtest 2 (Live CP Proof): Partitioning 3 of 5 Redlock masters forces safe ErrLockAcquisitionFailed.
	t.Run("Subtest2_LiveRedlockMinorityPartition_EnforcesCPSafetyRefusal", func(t *testing.T) {
		nodes := make([]redis.Engine, 5)
		for i := range nodes {
			nodes[i] = redis.NewMockClient()
			defer nodes[i].Close()
		}

		rl, err := redis.NewRedlock(nodes,
			redis.WithRedlockTTL(2*time.Second),
			redis.WithRedlockRetry(1, 5*time.Millisecond, 2*time.Millisecond),
			redis.WithRedlockNodeTimeout(20*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewRedlock failed: %v", err)
		}

		// Simulate a network partition slicing off 3 of 5 Redis masters cleanly!
		_ = nodes[2].Close()
		_ = nodes[3].Close()
		_ = nodes[4].Close()

		// Under CP rules (minority = 2/5 < quorum 3), Redlock MUST refuse acquisition cleanly.
		_, lockErr := rl.Acquire(ctx, "account:cap-d29-test:mutex")
		if !errors.Is(lockErr, redis.ErrLockAcquisitionFailed) {
			t.Fatalf("CP safety violation! Expected ErrLockAcquisitionFailed on 2/5 minority split, got: %v", lockErr)
		}

		// Mirror assertion via theoretical simulator confirms parity:
		simOut, simErr := concurrency.SimulateNetworkPartition(ctx, "redis-redlock-quorum", 5, 2)
		if !errors.Is(simErr, concurrency.ErrPartitionRefusedForConsistency) || simOut.WriteAccepted {
			t.Fatalf("partition simulator diverged from live Redlock CP behavior: %+v err=%v", simOut, simErr)
		}
		t.Log("✓ Subtest 2 PASS: Live 5-node Redlock minority partition refused cleanly (CP Safety Intact!)")
	})

	// Subtest 3 (Live AP Proof): FeatureEnricher falls back gracefully during Redis partition without dropping payments.
	t.Run("Subtest3_LiveFeatureEnricherPartition_EnforcesAPAvailabilityFallback", func(t *testing.T) {
		prod := streaming.NewMockProducer()
		prod.NumPartitions = 12
		defer prod.Close()

		store := enrichment.NewMockFeatureStore()
		defer store.Close()

		// Inject a simulated Redis network partition fault!
		store.SetFailNextGet(true)

		enricher, err := enrichment.NewFeatureEnricher(enrichment.EnricherConfig{
			WorkerID: "d29-cap-ap-enricher",
			Store:    store,
			Producer: prod,
			Timeout:  200 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("NewFeatureEnricher failed: %v", err)
		}
		defer enricher.Close()

		payerID := "d2900000-0000-0000-0000-000000000001"
		raw, _ := json.Marshal(streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: "tx-cap-ap-001",
			PayerID:       payerID,
			PayeeID:       "d2900000-0000-0000-0000-000000000002",
			AmountCents:   25000,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
			AccountSeq:    1,
		})

		// Even though Redis failed, AP policy dictates checkout continues via baseline fallback!
		if err := enricher.HandleMessage(ctx, kafka.Message{
			Topic: streaming.TopicTxInitiated,
			Key:   []byte(payerID),
			Value: raw,
		}); err != nil {
			t.Fatalf("AP availability violation: enricher dropped event during Redis outage: %v", err)
		}

		var published []kafka.Message
		for _, m := range prod.RawMessages {
			if m.Topic == streaming.TopicTxEnriched {
				published = append(published, m)
			}
		}
		if len(published) != 1 {
			t.Fatalf("expected 1 enriched fallback event, got %d", len(published))
		}
		var ev streaming.EnrichedTransactionEvent
		if err := json.Unmarshal(published[0].Value, &ev); err != nil {
			t.Fatalf("unmarshal enriched event: %v", err)
		}
		if !ev.Features.FallbackUsed {
			t.Fatalf("expected Features.FallbackUsed=true during Redis partition")
		}
		t.Log("✓ Subtest 3 PASS: Live FeatureEnricher survived Redis partition cleanly via AP FallbackUsed=true")
	})

	// Subtest 4 (Concurrency Safety Proof): Synchronized Mutex & OCC Version CAS defeat TOCTOU races.
	t.Run("Subtest4_RaceConditionDefense_MutexAndOCC_ZeroDrift", func(t *testing.T) {
		muxRes, err := concurrency.SimulateRaceVsSerialized(concurrency.StrategySerializedMutex, 32, 50000, 10000)
		if err != nil || muxRes.DriftCents != 0 || muxRes.SucceededDebits != 5 {
			t.Fatalf("Mutex conservation check failed: %+v err=%v", muxRes, err)
		}
		occRes, oErr := concurrency.SimulateRaceVsSerialized(concurrency.StrategyOCCVersionCAS, 32, 50000, 10000)
		if oErr != nil || occRes.DriftCents != 0 || occRes.SucceededDebits != 5 {
			t.Fatalf("OCC CAS conservation check failed: %+v err=%v", occRes, oErr)
		}
		t.Logf("✓ Subtest 4 PASS: Mutex (5/5 OK, 0 drift) & OCC CAS (5/5 OK, %d retries caught safely, 0 drift)",
			occRes.OCCCollisions)
	})
}

// BenchmarkDay29_PartitionSimulator benchmarks CAP partition routing decisions under tight allocations.
//
// ⚙️ Beginner Benchmark Insight:
// Go 1.24+'s `for b.Loop()` automatically calibrates iteration counts and omits setup timing so
// we can verify microsecond decision overhead (`~3.5µs/op`) before adding Day 32 Circuit Breakers.
func BenchmarkDay29_PartitionSimulator(b *testing.B) {
	ctx := context.Background()
	for b.Loop() {
		// Exercise one CP majority check alongside one AP degraded fallback path per iteration.
		_, _ = concurrency.SimulateNetworkPartition(ctx, "redis-redlock-quorum", 5, 3)
		_, _ = concurrency.SimulateNetworkPartition(ctx, "redis-online-feature-store", 3, 0)
	}
}
