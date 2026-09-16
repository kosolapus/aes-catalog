# Observability

AES exports Prometheus metrics, structured JSON logs, and (optionally) OpenTelemetry traces. Grafana dashboards and alert rules ship with the platform.

## Quick start (compose)

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,observability up -d
```

| Component | URL | Access |
| :--- | :--- | :--- |
| Grafana | http://localhost:3000 | Anonymous Admin |
| Prometheus | http://localhost:9099 | — |

## Health endpoints

Every AES service responds on:

| Endpoint | Purpose |
| :--- | :--- |
| `GET /healthz` | Liveness (process up) |
| `GET /readyz` | Readiness (PG/Kafka/Redis reachable) |
| `GET /metrics` | Prometheus metrics |

Example:

```bash
curl -sf http://localhost:8080/healthz    # gateway
curl -sf http://localhost:8083/readyz     # projection
curl -sf http://localhost:8086/healthz    # registry
```

The smoke test `./scripts/smoke-test.sh` checks health/readiness for gateway, ontology, repository, projection, interceptor, and validation.

## Prometheus

Configuration: `deploy/observability/prometheus.yml`. Scrape targets (inside the compose network):

| Job | Targets |
| :--- | :--- |
| `aes-services` | gateway, ontology, repository, projection, interceptor, validation `:8080/metrics` |

Alert rules: `deploy/observability/alerts.yml` — canary error rate, Kafka lag, projection p99.

## Grafana dashboards

Provisioning: `deploy/observability/grafana/provisioning/`. Bundled dashboards (`deploy/observability/grafana/dashboards/`):

| Dashboard | Contents |
| :--- | :--- |
| AES / Gateway | MCP latency, auth failures, trace publish rate |
| AES / Projection | p50/p99 latency, cache hit ratio, tool count |
| AES / Kafka Health | Consumer lag by group, DLQ rate |
| AES / Validation | Review queue depth, canary rollbacks |
| AES / Repository | Artifact counts by status, vector search latency |

## Logs

Logs are JSON on stdout. Key fields:

| Field | Purpose |
| :--- | :--- |
| `correlation_id` | MCP session id (end-to-end gateway → Kafka → interceptor) |
| `service` | Service name (`aes-gateway`, …) |
| `level` | `debug` / `info` / `warn` / `error` |

```bash
docker compose -f deploy/compose/docker-compose.yaml logs -f gateway
docker compose logs gateway | jq 'select(.correlation_id != null)'
```

## OpenTelemetry

Enable trace export per service:

```bash
AES_GATEWAY_OTLP_ENDPOINT=otel-collector:4318
AES_PROJECTION_OTLP_ENDPOINT=otel-collector:4318
```

In Helm — `config.otlpEndpoint`.

## Kubernetes

Deploy Prometheus/Grafana separately (kube-prometheus-stack) or use an existing monitoring stack. ServiceMonitor-compatible endpoints: `:8080/metrics` on each pod.

```bash
kubectl -n aes logs deploy/aes-gateway -f
kubectl -n aes top pods
```

## Troubleshooting

| Symptom | Action |
| :--- | :--- |
| Projection p99 > 50ms | Check cache hit ratio; cold Redis hurts more than CPU shortage |
| Kafka lag growing | Dashboard `AES / Kafka Health`; scale interceptor |
| MCP 401 | Check `AES_GATEWAY_API_KEYS`; default dev key is `aes-dev` |
| Registry sync failures | `GET /api/v1/tool-sources/{id}:health-check` |

See also: [runbook.md §4–6](../../runbook.md).

## Next steps

- [docker-compose.md](docker-compose.md) — `observability` profile
- [Architecture overview](../02-architecture-overview.md) — Kafka topics
