# Configuration Reference

All AES services use 12-factor configuration: environment variables `AES_<SERVICE>_<KEY>` with fallback to platform-wide `AES_<KEY>`. An optional YAML file `/etc/aes/config.yaml` inside the container is also supported.

## Naming convention

| Scope | Prefix | Example |
| :--- | :--- | :--- |
| Platform | `AES_` | `AES_PG_DSN`, `AES_KAFKA_BROKERS` |
| Service | `AES_<SVC>_` | `AES_GATEWAY_API_KEYS`, `AES_REGISTRY_SYNC_INTERVAL` |

## Platform variables

| Variable | Purpose | Default |
| :--- | :--- | :--- |
| `AES_PG_DSN` | PostgreSQL DSN | — (required for DB services) |
| `AES_KAFKA_BROKERS` | Kafka bootstrap (comma-separated) | `localhost:9092` |
| `AES_SCHEMA_REGISTRY_URL` | Confluent Schema Registry | compose: `http://schema-registry:8081` |
| `AES_KAFKA_SCHEMA_REGISTRY_DISABLED` | Raw protobuf without SR (tests) | disabled |
| `AES_REDIS_ADDR` | Redis for projection cache | `localhost:6379` |
| `AES_MINIO_ENDPOINT` | MinIO/S3 endpoint | — |
| `AES_MINIO_ACCESS_KEY` | MinIO access key | — |
| `AES_MINIO_SECRET_KEY` | MinIO secret key | — |
| `AES_LOG_LEVEL` | `debug` / `info` / `warn` / `error` | `info` |
| `AES_<SVC>_OTLP_ENDPOINT` | OpenTelemetry trace export | disabled |

## Gateway (`AES_GATEWAY_*`)

| Variable | Purpose | Default |
| :--- | :--- | :--- |
| `AES_GATEWAY_HTTP_ADDR` | Health/metrics HTTP | `:8080` |
| `AES_GATEWAY_MCP_ADDR` | MCP JSON-RPC endpoint | `:8090` |
| `AES_GATEWAY_API_KEYS` | `key:role` pairs (`agent`, `reviewer`, `admin`) | `aes-dev:agent` (dev fallback) |
| `AES_GATEWAY_JWT_SECRET` | HS256 secret for Bearer JWT | disabled |
| `AES_GATEWAY_REPOSITORY_ADDR` | repository gRPC | `localhost:9090` |
| `AES_GATEWAY_PROJECTION_ADDR` | projection gRPC | — |
| `AES_GATEWAY_REGISTRY_ADDR` | registry gRPC (federation) | — |
| `AES_GATEWAY_KAFKA_BROKERS` | Override platform Kafka | from `AES_KAFKA_BROKERS` |
| `AES_GATEWAY_TLS_CERT` / `_TLS_KEY` / `_TLS_CA` | mTLS client credentials | disabled |

## Registry (`AES_REGISTRY_*`)

| Variable | Purpose | Default |
| :--- | :--- | :--- |
| `AES_REGISTRY_HTTP_ADDR` | Health/metrics | `:8080` (host: `:8086`) |
| `AES_REGISTRY_REST_ADDR` | grpc-gateway REST | `:8081` (host: `:8186`) |
| `AES_REGISTRY_GRPC_ADDR` | gRPC | `:9090` (host: `:9096`) |
| `AES_REGISTRY_PG_DSN` | PostgreSQL | fallback `AES_PG_DSN` |
| `AES_REGISTRY_SYNC_INTERVAL` | Background sync period | `5m` |

## Validation (`AES_VALIDATION_*`)

| Variable | Purpose | Default |
| :--- | :--- | :--- |
| `AES_VALIDATION_CANARY_MIN_USAGE` | Min calls for canary decision | `50` |
| `AES_VALIDATION_CANARY_INTERVAL` | Canary metrics interval | `1m` |
| `AES_VALIDATION_SANDBOX_MODE` | `local` (compose) or `k8s` | `local` |
| `AES_VALIDATION_SANDBOX_NAMESPACE` | K8s namespace for sandbox Job | `default` |
| `AES_VALIDATION_SANDBOX_IMAGE` | Sandbox image | see Helm `sandbox.image` |

## TLS / Kafka security

| Variable | Purpose |
| :--- | :--- |
| `AES_<SVC>_TLS_CERT` / `_TLS_KEY` / `_TLS_CA` | mTLS between gRPC services |
| `AES_KAFKA_TLS_CA` / `_CERT` / `_KEY` | Kafka TLS |
| `AES_KAFKA_SASL_MECHANISM` / `_USERNAME` / `_PASSWORD` | Kafka SASL/SCRAM |

## Compose `.env` example

File `deploy/compose/.env.example`:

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

The Helm template `_helpers.tpl` maps `values.config` and `values.secrets` to container env vars. Example prod override:

```yaml
config:
  logLevel: warn
  kafkaBrokers: kafka.prod.svc:9092
secrets:
  existingSecret: aes-platform-secrets
  gatewayApiKeys: "prod-agent-key:agent,prod-admin:admin"
```

## Verify configuration

```bash
# service health
curl -sf http://localhost:8080/healthz   # gateway
curl -sf http://localhost:8086/healthz   # registry

# readiness (PG/Kafka/Redis)
curl -sf http://localhost:8080/readyz
```

## References

- [docker-compose.md](docker-compose.md) — local defaults
- [kubernetes-helm.md](kubernetes-helm.md) — Helm overlays
- [README.md](../../../README.md) — configuration table in repo root
