# ТЕХНИЧЕСКОЕ ЗАДАНИЕ v2.0
## на разработку платформы «Adaptive Execution Space» (AES)

> **SUPERSEDED / HISTORICAL.** Evolution, Kafka write-bus, and MCP SessionEngine requirements in this document are no longer product scope. Normative requirements for the catalog pivot live in OpenSpec: [`openspec/changes/slim-catalog-pivot/`](../../openspec/changes/slim-catalog-pivot/) (then archived `openspec/specs/`). Do not rewrite this TRS in place to match the catalog.

| Поле | Значение |
| :--- | :--- |
| **Версия документа** | 2.0 |
| **Статус** | Superseded (historical) |
| **Дата** | 2026-07-02 |
| **Связанные ADR** | [ADR-001](../adr/ADR-001-go-stack.md) … [ADR-012](../adr/ADR-012-projection-caching.md) |
| **План исполнения** | [PLAN.md](../plan/PLAN.md) |

---

## 1. Общие сведения

### 1.1. Наименование системы
**Adaptive Execution Space Platform (AES-P)**

### 1.2. Назначение
Создание самоэволюционирующей среды исполнения для LLM-агентов, обеспечивающей:
- динамическое управление процедурными знаниями;
- автоматическое извлечение навыков из логов;
- адаптивную проекцию инструментов в контекст агента.

### 1.3. Ключевая цель
Минимизация стоимости и задержки выполнения задач агентом при сохранении или повышении качества решений за счёт выноса мета-когнитивных функций во внешний детерминированный слой.

### 1.4. Область применения
Платформа предназначена для команд, разрабатывающих и эксплуатирующих LLM-агентов в production-средах, где требуется:
- снижение token-cost за счёт компиляции повторяющихся паттернов в Reflex;
- контролируемая эволюция инструментария агента;
- аудируемость и валидация артефактов перед публикацией.

---

## 2. Архитектурные принципы

| Принцип | Описание |
| :--- | :--- |
| **Микросервисная архитектура** | Каждый функциональный блок (Репозиторий, Интерсептор, Проекция, Валидация) — независимый сервис с собственным Docker-образом и Helm subchart. |
| **Event-Driven** | Взаимодействие между сервисами через асинхронную шину событий **Apache Kafka** (см. [ADR-002](../adr/ADR-002-kafka-event-bus.md)). |
| **Protocol-Agnostic** | Внешний интерфейс для агентов — MCP (Model Context Protocol); внутренняя логика не зависит от протокола. |
| **Separation of Concerns** | Агент выполняет задачи; Интерсептор обучает систему. Прямая запись агента в Репозиторий **запрещена**. |
| **Safety by Design** | Многоуровневая валидация артефактов перед публикацией. |
| **Contract-First** | Protobuf — источник истины для внутренних API; OpenAPI/MCP — для внешних (см. [ADR-004](../adr/ADR-004-contract-first-api.md)). |
| **Test-Driven Development** | Все функциональные изменения реализуются по циклу red-green-refactor (см. [ADR-006](../adr/ADR-006-tdd-methodology.md)). |

### 2.1. Архитектурная диаграмма

```mermaid
flowchart TB
    Agent[LLM Agent] -->|MCP| Gateway[MCP Gateway]
    Gateway -->|tools/list| Projection[Projection Operator]
    Gateway -->|tools/call| Runtime[Execution Runtime]
    Gateway -->|agent.trace.completed| Kafka[(Kafka)]
    Projection --> Repository[Execution Repository]
    Projection --> Ontology[Ontology Registry]
    Projection --> Redis[(Redis Cache)]
    Kafka --> Interceptor[Log Interceptor]
    Interceptor --> Repository
    Interceptor -->|artifact.candidate.created| Kafka
    Kafka --> Validation[Validation Pipeline]
    Validation --> Repository
    Validation -->|artifact.published| Kafka
    Repository --> PG[(PostgreSQL + pgvector)]
    Repository --> S3[(MinIO/S3)]
    Ontology --> PG
```

---

## 3. Технологический стек

