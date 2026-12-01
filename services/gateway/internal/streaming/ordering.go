// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: STREAMING CORE (Phase 2, Day 26: Partitioning & Ordering Guarantees)
// FILE: services/gateway/internal/streaming/ordering.go
// PURPOSE: Per-Account Partition Key Enforcement, Monotonic Sequencing & Order Verifier
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & DISTRIBUTED ORDERING THEORY FOR BEGINNERS:
//
// 1. TOTAL ORDER VS. PARTIAL ORDER IN DISTRIBUTED SYSTEMS (LAMPORT'S PRINCIPLE):
//    Imagine a bank processing 50,000 payments per second across millions of customers:
//      - Alice deposits $500 at 12:00:00.001, then withdraws $400 at 12:00:00.005.
//      - Bob buys coffee for $5 at 12:00:00.002.
//
//    Notice the two mathematical truths:
//      a) Alice's two transactions have a STRICT CAUSAL DEPENDENCY (Deposit -> Withdraw).
//         If the Withdrawal arrives before the Deposit, Alice suffers a false overdraft
//         rejection ("insufficient funds") even though she deposited first!
//      b) Alice's payments and Bob's coffee purchase are COMPLETELY INDEPENDENT.
//         Whether Bob's coffee is processed before or after Alice's deposit does NOT change
//         any financial invariant!
//
// 2. WHY KAFKA ONLY GUARANTEES ORDERING WITHIN A SINGLE PARTITION:
//    Apache Kafka achieves massive horizontal throughput by splitting a topic into N
//    independent append-only log files ("Partitions"): Partition 0, Partition 1, ..., N-1.
//    Different partitions can live on different physical broker machines and are read
//    simultaneously by different consumer worker pods. Because network latency between
//    brokers varies by milliseconds, Kafka CANNOT preserve ordering across different
//    partitions — it ONLY guarantees strict First-In, First-Out (FIFO) ordering WITHIN
//    a single partition!
//
// 3. THE CANONICAL PARTITION KEY INVARIANT ("SAME KEY -> SAME PARTITION -> GUARANTEED ORDER"):
//    By strictly setting the Kafka message Key = `account_id` (`PayerID`), the producer runs
//    the deterministic Murmur2 hash:
//
//        Partition = |Murmur2(account_id)| mod NumPartitions
//
//    Invariant:
//        ∀ e1, e2 ∈ Events: e1.AccountID == e2.AccountID ⇒ Partition(e1) == Partition(e2)
//        AND Offset(e1) < Offset(e2) ⇒ Consumer(e1) precedes Consumer(e2)
//
//    Never use `transaction_id` or an empty key! Using a unique `transaction_id` scatters
//    one account's history randomly across all partitions, destroying per-account ordering!
//
// 4. SPACED RECALL CONNECTION (DAYS 15-18: TRANSACTIONAL OUTBOX & REPLAY SAFETY):
//    - Why never publish directly to Kafka from HTTP request handlers?
//      Because writing to PostgreSQL and publishing to Kafka are two separate network calls
//      (the Dual-Write Hazard). Instead, the gateway inserts into the `outbox` table with
//      `aggregate_id = account_id` inside the SAME ACID transaction, guaranteeing durability.
//    - What happens if the Outbox Relay crashes mid-flight?
//      Unacknowledged rows remain `PENDING` in PostgreSQL in chronological `created_at`
//      order. When the relay restarts, it re-polls them in order and publishes each with
//      Partition Key = `account_id`, preserving deterministic partition placement!
// ==============================================================================

package streaming

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

var (
	// ErrEmptyAccountPartitionKey is returned when a streaming record lacks a mandatory
	// account_id partition key, which would otherwise trigger random/round-robin placement
	// and break per-account FIFO ordering guarantees.
	ErrEmptyAccountPartitionKey = errors.New("streaming: account_id partition key cannot be empty")

	// ErrInvalidPartitionCount is returned when configuring a topic log with < 1 partition.
	ErrInvalidPartitionCount = errors.New("streaming: partition count must be at least 1")

	// ErrOrderViolation is returned when an out-of-order or cross-partition invariant breaks.
	ErrOrderViolation = errors.New("streaming: per-account FIFO ordering invariant violated")
)

// ==============================================================================
// 1. CANONICAL ACCOUNT PARTITION KEY ENFORCEMENT
// ==============================================================================

// CanonicalAccountPartitionKey validates and normalizes an account identifier for use
// as a Kafka Partition Key across all NOVARIS topics (`tx.initiated`, `tx.enriched`,
// `tx.settled`, `tx.failed`, `tx.retry.*`, `tx.dlq`).
//
// 📚 The Invariant:
// Returning a trimmed non-empty key guarantees that empty keys never silently fall back
// to Kafka's round-robin partitioner, which would scatter an account's ordered stream.
func CanonicalAccountPartitionKey(accountID string) (string, error) {
	trimmed := strings.TrimSpace(accountID)
	if trimmed == "" {
		return "", ErrEmptyAccountPartitionKey
	}
	return trimmed, nil
}

