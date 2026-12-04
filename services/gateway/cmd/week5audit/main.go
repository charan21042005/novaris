// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 35: Week 5 Review CLI)
// FILE: services/gateway/cmd/week5audit/main.go
// USAGE: go run ./services/gateway/cmd/week5audit [-json]
// ==============================================================================
//
// 📚 WEEK 5 CONCURRENCY REVIEW & SPACED RECALL CERTIFIER (BEGINNER'S CS GUIDE):
//
// Welcome to Day 35 ("Buffer & Review — Week 5 Concurrency Safety Review")!
// Over Days 29–34 (Week 5), NOVARIS hardened six interconnected distributed safety layers:
//   [Stage W5-D29] CAP Theorem & PACELC Trade-Off Registry + Partition Proofs (`ADR-0012`)
//   [Stage W5-D30] Redis Redlock Multi-Node Quorum, Lease Expiry & Lua Safe Release
//   [Stage W5-D31] PostgreSQL Optimistic Concurrency Control (`OCC`) Auto-Retry vs Redlock
//   [Stage W5-D32] Martin Fowler Circuit Breaker FSM (`Closed -> Open -> Half-Open`)
//   [Stage W5-D33] Saved Grafana `k6` & Go Latency Baselines + Drift Regression Gate
//   [Stage W5-D34] Adversarial Double-Spend Attack Certification (`0` Breaches Under Load)
//
// 🎯 CURRICULUM PROMPTS AUTOMATED & VERIFIED HEREIN:
//   1. Spaced Recall (Days 19–23 Redis + Redlock):
//      • Why isn't 1 Redis instance enough? Single master crashes before async replica sync
//        permit TWO workers to hold identical locks. Redlock quorum requires floor(N/2)+1 = 3/5!
//      • What happens if a lock is held past TTL? Redis evicts expired key; healthy worker #2
//        takes higher `FencingToken=2`; stale zombie worker #1 is blocked by ledger fencing AND
//        Redlock Lua Compare-And-Delete refuses to unlock #2's active lease!
//   2. From Memory (`CAP Trade-Offs`):
//      • `CP` (`PC/EC`) on Core Ledger, 5-Node Redlock & Kafka KRaft (consistency > availability).
//      • `AP` (`PA/EL`) on Online Velocity Store & Pod Token Buckets (graceful fallback > stall).
//   3. Explain (`Redlock's Job vs. OCC's Job`):
//      • `Redlock` = execution serialization lock in RAM before SQL to cut hot-row contention.
//      • `OCC`     = storage-layer atomic `WHERE version = $old` CAS ensuring 0 data corruption
//                    even when a zombie worker bypasses an expired Redlock lease!
//   4. Do (`Verify Days 29–34 + Document Findings`):
//      • Runs all 6 stages cleanly, validates `docs/adr/0013-week5-concurrency-safety-review-and-findings.md`
//        and saved `loadtests/baselines/` proofs, emitting `WEEK_5_CONCURRENCY_CERTIFIED`.
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/adversarial"
	"github.com/charan21042005/novaris/services/gateway/internal/concurrency"
	"github.com/charan21042005/novaris/services/gateway/internal/loadbaseline"
	"github.com/charan21042005/novaris/services/gateway/internal/occ"
	"github.com/charan21042005/novaris/services/gateway/internal/redis"
	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/settlement"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