| Слой | Технология | ADR |
| :--- | :--- | :--- |
| Язык всех сервисов | **Go 1.22+** | [ADR-001](../adr/ADR-001-go-stack.md) |
| Внутренний API | gRPC + protobuf | [ADR-004](../adr/ADR-004-contract-first-api.md) |
| Внешний API | MCP (Streamable HTTP), REST | [ADR-004](../adr/ADR-004-contract-first-api.md) |
| Шина событий | Apache Kafka | [ADR-002](../adr/ADR-002-kafka-event-bus.md) |
| Реляционное хранилище | PostgreSQL 16 + pgvector | [ADR-005](../adr/ADR-005-storage-strategy.md) |
| Object Storage | MinIO / S3 | [ADR-005](../adr/ADR-005-storage-strategy.md) |
| Кэш | Redis 7 | [ADR-012](../adr/ADR-012-projection-caching.md) |
| Observability | OpenTelemetry, Prometheus, structured logs | [ADR-011](../adr/ADR-011-observability.md) |
| Развертывание | Docker, docker-compose, Helm | [ADR-007](../adr/ADR-007-deployment-strategy.md) |
| Тестирование | testify, testcontainers-go, k6 | [ADR-006](../adr/ADR-006-tdd-methodology.md) |

> **Примечание:** Идея all-in-one бинарника отложена (deferred). Каждый сервис — отдельный Docker-образ.

---

## 4. Состав и функциональные требования к микросервисам

### 4.1. Сервис «Ontology & Schema Registry» (`aes-ontology`)

**Назначение:** Хранение и управление схемой типов исполняемых сущностей.

**Функции:**
- CRUD для типов сущностей: `DSLTool`, `Skill`, `Routine`, `Reflex`.
- Управление отношениями: `requires`, `composed_of`, `evolves_to`.
- Версионирование схемы онтологии (semver).
- Валидация метаданных артефактов при записи в другие сервисы.

**API:**
| Протокол | Эндпоинты |
| :--- | :--- |
| gRPC | `OntologyService.CreateEntityType`, `GetEntityType`, `ListEntityTypes`, `CreateRelation`, `ValidateMetadata`, `GetSchemaVersion` |
| REST (admin) | `GET/POST /v1/entity-types`, `GET/POST /v1/relations`, `GET /v1/schema/version` |

**Хранилище:** PostgreSQL + JSONB.

**Эпик:** [E01](../plan/epics/E01-ontology.md)

---

### 4.2. Сервис «Execution Repository» (`aes-repository`)

**Назначение:** Персистентное хранение всех исполняемых артефактов.

**Функции:**

| Категория | Описание |
| :--- | :--- |
| **Хранение** | Метаданные и структура скиллов/рутин → PostgreSQL; семантические эмбеддинги → pgvector; исходный код рефлексов → MinIO/S3. |
| **Версионирование** | Автоматическое создание версий при изменении; SHA-256 хеши контента. |
| **Provenance** | Цепочка происхождения: `source_session_id`, `parent_artifact_id`, `promotion_history`. |
| **Lifecycle Management** | Политики устаревания (TTL, LRU) для статусов `DRAFT` и `EXPERIMENTAL`. |

**API:**
| Протокол | Эндпоинты |
| :--- | :--- |
| gRPC (read) | `RepositoryService.GetArtifact`, `ListArtifacts`, `SearchByEmbedding`, `GetVersionHistory` |
| REST (read) | `GET /v1/artifacts/{id}`, `GET /v1/artifacts?status=&type=&ontology_ref=` |
| Kafka (write) | Consumer: `artifact.candidate.created`, `artifact.validated`, `artifact.published` → upsert |

**Эпик:** [E02](../plan/epics/E02-repository.md)

---

### 4.3. Сервис «Log Interceptor & Evolution Engine» (`aes-interceptor`)

**Назначение:** Асинхронная обработка логов агентов и генерация кандидатов в артефакты.

**Входные данные:** Поток событий `agent.trace.completed` из Kafka.

**Функции:**
- **Pattern Mining:** Детерминированный анализ последовательности вызовов инструментов; выявление повторяющихся n-грамм.
- **Parameter Extraction:** Статистический анализ аргументов для выявления переменных vs констант.
- **Artifact Synthesis:** Генерация черновика Skill/Routine в формате Онтологии.
- **Risk Scoring:** Оценка риска (Read-only/Mutating, Complexity, Cost) для маршрутизации на валидацию.
- **Deduplication Check:** Семантический поиск по Repository; при схожести > порога → обновление существующего артефакта.
- **Publishing:** Событие `artifact.candidate.created` с указанием целевого уровня валидации.

