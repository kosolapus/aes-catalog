package projection

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// memoryBackend is an in-memory CacheBackend for unit tests.
type memoryBackend struct {
	mu   sync.Mutex
	data map[string][]byte
	err  error // injected failure
}

func newMemoryBackend() *memoryBackend {
	return &memoryBackend{data: map[string][]byte{}}
}

func (m *memoryBackend) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return nil, m.err
	}
	v, ok := m.data[key]
	if !ok {
		return nil, ErrCacheMiss
	}
	return v, nil
}

func (m *memoryBackend) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.data[key] = value
	return nil
}

func (m *memoryBackend) FlushAll(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = map[string][]byte{}
	return nil
}

func TestCacheKeyDeterministic(t *testing.T) {
	r := Request{AgentID: "a", Context: "ctx", History: []string{"t1", "t2"}, Budget: Budget{MaxTools: 5}}
	k1 := CacheKey(r)
	k2 := CacheKey(Request{AgentID: "a", Context: "ctx", History: []string{"t1", "t2"}, Budget: Budget{MaxTools: 5}})
	if k1 != k2 {
		t.Errorf("keys differ for identical requests: %s vs %s", k1, k2)
	}

	k3 := CacheKey(Request{AgentID: "b", Context: "ctx", History: []string{"t1", "t2"}, Budget: Budget{MaxTools: 5}})
	if k1 == k3 {
		t.Error("different agents share cache key")
	}
}

func TestCacheStoreAndRetrieve(t *testing.T) {
	c := NewCache(newMemoryBackend(), time.Minute, nil)
	ctx := context.Background()

	tools := []Tool{{ID: "1", Name: "x"}}
	c.Put(ctx, "k", tools)

	got, ok := c.Get(ctx, "k")
	if !ok {
		t.Fatal("cache miss after put")
	}
	if len(got) != 1 || got[0].Name != "x" {
		t.Errorf("got %v", got)
	}
}

func TestCacheMiss(t *testing.T) {
	c := NewCache(newMemoryBackend(), time.Minute, nil)
	if _, ok := c.Get(context.Background(), "missing"); ok {
		t.Error("hit on empty cache")
	}
}

func TestFallbackBackendDown(t *testing.T) {
	backend := newMemoryBackend()
	backend.err = errors.New("redis down")
	c := NewCache(backend, time.Minute, nil)
	ctx := context.Background()

	// Both operations must not panic or block; Get reports miss.
	c.Put(ctx, "k", []Tool{{Name: "x"}})
	if _, ok := c.Get(ctx, "k"); ok {
		t.Error("hit while backend down")
	}
}

func TestCacheInvalidate(t *testing.T) {
	backend := newMemoryBackend()
	c := NewCache(backend, time.Minute, nil)
	ctx := context.Background()

	c.Put(ctx, "k", []Tool{{Name: "x"}})
	if err := c.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Get(ctx, "k"); ok {
		t.Error("hit after invalidation")
	}
}
