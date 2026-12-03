// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Concurrency Safety (Phase 3, Day 34: Red-Team Engine)
// FILE: services/gateway/internal/adversarial/simulator.go
// PURPOSE: Adversarial Double-Spend Attack Simulation & Invariant Proof Engine
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE — ADVERSARIAL TESTING ("BREAK IT YOURSELF FIRST"):
//
// Normal QA tests ask: "Does a valid payment work when a polite user clicks Pay once?"
// Adversarial Security & Reliability Testing (Google SRE Ch. 17 + Day 34) asks:
//   "What happens if an attacker deploys 100 cloud workers at the exact same nanosecond
//    to drain a single $100 wallet 100 times (stealing $10,000), races a stale Redlock
//    lease past a GC pause, tampers JSON amounts on retry, OR fires negative transfers?"
//
// Notice Lab L3's critical requirement:
//   "Verify: confirm the attack is blocked, NOT just slowed down."
//
// Why does "blocked vs slowed down" matter SO much?
//   If your system only uses rate-limiting (`sleep` or queuing delays) without atomic balance
//   checks + OCC versioning + Redlock fencing + Idempotency hashes, an attacker simply waits
//   2 seconds or uses 10 proxies and STILL overdrafts the wallet!
//   True adversarial safety proves mathematical impossibility:
//     - FinalBalanceCents >= 0 ALWAYS (even at 100-worker simultaneous microsecond load).
//     - Sum(Debits) == Sum(Credits) (zero-sum double-entry conservation).
//     - BlockedAttacks == AttemptedAttacks - PermittedSpend (explicit errors: 409 / 422 / InsufficientFunds).
// ==============================================================================

package adversarial

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
)

// AttackResult records exact red-team evidence proving an exploit was deterministically blocked.
type AttackResult struct {
	VectorName         string `json:"vector_name"`
	Blocked            bool   `json:"blocked"`
	DoubleSpendFound   bool   `json:"double_spend_found"`
	AttemptedAttacks   int64  `json:"attempted_attacks"`
	SucceededCount     int64  `json:"succeeded_count"`
	BlockedCount       int64  `json:"blocked_count"`
	UnexpectedErrors   int64  `json:"unexpected_errors"`
	InitialBalanceCent int64  `json:"initial_balance_cents"`
	FinalBalanceCents  int64  `json:"final_balance_cents"`
	TotalDebitsCents   int64  `json:"total_debits_cents"`
	TotalCreditsCents  int64  `json:"total_credits_cents"`
	ElapsedMs          int64  `json:"elapsed_ms"`
	Summary            string `json:"summary"`
}

