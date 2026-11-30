// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - In-Memory Hermetic Mock Redis Engine (Day 19)
// FILE: services/gateway/internal/redis/mock.go
// ==============================================================================
//
// 📚 TESTING ARCHITECTURE & VIRTUAL CLOCK MECHANICS:
//
// Why a Mock Redis Engine is Critical:
// 1. Zero Dependency: Tests can execute in local developer IDEs, Windows environments,
//    and air-gapped CI/CD build environments without launching external Docker containers.
// 2. Deterministic TTL Verification: In traditional tests, verifying that a key
//    expires after 10 seconds requires calling `time.Sleep(10 * time.Second)`,
//    drastically slowing down test suites.
// 3. Fast-Forward Virtual Clock: The `MockClient` below supports `FastForward()`,
//    allowing tests to simulate the passage of hours or days in under 1 microsecond!
// 4. Thread-Safe Concurrency: Protected by `sync.RWMutex`, matching Redis's
//    atomic command isolation guarantees under 100+ concurrent Go routines.
// ==============================================================================

package redis

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// mockEntry represents a single stored value and its optional expiration timestamp.
type mockEntry struct {
	value     string
	expiresAt time.Time // Zero value means persistent (no expiry).
}

// isExpired checks whether the entry has expired relative to reference time `now`.
func (e mockEntry) isExpired(now time.Time) bool {
	if e.expiresAt.IsZero() {
		return false
	}
	return now.After(e.expiresAt)
}

// mockZMember represents a scored element in an in-memory sorted set.
type mockZMember struct {
	Score  float64
	Member string
}

// mockZSetEntry represents a sorted set and its optional key expiration deadline.
type mockZSetEntry struct {
	members   []mockZMember
	expiresAt time.Time // Zero value means persistent (no expiry).
}

// isExpired checks whether the sorted set has expired relative to reference time `now`.
func (e mockZSetEntry) isExpired(now time.Time) bool {
	if e.expiresAt.IsZero() {
		return false
	}
	return now.After(e.expiresAt)
}

// MockClient is a thread-safe, in-memory implementation of the Engine interface.
type MockClient struct {
	mu          sync.RWMutex
	store       map[string]mockEntry
	zsets       map[string]*mockZSetEntry
	config      RedisConfig
	virtualTime time.Time
	isClosed    bool
}

// Ensure MockClient strictly implements the Engine interface at compile time.
var _ Engine = (*MockClient)(nil)

// NewMockClient instantiates a clean, in-memory mock Redis engine.
func NewMockClient() *MockClient {
	return &MockClient{
		store:       make(map[string]mockEntry),
		zsets:       make(map[string]*mockZSetEntry),
		config:      DefaultConfig(),
		virtualTime: time.Now(),
	}
}

// now returns the current virtual time, or actual system time if virtual time is uninitialized.
func (m *MockClient) now() time.Time {
	if m.virtualTime.IsZero() {
		return time.Now()
	}
	return m.virtualTime
}

// Now returns the active virtual time reference (exported for external test fixtures).
func (m *MockClient) Now() time.Time {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.now()
}

// FastForward advances the mock's internal virtual clock by duration `d`.
// Any keys whose TTL expires during this delta will automatically be treated as expired!
func (m *MockClient) FastForward(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.virtualTime = m.now().Add(d)
}

// qualifyKey prepends the configured key prefix.
func (m *MockClient) qualifyKey(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", ErrEmptyKey
	}
	if strings.HasPrefix(key, m.config.KeyPrefix) {
		return key, nil
	}
	return m.config.KeyPrefix + key, nil
}

// Ping simulates a network ping returning sub-microsecond latency.
func (m *MockClient) Ping(ctx context.Context) (time.Duration, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}
	return 100 * time.Microsecond, nil
}

// Set stores a key-value pair with optional TTL.
func (m *MockClient) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl < 0 {
		return ErrInvalidTTL
	}
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return ErrClientClosed
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = m.now().Add(ttl)
	}

	m.store[qKey] = mockEntry{
		value:     fmt.Sprintf("%v", value),
		expiresAt: expiresAt,
	}
	return nil
}

