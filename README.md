# Adaptive Execution Space (AES) Platform

Самоэволюционирующая среда исполнения для LLM-агентов.

## Документация

| Документ | Описание |
| :--- | :--- |
| [TRS-AES-v2.md](docs/trs/TRS-AES-v2.md) | Техническое задание v2.0 (Go, Kafka, TDD, deployment) |
| [PLAN.md](docs/plan/PLAN.md) | Сводный план исполнения: roadmap, milestones, зависимости |
| [DOR-DOD.md](docs/plan/DOR-DOD.md) | Definition of Ready / Done / Acceptance Criteria |
| [traceability.md](docs/plan/traceability.md) | Матрица трассируемости: требование → ADR → эпик → тест |

## Architecture Decision Records (ADR)

| ADR | Решение |
| :--- | :--- |
| [ADR-000](docs/adr/ADR-000-template.md) | Шаблон ADR |
| [ADR-001](docs/adr/ADR-001-go-stack.md) | Единый стек Go |
| [ADR-002](docs/adr/ADR-002-kafka-event-bus.md) | Kafka как шина событий |
| [ADR-003](docs/adr/ADR-003-monorepo.md) | Монорепозиторий |
| [ADR-004](docs/adr/ADR-004-contract-first-api.md) | Contract-first API (protobuf) |
| [ADR-005](docs/adr/ADR-005-storage-strategy.md) | PostgreSQL + pgvector + MinIO |
| [ADR-006](docs/adr/ADR-006-tdd-methodology.md) | TDD методология |
| [ADR-007](docs/adr/ADR-007-deployment-strategy.md) | Docker / compose / Helm |
| [ADR-008](docs/adr/ADR-008-artifact-lifecycle.md) | Статусная модель артефактов |
| [ADR-009](docs/adr/ADR-009-validation-orchestration.md) | Оркестрация Validation Pipeline |
| [ADR-010](docs/adr/ADR-010-security.md) | Безопасность (mTLS, RBAC, sandbox) |
| [ADR-011](docs/adr/ADR-011-observability.md) | Observability (OTel, Prometheus) |
| [ADR-012](docs/adr/ADR-012-projection-caching.md) | Кэширование Projection (Redis) |
| [ADR-013](docs/adr/ADR-013-deferred-decisions.md) | Отложенные решения Phase 1 (SSE, subcharts, ESO, kind-тесты) |

## Эпики

| Эпик | Название | Phase | Файл |
| :--- | :--- | :--- | :--- |
| E00 | Foundation & Repo Infrastructure | 1 | [E00-foundation.md](docs/plan/epics/E00-foundation.md) |
| E01 | Ontology & Schema Registry | 1 | [E01-ontology.md](docs/plan/epics/E01-ontology.md) |
| E02 | Execution Repository | 1 | [E02-repository.md](docs/plan/epics/E02-repository.md) |
| E03 | MCP Gateway | 1 | [E03-gateway.md](docs/plan/epics/E03-gateway.md) |
| E04 | Projection Operator | 1, 4 | [E04-projection.md](docs/plan/epics/E04-projection.md) |
| E05 | Log Interceptor & Evolution Engine | 2 | [E05-interceptor.md](docs/plan/epics/E05-interceptor.md) |
| E06 | Validation Pipeline | 3 | [E06-validation.md](docs/plan/epics/E06-validation.md) |
| E07 | Deployment & Distribution | 1, 4 | [E07-deployment.md](docs/plan/epics/E07-deployment.md) |
| E08 | Hardening & Production Readiness | 4 | [E08-hardening.md](docs/plan/epics/E08-hardening.md) |

## Quick Start

