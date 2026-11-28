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

// MockClient is a thread-safe, in-memory implementation of the Engine interface.
type MockClient struct {
	mu          sync.RWMutex
	store       map[string]mockEntry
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
	if !exists || entry.isExpired(m.now()) {
		delete(m.store, qKey)
		return false, nil
	}

	entry.expiresAt = m.now().Add(ttl)
	m.store[qKey] = entry
	return true, nil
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

	entry, exists := m.store[qKey]
	if !exists {
		return 0, ErrCacheMiss
	}

	if entry.isExpired(m.now()) {
		delete(m.store, qKey)
		return 0, ErrCacheMiss
	}

	if entry.expiresAt.IsZero() {
		return -1 * time.Second, nil // Persistent key (no expiration)
	}

	remaining := entry.expiresAt.Sub(m.now())
	if remaining < 0 {
		delete(m.store, qKey)
		return 0, ErrCacheMiss
	}
	return remaining, nil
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
				continue
			}
			count++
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

// FlushAll empties the in-memory store.
func (m *MockClient) FlushAll(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return ErrClientClosed
	}
	m.store = make(map[string]mockEntry)
	return nil
}

// Close marks the mock client as terminated.
func (m *MockClient) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.isClosed = true
	m.store = nil
	return nil
}