// RouteAccountPartition deterministically maps an account_id to its owning partition
// index [0, numPartitions-1] using Apache Kafka Java-compatible Murmur2 hashing.
func RouteAccountPartition(accountID string, numPartitions int) (int, error) {
	key, err := CanonicalAccountPartitionKey(accountID)
	if err != nil {
		return 0, err
	}
	if numPartitions <= 0 {
		return 0, ErrInvalidPartitionCount
	}
	p := NewPartitioner(StrategyMurmur2)
	return p.RouteAccountKey(key, numPartitions), nil
}

// ==============================================================================
// 2. MONOTONIC PER-ACCOUNT SEQUENCE TRACKER
// ==============================================================================

// AccountSequenceTracker issues strictly monotonically increasing sequence numbers
// (1, 2, 3, ...) scoped independently to each account_id.
//
// ⚙️ Under the Hood Mechanics:
// Each account owns an independent counter guarded by a mutex so multiple concurrent
// accounts never serialize against a global lock, while events for the SAME account
// acquire an exact deterministic ordinal before enqueuing into Kafka.
type AccountSequenceTracker struct {
	mu        sync.Mutex
	sequences map[string]int64
}

// NewAccountSequenceTracker initializes a new thread-safe sequence generator.
func NewAccountSequenceTracker() *AccountSequenceTracker {
	return &AccountSequenceTracker{
		sequences: make(map[string]int64),
	}
}

// Next atomically increments and returns the next 1-based sequence ordinal for accountID.
func (t *AccountSequenceTracker) Next(accountID string) (int64, error) {
	key, err := CanonicalAccountPartitionKey(accountID)
	if err != nil {
		return 0, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sequences[key]++
	return t.sequences[key], nil
}

// Current returns the latest issued sequence number for accountID (0 if none issued).
func (t *AccountSequenceTracker) Current(accountID string) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.sequences[strings.TrimSpace(accountID)]
}

// Reset clears all tracked account sequences.
func (t *AccountSequenceTracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sequences = make(map[string]int64)
}

// ==============================================================================
// 3. PARTITIONED COMMIT LOG SIMULATOR (KAFKA BROKER MODEL)
// ==============================================================================