```bash
# Demo stack (9 контейнеров: Kafka, PG+pgvector, Redis, MinIO + 6 сервисов)
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh          # health + readiness + MCP flow

# Наблюдаемость (Prometheus :9099, Grafana :3000 с 5 дашбордами)
docker compose -f deploy/compose/docker-compose.yaml --profile observability up -d

# 10K артефактов для нагрузочных тестов
./scripts/seed-artifacts.sh 10000
AES_LOAD_PROJECTION_ADDR=localhost:9093 go test ./tests/load/ -run TestProjectionLatencyP99 -v
AES_LOAD_KAFKA_BROKERS=localhost:9092  go test ./tests/load/ -run TestInterceptorThroughput -v

# Полный приёмочный прогон (unit + contract + integration + e2e + lint + helm)
./scripts/acceptance-test.sh

# Kubernetes (staging)
helm install aes ./deploy/helm/aes-platform -f deploy/helm/aes-platform/values-staging.yaml
```

## Конфигурация

Все сервисы конфигурируются через env-переменные `AES_<SERVICE>_<KEY>`
с платформенными fallback `AES_<KEY>` (см. [.env.example](deploy/compose/.env.example)):

| Переменная | Назначение | Default |
| :--- | :--- | :--- |
| `AES_PG_DSN` | PostgreSQL DSN (все сервисы с БД) | — |
| `AES_KAFKA_BROKERS` | Kafka bootstrap (через запятую) | `localhost:9092` |
| `AES_REDIS_ADDR` | Redis для projection-кэша | `localhost:6379` |
| `AES_MINIO_ENDPOINT/_ACCESS_KEY/_SECRET_KEY` | MinIO для Reflex-кода | — |
| `AES_GATEWAY_API_KEYS` | `key:role` пары через запятую | dev-ключ `aes-dev:agent` |
| `AES_GATEWAY_REPOSITORY_ADDR` | gRPC репозитория | `localhost:9090` |
| `AES_GATEWAY_PROJECTION_ADDR` | gRPC проекции (опционально) | — |
| `AES_<SVC>_TLS_CERT/_TLS_KEY/_TLS_CA` | mTLS между сервисами (ADR-010) | выключено |
| `AES_<SVC>_OTLP_ENDPOINT` | Экспорт трейсов OpenTelemetry | выключено |
| `AES_LOG_LEVEL` | `debug`/`info`/`warn`/`error` | `info` |

Операционные процедуры (deploy, rollback, scaling, Kafka lag): [docs/runbook.md](docs/runbook.md).

## Architecture Overview

```
Agent ──MCP──▶ Gateway ──gRPC──▶ Projection ──▶ Repository (PG + pgvector)
                  │                    ▲              ▲
                  │ Kafka              │ Redis        │ Kafka
                  ▼                    │              │
             Interceptor ──Kafka──▶ Validation ──Kafka──┘
```

## Status

**Current phase:** E00–E08 реализованы; аудит-ревью против TRS закрыто.

- Все 6 сервисов + мигратор собираются в distroless-образы (~34MB) и проходят smoke в compose.
- Полный эволюционный цикл проверен e2e: трейсы → майнинг → кандидат → canary → EXPERIMENTAL → проекция; Edit-вердикт возвращает артефакт на повторную валидацию.
- Покрытие тестами: суммарно ≈82% statements по `internal/` + `pkg/`; гейт ≥80% (`make coverage-gate`) блокирует merge в CI.
- Приёмочные тесты в CI: AC-4 token-cost reduction (факт ≈80% при доменной проекции), дашборды, compose-startup ≤5 мин (job `compose-demo`); load-тесты — nightly job.
- NFR по latency/throughput проверяются load-тестами (`tests/load`): projection p99 SLO 50ms, interceptor 1000 ev/s; availability 99.9% обеспечена конфигурацией rollingUpdate, авто-тест отложен ([ADR-013](docs/adr/ADR-013-deferred-decisions.md)).
- Helm-чарт (dev/staging/prod overlays), Grafana-дашборды, alert-правила, runbook, приёмочный скрипт.
- Осознанные упрощения Phase 1 (SSE, Helm subcharts, ESO, kind-тесты AC-D2/D4) зафиксированы в [ADR-013](docs/adr/ADR-013-deferred-decisions.md).