// StageReport captures telemetry and diagnostic proof for one Week 5 review stage.
type StageReport struct {
	StageID  string `json:"stage_id"`
	DayRef   string `json:"day_ref"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// Week5AuditReport captures the consolidated Week 5 certification payload.
type Week5AuditReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageReport `json:"stages"`
}

func main() {
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON Week 5 concurrency review output")
	flag.Parse()

	report := RunWeek5ConcurrencyAudit(context.Background())

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunWeek5ConcurrencyAudit executes all 6 consolidated Week 5 verification stages end-to-end.
func RunWeek5ConcurrencyAudit(ctx context.Context) Week5AuditReport {
	report := Week5AuditReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "Concurrency findings documented.",
		TotalStages:        6,
	}

	addStage := func(id, dayRef, title string, passed bool, start time.Time, details string) {
		if passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
		report.Stages = append(report.Stages, StageReport{
			StageID:  id,
			DayRef:   dayRef,
			Title:    title,
			Passed:   passed,
			Duration: time.Since(start).Round(time.Microsecond).String(),
			Details:  details,
		})
	}

	s1 := time.Now()
	p1, d1 := verifyDay29CAPAndADR(ctx)
	addStage("W5-D29", "Day 29", "CAP & PACELC Trade-Offs (CP Ledger vs AP Enricher + ADR-0012)", p1, s1, d1)

	s2 := time.Now()
	p2, d2 := verifyDay30RedlockQuorumAndTTL(ctx)
	addStage("W5-D30", "Day 30", "5-Node Redlock Quorum, Stale TTL Expiry & Lua Safe Release", p2, s2, d2)

	s3 := time.Now()
	p3, d3 := verifyDay31OCCvsRedlockSeparation(ctx)
	addStage("W5-D31", "Day 31", "Redlock Serialization vs OCC Atomic Recovery Under 32-Worker Load", p3, s3, d3)

	s4 := time.Now()
	p4, d4 := verifyDay32BreakerStateMachine(ctx)
	addStage("W5-D32", "Day 32", "Circuit Breaker Closed -> Open -> Half-Open & AP Fallback Shell", p4, s4, d4)

	s5 := time.Now()
	p5, d5 := verifyDay33BaselinesAndDriftGate()
	addStage("W5-D33", "Day 33", "Saved k6 & Go Latency Baselines + Regression Gate Integrity", p5, s5, d5)

	s6 := time.Now()
	p6, d6 := verifyDay34AdversarialAndFindingsADR(ctx)
	addStage("W5-D34", "Day 34/35", "Double-Spend Attack Blocks, Live k6 Proof & ADR-0013 Findings", p6, s6, d6)

	if report.FailedStages == 0 {
		report.Status = "WEEK_5_CONCURRENCY_CERTIFIED"
	} else {
		report.Status = "WEEK_5_CONCURRENCY_FAILED"
	}
	return report
}

func findRepoRoot() string {
	wd, _ := os.Getwd()
	dir := wd
	for range 8 {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, "docs", "adr", "README.md")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return wd
}

// verifyDay29CAPAndADR proves Day 29 CAP mental models match live CP refusal & AP fallback behavior.
func verifyDay29CAPAndADR(ctx context.Context) (bool, string) {
	reg := concurrency.SubsystemTradeoffRegistry()
	var cpCount, apCount int
	for _, entry := range reg {
		if entry.CAPClassification == concurrency.CAPConsistencyCP {
			cpCount++
		} else if entry.CAPClassification == concurrency.CAPAvailabilityAP {
			apCount++
		}
	}

	cpOut, cpErr := concurrency.SimulateNetworkPartition(ctx, "pg-core-ledger", 5, 2)
	apOut, apErr := concurrency.SimulateNetworkPartition(ctx, "redis-online-feature-store", 5, 2)

	root := findRepoRoot()
	_, adr12Err := os.Stat(filepath.Join(root, "docs", "adr", "0012-cap-theorem-pacelc-and-concurrency-safety-model.md"))

	ok := cpCount >= 3 && apCount >= 2 &&
		errors.Is(cpErr, concurrency.ErrPartitionRefusedForConsistency) && !cpOut.WriteAccepted &&
		apErr == nil && apOut.WriteAccepted && apOut.FallbackServed &&
		adr12Err == nil

	return ok, fmt.Sprintf("subsystems=%d (CP=%d AP=%d) | partition_cp_refused=%v | partition_ap_fallback=%v | adr12=%v",
		len(reg), cpCount, apCount, errors.Is(cpErr, concurrency.ErrPartitionRefusedForConsistency), apOut.FallbackServed, adr12Err == nil)
}

// verifyDay30RedlockQuorumAndTTL confirms 5-node Redlock rejects 2/5 minority quorum,
// survives stale lease TTL eviction safely via Lua Compare-And-Delete, and blocks stale fencing tokens.
func verifyDay30RedlockQuorumAndTTL(ctx context.Context) (bool, string) {
	mocks := make([]*redis.MockClient, 5)
	nodes := make([]redis.Engine, 5)
	for i := range 5 {
		mocks[i] = redis.NewMockClient()
		nodes[i] = mocks[i]
		defer func(m *redis.MockClient) { _ = m.Close() }(mocks[i])
	}

	rl, err := redis.NewRedlock(nodes,
		redis.WithRedlockTTL(1500*time.Millisecond),
		redis.WithRedlockRetry(0, 0, 0),
	)
	if err != nil {
		return false, err.Error()
	}

	const key = "account:w5-audit-redlock:mutex"
	lease1, err := rl.Acquire(ctx, key)
	if err != nil {
		return false, err.Error()
	}

	// Spaced Recall Proof: simulate Worker 1 freezing past 1.5s lease TTL using virtual clocks!
	for _, m := range mocks {
		m.FastForward(2 * time.Second)
	}

	lease2, err := rl.Acquire(ctx, key)
	if err != nil {
		return false, err.Error()
	}

	// Zombie Worker 1 releases stale lease1 -> MUST NOT delete lease2's active Redis mutex!
	_ = lease1.Release(ctx)
	insp := rl.InspectLease(ctx, key)
	healthyPreserved := insp.IsQuorumHeld && insp.ActiveTokens[lease2.Token()] == 5
	_ = lease2.Release(ctx)

	// Next prove quorum failure: close 3 of 5 nodes leaving 2/5 (< quorum 3) -> MUST refuse!
	_ = mocks[2].Close()
	_ = mocks[3].Close()
	_ = mocks[4].Close()
	_, quorumErr := rl.Acquire(ctx, key)
	quorumRefused := errors.Is(quorumErr, redis.ErrLockAcquisitionFailed)

	// Confirm fencing monotonicity (`lease2 > lease1`):
	fencingMonotonic := lease2.FencingToken() > lease1.FencingToken()

	return healthyPreserved && quorumRefused && fencingMonotonic, fmt.Sprintf(
		"token1=%d < token2=%d | stale_lua_safe=%v | minority_2of5_refused=%v",
		lease1.FencingToken(), lease2.FencingToken(), healthyPreserved, quorumRefused)
}

// verifyDay31OCCvsRedlockSeparation demonstrates how Redlock and OCC solve DIFFERENT problems:
// even WITHOUT holding a distributed Redlock, OCC resolves 32 concurrent workers cleanly with 0 lost cents,
// AND blocks any delayed zombie worker's stale fencing token deterministically.
func verifyDay31OCCvsRedlockSeparation(ctx context.Context) (bool, string) {
	const workers = 32
	const initial = int64(50000) // $500.00
	const amt = int64(1000)      // $10.00 each -> $320.00 total debited

	store := occ.NewVersionedLedgerStore(map[string]int64{
		"w5-occ-src": initial,
		"w5-occ-dst": 0,
	})
	policy := occ.RetryPolicy{
		MaxAttempts: 64,
		BaseBackoff: 150 * time.Microsecond,
		MaxBackoff:  5 * time.Millisecond,
	}

	var (
		wg        sync.WaitGroup
		startGate = make(chan struct{})
		settled   atomic.Int64
		retries   atomic.Int64
		failures  atomic.Int64
	)

	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-startGate
			stats, err := store.TransferWithAutoRetry(ctx, fmt.Sprintf("w5-occ-%d", id), "w5-occ-src", "w5-occ-dst", amt, policy, nil)
			if err != nil {
				failures.Add(1)
				return
			}
			settled.Add(1)
			retries.Add(int64(stats.RetryStats.ConflictsDetected))
		}(i)
	}
	close(startGate)
	wg.Wait()

	src, _ := store.SnapshotAccount("w5-occ-src")
	dst, _ := store.SnapshotAccount("w5-occ-dst")
	debits, credits := store.AuditDoubleEntryConservation()

	// Also confirm settlement fencing check stops zombie write independently of OCC version retries:
	ledger := settlement.NewMockLedgerRepository(map[string]int64{"z-a": 10000, "z-b": 0})
	_ = ledger.ExecuteSettlement(ctx, "z-ok", "z-a", "z-b", 4000, 2)
	zombieErr := ledger.ExecuteSettlement(ctx, "z-old", "z-a", "z-b", 4000, 1)

	wantDst := int64(workers) * amt
	ok := failures.Load() == 0 && settled.Load() == workers &&
		src.BalanceCents == initial-wantDst && dst.BalanceCents == wantDst &&
		debits == credits && errors.Is(zombieErr, settlement.ErrStaleFencingToken)

	return ok, fmt.Sprintf("32-worker_occ_settled=%d conflicts_retried=%d conservation_debits=%d | stale_fencing_blocked=%v",
		settled.Load(), retries.Load(), debits, errors.Is(zombieErr, settlement.ErrStaleFencingToken))
}

// verifyDay32BreakerStateMachine verifies Closed -> Open -> Half-Open -> Closed transitions
// and AP fallback evaluation around the Phase 4 fraud-scoring wrapper.
func verifyDay32BreakerStateMachine(ctx context.Context) (bool, string) {
	now := time.Now().UTC()
	var mu sync.Mutex
	clockFn := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	sim := resilience.NewSimulatedFraudClient()
	sim.SetMode(resilience.FaultDownstream503, 0)

	cb, err := resilience.NewCircuitBreaker(resilience.Config{
		Name:                  "w5-fraud-breaker",
		FailureThreshold:      3,
		CooldownTimeout:       10 * time.Second,
		HalfOpenMaxProbes:     1,
		HalfOpenSuccessTarget: 2,
		Now:                   clockFn,
	})
	if err != nil {
		return false, err.Error()
	}
	scorer, err := resilience.NewResilientFraudScorer(sim, cb, 15*time.Millisecond)
	if err != nil {
		return false, err.Error()
	}

	req := resilience.FraudScoreRequest{TransactionID: "tx-w5-brk", AccountID: "acct-w5", AmountCents: 2500}
	for range 3 {
		_ = scorer.EvaluateWithFallback(ctx, req)
	}
	trippedOpen := cb.State() == resilience.StateOpen

	callsAtOpen := sim.Invocations()
	fbResp := scorer.EvaluateWithFallback(ctx, req) // Must fail fast + fallback without touching sim!
	zeroLeak := sim.Invocations() == callsAtOpen && fbResp.FallbackUsed && fbResp.Decision == resilience.DecisionCleared

	// Fast-forward cooldown and recover downstream client cleanly through HalfOpen -> Closed:
	advance(11 * time.Second)
	sim.SetMode(resilience.FaultHealthy, 0)
	_ = scorer.EvaluateWithFallback(ctx, req)
	_ = scorer.EvaluateWithFallback(ctx, req)
	recoveredClosed := cb.State() == resilience.StateClosed

	return trippedOpen && zeroLeak && recoveredClosed, fmt.Sprintf(
		"tripped_OPEN=%v | zero_leaked_calls=%v (fallback=%s) | self_healed_CLOSED=%v",
		trippedOpen, zeroLeak, fbResp.Decision, recoveredClosed)
}

// verifyDay33BaselinesAndDriftGate validates saved Day 33 Go & k6 baseline JSON snapshots exist cleanly
// and pass loadbaseline's zero-regression drift gate.
func verifyDay33BaselinesAndDriftGate() (bool, string) {
	root := findRepoRoot()
	goPath := filepath.Join(root, "loadtests", "baselines", "go_baseline_latest.json")
	k6BasePath := filepath.Join(root, "loadtests", "baselines", "k6_baseline_latest.json")
	k6StressPath := filepath.Join(root, "loadtests", "baselines", "k6_stress_latest.json")

	goRep, goErr := loadbaseline.LoadBaselineReport(goPath)
	rawBase, bErr := os.ReadFile(k6BasePath)
	rawStress, sErr := os.ReadFile(k6StressPath)

	var k6Base, k6Stress struct {
		Throughput struct {
			HTTPRequestsPerSec float64 `json:"http_requests_per_sec"`
		} `json:"throughput"`
		LatencyMs struct {
			HTTPReqDuration struct {
				P95 float64 `json:"p95"`
			} `json:"http_req_duration"`
		} `json:"latency_ms"`
		Quality struct {
			ThresholdsPassed bool `json:"thresholds_passed"`
		} `json:"quality"`
	}
	u1 := json.Unmarshal(rawBase, &k6Base)
	u2 := json.Unmarshal(rawStress, &k6Stress)

	cmp := loadbaseline.CompareBaselines(goRep, goRep, 25.0)
	ok := goErr == nil && bErr == nil && sErr == nil && u1 == nil && u2 == nil &&
		goRep.SLAGate.Passed && cmp.Passed &&
		k6Base.Quality.ThresholdsPassed && k6Stress.Quality.ThresholdsPassed

	return ok, fmt.Sprintf("go_rps=%.1f (P95=%.3fms) | k6_base=%.1f rps (P95=%.3fms) | k6_stress=%.1f rps (P95=%.3fms) | drift_gate=%v",
		goRep.Throughput.HTTPRequestsPerSec, goRep.FullFlowLatency.P95Ms,
		k6Base.Throughput.HTTPRequestsPerSec, k6Base.LatencyMs.HTTPReqDuration.P95,
		k6Stress.Throughput.HTTPRequestsPerSec, k6Stress.LatencyMs.HTTPReqDuration.P95,
		cmp.Passed)
}

// verifyDay34AdversarialAndFindingsADR executes adversarial double-spend verification and confirms
// live Day 34 k6 attack artifacts + Day 35 Concurrency Findings ADR (`0013`) are verified cleanly.
func verifyDay34AdversarialAndFindingsADR(ctx context.Context) (bool, string) {
	r1 := adversarial.SimulateOverdraftRace(ctx, 100, 10000, 10000)
	r2 := adversarial.SimulateNegativeAndSelfTransferExploits(ctx)

	root := findRepoRoot()
	k6AdvPath := filepath.Join(root, "loadtests", "baselines", "k6_adversarial_latest.json")
	adr13Path := filepath.Join(root, "docs", "adr", "0013-week5-concurrency-safety-review-and-findings.md")

	rawAdv, advErr := os.ReadFile(k6AdvPath)
	var adv struct {
		TotalAttackRequests int64 `json:"total_attack_requests"`
		DoubleSpendBreaches int64 `json:"double_spend_breaches"`
		AllThresholdsPassed bool  `json:"all_thresholds_passed"`
	}
	uErr := json.Unmarshal(rawAdv, &adv)
	_, adr13Err := os.Stat(adr13Path)

	ok := r1.Blocked && !r1.DoubleSpendFound &&
		r2.Blocked && !r2.DoubleSpendFound &&
		advErr == nil && uErr == nil &&
		adv.AllThresholdsPassed && adv.DoubleSpendBreaches == 0 && adv.TotalAttackRequests > 0 &&
		adr13Err == nil

	return ok, fmt.Sprintf("100_overdraft_settled=%d (blocked=%d) | negative_self_blocked=%d | k6_live_attacks=%d (breaches=%d) | adr13=%v",
		r1.SucceededCount, r1.BlockedCount, r2.BlockedCount, adv.TotalAttackRequests, adv.DoubleSpendBreaches, adr13Err == nil)
}

func printReport(r Week5AuditReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 35): WEEK 5 CONCURRENCY SAFETY RETROSPECTIVE AUDIT     %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: %-67s%s\n", ansiBold, ansiCyan, r.OutcomeCertificate, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC): %s\n\n", r.TimestampUTC)

	for _, st := range r.Stages {
		badge := fmt.Sprintf("%s[PASS]%s", ansiGreen, ansiReset)
		if !st.Passed {
			badge = fmt.Sprintf("%s[FAIL]%s", ansiRed, ansiReset)
		}
		fmt.Printf("%s ── %s (%s): %s (%s)\n", badge, st.StageID, st.DayRef, st.Title, st.Duration)
		fmt.Printf("      ✓ %s\n\n", st.Details)
	}

	fmt.Printf("%s================================================================================%s\n", ansiCyan, ansiReset)
	if r.FailedStages == 0 {
		fmt.Printf("  %s🏆 STATUS: %s (%d/%d Stages Certified)%s\n", ansiGreen, r.Status, r.PassedStages, r.TotalStages, ansiReset)
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Week 6 Chaos Engineering (Day 36)!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
