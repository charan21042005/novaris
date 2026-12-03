// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 31: OCC Refinement CLI)
// FILE: services/gateway/cmd/verifyocc/main.go
// PURPOSE: Automated 5-Stage Day 31 Verification of OCC Automatic Conflict Retry,
//          MVCC Serialization Recovery & Double-Entry Zero-Loss Conservation (L2/L3)
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW:
//
// On Day 09, we verified that OCC REJECTS stale writes (`0 rows affected`).
// On Day 31 (`OCC Refinement`), we verify that REJECTED writes automatically RETRY
// safely with fresh snapshots and full cryptographic jitter—resolving high contention
// without losing a single transaction or corrupting a single cent!
//
//   • Stage OCC-D31-01: Transient `ErrOptimisticLockConflict` + MVCC `SQLSTATE 40001`
//     automatic full-jitter recovery (`ExecuteWithRetry`).
//   • Stage OCC-D31-02: Non-Retryable Domain Rejection Fail-Fast (`ErrInsufficientFunds`
//     & `ErrDuplicateTransaction` stop at Attempt #1 cleanly).
//   • Stage OCC-D31-03: 32-Worker Shared Account Contention (`TransferWithAutoRetry`)
//     proving 32/32 transfers resolve cleanly (`Sum(Debits) == Sum(Credits)`).
//   • Stage OCC-D31-04: Overdraft Boundary Under Contention (`$100` wallet x `20` workers
//     withdrawing `$25` -> exact `4` settled, `16` rejected, `$0` negative leak).
//   • Stage OCC-D31-05: Live `SettlementWorker` Recovery From Injected MVCC `40001`
//     Collisions (`TotalOCCRetries == 3`, `TotalSettled == 1`, `TotalFailed == 0`).
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/occ"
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

// StageResult records diagnostic telemetry for one Day 31 OCC verification stage.
type StageResult struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyOCCReport captures the complete Day 31 certification report for ANSI & CI JSON output.
type VerifyOCCReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageResult `json:"stages"`
}

