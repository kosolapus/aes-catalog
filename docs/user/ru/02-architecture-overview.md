# Обзор архитектуры

Adaptive Execution Space (AES) — event-driven платформа оркестрации инструментов для LLM-агентов. Агент подключается к **одному** MCP Gateway; платформа сама выбирает релевантные инструменты, исполняет вызовы и эволюционирует артефакты из логов.

## Высокоуровневая схема

```mermaid
flowchart TB
    Agent[LLM Agent] -->|MCP HTTP :8090| Gateway[MCP Gateway]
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
    Gateway -->|federated tools| Registry[Tool Registry]
    Registry -->|MCP HTTP / Script| External[External Sources]
    Repository --> PG[(PostgreSQL + pgvector)]
    Repository --> S3[(MinIO/S3)]
```

## Микросервисы

| Сервис | Назначение | Порты (compose demo) |
| :--- | :--- | :--- |
| **gateway** | MCP JSON-RPC, auth, trace publishing | HTTP `:8080`, MCP `:8090` |
| **ontology** | Типы сущностей (`DSLTool`, `Skill`, `Routine`, `Reflex`) | HTTP `:8081`, REST `:8181`, gRPC `:9091` |
| **repository** | Хранение артефактов, эмбеддинги, provenance | HTTP `:8082`, REST `:8182`, gRPC `:9095` |
| **projection** | Контекстная выборка инструментов для агента | HTTP `:8083`, gRPC `:9093` |
| **interceptor** | Майнинг паттернов из trace-событий | HTTP `:8084` |
| **validation** | Canary / sandbox / human review | HTTP `:8085`, REST reviews `:8185` |
| **registry** | Федерация внешних MCP и скриптов | HTTP health `:8086`, REST `:8186`, gRPC `:9096` |

## Потоки данных

### 1. Вызов инструмента агентом

1. Агент отправляет `tools/list` или `tools/call` на `http://localhost:8090/mcp` с `Authorization: Bearer aes-dev`.
2. Gateway аутентифицирует запрос и маршрутизирует:
   - `tools/list` → Projection (gRPC) + кэшированные federated tools из Registry;
   - `tools/call` → ArtifactExecutor (repository-backed) или FederatedExecutor для имён вида `{source_id}__{tool_name}`.
3. Gateway публикует `agent.trace.completed` в Kafka с `correlation_id` = MCP session id.

### 2. Эволюция артефактов

1. Interceptor потребляет trace-события, ищет повторяющиеся n-граммы вызовов.
2. При обнаружении паттерна создаётся кандидат (`artifact.candidate.created`).
3. Validation Pipeline оценивает risk score:
   - **low** → canary, статус `EXPERIMENTAL`;
   - **medium** → sandbox Job;
   - **high** → очередь human review (`/api/v1/reviews`).
4. После публикации Projection инвалидирует Redis-кэш и начинает предлагать новый инструмент.

### 3. Федерация внешних MCP

Tool Registry хранит источники (`/api/v1/tool-sources/*`), синхронизирует каталог и экспонирует tools с namespaced-именами `{source_id}__{tool_name}`. Gateway объединяет projected tools и federated tools в единый `tools/list`.

## REST API (admin / operator)

| Путь | Сервис | Назначение |
| :--- | :--- | :--- |
| `/api/v1/ontology/*` | ontology | CRUD типов сущностей, relations, schema version |
| `/api/v1/artifacts/*` | repository | Просмотр и поиск артефактов |
| `/api/v1/reviews` | validation | Очередь human review |
| `/api/v1/audit/events` | audit | Журнал аудита (Phase 4, REST контракт готов) |
| `/api/v1/tool-sources/*` | registry | CRUD внешних источников, sync, health-check |

OpenAPI-спецификация: [openapi.yaml](../openapi.yaml) (генерация: `make openapi`).

## Kafka topics

| Topic | Producer | Consumer |
| :--- | :--- | :--- |
| `agent.trace.completed` | gateway | interceptor |
| `artifact.candidate.created` | interceptor | validation, repository |
| `artifact.validated` | validation | repository |
| `artifact.published` | validation | projection, repository |
| `artifact.deprecated` | repository | projection |
| `projection.feedback` | projection | interceptor |

## Принципы безопасности

- Агент **не пишет** напрямую в Repository — только через Validation Pipeline.
- Gateway RBAC: роли `agent`, `reviewer`, `admin` (API key или JWT).
- gRPC между сервисами может работать через mTLS (Helm staging/prod).
- Sandbox validation изолирует mutating-артефакты в отдельном контейнере/K8s Job.

## Следующие шаги

- [Docker Compose](deployment/docker-compose.md) — локальный запуск
- [Tools overview](tools/overview.md) — типы инструментов
- [Cursor & IDE](agents/cursor-and-ide.md) — подключение агента

## Ссылки

- [TRS-AES-v2.md](../../trs/TRS-AES-v2.md) — полная спецификация
- [runbook.md](../../runbook.md) — операционные процедуры
