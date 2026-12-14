# ADR-012: Кэширование Projection Operator

## Status
Accepted

## Context
Projection Operator — latency-critical service (NFR: p99 < 50ms). При 10 000 артефактов multi-stage retrieval (SQL filter → vector search → ranking) может превысить budget.

Без кэша каждый `tools/list` запрос проходит полный pipeline:
1. Ontology SQL filter (~5ms)
2. pgvector similarity search (~15ms)
3. Business rules ranking (~2ms)
4. Context budgeting (~1ms)
Total: ~23ms median, ~45ms p99 — близко к лимиту.

## Decision

### 1. Redis Cache Layer

- **Cache key:** `SHA-256(agent_id + context_hash + history_hash + budget)`.
- **Cache value:** serialized list of tool IDs + metadata (protobuf).
- **TTL:** 5 minutes (configurable via `AES_PROJECTION_CACHE_TTL`).
- **Max entries:** 10 000 (LRU eviction via Redis `maxmemory-policy allkeys-lru`).

### 2. Cache Invalidation

Event-driven invalidation via Kafka:

| Event | Invalidation Scope |
| :--- | :--- |
| `artifact.published` | Flush all entries (new tool available) |
| `artifact.deprecated` | Flush all entries (tool removed) |
| Ontology schema change | Flush all entries |

Implementation: consumer on `artifact.published` / `artifact.deprecated` → `FLUSHDB` on projection cache Redis instance (small cache, full flush is cheap).

### 3. Fallback Strategy

If Redis unavailable:
- Bypass cache, execute full retrieval pipeline.
- Log warning; increment `aes_projection_cache_miss_total{reason="redis_down"}`.
- Circuit breaker (gobreaker) on Redis client: 5 failures → open for 30s.

If retrieval exceeds timeout (configurable, default 40ms):
- Return cached stale result if available (stale-while-revalidate).
- If no cache: return static fallback tool list (pre-configured essentials).

### 4. Cache Warming

- On service startup: pre-cache top-100 most used tools (from Repository metrics).
- Background refresh every TTL/2 for hot keys.

## Consequences

### Positive
- Cache hit → ~1ms response (well within 50ms NFR).
- Event-driven invalidation ensures freshness on artifact changes.
- Fallback strategies prevent cache/Redis failures from blocking agents.
- Hit ratio metric enables tuning.

### Negative
- Full flush on any publish may be aggressive — acceptable for 10K entry cache.
- Stale-while-revalidate adds complexity.
- Redis adds infrastructure dependency (already in stack per ADR-005).

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| In-memory cache (no Redis) | Not shared across Projection replicas |
| Cache per artifact (granular invalidation) | Complex; full flush sufficient at current scale |
| No cache (optimize query only) | p99 too close to limit; no headroom for growth |

## References
- [TRS-AES-v2.md §4.5](../trs/TRS-AES-v2.md)
- [E04-projection.md](../plan/epics/E04-projection.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
| 2026-07-02 | AES Team | Appendix A: stale-while-revalidate deferred to Phase 4+ |

## Appendix A — Phase 4 enhancements (deferred)

The following ADR-012 §3 fallback behaviours are **not** implemented in
Phase 1–4 code; only basic Redis cache + event-driven invalidation is live:

| Enhancement | Status | Notes |
| :--- | :--- | :--- |
| Stale-while-revalidate on retrieval timeout | Deferred | Return cached stale result when pipeline exceeds budget; requires background refresh worker |
| Redis circuit breaker (gobreaker) | Partial | gobreaker dependency present; full open/half-open policy not wired to projection cache reads |
| Cache warming on startup | Deferred | Top-100 pre-cache from repository metrics |
| Static fallback tool list on miss | Deferred | Requires curated essentials config |

Revisit when NFR breach data shows cache miss or Redis outage as dominant
latency factor at 10K+ artifacts.