// Get retrieves the string value associated with key.
func (m *MockClient) Get(ctx context.Context, key string) (string, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return "", ErrClientClosed
	}

	entry, exists := m.store[qKey]
	if !exists {
		return "", ErrCacheMiss
	}

	// Active eviction check
	if entry.isExpired(m.now()) {
		delete(m.store, qKey)
		return "", ErrCacheMiss
	}

	return entry.value, nil
}

// GetBytes retrieves the byte slice value associated with key.
func (m *MockClient) GetBytes(ctx context.Context, key string) ([]byte, error) {
	val, err := m.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return []byte(val), nil
}

// SetNX executes an atomic SET if Not eXists with expiration lease.
func (m *MockClient) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, ErrInvalidTTL
	}
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return false, ErrClientClosed
	}

	// If key exists and is not expired, reject acquisition!
	if entry, exists := m.store[qKey]; exists {
		if !entry.isExpired(m.now()) {
			return false, nil // Lock/Key already held
		}
		// If expired, clean up and allow re-acquisition
		delete(m.store, qKey)
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = m.now().Add(ttl)
	}

	m.store[qKey] = mockEntry{
		value:     fmt.Sprintf("%v", value),
		expiresAt: expiresAt,
	}
	return true, nil
}

// Expire sets or refreshes Time-To-Live on a key.
func (m *MockClient) Expire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, ErrInvalidTTL
	}
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return false, ErrClientClosed
	}

	entry, exists := m.store[qKey]
	if exists && !entry.isExpired(m.now()) {
		entry.expiresAt = m.now().Add(ttl)
		m.store[qKey] = entry
		return true, nil
	}
	if exists {
		delete(m.store, qKey)
	}

	zEntry, zExists := m.zsets[qKey]
	if zExists && !zEntry.isExpired(m.now()) {
		zEntry.expiresAt = m.now().Add(ttl)
		m.zsets[qKey] = zEntry
		return true, nil
	}
	if zExists {
		delete(m.zsets, qKey)
	}

	return false, nil
}

// TTL queries remaining lifespan of a key.
func (m *MockClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	if entry, exists := m.store[qKey]; exists {
		if entry.isExpired(m.now()) {
			delete(m.store, qKey)
			return 0, ErrCacheMiss
		}
		if entry.expiresAt.IsZero() {
			return -1 * time.Second, nil // Persistent key
		}
		remaining := entry.expiresAt.Sub(m.now())
		if remaining < 0 {
			delete(m.store, qKey)
			return 0, ErrCacheMiss
		}
		return remaining, nil
	}

	if zEntry, exists := m.zsets[qKey]; exists {
		if zEntry.isExpired(m.now()) {
			delete(m.zsets, qKey)
			return 0, ErrCacheMiss
		}
		if zEntry.expiresAt.IsZero() {
			return -1 * time.Second, nil // Persistent key
		}
		remaining := zEntry.expiresAt.Sub(m.now())
		if remaining < 0 {
			delete(m.zsets, qKey)
			return 0, ErrCacheMiss
		}
		return remaining, nil
	}

	return 0, ErrCacheMiss
}

// Delete removes one or more keys.
func (m *MockClient) Delete(ctx context.Context, keys ...string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	var deletedCount int64
	for _, k := range keys {
		qk, err := m.qualifyKey(k)
		if err != nil {
			return deletedCount, err
		}
		if entry, exists := m.store[qk]; exists {
			if !entry.isExpired(m.now()) {
				deletedCount++
			}
			delete(m.store, qk)
		}
		if zEntry, exists := m.zsets[qk]; exists {
			if !zEntry.isExpired(m.now()) {
				deletedCount++
			}
			delete(m.zsets, qk)
		}
	}
	return deletedCount, nil
}

// Exists checks how many of the specified keys exist and are unexpired.
func (m *MockClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	var count int64
	for _, k := range keys {
		qk, err := m.qualifyKey(k)
		if err != nil {
			return count, err
		}
		if entry, exists := m.store[qk]; exists {
			if entry.isExpired(m.now()) {
				delete(m.store, qk)
			} else {
				count++
				continue
			}
		}
		if zEntry, exists := m.zsets[qk]; exists {
			if zEntry.isExpired(m.now()) {
				delete(m.zsets, qk)
			} else {
				count++
			}
		}
	}
	return count, nil
}

