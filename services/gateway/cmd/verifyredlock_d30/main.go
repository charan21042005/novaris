// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 30: Redlock Refinement CLI)
// FILE: services/gateway/cmd/verifyredlock_d30/main.go
// PURPOSE: Automated 5-Stage Day 30 Verification of Redlock Expiry, Crashed Holders
//          & Lock Survival Across Settlement Worker Instance Restarts (Lab L2/L3)
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW:
//
// Unlike Day 23's `cmd/verifyredlock` (which proved basic mutual exclusion),
// Day 30's `cmd/verifyredlock_d30` deliberately injects adversarial lease failures:
//
//   • Stage RDL-D30-01 (Expired Lock & Zombie Immunity):
//     Simulates Worker 1 freezing past TTL, Worker 2 acquiring legally, and Worker 1
//     calling Release() blindly—proving Lua `CompareAndDelete` protects Worker 2's lease.
//
//   • Stage RDL-D30-02 (Crashed Holder TTL Recovery Across 5 Nodes):
//     Worker 1 acquires the 5-node Redlock lease and crashes (`SIGKILL`, no Release).
//     Verifies mutual exclusion holds while t < TTL, then self-heals upon TTL expiration.
//
//   • Stage RDL-D30-03 (Quorum Fencing Monotonicity Across Worker Restarts):
//     Creates 4 independent fresh `Redlock` instances (simulating pod restarts with zero
//     shared RAM) and verifies `nextQuorumFencingToken` issues F4 > F3 > F2 > F1.
//
//   • Stage RDL-D30-04 (Watchdog Quorum-Loss Context Revocation):
//     Starts `WithLockAutoRenew`, kills 3/5 Redis masters mid-flight, and confirms the
//     active operation's `context.Context` cancels immediately with `ErrLockLeaseLost`.
//
//   • Stage RDL-D30-05 (Live Settlement Worker Restart Survival — Lab L3 Proof):
//     Proves a live lock on `account:acc` survives a `SettlementWorker` instance restart,
//     executes exactly-once settlement via `SettlementWorker.HandleMessage`, and blocks
//     any stale zombie write via `settlement.ErrStaleFencingToken`.
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

const (
	ansiReset  = "\033[0m"
	ansiGreen  = "\033[32m"
	ansiRed    = "\033[31m"
	ansiCyan   = "\033[36m"
	ansiYellow = "\033[33m"
	ansiBold   = "\033[1m"
)

// StageResult records outcome telemetry for a single Day 30 Redlock verification stage.
type StageResult struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyRedlockDay30Report captures the complete Day 30 certification report.
type VerifyRedlockDay30Report struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageResult `json:"stages"`
}