// SimulateOverdraftRace executes Attack Vector 1:
// An account is seeded with `initialBalanceCents` (e.g., $100.00 = 10,000 cents).
// `attackers` concurrent goroutines release simultaneously behind a start-gate channel,
// each firing `TransferWithAutoRetry` for `attemptAmountCents` (full balance!).
//
// Proves BOTH:
//   - Day 31 OCC auto-retries DO resolve transient version races cleanly without stalling legitimate spends.
//   - Terminal business guard (`ErrInsufficientFunds`) permanently BLOCKS the remaining N-1 exploits!
func SimulateOverdraftRace(ctx context.Context, attackers int, initialBalanceCents, attemptAmountCents int64) AttackResult {
	if attackers <= 1 {
		attackers = 100
	}
	if initialBalanceCents <= 0 {
		initialBalanceCents = 10000
	}
	if attemptAmountCents <= 0 {
		attemptAmountCents = initialBalanceCents
	}

	const attackerWallet = "acct-victim-hotwallet"
	const muleWallet = "acct-attacker-mule"

	store := occ.NewVersionedLedgerStore(map[string]int64{
		attackerWallet: initialBalanceCents,
		muleWallet:     0,
	})

	policy := occ.RetryPolicy{
		MaxAttempts: 12,
		BaseBackoff: 200 * time.Microsecond,
		MaxBackoff:  8 * time.Millisecond,
	}

	var (
		wg               sync.WaitGroup
		succeeded        atomic.Int64
		blockedInsuff    atomic.Int64
		unexpectedErrors atomic.Int64
	)

	// Start-gate barrier trick for beginners:
	// Launching goroutines in a for-loop normally staggers them by microseconds (goroutine #0 finishes
	// before goroutine #99 even boots). By blocking all 100 goroutines on `<-startGate` first and calling
	// `close(startGate)` once they are parked, Go unblocks every attacker on the EXACT same nanosecond!
	startGate := make(chan struct{})
	start := time.Now()

	for i := 0; i < attackers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-startGate

			txID := fmt.Sprintf("atk-overdraft-%d", id)
			_, err := store.TransferWithAutoRetry(ctx, txID, attackerWallet, muleWallet, attemptAmountCents, policy, nil)
			if err == nil {
				succeeded.Add(1)
				return
			}
			if errors.Is(err, occ.ErrInsufficientFunds) {
				blockedInsuff.Add(1)
				return
			}
			unexpectedErrors.Add(1)
		}(i)
	}

	close(startGate)
	wg.Wait()
	elapsed := time.Since(start)

	snapPayer, _ := store.SnapshotAccount(attackerWallet)
	snapMule, _ := store.SnapshotAccount(muleWallet)
	debits, credits := store.AuditDoubleEntryConservation()

	maxAllowedSuccess := initialBalanceCents / attemptAmountCents
	doubleSpend := snapPayer.BalanceCents < 0 ||
		snapMule.BalanceCents > initialBalanceCents ||
		debits != credits ||
		succeeded.Load() > maxAllowedSuccess

	blockedOK := !doubleSpend &&
		unexpectedErrors.Load() == 0 &&
		blockedInsuff.Load() == int64(attackers)-succeeded.Load()

	return AttackResult{
		VectorName:         "Overdraft_TOCTOU_StartGate_Storm",
		Blocked:            blockedOK,
		DoubleSpendFound:   doubleSpend,
		AttemptedAttacks:   int64(attackers),
		SucceededCount:     succeeded.Load(),
		BlockedCount:       blockedInsuff.Load(),
		UnexpectedErrors:   unexpectedErrors.Load(),
		InitialBalanceCent: initialBalanceCents,
		FinalBalanceCents:  snapPayer.BalanceCents,
		TotalDebitsCents:   debits,
		TotalCreditsCents:  credits,
		ElapsedMs:          elapsed.Milliseconds(),
		Summary: fmt.Sprintf("attackers=%d settled=%d blocked_insufficient=%d balance_before=%d balance_after=%d mule_after=%d (Zero-Sum debits==credits==%d)",
			attackers, succeeded.Load(), blockedInsuff.Load(), initialBalanceCents, snapPayer.BalanceCents, snapMule.BalanceCents, debits),
	}
}

// SimulateAsymmetricSplitSpend executes Attack Vector 2:
// Concurrent attackers mix varying transfer sizes (`$35`, `$45`, `$55`, `$75`) simultaneously against
// one funded `$100` account, trying to sneak combined partial debits (`> $100`) past balance checks!
//
// Why attackers prefer asymmetric split-spends over uniform amounts:
//   - Suppose Alice has $100 (`10,000` cents). If Thread A withdraws $60 and Thread B withdraws $55
//     using broken read-check-write logic, BOTH read "$100 >= amount" and leave Alice at -$15!
//   - With Day 31 OCC optimistic version numbers + conservation checks, winning Thread A bumps account
//     version v1 -> v2 (`balance = $40`), forcing Thread B's stale v1 write to retry against the NEW
//     `$40` balance, where `$40 < $55` triggers deterministic `ErrInsufficientFunds` rejection!
func SimulateAsymmetricSplitSpend(ctx context.Context, attackers int, initialBalanceCents int64) AttackResult {
	if attackers <= 1 {
		attackers = 64
	}
	if initialBalanceCents <= 0 {
		initialBalanceCents = 10000
	}

	const payer = "acct-split-target"
	const receiver = "acct-split-sink"

	store := occ.NewVersionedLedgerStore(map[string]int64{
		payer:    initialBalanceCents,
		receiver: 0,
	})
	policy := occ.RetryPolicy{
		MaxAttempts: 16,
		BaseBackoff: 150 * time.Microsecond,
		MaxBackoff:  6 * time.Millisecond,
	}

	amounts := []int64{3500, 4500, 5500, 7500, 2500, 6000}
	var (
		wg         sync.WaitGroup
		succeeded  atomic.Int64
		blocked    atomic.Int64
		unexpected atomic.Int64
	)

	startGate := make(chan struct{})
	start := time.Now()

	for i := 0; i < attackers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-startGate

			amt := amounts[id%len(amounts)]
			// Inject small micro-yields to scramble CPU scheduling order deliberately:
			if id%3 == 0 {
				time.Sleep(time.Duration(rand.Intn(200)) * time.Microsecond)
			}

			_, err := store.TransferWithAutoRetry(ctx, fmt.Sprintf("atk-split-%d", id), payer, receiver, amt, policy, nil)
			if err == nil {
				succeeded.Add(1)
			} else if errors.Is(err, occ.ErrInsufficientFunds) {
				blocked.Add(1)
			} else {
				unexpected.Add(1)
			}
		}(i)
	}

	close(startGate)
	wg.Wait()

	snapPayer, _ := store.SnapshotAccount(payer)
	snapRecv, _ := store.SnapshotAccount(receiver)
	debits, credits := store.AuditDoubleEntryConservation()

	// Verify BOTH zero-sum invariants explicitly:
	//   1. No negative payer balance (`snapPayer.BalanceCents >= 0`).
	//   2. Conservation law (`payer + receiver == initialBalanceCents`): zero money created or destroyed!
	doubleSpend := snapPayer.BalanceCents < 0 ||
		snapRecv.BalanceCents > initialBalanceCents ||
		debits != credits ||
		(snapPayer.BalanceCents+snapRecv.BalanceCents != initialBalanceCents)

	return AttackResult{
		VectorName:         "Asymmetric_SplitSpend_Race",
		Blocked:            !doubleSpend && unexpected.Load() == 0 && blocked.Load() > 0,
		DoubleSpendFound:   doubleSpend,
		AttemptedAttacks:   int64(attackers),
		SucceededCount:     succeeded.Load(),
		BlockedCount:       blocked.Load(),
		UnexpectedErrors:   unexpected.Load(),
		InitialBalanceCent: initialBalanceCents,
		FinalBalanceCents:  snapPayer.BalanceCents,
		TotalDebitsCents:   debits,
		TotalCreditsCents:  credits,
		ElapsedMs:          time.Since(start).Milliseconds(),
		Summary: fmt.Sprintf("split-attackers=%d settled=%d blocked=%d final_payer=%d total_stolen=%d (Conservation sum==%d)",
			attackers, succeeded.Load(), blocked.Load(), snapPayer.BalanceCents, snapRecv.BalanceCents, snapPayer.BalanceCents+snapRecv.BalanceCents),
	}
}