**Реализация stream-processing:** Kafka consumer groups (Go), без Flink/Kafka Streams.

**Эпик:** [E05](../plan/epics/E05-interceptor.md)

---

### 4.4. Сервис «Validation Pipeline» (`aes-validation`)

**Назначение:** Гибридная проверка кандидатов перед публикацией.

**Режимы работы (определяются Risk Score):**

| Режим | Условие | Действие |
| :--- | :--- | :--- |
| **Canary Validator** | risk = low | Мгновенная публикация со статусом `EXPERIMENTAL`; мониторинг метрик; авто-откат при error_rate > X% или latency > Y ms. |
| **Sandbox Executor** | risk = medium | Генерация тестовых кейсов из исходной траектории; запуск в изолированном контейнере с моками; проверка идемпотентности и отсутствия side-effects; при успехе → `VERIFIED`. |
| **Human Review Queue** | risk = high | Карточка ревью (граф вызовов, diff параметров); интеграция Slack/Jira/Custom UI; вердикт: Approve → `APPROVED`, Reject → `REJECTED`, Edit → повторная валидация. |

**Оркестрация:** Собственный worker на Kafka + Kubernetes Jobs для sandbox (см. [ADR-009](../adr/ADR-009-validation-orchestration.md)).

**Эпик:** [E06](../plan/epics/E06-validation.md)

---

### 4.5. Сервис «Projection Operator» (`aes-projection`)

**Назначение:** Формирование контекстно-релевантного набора инструментов для агента.

**Входные данные:** Запрос агента (MCP `tools/list` или gRPC), Context, History.

**Функции:**
1. **Multi-Stage Retrieval:**
   - Онтологическая фильтрация (SQL pushdown).
   - Семантическое ранжирование (pgvector).
   - Бизнес-правила (приоритет `APPROVED` > `VERIFIED` > `EXPERIMENTAL`).
2. **Context Budgeting:** Динамическое ограничение количества инструментов по размеру контекста модели.
3. **Caching:** Redis-кэш результатов; инвалидация по `artifact.published`.
4. **Feedback Collection:** Факт выбора инструмента видит Gateway (`tools/call`); он передаёт его в Projection через gRPC `RecordFeedback`, а Projection публикует событие `projection.feedback` в Kafka → Interceptor.

**NFR:** p99 latency < 50 ms при 10 000 артефактов.

**Эпик:** [E04](../plan/epics/E04-projection.md)

---

### 4.6. Сервис «MCP Gateway / Adapter» (`aes-gateway`)

**Назначение:** Единая точка входа для агентов.

**Функции:**
- Реализация спецификации Model Context Protocol.
- Маршрутизация `tools/list` → Projection Operator.
- Маршрутизация `tools/call` → Execution Runtime (Skill/Routine interpreter; Reflex eval — [ADR-013](../adr/ADR-013-implementation-closure.md) §7, Wave 1).
- Аутентификация и авторизация агентов (JWT/API-key).
- Стриминг логов исполнения → Kafka (`agent.trace.completed`).

**API:**
| MCP Method | Маршрут |
| :--- | :--- |
| `tools/list` | → aes-projection (gRPC) |
| `tools/call` | → Execution Runtime / backend proxy |
| `resources/list`, `resources/read` | → aes-repository (read-only) |

**Эпик:** [E03](../plan/epics/E03-gateway.md)

---

## 5. Требования к данным и моделям

### 5.1. Модель артефакта (Artifact)

```json
{
  "id": "uuid",
  "type": "skill | routine | reflex",
  "status": "draft | experimental | verified | approved | deprecated | rejected",
  "risk_level": "low | medium | high",
  "version": "semver",
  "content_hash": "sha256",
  "ontology_refs": ["domain.finance", "action.read"],
  "parameters_schema": {},
  "provenance": {
    "source_sessions": ["sess_123", "sess_456"],
    "parent_artifacts": ["tool_http_get"],
    "created_by": "interceptor_v1.2",
    "promotion_history": [
      { "from": "draft", "to": "experimental", "at": "ISO8601" }
    ]
  },
  "metrics": {
    "usage_count": 0,
    "success_rate": 0.0,
    "avg_latency_ms": 0
  }
}
```