// main parses optional CLI flags (`--json`) and renders the Day 30 Redlock verification dashboard.
//
// ⚙️ Beginner Education Note:
// Running without flags renders human-readable colorized verification badges (`[PASS]/[FAIL]`);
// passing `-json` outputs deterministic JSON for automated GitHub Actions quality gates.
func main() {
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON certification output")
	flag.Parse()

	// Execute all 5 deterministic Day 30 lease-expiry and worker-restart stages.
	report := RunDay30RedlockAudit(context.Background())

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	// Non-zero exit code stops CI merges immediately if any Redlock safety invariant regresses.
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// make5NodeMockEnsemble builds 5 completely independent in-memory Redis nodes (`N = 5`).
//
// ⚙️ Beginner Education Note:
// Why 5 nodes instead of 1 master + 4 replicas? Redlock explicitly forbids asynchronous
// replication! Every node is an independent consensus voter (`quorum = floor(5/2)+1 = 3`),
// allowing up to `F = 2` crashed Redis instances without split-brain!
func make5NodeMockEnsemble() ([]*redis.MockClient, []redis.Engine) {
	mocks := make([]*redis.MockClient, 5)
	engines := make([]redis.Engine, 5)
	for i := range 5 {
		mocks[i] = redis.NewMockClient()
		engines[i] = mocks[i]
	}
	return mocks, engines
}

// RunDay30RedlockAudit executes all 5 deterministic Day 30 edge-case & worker-restart stages.
func RunDay30RedlockAudit(ctx context.Context) VerifyRedlockDay30Report {
	report := VerifyRedlockDay30Report{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "Lock survives instance restarts.",
		TotalStages:        5,
	}

	appendStage := func(id, title string, passed bool, start time.Time, details string) {
		if passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
		report.Stages = append(report.Stages, StageResult{
			StageID:  id,
			Title:    title,
			Passed:   passed,
			Duration: time.Since(start).Round(time.Microsecond).String(),
			Details:  details,
		})
	}

	// Stage 1: Expired Lock Protection & Zombie Release Immunity
	s1 := time.Now()
	s1Pass, s1Details := verifyExpiredLockZombieRelease(ctx)
	appendStage("RDL-D30-01", "Expired Lock Protection & Zombie Release Immunity", s1Pass, s1, s1Details)

	// Stage 2: Crashed Lock Holder Auto-Recovery Across 5-Node Quorum
	s2 := time.Now()
	s2Pass, s2Details := verifyCrashedHolderRecovery(ctx)
	appendStage("RDL-D30-02", "Crashed Holder Auto-Recovery Across 5-Node Quorum", s2Pass, s2, s2Details)

	// Stage 3: Quorum Fencing Monotonicity Across Worker Process Restarts
	s3 := time.Now()
	s3Pass, s3Details := verifyQuorumFencingAcrossRestarts(ctx)
	appendStage("RDL-D30-03", "Quorum Fencing Monotonicity Across Worker Restarts", s3Pass, s3, s3Details)

	// Stage 4: Watchdog Quorum-Loss Context Revocation
	s4 := time.Now()
	s4Pass, s4Details := verifyWatchdogQuorumRevocation(ctx)
	appendStage("RDL-D30-04", "Watchdog Quorum-Loss Context Revocation (ErrLockLeaseLost)", s4Pass, s4, s4Details)

	// Stage 5: Live Settlement Worker Instance Restart Handover (Lab L3 Survival Proof)
	s5 := time.Now()
	s5Pass, s5Details := verifyWorkerRestartSurvival(ctx)
	appendStage("RDL-D30-05", "Settlement Worker Restart Survival & Stale Fence Rejection (Lab L3)", s5Pass, s5, s5Details)

	if report.FailedStages == 0 {
		report.Status = "DAY_30_REDLOCK_REFINEMENT_CERTIFIED"
	} else {
		report.Status = "DAY_30_REDLOCK_REFINEMENT_FAILED"
	}
	return report
}

// verifyExpiredLockZombieRelease proves Stage RDL-D30-01:
// A frozen ("zombie") worker waking AFTER its lock expired and blindly calling Release()
// NEVER deletes a healthy successor's lease because Lua `CompareAndDelete` checks token equality.
func verifyExpiredLockZombieRelease(ctx context.Context) (bool, string) {
	mocks, engines := make5NodeMockEnsemble()
	r, err := redis.NewRedlock(engines, redis.WithRedlockTTL(1*time.Second), redis.WithRedlockRetry(0, 0, 0))
	if err != nil {
		return false, err.Error()
	}

	const resource = "verify:d30:zombie_release"
	zombieLock, err := r.Acquire(ctx, resource)
	if err != nil {
		return false, err.Error()
	}
	for _, m := range mocks {
		m.FastForward(2 * time.Second)
	}
	healthyLock, err := r.Acquire(ctx, resource)
	if err != nil {
		return false, fmt.Sprintf("post-expiry reacquire failed: %v", err)
	}
	defer func() { _ = healthyLock.Release(ctx) }()

	// Zombie tries blindly releasing old expired lock -> MUST leave healthyLock intact!
	_ = zombieLock.Release(ctx)
	insp := r.InspectLease(ctx, resource)
	if !insp.IsQuorumHeld || insp.ActiveTokens[healthyLock.Token()] != 5 {
		return false, fmt.Sprintf("zombie release corrupted active owner lease: %+v", insp)
	}
	return true, fmt.Sprintf("Lua CompareAndDelete blocked zombie release; active lease intact across %d/5 nodes", insp.HealthyNodes)
}

// verifyCrashedHolderRecovery proves Stage RDL-D30-02:
// If Worker 1 holds a lock and suffers SIGKILL before Release(), Worker 2 stays blocked safely
// while TTL remains valid, then automatically takes over once Redis TTL expires.
func verifyCrashedHolderRecovery(ctx context.Context) (bool, string) {
	mocks, engines := make5NodeMockEnsemble()
	r1, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
	r2, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))

	const resource = "verify:d30:crashed_holder"
	l1, err := r1.Acquire(ctx, resource)
	if err != nil {
		return false, err.Error()
	}

	// Simulate Worker 1 SIGKILL crash (never releases). Before TTL, Worker 2 must stay blocked.
	for _, m := range mocks {
		m.FastForward(500 * time.Millisecond)
	}
	if _, err := r2.Acquire(ctx, resource); !errors.Is(err, redis.ErrLockAcquisitionFailed) {
		return false, fmt.Sprintf("expected ErrLockAcquisitionFailed pre-TTL, got %v", err)
	}

	// Advance past TTL: Redis evicts crashed holder lease cleanly, Worker 2 recovers automatically!
	for _, m := range mocks {
		m.FastForward(2 * time.Second)
	}
	l2, err := r2.Acquire(ctx, resource)
	if err != nil {
		return false, fmt.Sprintf("recovery failed post-TTL: %v", err)
	}
	defer func() { _ = l2.Release(ctx) }()
	if l2.FencingToken() <= l1.FencingToken() {
		return false, fmt.Sprintf("expected F2 (%d) > F1 (%d)", l2.FencingToken(), l1.FencingToken())
	}
	return true, fmt.Sprintf("Pre-TTL blocked safely; Post-TTL recovered seamlessly (F1=%d -> F2=%d)", l1.FencingToken(), l2.FencingToken())
}