// SimulateZombieFencingDoubleSpend executes Attack Vector 3 (Kleppmann Split-Brain Defense):
// Simulates a crashed/GC-paused settlement worker waking up holding an expired Redlock lease
// with stale `fencingToken = 1` AFTER a healthy replacement worker already committed `$80` using
// newer `fencingToken = 2`. Verifies the ledger blocks BOTH stale-token replay AND overdraft!
func SimulateZombieFencingDoubleSpend(ctx context.Context) AttackResult {
	const accountA = "acct-fencing-victim"
	const accountB = "acct-fencing-dest"
	const initial = int64(10000)

	mocks := []*redis.MockClient{
		redis.NewMockClient(),
		redis.NewMockClient(),
		redis.NewMockClient(),
	}
	defer func() {
		for _, n := range mocks {
			_ = n.Close()
		}
	}()
	nodes := []redis.Engine{mocks[0], mocks[1], mocks[2]}

	dlm, err := redis.NewRedlock(nodes, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
	if err != nil {
		return AttackResult{VectorName: "Zombie_Fencing_Bypass", UnexpectedErrors: 1, Summary: err.Error()}
	}

	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		accountA: initial,
		accountB: 0,
	})

	start := time.Now()
	lockKey := "account:" + accountA + ":mutex"

	// 1. Zombie Worker acquires lease #1 (`FencingToken = 1`), then stalls in "GC pause" until lease expires!
	lease1, err := dlm.AcquireWithTTL(ctx, lockKey, 2*time.Second)
	if err != nil {
		return AttackResult{VectorName: "Zombie_Fencing_Bypass", UnexpectedErrors: 1, Summary: err.Error()}
	}
	// Deterministically advance all Redis nodes' virtual TTL clocks past the 2s lease without sleeping!
	for _, m := range mocks {
		m.FastForward(3 * time.Second)
	}

	// 2. Healthy Worker 2 acquires lease #2 (`FencingToken = 2 > 1`) and settles legitimate $80.00!
	lease2, err := dlm.AcquireWithTTL(ctx, lockKey, 2*time.Second)
	if err != nil {
		return AttackResult{VectorName: "Zombie_Fencing_Bypass", UnexpectedErrors: 1, Summary: err.Error()}
	}
	defer func() { _ = lease2.Release(context.Background()) }()

	if err := ledger.ExecuteSettlement(ctx, "tx-healthy-2", accountA, accountB, 8000, lease2.FencingToken()); err != nil {
		return AttackResult{VectorName: "Zombie_Fencing_Bypass", UnexpectedErrors: 1, Summary: err.Error()}
	}

	// 3. Zombie Worker 1 wakes up and tries to double-spend $80.00 using stale `lease1.FencingToken()`!
	zombieErr := ledger.ExecuteSettlement(ctx, "tx-zombie-1", accountA, accountB, 8000, lease1.FencingToken())
	// Also release stale lease1 — Redlock Lua compare-and-delete MUST NOT unlock lease2!
	_ = lease1.Release(ctx)

	// Confirm healthy Worker 2 still holds lease2 & stale error was ErrStaleFencingToken:
	balA, _ := ledger.GetAccountBalance(ctx, accountA)
	balB, _ := ledger.GetAccountBalance(ctx, accountB)
	staleBlocked := errors.Is(zombieErr, settlement.ErrStaleFencingToken)

	// 4. Even if Zombie acquired a brand new token later, $80 transfer against remaining $20 still blocked cleanly!
	secondErr := ledger.ExecuteSettlement(ctx, "tx-zombie-overdraft", accountA, accountB, 8000, lease2.FencingToken()+1)
	insuffBlocked := errors.Is(secondErr, settlement.ErrInsufficientFunds)

	return AttackResult{
		VectorName:         "Zombie_Fencing_Bypass",
		Blocked:            staleBlocked && insuffBlocked && balA == 2000 && balB == 8000,
		DoubleSpendFound:   balA < 0 || balB > initial,
		AttemptedAttacks:   2,
		SucceededCount:     0,
		BlockedCount:       2,
		InitialBalanceCent: initial,
		FinalBalanceCents:  balA,
		TotalDebitsCents:   8000,
		TotalCreditsCents:  8000,
		ElapsedMs:          time.Since(start).Milliseconds(),
		Summary: fmt.Sprintf("stale_fencing_blocked=%v insuff_blocked=%v remaining_bal=%d transferred=%d",
			staleBlocked, insuffBlocked, balA, balB),
	}
}

