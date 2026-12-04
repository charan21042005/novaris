// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 36: Chaos Unit Tests)
// FILE: services/gateway/internal/chaos/injector_test.go
// ==============================================================================
//
// 📚 DAY 36 UNIT TESTS ("Kill something on purpose. Verify zero data loss."):
// Validates all 4 mid-transaction container/worker failure-injection scenarios:
//   1. OutboxRelay SIGKILL mid-batch (record #6/12) -> replacement drains all 12.
//   2. SettlementWorker SIGKILL mid-stream (#5/10) -> rebalance redelivers #1..10 cleanly
//      blocking 5 duplicate debits while keeping Exact Double-Entry Conservation!
//   3. Redis 5-node Redlock cascading kills (3/5 ok -> 2/5 CP pause -> restart heals 3/5).
//   4. Kafka + FeatureStore blackout -> Outbox buffers PENDING cleanly until heal!
// ==============================================================================

package chaos

import (
	"context"
	"testing"
)

func TestChaos_AllMidTransactionContainerKillExperiments(t *testing.T) {
	ctx := context.Background()

	// Experiment 1: Kill Outbox Relay worker container right after emitting event #6 to Kafka
	// (before PostgreSQL MarkPublished commits) -> replacement pod drains all 12 without drops.
	t.Run("Exp1_OutboxRelayMidBatchKill", func(t *testing.T) {
		res := ExperimentOutboxRelayMidBatchKill(ctx, 12, 6)
		if !res.ZeroDataLoss || !res.SteadyStateHeld {
			t.Fatalf("Chaos failure in Outbox recovery: %+v", res)
		}
		t.Logf("✓ %s PASS: %s", res.ExperimentID, res.Summary)
	})

	// Experiment 2: Kill Settlement Worker pod #1 right after settling 5 of 10 Kafka payments
	// before offset commit -> replacement pod #2 receives all 10 redeliveries and blocks 5 repeats.
	t.Run("Exp2_SettlementPodKillMidStream", func(t *testing.T) {
		res := ExperimentSettlementPodKillMidTransaction(ctx, 10, 5)
		if !res.ZeroDataLoss || !res.ZeroDoubleSpends || !res.SteadyStateHeld {
			t.Fatalf("Chaos failure in Settlement recovery: %+v", res)
		}
		t.Logf("✓ %s PASS: %s", res.ExperimentID, res.Summary)
	})

	// Experiment 3: Cascade-kill 2 Redis Redlock containers (3/5 survives), kill 3rd (2/5 enters
	// safe CP refusal), then spawn replacement container (3/5 quorum heals cleanly).
	t.Run("Exp3_RedisQuorumCascadeKillAndHeal", func(t *testing.T) {
		res := ExperimentRedisQuorumNodeKillsAndRecovery(ctx)
		if !res.SteadyStateHeld || !res.ZeroDataLoss {
			t.Fatalf("Chaos failure in Redis Quorum cascade: %+v", res)
		}
		t.Logf("✓ %s PASS: %s", res.ExperimentID, res.Summary)
	})

	// Experiment 4: Kill Kafka broker + Feature Store Redis simultaneously -> Outbox preserves rows
	// in PENDING until broker heals while FeatureEnricher stays online via AP fallback baseline.
	t.Run("Exp4_KafkaAndFeatureBlackoutRecovery", func(t *testing.T) {
		res := ExperimentKafkaAndFeatureContainerBlackout(ctx)
		if !res.SteadyStateHeld || !res.ZeroDataLoss {
			t.Fatalf("Chaos failure in Kafka+Feature blackout: %+v", res)
		}
		t.Logf("✓ %s PASS: %s", res.ExperimentID, res.Summary)
	})
}
