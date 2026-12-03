// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 34: Adversarial Tests)
// FILE: services/gateway/internal/adversarial/simulator_test.go
// ==============================================================================
//
// 📚 DAY 34 UNIT TESTS: PROVING DOUBLE-SPENDS ARE IMPOSSIBLE UNDER CONCURRENT LOAD
//
// Validates every attack vector inside `internal/adversarial/simulator.go` against Lab L3:
// "Confirm the attack is blocked, NOT just slowed down":
//   1. 100-Attacker Coordinated Overdraft Storm (`$100` balance vs `$10,000` attempted!)
//      -> Strictly 1 settles, 99 fail explicitly (`ErrInsufficientFunds`), `$0` left, `$100` conserved.
//   2. 64-Attacker Asymmetric Split-Spend Race (`TotalDebits <= InitialBalance`)
//      -> Mixed `$25–$75` transfers cannot breach `$100` initial balance (`payer + sink == 10000`).
//   3. Zombie Settlement Worker Fencing Token Bypass (`ErrStaleFencingToken` + lease safety)
//      -> Crashed GC-paused worker holding stale token #1 cannot overwrite healthy token #2, nor
//         accidentally delete token #2's Redlock mutex upon delayed `Release()`.
//   4. 40 Concurrent Negative / Zero / Self-Transfer Minting Exploits
//      -> Negative minting (`-99999999`) and circular `A -> A` loops are rejected cleanly (`0` effect).
// ==============================================================================

package adversarial

import (
	"context"
	"testing"
)

func TestAdversarial_AllCoreDoubleSpendVectorsBlocked(t *testing.T) {
	ctx := context.Background()

	t.Run("Vector1_100AttackerStartGateOverdraftStorm", func(t *testing.T) {
		res := SimulateOverdraftRace(ctx, 100, 10000, 10000)
		if !res.Blocked || res.DoubleSpendFound {
			t.Fatalf("SECURITY FAILURE: Double-spend NOT blocked cleanly: %+v", res)
		}
		if res.SucceededCount != 1 || res.BlockedCount != 99 || res.FinalBalanceCents != 0 {
			t.Fatalf("Expected exact 1 settled + 99 blocked + 0 remaining balance, got %+v", res)
		}
		t.Logf("✓ Vector 1 Blocked: %s", res.Summary)
	})

	t.Run("Vector2_AsymmetricSplitSpendStorm", func(t *testing.T) {
		res := SimulateAsymmetricSplitSpend(ctx, 64, 10000)
		if !res.Blocked || res.DoubleSpendFound {
			t.Fatalf("SECURITY FAILURE: Split-spend leak detected: %+v", res)
		}
		if res.FinalBalanceCents < 0 || res.TotalDebitsCents != res.TotalCreditsCents {
			t.Fatalf("Accounting violation: %+v", res)
		}
		t.Logf("✓ Vector 2 Blocked: %s", res.Summary)
	})

	t.Run("Vector3_ZombieWorkerRedlockFencingBypass", func(t *testing.T) {
		res := SimulateZombieFencingDoubleSpend(ctx)
		if !res.Blocked || res.DoubleSpendFound {
			t.Fatalf("SECURITY FAILURE: Stale fencing token bypassed guard: %+v", res)
		}
		t.Logf("✓ Vector 3 Blocked: %s", res.Summary)
	})

	t.Run("Vector4_NegativeZeroAndSelfTransferExploits", func(t *testing.T) {
		res := SimulateNegativeAndSelfTransferExploits(ctx)
		if !res.Blocked || res.DoubleSpendFound {
			t.Fatalf("SECURITY FAILURE: Input exploit bypassed ledger guards: %+v", res)
		}
		t.Logf("✓ Vector 4 Blocked: %s", res.Summary)
	})
}
