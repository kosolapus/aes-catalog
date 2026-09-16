# Агенты: обзор

AES не является LLM — это **среда исполнения** для агентов. Любой клиент, поддерживающий MCP (Model Context Protocol) over HTTP, может подключиться к единому Gateway и получить доступ ко всем инструментам платформы.

## Модель подключения

Каталог **закрыт контекстом** (ADR-018). При подключении виден только `aes_set_task_context`.

| Фаза | Доступные tools |
| :--- | :--- |
| Подключение (нет контекста) | только `aes_set_task_context` |
| Контекст установлен | подходящие tools + `aes_set_task_context` + `aes_task_begin` |
| Задача активна | подходящие tools + `aes_set_task_context` + `aes_task_end` |
| `aes_task_end` | снова только `aes_set_task_context` |

После `aes_set_task_context` gateway шлёт `notifications/tools/list_changed`; клиент вызывает `tools/list` повторно.

**Resources** (`resources/list`) не рекламируются при connect и пусты до установки контекста.

AES поддерживает MCP-транспорты на едином endpoint (протокол по умолчанию `2025-03-26`):

| Транспорт | Endpoints | Сценарий |
| :--- | :--- | :--- |
| **Streamable HTTP** | `POST/GET/DELETE /mcp` | Cursor, современные MCP-клиенты |
| **Sync JSON-RPC** | `POST /mcp` (без dual `Accept`) | curl, Go harness |
| **Legacy HTTP + SSE** | `GET /mcp/sse` + `POST /mcp/message` | Старые клиенты (`2024-11-05`) |

```
┌─────────────┐   POST /mcp              ┌──────────────┐
│  LLM Agent  │ ─────────────────────▶ │ MCP Gateway  │
│ (Cursor,    │   (Streamable HTTP)    │   :8090      │
│  CLI, SDK)  │   Bearer aes-dev       └──────────────┘
└─────────────┘
```

Streamable HTTP клиенты отправляют `Accept: application/json, text/event-stream`. `initialize` возвращает JSON с заголовком `Mcp-Session-Id`. `tools/call` может стримить `notifications/progress` по SSE до финального JSON-RPC ответа.

Агент **не обращается** напрямую к repository, projection или registry — только через Gateway.

## Поддерживаемые MCP methods

| Method | Назначение |
| :--- | :--- |
| `initialize` | Handshake, protocol version `2025-03-26` (legacy `2024-11-05` по negotiation) |
| `ping` | Health check |
| `tools/list` | Список доступных инструментов (projection + federation) |
| `tools/call` | Выполнение инструмента |
| `resources/list` | Артефакты как MCP resources |
| `resources/read` | Чтение содержимого resource |

## Типы агентов

| Тип | Примеры | Документ |
| :--- | :--- | :--- |
| IDE-агент | Cursor, VS Code + MCP extension | [cursor-and-ide.md](cursor-and-ide.md) |
| Локальный dev | curl, `pkg/harness` mock agent | [local-development.md](local-development.md) |
| Удалённый / benchmark | experiment-agent, CI harness | [remote-agents.md](remote-agents.md) |

## Аутентификация

Все MCP-запросы требуют credentials:

```http
Authorization: Bearer aes-dev
```

или заголовок `X-API-Key: aes-dev`. Роли: `agent`, `reviewer`, `admin`. Подробнее: [authentication.md](authentication.md).

## Что видит агент в `tools/list`

1. **Projected tools** — релевантные артефакты из Repository (Skills, Routines, Reflexes, static DSL).
2. **Federated tools** — внешние MCP/скрипты с namespaced-именами `{source_id}__{tool_name}`.
3. **Baseline builtins** — `echo`, `fetch`, `parse`, `store`, `get_data` (всегда доступны после `make seed-tools`).

Projection учитывает **контекст задачи сессии** (ontology refs), историю и budget.

## Контекст задачи (ADR-018)

Перед `tools/list` задайте контекст через meta-tool `aes_set_task_context` (не free-text `tools/list.context`). Gateway сохраняет `ontology_refs`, шлёт `notifications/tools/list_changed` (SSE), затем агент вызывает `tools/list`. Границы задачи: `aes_task_begin` / `aes_task_end`.

## Trace и эволюция

Каждый `tools/call` публикует `agent.events` (`tool.invoked` и др.). **SessionEvolutionEngine** в Gateway синтезирует Skills из успешных задач и продвигает Skill→Routine→Reflex. Legacy interceptor выключен по умолчанию (`AES_EVOLUTION_LEGACY_MINER=1` для regression).

## Admin UI

Операторы управляют артефактами, review-очередью и tool sources через веб-консоль:

- URL: http://localhost:3001 (profile `admin`)
- REST API: `/api/v1/ontology/*`, `/api/v1/artifacts/*`, `/api/v1/reviews`, `/api/v1/tool-sources/*`

## Быстрый тест

Sync JSON-RPC:

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"hello":"world"}}}'
```

SSE-транспорт (откройте stream, затем POST на URI из первого события):

```bash
curl -N -H "Authorization: Bearer aes-dev" -H "Accept: text/event-stream" \
  http://localhost:8090/mcp/sse
```

## Следующие шаги

- [Cursor & IDE](cursor-and-ide.md) — конфигурация Cursor
- [Tools overview](../tools/overview.md) — типы инструментов
- [Getting started](../01-getting-started.md) — первый запуск