// main parses CLI flags (`--json`) and executes the 5-stage Day 31 OCC audit suite.
//
// ⚙️ Beginner Education Note:
// Running without flags renders an operator-friendly ANSI dashboard showing each stage pass/fail;
// passing `-json` outputs deterministic telemetry consumed by GitHub Actions CI pipelines.
func main() {
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON certification output")
	flag.Parse()

	// Run all 5 deterministic OCC & MVCC conflict-resolution checks cleanly.
	report := RunDay31OCCAudit(context.Background())

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	// Non-zero exit code stops CI builds immediately if any data-loss or conflict bug regresses.
	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunDay31OCCAudit runs all 5 deterministic Day 31 OCC retry & MVCC conservation proofs.
func RunDay31OCCAudit(ctx context.Context) VerifyOCCReport {
	report := VerifyOCCReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "Conflicts resolved without data loss.",
		TotalStages:        5,
	}

	addStage := func(id, title string, passed bool, start time.Time, details string) {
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

	s1 := time.Now()
	p1, d1 := verifyMVCCConflictAutoRetry(ctx)
	addStage("OCC-D31-01", "MVCC (40001) & CAS Version Conflict Automatic Retry", p1, s1, d1)

	s2 := time.Now()
	p2, d2 := verifyTerminalErrorsFailFast(ctx)
	addStage("OCC-D31-02", "Non-Retryable Business Errors Fail-Fast (Zero Wasted Retries)", p2, s2, d2)

	s3 := time.Now()
	p3, d3 := verify32WorkerContentionResolution(ctx)
	addStage("OCC-D31-03", "32-Worker Hot-Account Double-Entry Contention (Lab L3 Zero Loss)", p3, s3, d3)

	s4 := time.Now()
	p4, d4 := verifyOverdraftFloorUnderContention(ctx)
	addStage("OCC-D31-04", "Overdraft Floor Conservation Under 20-Worker Contention", p4, s4, d4)

	s5 := time.Now()
	p5, d5 := verifyWorkerMVCCRecovery(ctx)
	addStage("OCC-D31-05", "Live SettlementWorker Recovery From MVCC Serialization Conflicts", p5, s5, d5)

	if report.FailedStages == 0 {
		report.Status = "DAY_31_OCC_REFINEMENT_CERTIFIED"
	} else {
		report.Status = "DAY_31_OCC_REFINEMENT_FAILED"
	}
	return report
}

// verifyMVCCConflictAutoRetry proves Stage OCC-D31-01: transient CAS & Postgres 40001 collisions
// resolve cleanly within bounded backoff without propagating artificial failures.
func verifyMVCCConflictAutoRetry(ctx context.Context) (bool, string) {
	policy := occ.RetryPolicy{MaxAttempts: 6, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 4 * time.Millisecond}
	var calls int
	out, metrics, err := occ.ExecuteWithRetry(ctx, policy, nil, func(_ int) (string, error) {
		calls++
		if calls <= 3 {
			return "", fmt.Errorf("pq: could not serialize access (SQLSTATE 40001)")
		}
		return "COMMITTED", nil
	})
	if err != nil || out != "COMMITTED" || metrics.ConflictsDetected != 3 || metrics.Attempts != 4 {
		return false, fmt.Sprintf("err=%v metrics=%+v", err, metrics)
	}
	return true, fmt.Sprintf("Resolved %d MVCC 40001 conflicts cleanly on attempt #%d (Backoff=%v)",
		metrics.ConflictsDetected, metrics.Attempts, metrics.TotalBackoff.Round(time.Microsecond))
}

// verifyTerminalErrorsFailFast proves Stage OCC-D31-02: insufficient funds aborts on Attempt #1.
func verifyTerminalErrorsFailFast(ctx context.Context) (bool, string) {
	var attempts int
	_, metrics, err := occ.ExecuteWithRetry(ctx, occ.DefaultRetryPolicy(), nil, func(_ int) (int, error) {
		attempts++
		return 0, occ.ErrInsufficientFunds
	})
	if !errors.Is(err, occ.ErrInsufficientFunds) || attempts != 1 || metrics.ConflictsDetected != 0 {
		return false, fmt.Sprintf("expected fail-fast attempt=1, got attempts=%d err=%v", attempts, err)
	}
	return true, "ErrInsufficientFunds aborted immediately at Attempt #1 (0 spurious retries)"
}

// verify32WorkerContentionResolution proves Stage OCC-D31-03 (Lab L3): 32 concurrent workers
// targeting one shared payer/payee resolve 100% cleanly with exact Sum(Debits) == Sum(Credits).
func verify32WorkerContentionResolution(ctx context.Context) (bool, string) {
	const workers = 32
	const amount = int64(500)
	store := occ.NewVersionedLedgerStore(map[string]int64{
		"verify_payer": 100000,
		"verify_payee": 0,
	})
	policy := occ.RetryPolicy{MaxAttempts: 64, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 12 * time.Millisecond}

	var wg sync.WaitGroup
	gate := make(chan struct{})
	var errs atomic.Int64

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-gate
			_, err := store.TransferWithAutoRetry(ctx, fmt.Sprintf("cli_32w_%d", idx), "verify_payer", "verify_payee", amount, policy, func(_ int) {
				runtime.Gosched()
			})
			if err != nil {
				errs.Add(1)
			}
		}(i)
	}
	close(gate)
	wg.Wait()

	debits, credits := store.AuditDoubleEntryConservation()
	payer, _ := store.SnapshotAccount("verify_payer")
	payee, _ := store.SnapshotAccount("verify_payee")
	if errs.Load() != 0 || debits != credits || payer.BalanceCents != 84000 || payee.BalanceCents != 16000 || payer.Version != 33 {
		return false, fmt.Sprintf("errs=%d debits=%d credits=%d payer=%+v payee=%+v", errs.Load(), debits, credits, payer, payee)
	}
	return true, fmt.Sprintf("32/32 transfers resolved over %d real OCC collisions | Version 1->%d | Debits==Credits==%dc",
		store.TotalConflictsObserved(), payer.Version, debits)
}

