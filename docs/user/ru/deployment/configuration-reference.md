# Справочник конфигурации

Все сервисы AES используют 12-factor конфигурацию: переменные окружения `AES_<SERVICE>_<KEY>` с fallback на платформенные `AES_<KEY>`. Опционально — YAML-файл `/etc/aes/config.yaml` внутри контейнера.

## Соглашение об именовании

| Scope | Prefix | Пример |
| :--- | :--- | :--- |
| Платформа | `AES_` | `AES_PG_DSN`, `AES_KAFKA_BROKERS` |
| Сервис | `AES_<SVC>_` | `AES_GATEWAY_API_KEYS`, `AES_REGISTRY_SYNC_INTERVAL` |

## Платформенные переменные

| Переменная | Назначение | Default |
| :--- | :--- | :--- |
| `AES_PG_DSN` | PostgreSQL DSN | — (required для сервисов с БД) |
| `AES_KAFKA_BROKERS` | Kafka bootstrap (через запятую) | `localhost:9092` |
| `AES_SCHEMA_REGISTRY_URL` | Confluent Schema Registry | compose: `http://schema-registry:8081` |
| `AES_KAFKA_SCHEMA_REGISTRY_DISABLED` | Raw protobuf без SR (тесты) | выключено |
| `AES_REDIS_ADDR` | Redis для projection-кэша | `localhost:6379` |
| `AES_MINIO_ENDPOINT` | MinIO/S3 endpoint | — |
| `AES_MINIO_ACCESS_KEY` | MinIO access key | — |
| `AES_MINIO_SECRET_KEY` | MinIO secret key | — |
| `AES_LOG_LEVEL` | `debug` / `info` / `warn` / `error` | `info` |
| `AES_<SVC>_OTLP_ENDPOINT` | OpenTelemetry trace export | выключено |

## Gateway (`AES_GATEWAY_*`)

| Переменная | Назначение | Default |
| :--- | :--- | :--- |
| `AES_GATEWAY_HTTP_ADDR` | Health/metrics HTTP | `:8080` |
| `AES_GATEWAY_MCP_ADDR` | MCP JSON-RPC endpoint | `:8090` |
| `AES_GATEWAY_API_KEYS` | `key:role` пары (`agent`, `reviewer`, `admin`) | `aes-dev:agent` (dev fallback) |
| `AES_GATEWAY_JWT_SECRET` | HS256 secret для Bearer JWT | выключено |
| `AES_GATEWAY_REPOSITORY_ADDR` | gRPC repository | `localhost:9090` |
| `AES_GATEWAY_PROJECTION_ADDR` | gRPC projection | — |
| `AES_GATEWAY_REGISTRY_ADDR` | gRPC registry (федерация) | — |
| `AES_GATEWAY_KAFKA_BROKERS` | Override platform Kafka | из `AES_KAFKA_BROKERS` |
| `AES_GATEWAY_TLS_CERT` / `_TLS_KEY` / `_TLS_CA` | mTLS client credentials | выключено |

## Registry (`AES_REGISTRY_*`)

| Переменная | Назначение | Default |
| :--- | :--- | :--- |
| `AES_REGISTRY_HTTP_ADDR` | Health/metrics | `:8080` (host: `:8086`) |
| `AES_REGISTRY_REST_ADDR` | grpc-gateway REST | `:8081` (host: `:8186`) |
| `AES_REGISTRY_GRPC_ADDR` | gRPC | `:9090` (host: `:9096`) |
| `AES_REGISTRY_PG_DSN` | PostgreSQL | fallback `AES_PG_DSN` |
| `AES_REGISTRY_SYNC_INTERVAL` | Период background sync | `5m` |

## Validation (`AES_VALIDATION_*`)

| Переменная | Назначение | Default |
| :--- | :--- | :--- |
| `AES_VALIDATION_CANARY_MIN_USAGE` | Мин. вызовов для canary-решения | `50` |
| `AES_VALIDATION_CANARY_INTERVAL` | Интервал canary-метрик | `1m` |
| `AES_VALIDATION_SANDBOX_MODE` | `local` (compose) или `k8s` | `local` |
| `AES_VALIDATION_SANDBOX_NAMESPACE` | K8s namespace для sandbox Job | `default` |
| `AES_VALIDATION_SANDBOX_IMAGE` | Образ sandbox | см. Helm `sandbox.image` |

## TLS / Kafka security

| Переменная | Назначение |
| :--- | :--- |
| `AES_<SVC>_TLS_CERT` / `_TLS_KEY` / `_TLS_CA` | mTLS между gRPC-сервисами |
| `AES_KAFKA_TLS_CA` / `_CERT` / `_KEY` | Kafka TLS |
| `AES_KAFKA_SASL_MECHANISM` / `_USERNAME` / `_PASSWORD` | Kafka SASL/SCRAM |

## Compose `.env` example

Файл `deploy/compose/.env.example`:

```bash
AES_LOG_LEVEL=debug
AES_PG_DSN=postgres://aes:aes@postgres:5432/aes?sslmode=disable
AES_KAFKA_BROKERS=kafka:29092
AES_REDIS_ADDR=redis:6379
AES_GATEWAY_API_KEYS=aes-dev:agent
AES_GATEWAY_REPOSITORY_ADDR=repository:9090
AES_GATEWAY_PROJECTION_ADDR=projection:9090
AES_GATEWAY_REGISTRY_ADDR=registry:9090
```

## Helm values → env

Helm template `_helpers.tpl` мапит `values.config` и `values.secrets` в env vars контейнеров. Пример prod override:

```yaml
config:
  logLevel: warn
  kafkaBrokers: kafka.prod.svc:9092
secrets:
  existingSecret: aes-platform-secrets
  gatewayApiKeys: "prod-agent-key:agent,prod-admin:admin"
```

## Проверка конфигурации

```bash
# health всех сервисов
curl -sf http://localhost:8080/healthz   # gateway
curl -sf http://localhost:8086/healthz   # registry

# readiness (PG/Kafka/Redis)
curl -sf http://localhost:8080/readyz
```

## Ссылки

- [docker-compose.md](docker-compose.md) — локальные defaults
- [kubernetes-helm.md](kubernetes-helm.md) — Helm overlays
- [README.md](../../../README.md) — таблица конфигурации в корне репозитория
