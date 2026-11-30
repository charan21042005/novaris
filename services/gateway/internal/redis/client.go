// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Production Redis Client Implementation (Day 19)
// FILE: services/gateway/internal/redis/client.go
// ==============================================================================
//
// 📚 SYSTEMS ENGINEERING & CLIENT RESILIENCE MECHANISMS:
//
// 1. Connection Pooling & Zero-Handshake Reuse:
//    Establishing a new TCP socket + TLS handshake for every incoming payment
//    adds 3ms-10ms of overhead. This Client maintains a pooled ring of pre-warmed
//    TCP connections, dynamically checking out sockets and returning them to the
//    pool upon command completion.
//
// 2. Namespacing & Key Isolation:
//    In shared Redis clusters, multiple microservices share the same key space.
//    The Client automatically qualifies all raw keys with a configurable prefix
//    (e.g., "novaris:idemp:83a4..."), eliminating accidental key collisions.
//
// 3. Idiomatic Error Translation:
//    The upstream library `go-redis` returns `redis.Nil` when a key does not exist.
//    To prevent leaking external driver specifics across package boundaries,
//    this wrapper maps `redis.Nil` directly to NOVARIS's canonical `ErrCacheMiss`.
// ==============================================================================

package redis

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Client is the concrete implementation of the Engine interface wrapping go-redis/v9.
type Client struct {
	rdb    *goredis.Client
	config RedisConfig
}

// Ensure Client strictly implements the Engine interface at compile time.
var _ Engine = (*Client)(nil)

// NewClient establishes a new Redis connection pool configured via RedisConfig.
func NewClient(cfg RedisConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("redis: invalid configuration: %w", err)
	}

	rdb := goredis.NewClient(&goredis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		MaxRetries:   cfg.MaxRetries,
	})

	return &Client{
		rdb:    rdb,
		config: cfg,
	}, nil
}

// qualifyKey prepends the configured prefix to the given key if not already present.
func (c *Client) qualifyKey(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", ErrEmptyKey
	}
	if strings.HasPrefix(key, c.config.KeyPrefix) {
		return key, nil
	}
	return c.config.KeyPrefix + key, nil
}

// Ping probes the target Redis server and computes exact round-trip network latency.
func (c *Client) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	res, err := c.rdb.Ping(ctx).Result()
	if err != nil {
		return 0, fmt.Errorf("redis ping failed: %w", err)
	}
	if res != "PONG" {
		return 0, fmt.Errorf("unexpected ping reply: %s", res)
	}
	return time.Since(start), nil
}

// Set stores a key-value pair with Time-To-Live (TTL).
func (c *Client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl < 0 {
		return ErrInvalidTTL
	}
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, qKey, value, ttl).Err()
}

// Get retrieves the string value associated with key.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return "", err
	}
	val, err := c.rdb.Get(ctx, qKey).Result()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return "", ErrCacheMiss
		}
		return "", err
	}
	return val, nil
}

// GetBytes retrieves the raw byte representation of a key's value.
func (c *Client) GetBytes(ctx context.Context, key string) ([]byte, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return nil, err
	}
	bytes, err := c.rdb.Get(ctx, qKey).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, err
	}
	return bytes, nil
}

// SetNX executes an atomic SET if Not eXists with an expiration lease.
func (c *Client) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, ErrInvalidTTL
	}
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return false, err
	}
	return c.rdb.SetNX(ctx, qKey, value, ttl).Result()
}

// Expire sets or updates the Time-To-Live on an existing key.
func (c *Client) Expire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, ErrInvalidTTL
	}
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return false, err
	}
	return c.rdb.Expire(ctx, qKey, ttl).Result()
}

// TTL queries the remaining lifespan of a key.
func (c *Client) TTL(ctx context.Context, key string) (time.Duration, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return 0, err
	}
	duration, err := c.rdb.TTL(ctx, qKey).Result()
	if err != nil {
		return 0, err
	}
	// In Redis RESP protocol: -2 means key does not exist, -1 means key exists but has no associated expire.
	if duration == -2*time.Second {
		return 0, ErrCacheMiss
	}
	return duration, nil
}

// Delete removes one or more keys from the datastore.
func (c *Client) Delete(ctx context.Context, keys ...string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	qualifiedKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		qk, err := c.qualifyKey(k)
		if err != nil {
			return 0, err
		}
		qualifiedKeys = append(qualifiedKeys, qk)
	}
	return c.rdb.Del(ctx, qualifiedKeys...).Result()
}