Статусная модель и правила переходов — см. [ADR-008](../adr/ADR-008-artifact-lifecycle.md).

### 5.2. Модель событий агента (Agent Event, ADR-018)

Primary topic: `agent.events` (key=`session_id`). Kinds: `task.started`, `context.set`, `context.revised`, `tools.offered`, `tool.selected`, `tool.invoked`, `task.completed`.

`tool.invoked` dual-publishes to deprecated `agent.trace.completed` (`TraceEvent`) for one release.

Legacy trace shape (subset of `tool.invoked`):

```json
{
  "event_id": "uuid",
  "session_id": "string",
  "timestamp": "ISO8601",
  "tool_name": "string",
  "input_params": {},
  "output_result": {},
  "error_code": "string | null",
  "latency_ms": 123,
  "agent_context_snapshot": {},
  "agent_id": "string",
  "correlation_id": "string"
}
```

### 5.3. Kafka Topics и схемы событий

| Topic | Key | Producer | Consumer(s) | Schema |
| :--- | :--- | :--- | :--- | :--- |
| `agent.events` | `session_id` | aes-gateway | aes-telemetry, aes-repository | `AgentEvent` (protobuf) |
| `agent.trace.completed` | `session_id` | aes-gateway (dual-publish) | aes-interceptor (legacy) | `TraceEvent` (protobuf) |
| `artifact.candidate.created` | `artifact_id` | aes-gateway (session evolution), aes-interceptor (legacy) | aes-validation, aes-repository | `ArtifactCandidate` |
| `artifact.validated` | `artifact_id` | aes-validation | aes-repository | `ValidationResult` |
| `artifact.published` | `artifact_id` | aes-validation | aes-projection, aes-repository | `ArtifactPublished` |
| `artifact.deprecated` | `artifact_id` | aes-repository | aes-projection | `ArtifactDeprecated` |
| `projection.feedback` | `session_id` | aes-projection (по gRPC-запросу aes-gateway) | aes-interceptor | `ProjectionFeedback` |

**Требования к событиям:**
- Все payload — protobuf, зарегистрированы в Schema Registry (Confluent или встроенный).
- Версионирование схем: backward-compatible changes only; breaking changes → новый topic или version suffix.
- Idempotency: consumer обязан обрабатывать дубликаты по `event_id`.
- Retention: `agent.trace.completed` — 30 дней; остальные — бессрочно (compacted).

---

## 6. Методология разработки (TDD)

Подробности — [ADR-006](../adr/ADR-006-tdd-methodology.md). Кратко:

### 6.1. Цикл разработки
1. **Red:** Написать failing test (unit / integration / contract).
2. **Green:** Минимальная реализация для прохождения теста.
3. **Refactor:** Улучшение кода без изменения поведения; тесты остаются зелёными.

### 6.2. Пирамида тестов

| Уровень | Инструмент | Покрытие | Когда писать |
| :--- | :--- | :--- | :--- |
| Unit | testify, mock | ≥ 80% business logic | Первым (TDD) |
| Integration | testcontainers-go (PG, Kafka, Redis, MinIO) | Критические пути | После unit green |
| Contract | protobuf validation, Pact (опционально) | Все gRPC/REST контракты | До реализации сервиса |
| E2E | docker-compose + test client | Сценарии из §12 | После интеграции сервисов |
| Load | k6 | NFR из §7 | Phase 4 (E08) |

### 6.3. Правила merge
- PR без тестов — **отклоняется**.
- Покрытие business logic < 80% — **блокирует merge** (CI gate).
- Контракт-тесты должны быть зелёными до merge proto-изменений.
- Каждый таск в плане содержит явный TDD-шаг (см. [DOR-DOD.md](../plan/DOR-DOD.md)).

---

## 7. Нефункциональные требования