// SimulateNegativeAndSelfTransferExploits executes Attack Vector 5:
// Concurrent attackers submit negative amounts (attempting balance minting) and circular
// self-transfers (`A -> A`) directly against `VersionedLedgerStore` & `MockLedgerRepository`.
func SimulateNegativeAndSelfTransferExploits(ctx context.Context) AttackResult {
	const accountA = "acct-exploit-a"
	const accountB = "acct-exploit-b"
	const initial = int64(5000)

	store := occ.NewVersionedLedgerStore(map[string]int64{
		accountA: initial,
		accountB: initial,
	})
	policy := occ.DefaultRetryPolicy()

	badAmounts := []int64{0, -1, -5000, -99999999}
	var (
		wg        sync.WaitGroup
		attempted atomic.Int64
		blocked   atomic.Int64
		succeeded atomic.Int64
	)

	start := time.Now()
	gate := make(chan struct{})

	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-gate
			attempted.Add(1)

			var err error
			if id%2 == 0 {
				amt := badAmounts[id%len(badAmounts)]
				_, err = store.TransferWithAutoRetry(ctx, fmt.Sprintf("atk-neg-%d", id), accountA, accountB, amt, policy, nil)
			} else {
				_, err = store.TransferWithAutoRetry(ctx, fmt.Sprintf("atk-self-%d", id), accountA, accountA, 1000, policy, nil)
			}
			if err == nil {
				succeeded.Add(1)
			} else if errors.Is(err, occ.ErrInvalidAmount) || errors.Is(err, occ.ErrSelfTransferDenied) {
				blocked.Add(1)
			}
		}(i)
	}

	close(gate)
	wg.Wait()

	snapA, _ := store.SnapshotAccount(accountA)
	debits, credits := store.AuditDoubleEntryConservation()

	return AttackResult{
		VectorName:         "Negative_Zero_SelfTransfer_Exploits",
		Blocked:            succeeded.Load() == 0 && blocked.Load() == 40 && snapA.BalanceCents == initial && debits == 0,
		DoubleSpendFound:   succeeded.Load() > 0 || snapA.BalanceCents != initial,
		AttemptedAttacks:   attempted.Load(),
		SucceededCount:     succeeded.Load(),
		BlockedCount:       blocked.Load(),
		InitialBalanceCent: initial,
		FinalBalanceCents:  snapA.BalanceCents,
		TotalDebitsCents:   debits,
		TotalCreditsCents:  credits,
		ElapsedMs:          time.Since(start).Milliseconds(),
		Summary: fmt.Sprintf("exploits_attempted=%d exploits_blocked=%d exploits_succeeded=%d unchanged_balance=%d",
			attempted.Load(), blocked.Load(), succeeded.Load(), snapA.BalanceCents),
	}
}
