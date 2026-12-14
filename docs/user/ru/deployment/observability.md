# Наблюдаемость (Observability)

AES экспортирует метрики Prometheus, структурированные JSON-логи и (опционально) трейсы OpenTelemetry. Grafana-дашборды и alert-правила поставляются вместе с платформой.

## Быстрый старт (compose)

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,observability up -d
```

| Компонент | URL | Доступ |
| :--- | :--- | :--- |
| Grafana | http://localhost:3000 | Anonymous Admin |
| Prometheus | http://localhost:9099 | — |

## Health endpoints

Каждый сервис AES отвечает на:

| Endpoint | Назначение |
| :--- | :--- |
| `GET /healthz` | Liveness (процесс жив) |
| `GET /readyz` | Readiness (PG/Kafka/Redis доступны) |
| `GET /metrics` | Prometheus metrics |

Пример:

```bash
curl -sf http://localhost:8080/healthz    # gateway
curl -sf http://localhost:8083/readyz     # projection
curl -sf http://localhost:8086/healthz    # registry
```

Smoke-test `./scripts/smoke-test.sh` проверяет health/readiness gateway, ontology, repository, projection, interceptor, validation.

## Prometheus

Конфигурация: `deploy/observability/prometheus.yml`. Scrape targets (внутри compose-сети):

| Job | Targets |
| :--- | :--- |
| `aes-services` | gateway, ontology, repository, projection, interceptor, validation `:8080/metrics` |

Alert rules: `deploy/observability/alerts.yml` — canary error rate, Kafka lag, projection p99.

## Grafana dashboards

Provisioning: `deploy/observability/grafana/provisioning/`. Предустановленные дашборды (`deploy/observability/grafana/dashboards/`):

| Dashboard | Содержание |
| :--- | :--- |
| AES / Gateway | MCP latency, auth failures, trace publish rate |
| AES / Projection | p50/p99 latency, cache hit ratio, tool count |
| AES / Kafka Health | Consumer lag by group, DLQ rate |
| AES / Validation | Review queue depth, canary rollbacks |
| AES / Repository | Artifact counts by status, vector search latency |

## Логи

Логи — JSON на stdout. Ключевые поля:

| Поле | Назначение |
| :--- | :--- |
| `correlation_id` | MCP session id (сквозная трассировка gateway → Kafka → interceptor) |
| `service` | Имя сервиса (`aes-gateway`, …) |
| `level` | `debug` / `info` / `warn` / `error` |

```bash
docker compose -f deploy/compose/docker-compose.yaml logs -f gateway
docker compose logs gateway | jq 'select(.correlation_id != null)'
```

## OpenTelemetry

Включите экспорт трейсов per-service:

```bash
AES_GATEWAY_OTLP_ENDPOINT=otel-collector:4318
AES_PROJECTION_OTLP_ENDPOINT=otel-collector:4318
```

В Helm — `config.otlpEndpoint`.

## Kubernetes

Prometheus/Grafana разворачиваются отдельно (kube-prometheus-stack) или через существующий monitoring stack. ServiceMonitor-совместимые endpoints: `:8080/metrics` на каждом pod.

```bash
kubectl -n aes logs deploy/aes-gateway -f
kubectl -n aes top pods
```

## Troubleshooting

| Симптом | Действие |
| :--- | :--- |
| Projection p99 > 50ms | Проверить cache hit ratio; cold Redis хуже, чем нехватка CPU |
| Kafka lag растёт | Dashboard `AES / Kafka Health`; scale interceptor |
| MCP 401 | Проверить `AES_GATEWAY_API_KEYS`; default dev key — `aes-dev` |
| Registry sync failures | `GET /api/v1/tool-sources/{id}:health-check` |

Подробнее: [runbook.md §4–6](../../runbook.md).

## Следующие шаги

- [docker-compose.md](docker-compose.md) — profile `observability`
- [Architecture overview](../02-architecture-overview.md) — Kafka topics