// OrderedEventRecord represents a single immutable event persisted in a topic partition.
type OrderedEventRecord struct {
	Topic      string    `json:"topic"`
	AccountID  string    `json:"account_id"`
	AccountSeq int64     `json:"account_seq"`
	EventID    string    `json:"event_id"`
	Partition  int       `json:"partition"`
	Offset     int64     `json:"offset"`
	Payload    []byte    `json:"payload,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

// PartitionedTopicLog simulates a partitioned Kafka topic with N independent, strict-FIFO
// commit log partitions and Murmur2 key routing.
//
// 🎓 Why This Proves Kafka's Ordering Guarantee:
// Each partition `i` maintains its own mutex and append-only slice:
//   - Two different accounts hashing to partitions 0 and 2 append and consume IN PARALLEL
//     (zero cross-partition contention!).
//   - All events for the SAME account hash identically to partition `P` and are serialized
//     into strictly increasing offsets `0, 1, 2, ...` on partition `P`.
//   - In parallel consumer group mode, each consumer worker owns a disjoint subset of
//     partitions and processes each partition's log strictly sequentially from offset 0 to N.
type PartitionedTopicLog struct {
	topic         string
	numPartitions int
	partitioner   *Partitioner
	partMu        []sync.Mutex
	partitions    [][]OrderedEventRecord
}

// NewPartitionedTopicLog constructs a multi-partition commit log for a Kafka topic.
func NewPartitionedTopicLog(topic string, numPartitions int) (*PartitionedTopicLog, error) {
	if strings.TrimSpace(topic) == "" {
		return nil, ErrEmptyTopic
	}
	if numPartitions <= 0 {
		return nil, ErrInvalidPartitionCount
	}

	partMu := make([]sync.Mutex, numPartitions)
	partitions := make([][]OrderedEventRecord, numPartitions)
	for i := 0; i < numPartitions; i++ {
		partitions[i] = make([]OrderedEventRecord, 0)
	}

	return &PartitionedTopicLog{
		topic:         topic,
		numPartitions: numPartitions,
		partitioner:   NewPartitioner(StrategyMurmur2),
		partMu:        partMu,
		partitions:    partitions,
	}, nil
}

// Append validates the account_id partition key, computes its Murmur2 partition index,
// and appends the record atomically at the tail of that partition's commit log.
func (l *PartitionedTopicLog) Append(accountID string, accountSeq int64, eventID string, payload []byte) (OrderedEventRecord, error) {
	key, err := CanonicalAccountPartitionKey(accountID)
	if err != nil {
		return OrderedEventRecord{}, err
	}

	part := l.partitioner.RouteAccountKey(key, l.numPartitions)
	payloadCopy := append([]byte(nil), payload...)

	l.partMu[part].Lock()
	offset := int64(len(l.partitions[part]))
	rec := OrderedEventRecord{
		Topic:      l.topic,
		AccountID:  key,
		AccountSeq: accountSeq,
		EventID:    eventID,
		Partition:  part,
		Offset:     offset,
		Payload:    payloadCopy,
		Timestamp:  time.Now().UTC(),
	}
	l.partitions[part] = append(l.partitions[part], rec)
	l.partMu[part].Unlock()

	return rec, nil
}

// PartitionCount returns the configured partition count for the topic.
func (l *PartitionedTopicLog) PartitionCount() int {
	return l.numPartitions
}

// PartitionSnapshot returns a thread-safe copy of records stored in partition idx.
func (l *PartitionedTopicLog) PartitionSnapshot(partition int) ([]OrderedEventRecord, error) {
	if partition < 0 || partition >= l.numPartitions {
		return nil, fmt.Errorf("streaming: partition %d out of range [0, %d)", partition, l.numPartitions)
	}
	l.partMu[partition].Lock()
	defer l.partMu[partition].Unlock()

	out := make([]OrderedEventRecord, len(l.partitions[partition]))
	copy(out, l.partitions[partition])
	return out, nil
}

// ConsumeWithConsumerGroup simulates a live Kafka Consumer Group with `numWorkers`
// concurrent worker goroutines consuming assigned partitions in parallel.
//
// 💡 Real-World FinTech Scenario:
// When a settlement consumer group scales from 1 worker to 6 workers across a 12-partition
// topic, each worker owns 2 partitions and processes them concurrently. Even if Worker A
// runs twice as fast as Worker B, any single customer's events sit entirely inside ONE
// partition owned by ONE worker, so their history can NEVER arrive out of order!
func (l *PartitionedTopicLog) ConsumeWithConsumerGroup(
	ctx context.Context,
	numWorkers int,
	handler func(ctx context.Context, workerID int, rec OrderedEventRecord) error,
) ([]OrderedEventRecord, error) {
	if numWorkers <= 0 {
		numWorkers = 1
	}
	if numWorkers > l.numPartitions {
		// Standard Kafka invariant: idle extra consumers cannot share a single partition!
		numWorkers = l.numPartitions
	}

	// Assign disjoint partitions to each consumer worker (round-robin partition assignment):
	workerPartitions := make([][]int, numWorkers)
	for p := 0; p < l.numPartitions; p++ {
		w := p % numWorkers
		workerPartitions[w] = append(workerPartitions[w], p)
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		consumed []OrderedEventRecord
		firstErr error
	)

	wg.Add(numWorkers)
	for w := 0; w < numWorkers; w++ {
		workerID := w
		assigned := workerPartitions[workerID]

		go func() {
			defer wg.Done()
			for _, part := range assigned {
				records, err := l.PartitionSnapshot(part)
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
					return
				}
				// Strictly sequential iteration from Offset 0..K within partition `part`:
				for _, rec := range records {
					select {
					case <-ctx.Done():
						mu.Lock()
						if firstErr == nil {
							firstErr = ctx.Err()
						}
						mu.Unlock()
						return
					default:
					}

					if handler != nil {
						if err := handler(ctx, workerID, rec); err != nil {
							mu.Lock()
							if firstErr == nil {
								firstErr = err
							}
							mu.Unlock()
							return
						}
					}

					mu.Lock()
					consumed = append(consumed, rec)
					mu.Unlock()
				}
			}
		}()
	}

	wg.Wait()
	return consumed, firstErr
}

// ==============================================================================
// 4. ORDERING INVARIANT AUDITOR (VERIFIES LAB L3 UNDER CONCURRENT LOAD)
// ==============================================================================

// AccountOrderSummary captures ordering and affinity telemetry for one account_id.
type AccountOrderSummary struct {
	AccountID          string `json:"account_id"`
	EventCount         int    `json:"event_count"`
	Partition          int    `json:"partition"`
	PartitionsObserved []int  `json:"partitions_observed"`
	LastSequence       int64  `json:"last_sequence"`
	OutOfOrderEvents   int    `json:"out_of_order_events"`
	PartitionSplits    int    `json:"partition_splits"`
	StrictFIFO         bool   `json:"strict_fifo"`
}

// OrderAuditReport aggregates global verification results across all accounts and partitions.
type OrderAuditReport struct {
	Topic                    string                         `json:"topic"`
	NumPartitions            int                            `json:"num_partitions"`
	TotalEvents              int                            `json:"total_events"`
	TotalAccounts            int                            `json:"total_accounts"`
	ActivePartitions         int                            `json:"active_partitions"`
	PartitionLoads           map[int]int                    `json:"partition_loads"`
	SkewStdDev               float64                        `json:"skew_std_dev"`
	OutOfOrderViolations     int                            `json:"out_of_order_violations"`
	CrossPartitionViolations int                            `json:"cross_partition_violations"`
	PerAccountSummaries      map[string]AccountOrderSummary `json:"per_account_summaries"`
	Violations               []string                       `json:"violations,omitempty"`
	Passed                   bool                           `json:"passed"`
}

// VerifyAccountStreamOrdering inspects a consumed slice of OrderedEventRecords (which may
// contain events interleaved concurrently from multiple partitions) and proves whether every
// individual account's events maintained:
//   1. Single-Partition Affinity (all events for account A landed on the exact same partition)
//   2. Strictly Monotonic Sequence Order (seq[i] > seq[i-1], e.g. 1, 2, 3, ..., M)
func VerifyAccountStreamOrdering(topic string, numPartitions int, records []OrderedEventRecord) OrderAuditReport {
	report := OrderAuditReport{
		Topic:               topic,
		NumPartitions:       numPartitions,
		TotalEvents:         len(records),
		PartitionLoads:      make(map[int]int, numPartitions),
		PerAccountSummaries: make(map[string]AccountOrderSummary),
		Violations:          make([]string, 0),
	}

	for p := 0; p < numPartitions; p++ {
		report.PartitionLoads[p] = 0
	}

	type accState struct {
		partitions map[int]struct{}
		partList   []int
		lastSeq    int64
		count      int
		inversions int
		splits     int
	}
	states := make(map[string]*accState)

	for _, rec := range records {
		report.PartitionLoads[rec.Partition]++

		st, ok := states[rec.AccountID]
		if !ok {
			st = &accState{
				partitions: make(map[int]struct{}),
				partList:   make([]int, 0, 1),
			}
			states[rec.AccountID] = st
		}

		// 1. Check Partition Affinity:
		if _, seen := st.partitions[rec.Partition]; !seen {
			st.partitions[rec.Partition] = struct{}{}
			st.partList = append(st.partList, rec.Partition)
			if len(st.partList) > 1 {
				st.splits++
				report.CrossPartitionViolations++
				report.Violations = append(report.Violations,
					fmt.Sprintf("partition split for account %s: seen partitions %v", rec.AccountID, st.partList))
			}
		}

		// 2. Check Monotonic Ordering (Strictly Increasing Sequence):
		if st.count > 0 && rec.AccountSeq <= st.lastSeq {
			st.inversions++
			report.OutOfOrderViolations++
			report.Violations = append(report.Violations,
				fmt.Sprintf("out-of-order arrival for account %s on partition %d: got seq %d after %d",
					rec.AccountID, rec.Partition, rec.AccountSeq, st.lastSeq))
		}
		if rec.AccountSeq > st.lastSeq {
			st.lastSeq = rec.AccountSeq
		}
		st.count++
	}

	report.TotalAccounts = len(states)
	for accID, st := range states {
		primaryPart := -1
		if len(st.partList) > 0 {
			primaryPart = st.partList[0]
		}
		report.PerAccountSummaries[accID] = AccountOrderSummary{
			AccountID:          accID,
			EventCount:         st.count,
			Partition:          primaryPart,
			PartitionsObserved: st.partList,
			LastSequence:       st.lastSeq,
			OutOfOrderEvents:   st.inversions,
			PartitionSplits:    st.splits,
			StrictFIFO:         st.inversions == 0 && st.splits == 0,
		}
	}

	// Calculate active partition count and load distribution standard deviation:
	var sumSqDiff float64
	mean := 0.0
	if numPartitions > 0 {
		mean = float64(report.TotalEvents) / float64(numPartitions)
	}
	for p := 0; p < numPartitions; p++ {
		load := report.PartitionLoads[p]
		if load > 0 {
			report.ActivePartitions++
		}
		diff := float64(load) - mean
		sumSqDiff += diff * diff
	}
	if numPartitions > 0 {
		report.SkewStdDev = math.Round(math.Sqrt(sumSqDiff/float64(numPartitions))*100) / 100
	}

	report.Passed = (report.OutOfOrderViolations == 0 && report.CrossPartitionViolations == 0)
	return report
}