// verifyQuorumFencingAcrossRestarts proves Stage RDL-D30-03:
// Recreating brand-new `Redlock` instances (simulating pod restarts with zero shared memory)
// still emits strictly increasing fencing tokens via quorum key `redlock:fencing:global`.
func verifyQuorumFencingAcrossRestarts(ctx context.Context) (bool, string) {
	_, engines := make5NodeMockEnsemble()
	const resource = "verify:d30:fencing_restarts"
	var prev int64
	tokens := make([]int64, 0, 4)

	for range 4 {
		freshManager, err := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second))
		if err != nil {
			return false, err.Error()
		}
		lk, err := freshManager.Acquire(ctx, resource)
		if err != nil {
			return false, err.Error()
		}
		tok := lk.FencingToken()
		if tok <= prev {
			return false, fmt.Sprintf("non-monotonic token %d <= %d across restart", tok, prev)
		}
		tokens = append(tokens, tok)
		prev = tok
		_ = lk.Release(ctx)
	}
	return true, fmt.Sprintf("4 independent worker restarts produced strict quorum tokens %v", tokens)
}

// verifyWatchdogQuorumRevocation proves Stage RDL-D30-04:
// Dropping 3/5 Redis masters during `WithLockAutoRenew` triggers immediate lease revocation
// and cancels `opCtx` cleanly (`ErrLockLeaseLost`) before stale state commits.
func verifyWatchdogQuorumRevocation(ctx context.Context) (bool, string) {
	mocks, engines := make5NodeMockEnsemble()
	r, _ := redis.NewRedlock(engines,
		redis.WithRedlockTTL(90*time.Millisecond),
		redis.WithRedlockNodeTimeout(15*time.Millisecond),
		redis.WithRedlockRetry(0, 0, 0),
	)

	var canceled atomic.Bool
	err := r.WithLockAutoRenew(ctx, "verify:d30:watchdog_revoke", 90*time.Millisecond, func(opCtx context.Context, _ *redis.Lock) error {
		_ = mocks[2].Close()
		_ = mocks[3].Close()
		_ = mocks[4].Close()

		select {
		case <-opCtx.Done():
			canceled.Store(true)
			return context.Cause(opCtx)
		case <-time.After(1 * time.Second):
			return errors.New("watchdog failed to cancel lost lease")
		}
	})

	if !canceled.Load() || !errors.Is(err, redis.ErrLockLeaseLost) {
		return false, fmt.Sprintf("canceled=%v err=%v", canceled.Load(), err)
	}
	return true, "Watchdog aborted active operation immediately on 2/5 quorum drop (ErrLockLeaseLost)"
}

