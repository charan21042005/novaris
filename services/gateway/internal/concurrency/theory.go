// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core - Concurrency Safety (Phase 3, Day 29)
// FILE: services/gateway/internal/concurrency/theory.go
// PURPOSE: CAP Theorem, PACELC Trade-Off Registry & Executable Race Simulators
// ==============================================================================
//
// 📚 DISTRIBUTED SYSTEMS THEORY FOR BEGINNERS (DAY 29 FIRST PRINCIPLES):
//
// 1. THE CAP THEOREM (ERIC BREWER 2000 / GILBERT & LYNCH PROOF 2002):
//    Suppose two NOVARIS datacenters (East Vault and West Vault) are separated by a
//    severed fiber-optic cable—a Network Partition (P). Meanwhile, customer Maya taps
//    "Pay $100" at East Vault while another terminal asks West Vault "Does Maya have
//    $100?". You have ONLY two honest choices during the cable cut:
//      • Choice CP (Consistency over Availability):
//        Refuse writes on any minority/disconnected side of the cut (`503 / Retry`).
//        Nobody ever spends money twice, at the cost of temporary downtime for cut nodes.
//        -> Used by NOVARIS for: PostgreSQL Ledger, 5-Node Redlock Quorum, Kafka KRaft.
//      • Choice AP (Availability over Consistency):
//        Keep answering requests locally using cached/baseline data even if slightly stale.
//        Zero checkout stalls, at the cost of temporary staleness until healed.
//        -> Used by NOVARIS for: Redis Online Feature Store (`fallback_used=true`), Local Rate Limiter.
//
// 2. PACELC EXTENSION (DANIEL ABADI 2012):
//    Networks are healthy 99.9% of the time! PACELC asks what you trade when healthy (E):
//      "If P (Partition), trade A vs C; ELse (Normal), trade Latency (L) vs Consistency (C)."
//    - Core Ledger (`PC/EC`): Refuses split writes (C) and always commits durably (C).
//    - Feature Cache (`PA/EL`): Returns safe defaults during splits (A) and <0.4ms RAM hits (L).
//
// 3. DATA RACE vs. LOGICAL RACE CONDITION (THE CRITICAL CS DISTINCTION):
//    Beginners often confuse these two bugs:
//    - Data Race: Two goroutines access the SAME variable concurrently with >=1 write and
//      NO memory synchronization -> memory tearing / undefined behavior caught by `-race`.
//    - Logical Race Condition (TOCTOU Lost-Update): Every single read and write holds a
//      mutex cleanly (so `-race` detects NOTHING!), yet unlocking between READ and WRITE
//      allows two workers to read `$100` concurrently and both withdraw `$100`, leaving `$0`
//      while dispensing `$200`! Both Redlock (`Day 23`) and SQL OCC `version` (`Day 09`)
//      exist specifically to eliminate this TOCTOU timing flaw across distributed fleets.
// ==============================================================================

package concurrency

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
)

// CAPChoice identifies the fundamental CAP Theorem guarantee selected during a network partition.
type CAPChoice string

const (
	// CAPConsistencyCP prioritizes linearizable consistency: refuses writes on minority/isolated partitions
	// so conflicting account balances can never diverge or double-spend.
	CAPConsistencyCP CAPChoice = "CP"

	// CAPAvailabilityAP prioritizes high availability: serves cached or deterministic baseline responses
	// when upstream state links partition, ensuring auxiliary services never halt checkouts.
	CAPAvailabilityAP CAPChoice = "AP"
)

// PACELCProfile encodes Daniel Abadi's full trade-off vector across both partition failures and healthy runs.
type PACELCProfile string

const (
	// PACELCPCEC chooses Consistency on partition (PC) and Consistency on normal commits (EC).
	PACELCPCEC PACELCProfile = "PC/EC"

	// PACELCPAEL chooses Availability on partition (PA) and sub-millisecond Latency on normal runs (EL).
	PACELCPAEL PACELCProfile = "PA/EL"
)

