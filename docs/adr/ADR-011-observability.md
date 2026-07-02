# ADR-011: Observability

## Status
Accepted

## Context
Distributed system из 6+ сервисов, async event pipeline, strict NFR (50ms p99 projection, 1000 ev/s interceptor). Без observability:
- latency regressions необнаружимы до user complaints;
- Kafka consumer lag растёт незаметно;
- debugging cross-service flows невозможен.

## Decision

### 1. Three Pillars

| Pillar | Technology | Scope |
| :--- | :--- | :--- |
| **Traces** | OpenTelemetry SDK → OTLP → Jaeger/Tempo | All services, all gRPC/Kafka operations |
| **Metrics** | Prometheus client → `/metrics` endpoint | Latency, throughput, error rate, business metrics |
| **Logs** | `log/slog` structured JSON → stdout → Loki/ELK | All services, trace_id correlation |

### 2. Correlation

- `correlation_id` = `session_id` from agent request.
- Propagated via: HTTP header → gRPC metadata → Kafka message header → log field.
- OTel trace context injected at Gateway entry point.

### 3. Key Metrics (per service)

| Service | Metric | Type | Alert Threshold |
| :--- | :--- | :--- | :--- |
| gateway | `aes_gateway_request_duration_seconds` | Histogram | p99 > 100ms |
| gateway | `aes_gateway_trace_events_published_total` | Counter | — |
| projection | `aes_projection_query_duration_seconds` | Histogram | p99 > 50ms |
| projection | `aes_projection_cache_hit_ratio` | Gauge | < 0.7 |
| projection | `aes_projection_tools_returned` | Histogram | — |
| interceptor | `aes_interceptor_events_processed_total` | Counter | rate < 100/s |
| interceptor | `aes_interceptor_candidates_created_total` | Counter | — |
| interceptor | `aes_interceptor_kafka_lag` | Gauge | > 1000 |
| validation | `aes_validation_queue_depth` | Gauge | > 100 |
| validation | `aes_validation_duration_seconds` | Histogram | p99 > 60s |
| repository | `aes_repository_artifacts_total` | Gauge | — |
| repository | `aes_repository_write_duration_seconds` | Histogram | p99 > 200ms |

### 4. Dashboards (Grafana)

| Dashboard | Panels |
| :--- | :--- |
| AES Overview | Service health, request rates, error rates |
| Projection Performance | Latency percentiles, cache hit ratio, tools returned |
| Interceptor Throughput | Events/sec, lag, candidates created |
| Validation Pipeline | Queue depth, mode distribution, pass/fail rate |
| Kafka Health | Topic lag, partition distribution, DLQ rate |

### 5. Shared Library (`pkg/observability/`)

```go
// Usage in every service main.go:
obs := observability.Init(observability.Config{
    ServiceName: "aes-projection",
    OTLPEndpoint: cfg.OTLPEndpoint,
    MetricsPort:  cfg.MetricsPort,
})
defer obs.Shutdown()
```

Provides: OTel tracer provider, Prometheus registry, slog handler with trace_id injection, gRPC/HTTP middleware.

## Consequences

### Positive
- End-to-end tracing from agent request to artifact publication.
- Proactive alerting before NFR violations impact users.
- Shared library ensures consistent instrumentation.
- Business metrics (candidates created, cache hit ratio) enable product decisions.

### Negative
- OTel SDK adds ~2-3ms overhead per request (acceptable).
- Storage costs for traces/logs at scale — retention policies needed.
- Dashboard maintenance as metrics evolve.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Datadog (SaaS) | Cost at scale; vendor lock-in |
| Custom metrics only (no tracing) | Insufficient for cross-service debugging |
| Elastic APM | Heavier agent; OTel is vendor-neutral |

## References
- [TRS-AES-v2.md §9](../trs/TRS-AES-v2.md)
- [E00-foundation.md](../plan/epics/E00-foundation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
