// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Redis Configuration & Environment Loader (Day 19)
// FILE: services/gateway/internal/redis/config.go
// ==============================================================================
//
// 📚 COMPUTER SCIENCE PRINCIPLES & IN-MEMORY CACHE TOPOLOGY FOR BEGINNERS:
//
// What is Redis?
// Remote Dictionary Server (Redis) is an open-source, in-memory, key-value data
// structure store used as a database, cache, message broker, and streaming engine.
//
// Why does a Payment Gateway need an In-Memory Layer?
// Relational databases (like PostgreSQL) store data on disk and utilize ACID
// transactions with Write-Ahead Logging (WAL). While disk guarantees durability,
// disk I/O introduces physical latency (typically 5ms to 25ms per query).
//
// In high-frequency FinTech environments, incoming API traffic must execute
// pre-flight security checks before ever touching the database:
//   1. Idempotency Key Leases: Has this exact payment payload been submitted in
//      the last 60 seconds? (Sub-millisecond duplicate rejection via SETNX).
//   2. Rate Limiting: Has this merchant exceeded their tier quota of 2,000 req/sec?
//   3. Velocity Checks: Has this payment card executed 5 transactions across 3
//      different countries in the last 2 minutes?
//
// By storing ephemeral counters and locks in RAM (Random Access Memory), Redis
// resolves queries in sub-millisecond durations (< 0.5ms), shielding the relational
// database from catastrophic thundering-herd connection saturation.
// ==============================================================================

package redis

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Default Redis configuration constants for cloud-native deployment.
const (
	// DefaultRedisAddr is the default host:port socket for local development.
	DefaultRedisAddr = "localhost:6379"

	// DefaultRedisDB is the default logical database index (0 to 15).
	DefaultRedisDB = 0

	// DefaultPoolSize represents the maximum number of simultaneous socket connections
	// maintained in the connection pool. Sized to match maximum concurrent Go workers.
	DefaultPoolSize = 100

	// DefaultMinIdleConns keeps pre-warmed sockets open to eliminate TCP handshake latency.
	DefaultMinIdleConns = 10

	// DefaultDialTimeout is the maximum duration allowed to establish a new TCP socket.
	DefaultDialTimeout = 5 * time.Second

	// DefaultReadTimeout is the maximum duration allowed for Redis to respond to a query.
	DefaultReadTimeout = 3 * time.Second

	// DefaultWriteTimeout is the maximum duration allowed to transmit a command to Redis.
	DefaultWriteTimeout = 3 * time.Second

	// DefaultMaxRetries is the number of automatic retries on transient network disconnects.
	DefaultMaxRetries = 3

	// DefaultKeyPrefix namespaces all NOVARIS keys, preventing collisions in shared clusters.
	DefaultKeyPrefix = "novaris:"
)

// RedisConfig encapsulates all connection parameters, pooling options, and security
// credentials required to establish a robust connection to a Redis cluster or standalone node.
type RedisConfig struct {
	// Addr specifies the host:port network address of the target Redis server.
	Addr string `json:"addr"`

	// Password provides the AUTH secret for protected Redis instances.
	Password string `json:"password,omitempty"`

	// DB specifies the logical database number (0-15) selected upon connection.
	DB int `json:"db"`

	// PoolSize defines the maximum number of socket connections allowed in the pool.
	PoolSize int `json:"pool_size"`

	// MinIdleConns defines the minimum number of idle connections kept alive.
	MinIdleConns int `json:"min_idle_conns"`

	// DialTimeout is the timeout for establishing new network connections.
	DialTimeout time.Duration `json:"dial_timeout"`

	// ReadTimeout is the timeout for reading server responses over established sockets.
	ReadTimeout time.Duration `json:"read_timeout"`

	// WriteTimeout is the timeout for writing command buffers to established sockets.
	WriteTimeout time.Duration `json:"write_timeout"`

	// MaxRetries specifies how many times a command is automatically retried on failure.
	MaxRetries int `json:"max_retries"`

	// KeyPrefix is prepended to all keys to namespace NOVARIS data (e.g., "novaris:").
	KeyPrefix string `json:"key_prefix"`
}

// DefaultConfig constructs a production-ready RedisConfig populated with safe defaults.
func DefaultConfig() RedisConfig {
	return RedisConfig{
		Addr:         DefaultRedisAddr,
		Password:     "",
		DB:           DefaultRedisDB,
		PoolSize:     DefaultPoolSize,
		MinIdleConns: DefaultMinIdleConns,
		DialTimeout:  DefaultDialTimeout,
		ReadTimeout:  DefaultReadTimeout,
		WriteTimeout: DefaultWriteTimeout,
		MaxRetries:   DefaultMaxRetries,
		KeyPrefix:    DefaultKeyPrefix,
	}
}

// LoadConfigFromEnv inspects operating system environment variables to construct
// a customized RedisConfig, falling back gracefully to Defaults when unset.
func LoadConfigFromEnv() RedisConfig {
	cfg := DefaultConfig()

	// 1. Resolve Host and Port
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		cfg.Addr = addr
	} else {
		host := os.Getenv("REDIS_HOST")
		port := os.Getenv("REDIS_PORT")
		if host != "" && port != "" {
			cfg.Addr = fmt.Sprintf("%s:%s", host, port)
		} else if host != "" {
			cfg.Addr = fmt.Sprintf("%s:6379", host)
		}
	}

	// 2. Resolve Authentication Secret
	if pwd := os.Getenv("REDIS_PASSWORD"); pwd != "" {
		cfg.Password = pwd
	} else if auth := os.Getenv("REDIS_AUTH"); auth != "" {
		cfg.Password = auth
	}

	// 3. Resolve Logical Database Number
	if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
		if dbVal, err := strconv.Atoi(dbStr); err == nil && dbVal >= 0 && dbVal <= 15 {
			cfg.DB = dbVal
		}
	}

	// 4. Resolve Connection Pool Settings
	if poolStr := os.Getenv("REDIS_POOL_SIZE"); poolStr != "" {
		if poolVal, err := strconv.Atoi(poolStr); err == nil && poolVal > 0 {
			cfg.PoolSize = poolVal
		}
	}
	if idleStr := os.Getenv("REDIS_MIN_IDLE_CONNS"); idleStr != "" {
		if idleVal, err := strconv.Atoi(idleStr); err == nil && idleVal >= 0 {
			cfg.MinIdleConns = idleVal
		}
	}

	// 5. Resolve Key Prefix
	if prefix := os.Getenv("REDIS_KEY_PREFIX"); prefix != "" {
		if !strings.HasSuffix(prefix, ":") {
			prefix += ":"
		}
		cfg.KeyPrefix = prefix
	}

	return cfg
}

// Validate asserts that the configuration adheres to all distributed systems invariants.
func (c *RedisConfig) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("redis: server address (Addr) cannot be empty")
	}
	if c.DB < 0 || c.DB > 15 {
		return fmt.Errorf("redis: database index %d out of bounds (allowed: 0-15)", c.DB)
	}
	if c.PoolSize <= 0 {
		return errors.New("redis: connection pool size must be strictly positive")
	}
	if c.DialTimeout <= 0 {
		return errors.New("redis: dial timeout must be strictly positive")
	}
	return nil
}