// verifyWorkerRestartSurvival proves Stage RDL-D30-05 (Lab L3):
// Confirms a live Redlock lease survives a `SettlementWorker` instance restarting, settles
// once post-expiry with strictly higher fencing `F2`, and blocks zombie `F1` via ErrStaleFencingToken.
func verifyWorkerRestartSurvival(ctx context.Context) (bool, string) {
	mocks, engines := make5NodeMockEnsemble()
	const payerID = "acc_cli_restart_01"
	const payeeID = "acc_cli_merchant_01"

	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		payerID: 30000, // $300.00
		payeeID: 0,
	})

	// Worker 1 locks account, gets fencing token F1, then stalls/crashes without release.
	rl1, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(1500*time.Millisecond), redis.WithRedlockRetry(0, 0, 0))
	lock1, err := redis.NewAccountMutex(rl1).LockAccount(ctx, payerID)
	if err != nil {
		return false, err.Error()
	}

	// Restarted Worker 2 observes surviving lock intact pre-TTL!
	rl2, _ := redis.NewRedlock(engines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(0, 0, 0))
	insp := rl2.InspectLease(ctx, "account:"+payerID+":mutex")
	if !insp.IsQuorumHeld {
		return false, "lock vanished before TTL expiry during sibling restart"
	}

	// Fast-forward past TTL so crashed lock frees safely for Worker 2:
	for _, m := range mocks {
		m.FastForward(2 * time.Second)
	}

	worker2, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		WorkerID:     "verify-worker-02",
		Ledger:       ledger,
		AccountMutex: redis.NewAccountMutex(rl2),
		Producer:     streaming.NewMockProducer(),
	})
	if err != nil {
		return false, err.Error()
	}
	defer func() { _ = worker2.Close() }()

	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		Version:       "1.0",
		TransactionID: uuid.New().String(),
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   10000,
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	raw, _ := json.Marshal(evt)
	if err := worker2.HandleMessage(ctx, kafka.Message{Topic: settlement.TopicTxInitiated, Key: []byte(payerID), Value: raw}); err != nil {
		return false, fmt.Sprintf("worker 2 settlement failed: %v", err)
	}

	// Zombie Worker 1 attempts late commit with expired F1 -> MUST reject!
	zombieErr := ledger.ExecuteSettlement(ctx, uuid.New().String(), payerID, payeeID, 10000, lock1.FencingToken())
	if !errors.Is(zombieErr, settlement.ErrStaleFencingToken) {
		return false, fmt.Sprintf("expected ErrStaleFencingToken rejecting stale F1, got %v", zombieErr)
	}

	bal, _ := ledger.GetAccountBalance(ctx, payerID)
	if bal != 20000 {
		return false, fmt.Sprintf("balance drift detected: got %d, want 20000", bal)
	}
	return true, fmt.Sprintf("Lock survived restart pre-TTL (%d/5 nodes), settled once ($300->$200, F2=%d), zombie F1=%d blocked!",
		insp.HealthyNodes, ledger.HighestFencingToken(payerID), lock1.FencingToken())
}

// printReport renders the ANSI Day 30 terminal certification banner and 5-stage diagnostic summary.
func printReport(r VerifyRedlockDay30Report) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 30): REDLOCK EXPIRY & INSTANCE RESTART VERIFIER      %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: %-67s%s\n", ansiBold, ansiCyan, r.OutcomeCertificate, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC): %s\n\n", r.TimestampUTC)

	for _, st := range r.Stages {
		badge := fmt.Sprintf("%s[PASS]%s", ansiGreen, ansiReset)
		if !st.Passed {
			badge = fmt.Sprintf("%s[FAIL]%s", ansiRed, ansiReset)
		}
		fmt.Printf("%s ── %s: %s (%s)\n", badge, st.StageID, st.Title, st.Duration)
		fmt.Printf("      ✓ %s\n\n", st.Details)
	}

	fmt.Printf("%s================================================================================%s\n", ansiCyan, ansiReset)
	if r.FailedStages == 0 {
		fmt.Printf("  %s🏆 STATUS: %s (%d/%d Stages Certified)%s\n", ansiGreen, r.Status, r.PassedStages, r.TotalStages, ansiReset)
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 31 OCC Auto-Retry Refinement!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