| Параметр | Требование | Измерение | Эпик |
| :--- | :--- | :--- | :--- |
| **Latency (Projection)** | < 50 ms (p99) | k6 load test | E04, E08 |
| **Throughput (Interceptor)** | > 1000 events/sec | k6 + Kafka benchmark | E05, E08 |
| **Availability** | 99.9% (Projection, Gateway) | Uptime monitoring | E08 |
| **Data Retention** | Raw logs: 30 дней; Artifacts: бессрочно | Kafka retention policy | E02, E05 |
| **Security** | mTLS между сервисами; RBAC для Human Review | Security audit | E06, E08 |
| **Scalability** | Горизонтальное масштабирование всех сервисов | K8s HPA | E07 |
| **Test Coverage** | ≥ 80% business logic per service | CI coverage gate | E00 |
| **Deploy Time** | docker-compose up ≤ 5 min (dev profile) | Smoke test | E07 |
| **Observability** | 100% сервисов экспортируют метрики и traces | Prometheus scrape | E00, E08 |

---

## 8. Развертывание и дистрибуция

Подробности — [ADR-007](../adr/ADR-007-deployment-strategy.md).

### 8.1. Docker (per-service)

- Multi-stage build: `golang:1.22-alpine` (build) → `distroless/static` (runtime).
- Образ на каждый сервис: `aes-ontology`, `aes-repository`, `aes-gateway`, `aes-projection`, `aes-interceptor`, `aes-validation`.
- Health: `GET /healthz` (liveness), `GET /readyz` (readiness — проверка зависимостей).
- Non-root user, read-only filesystem.

### 8.2. docker-compose

| Профиль | Состав | Назначение |
| :--- | :--- | :--- |
| `infra` | Kafka, PostgreSQL+pgvector, MinIO, Redis, Schema Registry | Локальная разработка |
| `dev` | infra + все aes-сервисы (hot-reload через volumes) | Разработка |
| `demo` | infra + все aes-сервисы (production-like config) | Демо / E2E тесты |

Команда: `docker compose --profile demo up -d`

### 8.3. Helm Chart

- Umbrella chart `aes-platform` с subcharts для каждого серvice + infra dependencies.
- Values-матрица: `values-dev.yaml`, `values-staging.yaml`, `values-prod.yaml`.
- HPA для Gateway, Projection, Interceptor.
- Secrets через External Secrets Operator или K8s Secrets.
- `helm lint` + `helm template` — обязательные CI-проверки.

### 8.4. Конфигурация (12-factor)

- Все параметры через env vars с префиксом `AES_<SERVICE>_`.
- Поддержка config file (`/etc/aes/config.yaml`) как fallback.
- Миграции БД — init container или отдельный Job (`aes-migrate`).

---

## 9. Observability

Подробности — [ADR-011](../adr/ADR-011-observability.md).

| Аспект | Реализация |
| :--- | :--- |
| **Traces** | OpenTelemetry SDK → OTLP exporter; correlation-id = `session_id`. |
| **Metrics** | Prometheus `/metrics`: request latency histogram, error rate, kafka lag, cache hit ratio. |
| **Logs** | Structured JSON (slog); level через env; trace_id в каждой записи. |
| **Dashboards** | Grafana: AES Overview, Projection Performance, Interceptor Throughput, Validation Queue. |
| **Alerting** | Projection p99 > 50ms; Interceptor lag > 1000; Validation queue depth > 100. |

---

## 10. Безопасность

Подробности — [ADR-010](../adr/ADR-010-security.md).

- **mTLS** между всеми внутренними gRPC-сервисами (cert-manager в K8s).
- **AuthN/AuthZ** на Gateway: JWT или API-key; RBAC roles: `agent`, `reviewer`, `admin`.
  Reviewer/admin — JWT/API-key today; full OIDC on admin REST/BFF — [ADR-013](../adr/ADR-013-implementation-closure.md) §10, Wave 4.
- **Audit trail:** переходы статусов записываются в `promotion_history`; unified `audit_log` на все transitions — [ADR-013](../adr/ADR-013-implementation-closure.md) §11, Wave 3.
- **Sandbox isolation:** NetworkPolicy deny-all; ephemeral containers; no host mounts.
- **PII scrubbing:** Gateway фильтрует PII из trace events перед публикацией в Kafka.
- **Secrets:** Vault / K8s Secrets; никогда в env plaintext в prod.

---

## 11. Error Handling и Idempotency

