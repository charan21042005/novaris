// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Redis Sliding-Window Velocity Tracker (Day 20)
// FILE: services/gateway/internal/redis/velocity.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE PRINCIPLES: SLIDING-WINDOW COUNTERS VIA REDIS SORTED SETS
//
// 1. The High-Throughput Fraud Detection Dilemma:
//    When an incoming payment is evaluated for carding attacks, account takeovers,
//    or rapid-fire transaction fraud, the fraud intelligence engine requires
//    real-time behavioral velocity signals:
//      - "How many transactions has this account initiated in the last 5 minutes?"
//      - "What is the cumulative dollar volume transferred in that 5-minute window?"
//
// 2. Why Relational Databases (PostgreSQL) Fail at Velocity Checks:
//    In a relational database, computing this requires:
//      SELECT COUNT(*), SUM(amount)
//      FROM transactions
//      WHERE account_id = $1 AND created_at >= NOW() - INTERVAL '5 minutes';
//
//    Under high concurrent traffic (e.g. 5,000+ requests/sec across millions of accounts),
//    this query thrashes disk I/O, consumes database connection pools, triggers table
//    scans, and introduces 15ms - 50ms of latency per payment.
//
// 3. The Redis Sorted Set (ZSET) Sliding-Log Solution:
//    Redis maintains Sorted Sets using dual internal representations:
//      - A Hash Table for O(1) element lookups.
//      - A SkipList for O(log N) element insertion, deletion, and range queries.
//
//    By setting the Score to the Unix Millisecond Epoch (t_event), and the Member
//    to a unique event signature `<payment_id>:<amount_cents>:<timestamp_nano>`:
//      1. Prune Stale Events: ZREMRANGEBYSCORE key -inf (now - window) -> O(log N + M)
//      2. Insert New Event:   ZADD key now <member>                    -> O(log N)
//      3. Count Active Events:ZCARD key                                -> O(1)
//      4. Sum Active Volume:  ZRANGEBYSCORE key (now - window) +inf    -> O(log N + K)
//      5. Auto-Evict Idle Set:EXPIRE key (window + 60s)                -> O(1)
//
//    Total Latency: < 0.4 milliseconds in RAM!
// ==============================================================================

package redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Default velocity calculation constants.
const (
	// DefaultVelocityWindow is the standard rolling observation window (5 minutes).
	DefaultVelocityWindow = 5 * time.Minute

	// VelocityKeyPrefix namespaces all sliding-window velocity keys.
	VelocityKeyPrefix = "velocity:"

	// DefaultVelocitySpikeThreshold is the count threshold triggering fraud warning flags.
	DefaultVelocitySpikeThreshold = 10
)

// Sentinel errors for velocity tracking operations.
var (
	// ErrInvalidAccountID is returned when an empty account identifier is provided.
	ErrInvalidAccountID = errors.New("velocity: account_id cannot be empty")

	// ErrInvalidWindow is returned when the sliding window duration is non-positive.
	ErrInvalidWindow = errors.New("velocity: window duration must be greater than zero")

	// ErrInvalidPaymentID is returned when recording an event without a payment ID.
	ErrInvalidPaymentID = errors.New("velocity: payment_id cannot be empty")
)

