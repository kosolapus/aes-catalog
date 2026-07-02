package projection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrCacheMiss is returned by backends when a key is absent.
var ErrCacheMiss = errors.New("cache miss")

// CacheBackend abstracts Redis so unit tests run without it and the cache
// degrades gracefully (E04-F04-T03).
type CacheBackend interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	FlushAll(ctx context.Context) error
}

// CacheKey derives the deterministic key per ADR-012:
// SHA-256(agent_id + context + history + budget).
func CacheKey(r Request) string {
	payload := fmt.Sprintf("%s|%s|%s|%d|%d",
		r.AgentID, r.Context, strings.Join(r.History, ","), r.Budget.MaxTools, r.Budget.MaxTokens)
	sum := sha256.Sum256([]byte(payload))
	return "proj:" + hex.EncodeToString(sum[:])
}

// Cache stores projection results with TTL; backend failures degrade to
// cache bypass instead of failing the request.
type Cache struct {
	backend CacheBackend
	ttl     time.Duration
	log     *slog.Logger
}

// NewCache wires the cache; log may be nil.
func NewCache(backend CacheBackend, ttl time.Duration, log *slog.Logger) *Cache {
	if log == nil {
		log = slog.Default()
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute // ADR-012 default
	}
	return &Cache{backend: backend, ttl: ttl, log: log}
}

// Get returns the cached tools for key, if present.
func (c *Cache) Get(ctx context.Context, key string) ([]Tool, bool) {
	data, err := c.backend.Get(ctx, key)
	if err != nil {
		if !errors.Is(err, ErrCacheMiss) {
			c.log.WarnContext(ctx, "cache get failed, bypassing", "err", err)
		}
		return nil, false
	}
	var tools []Tool
	if err := json.Unmarshal(data, &tools); err != nil {
		c.log.WarnContext(ctx, "cache entry corrupt, bypassing", "err", err)
		return nil, false
	}
	return tools, true
}

// Put stores tools under key; failures are logged and ignored.
func (c *Cache) Put(ctx context.Context, key string, tools []Tool) {
	data, err := json.Marshal(tools)
	if err != nil {
		return
	}
	if err := c.backend.Set(ctx, key, data, c.ttl); err != nil {
		c.log.WarnContext(ctx, "cache put failed", "err", err)
	}
}

// Invalidate drops all cached projections (event-driven, ADR-012).
func (c *Cache) Invalidate(ctx context.Context) error {
	return c.backend.FlushAll(ctx)
}

// RedisBackend implements CacheBackend on go-redis.
type RedisBackend struct {
	client *redis.Client
}

// NewRedisBackend connects to Redis at addr.
func NewRedisBackend(addr string) *RedisBackend {
	return &RedisBackend{client: redis.NewClient(&redis.Options{Addr: addr})}
}

// Ping verifies connectivity (used for readiness).
func (r *RedisBackend) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Get implements CacheBackend.
func (r *RedisBackend) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := r.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrCacheMiss
	}
	return data, err
}

// Set implements CacheBackend.
func (r *RedisBackend) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// FlushAll implements CacheBackend.
func (r *RedisBackend) FlushAll(ctx context.Context) error {
	return r.client.FlushAll(ctx).Err()
}