// Exists checks how many of the specified keys exist.
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	qualifiedKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		qk, err := c.qualifyKey(k)
		if err != nil {
			return 0, err
		}
		qualifiedKeys = append(qualifiedKeys, qk)
	}
	return c.rdb.Exists(ctx, qualifiedKeys...).Result()
}

// Increment atomically increments the numeric value stored at key by 1.
func (c *Client) Increment(ctx context.Context, key string) (int64, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return 0, err
	}
	return c.rdb.Incr(ctx, qKey).Result()
}

// IncrementBy atomically increments the numeric value stored at key by value.
func (c *Client) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return 0, err
	}
	return c.rdb.IncrBy(ctx, qKey, value).Result()
}

// ZAdd adds a member with the specified score to the sorted set stored at key.
func (c *Client) ZAdd(ctx context.Context, key string, score float64, member string) error {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return err
	}
	return c.rdb.ZAdd(ctx, qKey, goredis.Z{
		Score:  score,
		Member: member,
	}).Err()
}

// ZRemRangeByScore removes all elements in the sorted set stored at key with a score between minScore and maxScore.
func (c *Client) ZRemRangeByScore(ctx context.Context, key string, minScore, maxScore string) (int64, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return 0, err
	}
	return c.rdb.ZRemRangeByScore(ctx, qKey, minScore, maxScore).Result()
}

// ZCount returns the number of elements in the sorted set at key with a score between min and max.
func (c *Client) ZCount(ctx context.Context, key string, minScore, maxScore string) (int64, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return 0, err
	}
	return c.rdb.ZCount(ctx, qKey, minScore, maxScore).Result()
}

// ZRangeByScore returns all elements in the sorted set at key with a score between min and max.
func (c *Client) ZRangeByScore(ctx context.Context, key string, minScore, maxScore string) ([]string, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return nil, err
	}
	return c.rdb.ZRangeByScore(ctx, qKey, &goredis.ZRangeBy{
		Min: minScore,
		Max: maxScore,
	}).Result()
}

// ZRangeByScoreWithScores returns elements along with their floating-point scores.
func (c *Client) ZRangeByScoreWithScores(ctx context.Context, key string, minScore, maxScore string) ([]ZMember, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return nil, err
	}
	results, err := c.rdb.ZRangeByScoreWithScores(ctx, qKey, &goredis.ZRangeBy{
		Min: minScore,
		Max: maxScore,
	}).Result()
	if err != nil {
		return nil, err
	}

	members := make([]ZMember, len(results))
	for i, r := range results {
		members[i] = ZMember{
			Score:  r.Score,
			Member: fmt.Sprint(r.Member),
		}
	}
	return members, nil
}

// ZCard returns the sorted set cardinality of the set at key.
func (c *Client) ZCard(ctx context.Context, key string) (int64, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return 0, err
	}
	return c.rdb.ZCard(ctx, qKey).Result()
}

// Lua script constants for atomic compare-and-swap distributed lock operations:
const (
	luaCompareAndDelete = `
if redis.call("get", KEYS[1]) == ARGV[1] then
    return redis.call("del", KEYS[1])
else
    return 0
end
`
	luaCompareAndExpire = `
if redis.call("get", KEYS[1]) == ARGV[1] then
    return redis.call("pexpire", KEYS[1], ARGV[2])
else
    return 0
end
`
)

// CompareAndDelete atomically removes the key if and only if its current value matches expectedValue.
func (c *Client) CompareAndDelete(ctx context.Context, key string, expectedValue string) (bool, error) {
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return false, err
	}
	res, err := c.rdb.Eval(ctx, luaCompareAndDelete, []string{qKey}, expectedValue).Int64()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

// CompareAndExpire atomically refreshes the key's TTL if and only if its current value matches expectedValue.
func (c *Client) CompareAndExpire(ctx context.Context, key string, expectedValue string, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, ErrInvalidTTL
	}
	qKey, err := c.qualifyKey(key)
	if err != nil {
		return false, err
	}
	res, err := c.rdb.Eval(ctx, luaCompareAndExpire, []string{qKey}, expectedValue, ttl.Milliseconds()).Int64()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

// FlushAll removes all keys from the current database index.
func (c *Client) FlushAll(ctx context.Context) error {
	return c.rdb.FlushDB(ctx).Err()
}

// Close terminates the connection pool.
func (c *Client) Close() error {
	return c.rdb.Close()
}