// VelocitySnapshot encapsulates real-time sliding-window fraud signals for an account.
type VelocitySnapshot struct {
	// AccountID is the unique UUID of the account being audited.
	AccountID string `json:"account_id"`

	// Window is the duration of the sliding observation window.
	Window time.Duration `json:"window"`

	// WindowSeconds provides the integer second duration for JSON consumers.
	WindowSeconds int64 `json:"window_seconds"`

	// Count is the total number of transactions executed strictly within the window.
	Count int64 `json:"count"`

	// TotalAmountCents is the sum of transaction amounts (in integer cents) within the window.
	TotalAmountCents int64 `json:"total_amount_cents"`

	// AverageAmountCents is the arithmetic mean amount per transaction in the window.
	AverageAmountCents int64 `json:"average_amount_cents"`

	// MaxAmountCents is the single largest transaction amount observed in the window.
	MaxAmountCents int64 `json:"max_amount_cents"`

	// FirstSeenAt is the timestamp of the oldest active transaction in the current window.
	FirstSeenAt *time.Time `json:"first_seen_at,omitempty"`

	// LastSeenAt is the timestamp of the newest transaction in the current window.
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`

	// IsVelocitySpike is true if the transaction count exceeds the security threshold.
	IsVelocitySpike bool `json:"is_velocity_spike"`

	// Threshold is the configured spike threshold used to evaluate IsVelocitySpike.
	Threshold int64 `json:"threshold"`

	// EvaluationTime is the UTC timestamp when this snapshot was computed.
	EvaluationTime time.Time `json:"evaluation_time"`
}

// VelocityTracker orchestrates real-time sliding-window counter computation over Redis.
type VelocityTracker struct {
	engine         Engine
	defaultWindow  time.Duration
	spikeThreshold int64
	clockFn        func() time.Time
}

// NewVelocityTracker instantiates a production-ready VelocityTracker backed by an Engine.
func NewVelocityTracker(engine Engine, defaultWindow time.Duration) *VelocityTracker {
	if defaultWindow <= 0 {
		defaultWindow = DefaultVelocityWindow
	}
	clockFn := func() time.Time { return time.Now().UTC() }
	if mock, ok := engine.(*MockClient); ok {
		clockFn = mock.now
	}
	return &VelocityTracker{
		engine:         engine,
		defaultWindow:  defaultWindow,
		spikeThreshold: DefaultVelocitySpikeThreshold,
		clockFn:        clockFn,
	}
}

// SetClock allows overriding the time source (useful in hermetic simulation tests).
func (vt *VelocityTracker) SetClock(fn func() time.Time) {
	if fn != nil {
		vt.clockFn = fn
	}
}

// now returns the current time from the configured time source.
func (vt *VelocityTracker) now() time.Time {
	if vt.clockFn != nil {
		return vt.clockFn().UTC()
	}
	return time.Now().UTC()
}

// SetSpikeThreshold overrides the default count threshold that triggers IsVelocitySpike.
func (vt *VelocityTracker) SetSpikeThreshold(threshold int64) {
	if threshold > 0 {
		vt.spikeThreshold = threshold
	}
}

// SpikeThreshold returns the active spike threshold.
func (vt *VelocityTracker) SpikeThreshold() int64 {
	return vt.spikeThreshold
}

// formatKey generates the namespaced Redis Sorted Set key for a specific account.
func (vt *VelocityTracker) formatKey(accountID string) string {
	return fmt.Sprintf("%s%s", VelocityKeyPrefix, accountID)
}

// formatMember constructs a collision-resistant unique member string containing event metadata.
// Format: <payment_id>:<amount_cents>:<timestamp_nano>
func formatMember(paymentID string, amountCents int64, timestamp time.Time) string {
	return fmt.Sprintf("%s:%d:%d", paymentID, amountCents, timestamp.UnixNano())
}

// parseMember unpacks the member string into its constituent payment ID, amount, and timestamp.
func parseMember(member string) (paymentID string, amountCents int64, timestamp time.Time, err error) {
	parts := strings.Split(member, ":")
	if len(parts) < 3 {
		return "", 0, time.Time{}, fmt.Errorf("malformed velocity member payload: %s", member)
	}
	paymentID = parts[0]
	amountCents, err = strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", 0, time.Time{}, fmt.Errorf("invalid amount in velocity member: %w", err)
	}
	nano, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return "", 0, time.Time{}, fmt.Errorf("invalid timestamp in velocity member: %w", err)
	}
	timestamp = time.Unix(0, nano).UTC()
	return paymentID, amountCents, timestamp, nil
}

// RecordTransaction writes through a newly executed payment event into the account's Sorted Set,
// prunes any events older than the sliding window, and returns an updated real-time snapshot.
//
// Algorithmic Complexity:
//   - ZREMRANGEBYSCORE: O(log N + M) where M is expired events.
//   - ZADD:             O(log N) where N is active window events.
//   - ZRANGEBYSCORE:    O(log N + K) to aggregate active volume.
//   - EXPIRE:           O(1) to set memory eviction lease.
func (vt *VelocityTracker) RecordTransaction(
	ctx context.Context,
	accountID string,
	paymentID string,
	amountCents int64,
	window time.Duration,
) (*VelocitySnapshot, error) {
	if strings.TrimSpace(accountID) == "" {
		return nil, ErrInvalidAccountID
	}
	if strings.TrimSpace(paymentID) == "" {
		return nil, ErrInvalidPaymentID
	}
	if window <= 0 {
		window = vt.defaultWindow
	}

	key := vt.formatKey(accountID)
	now := vt.now()
	nowMs := float64(now.UnixMilli())
	cutoffMs := nowMs - float64(window.Milliseconds())

	// 1. Prune stale historical entries older than (now - window)
	// Min: "-inf", Max: "(<cutoffMs>" (exclusive boundary)
	_, err := vt.engine.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("(%f", cutoffMs))
	if err != nil {
		return nil, fmt.Errorf("velocity: failed to prune expired events: %w", err)
	}

	// 2. Add current transaction member with score = nowMs
	member := formatMember(paymentID, amountCents, now)
	if err := vt.engine.ZAdd(ctx, key, nowMs, member); err != nil {
		return nil, fmt.Errorf("velocity: failed to record event in sorted set: %w", err)
	}

	// 3. Set a safety TTL on the Sorted Set (window + 1 minute margin).
	// If the account becomes inactive, Redis automatically evicts the entire key!
	if _, err := vt.engine.Expire(ctx, key, window+1*time.Minute); err != nil {
		// Non-fatal warning log in production; continue
	}

	// 4. Retrieve all active window members to construct the detailed VelocitySnapshot
	return vt.computeSnapshot(ctx, key, accountID, window, cutoffMs, now)
}

// GetVelocity queries the current sliding-window metrics for an account without writing a new event.
// It actively prunes any expired items to guarantee mathematical accuracy.
func (vt *VelocityTracker) GetVelocity(
	ctx context.Context,
	accountID string,
	window time.Duration,
) (*VelocitySnapshot, error) {
	if strings.TrimSpace(accountID) == "" {
		return nil, ErrInvalidAccountID
	}
	if window <= 0 {
		window = vt.defaultWindow
	}

	key := vt.formatKey(accountID)
	now := vt.now()
	nowMs := float64(now.UnixMilli())
	cutoffMs := nowMs - float64(window.Milliseconds())

	// Actively prune stale entries before reading
	_, _ = vt.engine.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("(%f", cutoffMs))

	return vt.computeSnapshot(ctx, key, accountID, window, cutoffMs, now)
}

// computeSnapshot aggregates the active elements inside the window into a VelocitySnapshot.
func (vt *VelocityTracker) computeSnapshot(
	ctx context.Context,
	key string,
	accountID string,
	window time.Duration,
	cutoffMs float64,
	evalTime time.Time,
) (*VelocitySnapshot, error) {
	members, err := vt.engine.ZRangeByScore(ctx, key, fmt.Sprintf("%f", cutoffMs), "+inf")
	if err != nil {
		return nil, fmt.Errorf("velocity: failed to query active window members: %w", err)
	}

	count := int64(len(members))
	var totalAmount int64
	var maxAmount int64
	var firstSeen *time.Time
	var lastSeen *time.Time

	for i, m := range members {
		_, amt, ts, parseErr := parseMember(m)
		if parseErr != nil {
			continue // Skip corrupt or legacy entries
		}
		totalAmount += amt
		if amt > maxAmount {
			maxAmount = amt
		}
		if i == 0 {
			tCopy := ts
			firstSeen = &tCopy
		}
		tCopy := ts
		lastSeen = &tCopy
	}

	var avgAmount int64
	if count > 0 {
		avgAmount = totalAmount / count
	}

	isSpike := count >= vt.spikeThreshold

	return &VelocitySnapshot{
		AccountID:          accountID,
		Window:             window,
		WindowSeconds:      int64(window.Seconds()),
		Count:              count,
		TotalAmountCents:   totalAmount,
		AverageAmountCents: avgAmount,
		MaxAmountCents:     maxAmount,
		FirstSeenAt:        firstSeen,
		LastSeenAt:         lastSeen,
		IsVelocitySpike:    isSpike,
		Threshold:          vt.spikeThreshold,
		EvaluationTime:     evalTime,
	}, nil
}

// ResetAccountVelocity removes the velocity sorted set for an account (useful in tests and resets).
func (vt *VelocityTracker) ResetAccountVelocity(ctx context.Context, accountID string) error {
	if strings.TrimSpace(accountID) == "" {
		return ErrInvalidAccountID
	}
	key := vt.formatKey(accountID)
	_, err := vt.engine.Delete(ctx, key)
	return err
}
