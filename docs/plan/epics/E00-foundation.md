# E00 — Foundation & Repo Infrastructure

| Поле | Значение |
| :--- | :--- |
| **Phase** | 1 |
| **Зависимости** | — (root epic) |
| **ADR** | [ADR-001](../adr/ADR-001-go-stack.md), [ADR-003](../adr/ADR-003-monorepo.md), [ADR-006](../adr/ADR-006-tdd-methodology.md), [ADR-011](../adr/ADR-011-observability.md) |
| **Сервисы** | shared infra (all services depend on this) |
| **Оценка** | 3-4 недели |

## DoR Эпика

- [x] ADR-001, ADR-003, ADR-006, ADR-011 приняты
- [x] Структура монорепо определена (ADR-003)
- [x] CI pipeline design готов

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E00-AC-1 | `make proto` генерирует Go code из proto definitions | CI: proto-gen job |
| E00-AC-2 | `make test` запускает unit-тесты всех пакетов | CI: test job |
| E00-AC-3 | `docker compose --profile infra up` поднимает Kafka, PG, Redis, MinIO | integration: TestInfraStartup |
| E00-AC-4 | Shared libraries (config, logging, kafka, observability) имеют unit-тесты ≥ 80% | coverage report |
| E00-AC-5 | CI pipeline: lint + test + build на каждый PR | GitHub Actions green |

---

## F01 — Monorepo Scaffolding

**Описание:** Инициализация монорепозитория, go.mod, Makefile, directory structure.

### E00-F01-T01: Init go.mod and directory structure

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | ADR-003 accepted |
| **TDD** | `TestModulePath`, `TestDirectoryStructure` — verify expected dirs exist |
| **AC** | `go mod tidy` succeeds; all dirs from ADR-003 exist |
| **Зависимости** | — |

### E00-F01-T02: Makefile with core targets

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | Shell test: `make help` lists targets; `make lint` runs golangci-lint |
| **AC** | Targets: `proto`, `test`, `lint`, `build`, `docker-build`, `compose-up`, `compose-down` |
| **Зависимости** | T01 |

### E00-F01-T03: CI pipeline (GitHub Actions)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done |
| **TDD** | CI workflow YAML valid; test with act or push to branch |
| **AC** | Jobs: lint, test, proto-gen, coverage-report; path-based triggers |
| **Зависимости** | T02 |

---

## F02 — Proto Definitions & Code Generation

**Описание:** Buf setup, initial proto definitions for all services, code generation.

### E00-F02-T01: Buf configuration and lint rules

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `make proto-lint` passes on empty proto; `TestBufConfigValid` |
| **AC** | `buf.yaml`, `buf.gen.yaml` configured; breaking change detection enabled |
| **Зависимости** | F01-T01 |

### E00-F02-T02: Event proto schemas (Kafka)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; ADR-002 topic list |
| **TDD** | Contract test: `TestTraceEventSchema`, `TestArtifactCandidateSchema`, `TestArtifactPublishedSchema` — validate required fields |
| **AC** | Proto files: `api/events/v1/trace.proto`, `artifact.proto`, `validation.proto`; `make proto` generates Go |
| **Зависимости** | T01 |

### E00-F02-T03: Service proto stubs (skeleton)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done |
| **TDD** | Contract test per service: proto compiles, service definitions exist |
| **AC** | Proto files for ontology, repository, projection, gateway, interceptor, validation; generated Go stubs compile |
| **Зависимости** | T02 |

---

## F03 — Shared Libraries (pkg/)

**Описание:** Общие Go-библиотеки для всех сервисов.

### E00-F03-T01: pkg/config — configuration loader

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestLoadFromEnv`, `TestLoadFromFile`, `TestDefaults`, `TestRequiredMissing` |
| **AC** | 12-factor config: env vars with `AES_` prefix, file fallback, validation |
| **Зависимости** | F01-T01 |

### E00-F03-T02: pkg/logging — structured logging (slog)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestJSONFormat`, `TestLogLevel`, `TestTraceIDInjection` |
| **AC** | JSON output; level from env; trace_id field support |
| **Зависимости** | F01-T01 |

### E00-F03-T03: pkg/kafka — producer/consumer wrapper

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | T02 done; infra Kafka available |
| **TDD** | `TestProducerPublish`, `TestConsumerSubscribe`, `TestConsumerGroup`, `TestIdempotentProcessing` |
| **AC** | Wrapper over franz-go/confluent-kafka-go; protobuf serialization; consumer group support; DLQ routing |
| **Зависимости** | F02-T02, F04-T01 |

### E00-F03-T04: pkg/grpc — gRPC server/client middleware

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestHealthCheck`, `TestRecoveryMiddleware`, `TestLoggingMiddleware`, `TestMetricsMiddleware` |
| **AC** | Interceptors: logging, metrics, recovery, health service |
| **Зависимости** | F03-T02, F03-T05 |

### E00-F03-T05: pkg/observability — OTel + Prometheus

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-011 accepted |
| **TDD** | `TestTracerProvider`, `TestMetricsRegistry`, `TestSlogHandlerWithTraceID` |
| **AC** | Init/shutdown; OTel tracer; Prometheus registry; slog handler with trace_id |
| **Зависимости** | F03-T02 |

### E00-F03-T06: pkg/testutil — test helpers

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T03 done |
| **TDD** | Self-test: `TestPostgresContainer`, `TestKafkaContainer`, `TestRedisContainer`, `TestMinioContainer` |
| **AC** | testcontainers-go wrappers for PG, Kafka, Redis, MinIO; helper functions for test setup/teardown |
| **Зависимости** | F03-T03 |

---

## F04 — Local Dev Infrastructure (docker-compose)

**Описание:** docker-compose profiles для локальной разработки.

### E00-F04-T01: Infra profile (Kafka, PG, Redis, MinIO)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-005, ADR-007 accepted |
| **TDD** | Integration: `TestInfraStartup` — compose up, verify all services healthy |
| **AC** | `docker compose --profile infra up` starts Kafka (KRaft), PG 16 + pgvector, Redis 7, MinIO, Schema Registry; health checks pass |
| **Зависимости** | F01-T02 |

### E00-F04-T02: DB migrations tooling

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestMigrationUp`, `TestMigrationDown`, `TestMigrationIdempotent` |
| **AC** | golang-migrate setup; initial migration (empty schema); `make migrate-up` works |
| **Зависимости** | F04-T01 |

### E00-F04-T03: Dev profile (infra + placeholder services)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestDevProfileStartup` — all services respond to /healthz |
| **AC** | `docker compose --profile dev up` starts infra + 6 aes-service stubs (return 200 on /healthz) |
| **Зависимости** | F04-T01 |

---

## F05 — Service Skeleton

**Описание:** Entrypoints для каждого сервиса (main.go, health, graceful shutdown).

### E00-F05-T01: Service main.go template

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F03 done |
| **TDD** | `TestServiceStartup`, `TestGracefulShutdown`, `TestHealthEndpoint`, `TestReadyEndpoint` |
| **AC** | Each `cmd/{service}/main.go` starts, serves /healthz + /readyz + /metrics, graceful shutdown on SIGTERM |
| **Зависимости** | F03-T01..T05 |