// Increment atomically increments the numeric value of key by 1.
func (m *MockClient) Increment(ctx context.Context, key string) (int64, error) {
	return m.IncrementBy(ctx, key, 1)
}

// IncrementBy atomically increments the numeric value of key by delta.
func (m *MockClient) IncrementBy(ctx context.Context, key string, delta int64) (int64, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	entry, exists := m.store[qKey]
	if !exists || entry.isExpired(m.now()) {
		// Initialize to delta
		m.store[qKey] = mockEntry{
			value: strconv.FormatInt(delta, 10),
		}
		return delta, nil
	}

	currentVal, parseErr := strconv.ParseInt(entry.value, 10, 64)
	if parseErr != nil {
		return 0, fmt.Errorf("redis: value is not an integer or out of range: %w", parseErr)
	}

	newVal := currentVal + delta
	entry.value = strconv.FormatInt(newVal, 10)
	m.store[qKey] = entry
	return newVal, nil
}

// ZAdd adds a member with the specified score to the sorted set stored at key.
func (m *MockClient) ZAdd(ctx context.Context, key string, score float64, member string) error {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return ErrClientClosed
	}

	entry, exists := m.zsets[qKey]
	if !exists || entry.isExpired(m.now()) {
		entry = &mockZSetEntry{
			members: make([]mockZMember, 0),
		}
		m.zsets[qKey] = entry
	}

	// Update score if member already exists, else append
	found := false
	for i := range entry.members {
		if entry.members[i].Member == member {
			entry.members[i].Score = score
			found = true
			break
		}
	}
	if !found {
		entry.members = append(entry.members, mockZMember{Score: score, Member: member})
	}

	// Maintain sorted order by score ascending, tie-break by member name
	sort.Slice(entry.members, func(i, j int) bool {
		if entry.members[i].Score == entry.members[j].Score {
			return entry.members[i].Member < entry.members[j].Member
		}
		return entry.members[i].Score < entry.members[j].Score
	})

	return nil
}

// ZRemRangeByScore removes all elements with a score between minScore and maxScore.
func (m *MockClient) ZRemRangeByScore(ctx context.Context, key string, minScore, maxScore string) (int64, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return 0, err
	}

	minVal, minEx, err := parseScoreBound(minScore, true)
	if err != nil {
		return 0, err
	}
	maxVal, maxEx, err := parseScoreBound(maxScore, false)
	if err != nil {
		return 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	entry, exists := m.zsets[qKey]
	if !exists || entry.isExpired(m.now()) {
		delete(m.zsets, qKey)
		return 0, nil
	}

	retained := make([]mockZMember, 0, len(entry.members))
	var removedCount int64
	for _, item := range entry.members {
		if scoreMatches(item.Score, minVal, minEx, maxVal, maxEx) {
			removedCount++
		} else {
			retained = append(retained, item)
		}
	}
	entry.members = retained
	return removedCount, nil
}

// ZCount returns the number of elements with a score between minScore and maxScore.
func (m *MockClient) ZCount(ctx context.Context, key string, minScore, maxScore string) (int64, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return 0, err
	}

	minVal, minEx, err := parseScoreBound(minScore, true)
	if err != nil {
		return 0, err
	}
	maxVal, maxEx, err := parseScoreBound(maxScore, false)
	if err != nil {
		return 0, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	entry, exists := m.zsets[qKey]
	if !exists || entry.isExpired(m.now()) {
		return 0, nil
	}

	var count int64
	for _, item := range entry.members {
		if scoreMatches(item.Score, minVal, minEx, maxVal, maxEx) {
			count++
		}
	}
	return count, nil
}

// ZRangeByScore returns all element members with a score between min and max.
func (m *MockClient) ZRangeByScore(ctx context.Context, key string, minScore, maxScore string) ([]string, error) {
	membersWithScores, err := m.ZRangeByScoreWithScores(ctx, key, minScore, maxScore)
	if err != nil {
		return nil, err
	}
	result := make([]string, len(membersWithScores))
	for i, mws := range membersWithScores {
		result[i] = mws.Member
	}
	return result, nil
}