var (
	// ErrPartitionRefusedForConsistency is returned by CP subsystems during minority partitions
	// to uphold financial conservation over blind request acceptance.
	ErrPartitionRefusedForConsistency = errors.New("cap-cp: operation refused due to network partition quorum loss")

	// ErrUnknownSubsystem is returned when querying a subsystem ID absent from the NOVARIS registry.
	ErrUnknownSubsystem = errors.New("concurrency: unknown NOVARIS subsystem identifier")

	// ErrInsufficientFunds is returned when serialized/OCC guards legitimately reject an overdraft attempt.
	ErrInsufficientFunds = errors.New("settlement: insufficient funds")
)

// SubsystemTradeoff records a concrete architectural place in NOVARIS where a deliberate
// CAP Theorem & PACELC design trade-off was engineered and codified (Day 29 Lab L2 & L3).
type SubsystemTradeoff struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	SourcePath        string        `json:"source_path"`
	CAPClassification CAPChoice     `json:"cap_classification"`
	PACELC            PACELCProfile `json:"pacelc_profile"`
	PartitionBehavior string        `json:"partition_behavior"`
	Rationale         string        `json:"rationale"`
}

// SubsystemTradeoffRegistry returns the canonical inventory of concrete NOVARIS subsystems
// sorted deterministically by ID. Every entry maps directly to an implemented file in the repo.
func SubsystemTradeoffRegistry() []SubsystemTradeoff {
	entries := []SubsystemTradeoff{
		{
			ID:                "gateway-token-bucket-limiter",
			Name:              "In-Memory Token-Bucket Rate Limiter",
			SourcePath:        "services/gateway/internal/ratelimit/limiter.go",
			CAPClassification: CAPAvailabilityAP,
			PACELC:            PACELCPAEL,
			PartitionBehavior: "Continues local pod RAM throttling independently without cross-pod consensus delays.",
			Rationale:         "Edge DDoS shedding demands nanosecond local latency (L) and zero external coordination hops during partitions.",
		},
		{
			ID:                "kafka-kraft-event-spine",
			Name:              "Apache Kafka 3.7+ KRaft Event Backbone",
			SourcePath:        "services/gateway/internal/streaming/config.go",
			CAPClassification: CAPConsistencyCP,
			PACELC:            PACELCPCEC,
			PartitionBehavior: "KRaft metadata quorum halts leader writes if fewer than majority/min.insync.replicas ACK.",
			Rationale:         "Committed payment events (`novaris.tx.initiated`) must never suffer split-brain log forks across broker partitions.",
		},
		{
			ID:                "pg-core-ledger",
			Name:              "PostgreSQL 16 Double-Entry Ledger & OCC Engine",
			SourcePath:        "migrations/001_initial_ledger_schema.sql",
			CAPClassification: CAPConsistencyCP,
			PACELC:            PACELCPCEC,
			PartitionBehavior: "Refuses disconnected commits and fails conflicting `WHERE version = $old` updates cleanly.",
			Rationale:         "Financial money conservation requires strict CP truth; accepting split-brain writes allows double-spending.",
		},
		{
			ID:                "redis-online-feature-store",
			Name:              "Redis Online Feature Store & FeatureEnricher Fallback",
			SourcePath:        "services/gateway/internal/enrichment/enricher.go",
			CAPClassification: CAPAvailabilityAP,
			PACELC:            PACELCPAEL,
			PartitionBehavior: "Attaches deterministic baseline FeatureVector with `fallback_used=true` when Redis times out.",
			Rationale:         "Auxiliary ML feature cache degradation must never freeze healthy merchant payment streams (`>5,000 msgs/sec` SLA).",
		},
		{
			ID:                "redis-redlock-quorum",
			Name:              "5-Node Redis Redlock Quorum Distributed Mutex",
			SourcePath:        "services/gateway/internal/redis/redlock.go",
			CAPClassification: CAPConsistencyCP,
			PACELC:            PACELCPCEC,
			PartitionBehavior: "Returns ErrLockAcquisitionFailed immediately whenever reachable nodes fall below quorum (floor(N/2)+1).",
			Rationale:         "Mutual exclusion invariant `|Holders(account)| <= 1` prohibits dual leases across two halves of a partitioned cluster.",
		},
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries
}

// LookupSubsystemTradeoff retrieves a single concrete subsystem CAP record by its canonical ID.
func LookupSubsystemTradeoff(id string) (SubsystemTradeoff, error) {
	for _, entry := range SubsystemTradeoffRegistry() {
		if entry.ID == id {
			return entry, nil
		}
	}
	return SubsystemTradeoff{}, fmt.Errorf("%w: %q", ErrUnknownSubsystem, id)
}

// PartitionSimulationOutcome reports the exact quantitative and behavioral effect of a
// simulated network partition against either a CP or AP NOVARIS subsystem.
type PartitionSimulationOutcome struct {
	SubsystemID         string    `json:"subsystem_id"`
	CAPMode             CAPChoice `json:"cap_mode"`
	Partitioned         bool      `json:"partitioned"`
	ReachableNodes      int       `json:"reachable_nodes"`
	RequiredQuorum      int       `json:"required_quorum"`
	WriteAccepted       bool      `json:"write_accepted"`
	FallbackServed      bool      `json:"fallback_served"`
	DivergenceRiskCents int64     `json:"divergence_risk_cents"`
	Explanation         string    `json:"explanation"`
}

// SimulateNetworkPartition models how NOVARIS behaves when a network split reduces the
// reachable cluster nodes out of `totalNodes` (e.g. 2 of 5 masters reachable during split):
//   - For `CAPConsistencyCP`: enforces strict quorum (`reachable >= totalNodes/2 + 1`). If quorum
//     is lost, writes fail safely (`WriteAccepted=false`, `DivergenceRiskCents=0`).
//   - For `CAPAvailabilityAP`: serves a degraded fallback response (`WriteAccepted=true`,
//     `FallbackServed=true`) so customer pipelines keep flowing without blocking.
func SimulateNetworkPartition(ctx context.Context, subsystemID string, totalNodes, reachableNodes int) (PartitionSimulationOutcome, error) {
	if err := ctx.Err(); err != nil {
		return PartitionSimulationOutcome{}, err
	}
	if totalNodes <= 0 || reachableNodes < 0 || reachableNodes > totalNodes {
		return PartitionSimulationOutcome{}, fmt.Errorf("concurrency: invalid cluster node counts total=%d reachable=%d", totalNodes, reachableNodes)
	}

	spec, err := LookupSubsystemTradeoff(subsystemID)
	if err != nil {
		return PartitionSimulationOutcome{}, err
	}

	quorum := (totalNodes / 2) + 1
	partitioned := reachableNodes < quorum

	out := PartitionSimulationOutcome{
		SubsystemID:    spec.ID,
		CAPMode:        spec.CAPClassification,
		Partitioned:    partitioned,
		ReachableNodes: reachableNodes,
		RequiredQuorum: quorum,
	}

	if spec.CAPClassification == CAPConsistencyCP {
		if partitioned {
			// CP safety rule: minority side refuses commits rather than corrupt ledger truth.
			out.WriteAccepted = false
			out.FallbackServed = false
			out.DivergenceRiskCents = 0
			out.Explanation = fmt.Sprintf("CP refusal preserved safety: %d/%d nodes < quorum %d; write rejected cleanly", reachableNodes, totalNodes, quorum)
			return out, ErrPartitionRefusedForConsistency
		}
		out.WriteAccepted = true
		out.Explanation = fmt.Sprintf("CP quorum healthy (%d/%d >= %d): write committed with linearizable safety", reachableNodes, totalNodes, quorum)
		return out, nil
	}

	// AP path: auxiliary state (e.g. FeatureEnricher / local rate limiter) stays available via fallback.
	out.WriteAccepted = true
	if partitioned {
		out.FallbackServed = true
		out.Explanation = fmt.Sprintf("AP degradation: %d/%d nodes partitioned; baseline fallback served to protect uptime", reachableNodes, totalNodes)
	} else {
		out.FallbackServed = false
		out.Explanation = fmt.Sprintf("AP healthy (%d/%d): served live sub-millisecond RAM state", reachableNodes, totalNodes)
	}
	return out, nil
}

// IsolationStrategy defines the synchronization guard applied in `SimulateRaceVsSerialized`.
type IsolationStrategy string

const (
	// StrategyUnsynchronizedCheckThenAct models a classic TOCTOU logical race condition:
	// memory reads/writes use fine-grained locks around single field accesses (avoiding memory corruption)
	// WITHOUT holding a transaction-wide mutex across the read-check-write critical section!
	StrategyUnsynchronizedCheckThenAct IsolationStrategy = "UNSYNCHRONIZED_TOCTOU"

	// StrategySerializedMutex wraps the entire check-compute-write cycle under exclusive mutual exclusion
	// (modeling Day 23 Redlock / critical-section locking).
	StrategySerializedMutex IsolationStrategy = "SERIALIZED_MUTEX"

	// StrategyOCCVersionCAS models Day 09 Optimistic Concurrency Control: retries automatically whenever
	// another concurrent worker advances the account `version` between read and write.
	StrategyOCCVersionCAS IsolationStrategy = "OCC_VERSION_CAS"
)

// ConcurrencyExperimentReport quantifies whether concurrent debits conserved money accurately
// or fell victim to Lost-Update / Double-Spend timing anomalies.
type ConcurrencyExperimentReport struct {
	Strategy             IsolationStrategy `json:"strategy"`
	Workers              int               `json:"workers"`
	InitialBalanceCents  int64             `json:"initial_balance_cents"`
	AttemptedDebitCents  int64             `json:"attempted_debit_cents"`
	SucceededDebits      int64             `json:"succeeded_debits"`
	RejectedInsufficient int64             `json:"rejected_insufficient"`
	OCCCollisions        int64             `json:"occ_collisions"`
	ExpectedFinalCents   int64             `json:"expected_final_cents"`
	ObservedFinalCents   int64             `json:"observed_final_cents"`
	DriftCents           int64             `json:"drift_cents"`
	DoubleSpendOccurred  bool              `json:"double_spend_occurred"`
}

// SimulateRaceVsSerialized launches `workers` goroutines behind a nanosecond start gate (`chan struct{}`)
// all attempting to debit `debitCents` simultaneously from a shared account holding `initialCents`.
//
// ⚙️ Beginner Education Note:
// Notice `StrategyUnsynchronizedCheckThenAct` yields cleanly between its memory-safe READ and
// its memory-safe WRITE. Even with Go's `-race` ThreadSanitizer clean, logical timing gaps
// cause Lost Updates and Double Spending—proving why Redlock + SQL OCC are indispensable!
func SimulateRaceVsSerialized(strategy IsolationStrategy, workers int, initialCents, debitCents int64) (ConcurrencyExperimentReport, error) {
	if workers <= 0 || initialCents < 0 || debitCents <= 0 {
		return ConcurrencyExperimentReport{}, fmt.Errorf("concurrency: invalid simulation params workers=%d init=%d debit=%d", workers, initialCents, debitCents)
	}

	var (
		fieldMu   sync.Mutex // Guards raw Go variable memory access cleanly (zero memory UB).
		txMu      sync.Mutex // Guards full Check-Then-Act transaction when StrategySerializedMutex is enabled.
		balance   = initialCents
		version   int64 = 1
		succeeded atomic.Int64
		rejected  atomic.Int64
		retries   atomic.Int64
		startGate = make(chan struct{})
		wg        sync.WaitGroup
	)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Park every worker at the starting gun so all collide at the same microsecond.
			<-startGate

			switch strategy {
			case StrategyUnsynchronizedCheckThenAct:
				// Step 1 (CHECK): Read balance safely into local variable, then unlock too early!
				fieldMu.Lock()
				seenBal := balance
				fieldMu.Unlock()

				// Yield CPU to expose the exact TOCTOU window between read and write.
				runtime.Gosched()

				if seenBal >= debitCents {
					// Step 2 (ACT): Blindly write `seenBal - debitCents`, clobbering sibling workers!
					fieldMu.Lock()
					balance = seenBal - debitCents
					fieldMu.Unlock()
					succeeded.Add(1)
				} else {
					rejected.Add(1)
				}

			case StrategySerializedMutex:
				// Hold exclusive transaction lock across the ENTIRE read-check-write critical section.
				txMu.Lock()
				if balance >= debitCents {
					balance -= debitCents
					succeeded.Add(1)
				} else {
					rejected.Add(1)
				}
				txMu.Unlock()

			case StrategyOCCVersionCAS:
				// Optimistic Compare-And-Swap loop (Day 09): no long lock held during compute!
				// CS Concept: Instead of blocking every caller up front (Pessimistic Locking), we let
				// workers read optimistically and ONLY commit if no rival bumped `version` in between.
				for {
					// Phase 1 (Optimistic Snapshot Read): Capture both current balance AND monotonic version.
					fieldMu.Lock()
					seenBal := balance
					seenVer := version
					fieldMu.Unlock()

					// Short-circuit immediately if funds were already exhausted by an earlier winner.
					if seenBal < debitCents {
						rejected.Add(1)
						return
					}

					// Phase 2 (Atomic Commit Boundary / Compare-And-Swap):
					// In PostgreSQL SQL (Day 09), this maps 1-to-1 to:
					// `UPDATE accounts SET balance = $1, version = version + 1 WHERE id = $2 AND version = $3`
					fieldMu.Lock()
					if version == seenVer {
						balance = seenBal - debitCents
						version++ // Invalidates any rival goroutine holding the stale `seenVer` snapshot!
						fieldMu.Unlock()
						succeeded.Add(1)
						return
					}
					fieldMu.Unlock()

					// Conflict detected! Back off one scheduler slice, record the retry, and re-read fresh state.
					retries.Add(1)
					runtime.Gosched()
				}
			}
		}()
	}

	// Release the starting-gun channel (closing a channel unblocks ALL waiting goroutines simultaneously!),
	// then block until every worker completes its attempt.
	close(startGate)
	wg.Wait()

	// Conservation invariant calculation:
	// Maximum legal debits = floor(initialCents / debitCents), bounded by total workers dispatched.
	// Any run where SucceededDebits exceeds `maxAffordable` or `balance != expectedFinal` proves a bug!
	maxAffordable := initialCents / debitCents
	if int64(workers) < maxAffordable {
		maxAffordable = int64(workers)
	}
	expectedFinal := initialCents - (maxAffordable * debitCents)
	succ := succeeded.Load()
	drift := balance - expectedFinal
	if drift < 0 {
		drift = -drift
	}

	return ConcurrencyExperimentReport{
		Strategy:             strategy,
		Workers:              workers,
		InitialBalanceCents:  initialCents,
		AttemptedDebitCents:  debitCents,
		SucceededDebits:      succ,
		RejectedInsufficient: rejected.Load(),
		OCCCollisions:        retries.Load(),
		ExpectedFinalCents:   expectedFinal,
		ObservedFinalCents:   balance,
		DriftCents:           drift,
		DoubleSpendOccurred:  succ > maxAffordable || drift != 0,
	}, nil
}
