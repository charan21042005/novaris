// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Redis Engine Contract & Sentinel Errors (Day 19)
// FILE: services/gateway/internal/redis/engine.go
// ==============================================================================
//
// 📚 ARCHITECTURAL CONTRACT & THE INTERFACE SEGREGATION PRINCIPLE:
//
// In production FinTech systems, core business services (Gateway, Settlement, Fraud)
// must never be tightly coupled to a specific external client library or network socket.
//
// By declaring the `Engine` interface below:
// 1. Dependency Inversion: Downstream services depend on an abstract interface,
//    not the concrete *redis.Client struct.
// 2. Hermetic Unit Testing: Unit tests can substitute the real network client with
//    our in-memory `MockClient`, enabling fast, 100% deterministic test execution
//    without requiring a running Redis daemon or Docker container.
// 3. Operational Agility: Swapping the backing driver (e.g. from go-redis to
//    Redigo or a Redis Cluster proxy) requires zero modifications to business code.
// ==============================================================================

package redis

import (
	"context"
	"errors"
	"time"
)

// Standard sentinel domain errors for in-memory cache operations.
var (
	// ErrCacheMiss is returned when the requested key does not exist or has expired.
	ErrCacheMiss = errors.New("redis: key not found / cache miss")

	// ErrLockNotAcquired is returned when an atomic SETNX lease cannot be acquired.
	ErrLockNotAcquired = errors.New("redis: lock could not be acquired (already held)")

	// ErrEmptyKey is returned when attempting an operation with an empty string key.
	ErrEmptyKey = errors.New("redis: key cannot be empty")

	// ErrInvalidTTL is returned when an expiration duration is negative.
	ErrInvalidTTL = errors.New("redis: ttl must be non-negative")

	// ErrClientClosed is returned when an operation is executed on a terminated client.
	ErrClientClosed = errors.New("redis: client connection pool is closed")
)

// Engine defines the complete contract for in-memory key-value storage, atomic leases,
// and Time-To-Live (TTL) lifecycle management in NOVARIS.
type Engine interface {
	// Ping probes server reachability and returns round-trip network latency.
	Ping(ctx context.Context) (time.Duration, error)

	// Set stores a key-value pair with an expiration Time-To-Live (TTL).
	// If ttl is 0, the key persists indefinitely (or until evicted by memory policy).
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Get retrieves the string value associated with a key.
	// Returns ErrCacheMiss if the key does not exist or has expired.
	Get(ctx context.Context, key string) (string, error)

	// GetBytes retrieves raw binary payload associated with a key.
	GetBytes(ctx context.Context, key string) ([]byte, error)

	// SetNX executes an atomic SET if Not eXists with an expiration lease.
	// Returns true if the key was set (lease acquired), false if the key already exists.
	// This is the fundamental atomic primitive for distributed locking and idempotency.
	SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)

	// Expire sets or refreshes the Time-To-Live on an existing key.
	// Returns true if the timeout was set, false if the key does not exist.
	Expire(ctx context.Context, key string, ttl time.Duration) (bool, error)

	// TTL queries the remaining time before an existing key expires.
	// Returns duration > 0 for active expiring keys, -1 for persistent keys (no TTL),
	// and ErrCacheMiss if the key does not exist.
	TTL(ctx context.Context, key string) (time.Duration, error)

	// Delete removes one or more keys from the datastore.
	// Returns the number of keys successfully removed.
	Delete(ctx context.Context, keys ...string) (int64, error)

	// Exists checks how many of the specified keys exist in the datastore.
	Exists(ctx context.Context, keys ...string) (int64, error)

	// Increment atomically increments the numeric value stored at key by 1.
	// If the key does not exist, it is initialized to 0 before performing the increment.
	Increment(ctx context.Context, key string) (int64, error)

	// IncrementBy atomically increments the numeric value stored at key by delta.
	IncrementBy(ctx context.Context, key string, value int64) (int64, error)

	// FlushAll clears all keys from the current database (intended for testing environments).
	FlushAll(ctx context.Context) error

	// Close terminates all active pool connections and releases system resources.
	Close() error
}