// verifyOverdraftFloorUnderContention proves Stage OCC-D31-04: under intense version collisions,
// a $100 wallet still blocks overdrafts strictly (`4` wins, `16` rejected cleanly).
func verifyOverdraftFloorUnderContention(ctx context.Context) (bool, string) {
	store := occ.NewVersionedLedgerStore(map[string]int64{
		"od_wallet":   10000, // $100.00
		"od_merchant": 0,
	})
	policy := occ.RetryPolicy{MaxAttempts: 32, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 10 * time.Millisecond}

	var wg sync.WaitGroup
	gate := make(chan struct{})
	var wins, rejected atomic.Int64

	for i := range 20 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-gate
			_, err := store.TransferWithAutoRetry(ctx, fmt.Sprintf("cli_od_%d", idx), "od_wallet", "od_merchant", 2500, policy, func(_ int) {
				runtime.Gosched()
			})
			if err == nil {
				wins.Add(1)
			} else if errors.Is(err, occ.ErrInsufficientFunds) {
				rejected.Add(1)
			}
		}(i)
	}
	close(gate)
	wg.Wait()

	w, _ := store.SnapshotAccount("od_wallet")
	if wins.Load() != 4 || rejected.Load() != 16 || w.BalanceCents != 0 {
		return false, fmt.Sprintf("wins=%d rejected=%d balance=%d", wins.Load(), rejected.Load(), w.BalanceCents)
	}
	return true, "Exact conservation preserved under contention: 4/20 approved ($100->$0), 16/20 safely rejected"
}

// verifyWorkerMVCCRecovery proves Stage OCC-D31-05: live `SettlementWorker` absorbs injected
// SQLSTATE 40001 conflicts automatically cleanly without marking payments failed or routing to DLQ.
func verifyWorkerMVCCRecovery(ctx context.Context) (bool, string) {
	const payerID = "cli_worker_payer"
	const payeeID = "cli_worker_payee"
	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		payerID: 40000,
		payeeID: 0,
	})
	ledger.InjectTransientConflicts(3, errors.New("pq: could not serialize access due to concurrent update (SQLSTATE 40001)"))

	policy := occ.RetryPolicy{MaxAttempts: 6, BaseBackoff: 1 * time.Millisecond, MaxBackoff: 5 * time.Millisecond}
	w, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		WorkerID:  "cli-occ-worker-31",
		Ledger:    ledger,
		Producer:  streaming.NewMockProducer(),
		OCCPolicy: &policy,
	})
	if err != nil {
		return false, err.Error()
	}
	defer func() { _ = w.Close() }()

	evt := streaming.TransactionInitiatedEvent{
		EventID:       uuid.New().String(),
		EventType:     streaming.TopicTxInitiated,
		Version:       "1.0",
		TransactionID: uuid.New().String(),
		PayerID:       payerID,
		PayeeID:       payeeID,
		AmountCents:   15000,
		Currency:      "USD",
		Timestamp:     time.Now().UTC(),
	}
	raw, _ := json.Marshal(evt)
	if err := w.HandleMessage(ctx, kafka.Message{Topic: settlement.TopicTxInitiated, Key: []byte(payerID), Value: raw}); err != nil {
		return false, err.Error()
	}

	stats := w.Stats()
	bal, _ := ledger.GetAccountBalance(ctx, payerID)
	if stats.TotalSettled != 1 || stats.TotalOCCRetries != 3 || stats.TotalFailed != 0 || bal != 25000 {
		return false, fmt.Sprintf("stats=%+v bal=%d", stats, bal)
	}
	return true, fmt.Sprintf("SettlementWorker auto-retried %d MVCC 40001 conflicts cleanly -> $400->$250 (0 failures)",
		stats.TotalOCCRetries)
}

// printReport renders the ANSI Day 31 terminal certification dashboard and 5-stage telemetry.
func printReport(r VerifyOCCReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 31): OCC REFINEMENT & CONFLICT-RETRY VERIFIER          %s\n", ansiBold, ansiCyan, ansiReset)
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
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 32 Circuit Breaker Guard!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