// ZRangeByScoreWithScores returns elements along with their floating-point scores.
func (m *MockClient) ZRangeByScoreWithScores(ctx context.Context, key string, minScore, maxScore string) ([]ZMember, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return nil, err
	}

	minVal, minEx, err := parseScoreBound(minScore, true)
	if err != nil {
		return nil, err
	}
	maxVal, maxEx, err := parseScoreBound(maxScore, false)
	if err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isClosed {
		return nil, ErrClientClosed
	}

	entry, exists := m.zsets[qKey]
	if !exists || entry.isExpired(m.now()) {
		return []ZMember{}, nil
	}

	result := make([]ZMember, 0)
	for _, item := range entry.members {
		if scoreMatches(item.Score, minVal, minEx, maxVal, maxEx) {
			result = append(result, ZMember{
				Score:  item.Score,
				Member: item.Member,
			})
		}
	}
	return result, nil
}

// ZCard returns the cardinality of the sorted set at key.
func (m *MockClient) ZCard(ctx context.Context, key string) (int64, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return 0, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isClosed {
		return 0, ErrClientClosed
	}

	entry, exists := m.zsets[qKey]
	if !exists || entry.isExpired(m.now()) {
		return 0, nil
	}

	return int64(len(entry.members)), nil
}

// Helper functions for score bound parsing.
func parseScoreBound(bound string, isMin bool) (float64, bool, error) {
	bound = strings.TrimSpace(bound)
	if isMin && (bound == "-inf" || bound == "-infinity") {
		return math.Inf(-1), false, nil
	}
	if !isMin && (bound == "+inf" || bound == "+infinity" || bound == "inf" || bound == "infinity") {
		return math.Inf(1), false, nil
	}
	exclusive := false
	if strings.HasPrefix(bound, "(") {
		exclusive = true
		bound = bound[1:]
	}
	val, err := strconv.ParseFloat(bound, 64)
	if err != nil {
		return 0, false, fmt.Errorf("invalid score bound: %s", bound)
	}
	return val, exclusive, nil
}

func scoreMatches(score float64, minVal float64, minEx bool, maxVal float64, maxEx bool) bool {
	if minEx {
		if score <= minVal {
			return false
		}
	} else {
		if score < minVal {
			return false
		}
	}

	if maxEx {
		if score >= maxVal {
			return false
		}
	} else {
		if score > maxVal {
			return false
		}
	}
	return true
}

// CompareAndDelete atomically removes the key if and only if its current value matches expectedValue.
func (m *MockClient) CompareAndDelete(ctx context.Context, key string, expectedValue string) (bool, error) {
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return false, ErrClientClosed
	}

	entry, exists := m.store[qKey]
	if !exists {
		return false, nil
	}
	if entry.isExpired(m.now()) {
		delete(m.store, qKey)
		return false, nil
	}

	if entry.value == expectedValue {
		delete(m.store, qKey)
		return true, nil
	}
	return false, nil
}

// CompareAndExpire atomically refreshes the key's TTL if and only if its current value matches expectedValue.
func (m *MockClient) CompareAndExpire(ctx context.Context, key string, expectedValue string, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, ErrInvalidTTL
	}
	qKey, err := m.qualifyKey(key)
	if err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return false, ErrClientClosed
	}

	entry, exists := m.store[qKey]
	if !exists {
		return false, nil
	}
	if entry.isExpired(m.now()) {
		delete(m.store, qKey)
		return false, nil
	}

	if entry.value == expectedValue {
		var expiresAt time.Time
		if ttl > 0 {
			expiresAt = m.now().Add(ttl)
		}
		entry.expiresAt = expiresAt
		m.store[qKey] = entry
		return true, nil
	}
	return false, nil
}

// FlushAll empties the in-memory store.
func (m *MockClient) FlushAll(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return ErrClientClosed
	}
	m.store = make(map[string]mockEntry)
	m.zsets = make(map[string]*mockZSetEntry)
	return nil
}

// Close marks the mock client as terminated.
func (m *MockClient) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.isClosed = true
	m.store = nil
	m.zsets = nil
	return nil
}