- Все Kafka consumers: at-least-once delivery; idempotent processing по `event_id` (dedup table в PG).
- gRPC: стандартные status codes; retry с exponential backoff для transient errors.
- Circuit breaker (gobreaker) на вызовах между сервисами.
- Dead Letter Queue (DLQ) topic для необработанных событий: `*.dlq`.
- Graceful shutdown: drain in-flight requests, commit Kafka offsets.

---

## 12. Этапы реализации (Roadmap)

| Phase | Срок | Эпики | Результат |
| :--- | :--- | :--- | :--- |
| **Phase 1: Foundation** | Мес. 1–2 | E00, E01, E02, E03, E04 (partial) | Статический каталог инструментов через MCP |
| **Phase 2: Interception** | Мес. 3–4 | E05 | Генерация кандидатов в Skills (без публикации) |
| **Phase 3: Validation** | Мес. 5–6 | E06 | Полный цикл эволюции в тестовом режиме |
| **Phase 4: Hardening** | Мес. 7–8 | E07, E08 | Production-ready платформа |

Детальный план — [PLAN.md](../plan/PLAN.md).

---

## 13. Риски и стратегии митигации

| Риск | Вероятность | Влияние | Стратегия |
| :--- | :--- | :--- | :--- |
| Низкое качество сгенерированных скиллов | Высокая | Среднее | Консервативные пороги Risk Score; Human Review на старте; A/B Canary. |
| Overhead Projection > экономия | Средняя | Высокое | Бенчмаркинг Phase 1; агрессивное кэширование; fallback на статический список. |
| Утечка данных через Sandbox | Низкая | Критическое | Сетевая изоляция; ephemeral containers; PII scrubbing. |
| Холодный старт | Низкая | Среднее | Предзагрузка DSL Tools; импорт скиллов из внешних источников. |
| Kafka operational complexity | Средняя | Среднее | docker-compose dev profile; Strimzi operator в K8s; мониторинг lag. |

---

## 14. Критерии приемки

### 14.1. Функциональные

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| AC-1 | Агент выполняет задачу, используя только инструменты Projection Operator | E2E test: agent task → tools/list → tools/call → success |
| AC-2 | После N успешных **task** Gateway синтезирует Skill; LLM-агент проходит полную лестницу | E2E: `TestFullEvolutionE2E` (Ollama); regression: `TestFullEvolutionE2E_Synthetic` |
| AC-3 | Кандидат проходит валидацию и становится доступен агенту без перезагрузки | E2E: `TestFullEvolutionE2E` (skill/routine/reflex lifecycle) |
| AC-4 | Token-cost повторяющейся задачи снижается ≥ 20% после компиляции в Reflex | Benchmark: before/after token count comparison |
| AC-5 | Latency tools/list ≤ 50 ms p99 при 10 000 артефактов | k6 load test |

### 14.2. Развертывание

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| AC-D1 | `docker compose --profile demo up` поднимает полный стек ≤ 5 min | Smoke test script |
| AC-D2 | `helm install aes ./deploy/helm/aes-platform -f values-staging.yaml` успешен | helm lint + install test |
| AC-D3 | Все сервисы отвечают на `/healthz` и `/readyz` после deploy | Health check script |
| AC-D4 | `helm upgrade` без downtime для Gateway и Projection | Rolling update test |

### 14.3. Качество

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| AC-Q1 | Coverage ≥ 80% business logic per service | CI coverage report |
| AC-Q2 | Все contract-тесты зелёные | CI contract test job |
| AC-Q3 | Zero critical/high vulnerabilities в Docker images | Trivy scan in CI |

---

## 15. Глоссарий

| Термин | Определение |
| :--- | :--- |
| **Artifact** | Исполняемая сущность (Skill, Routine, Reflex) в Repository |
| **Reflex** | Скомпилированный Skill с минимальным token-footprint |
| **Projection** | Процесс формирования релевантного набора инструментов для агента |
| **Trace Event** | Запись одного вызова инструмента агентом |
| **Risk Score** | Числовая оценка риска артефакта, определяющая уровень валидации |
| **Canary** | Режим валидации с мгновенной публикацией и мониторингом |
| **MCP** | Model Context Protocol — стандарт взаимодействия LLM-агентов с инструментами |
