# Инструменты: обзор

AES управляет **исполняемыми артефактами** — typed tools, которые агент видит через MCP `tools/list` и вызывает через `tools/call`.

## Иерархия типов

| Тип | Ontology kind | Описание | Пример |
| :--- | :--- | :--- | :--- |
| **Static DSL Tool** | `DSLTool` | Read-only примитив, встроенный в gateway | `fetch`, `parse`, `echo` |
| **Skill** | `Skill` | Одношаговая процедура с параметрами | HTTP GET wrapper |
| **Routine** | `Routine` | Multi-step workflow (composed tools) | «fetch → parse → store» |
| **Reflex** | `Reflex` | Скомпилированный паттерн из trace-логов | Auto-generated from interceptor |

## Источники инструментов

```
tools/list
    ├── Projection (repository artifacts, ranked by context)
    ├── Baseline builtins (in-process: echo, fetch, …)
    └── Federation (registry: {source_id}__{tool_name})
```

## Lifecycle статусов

| Status | Видимость в projection |
| :--- | :--- |
| `draft` | Нет |
| `experimental` | Да (canary) |
| `verified` | Да |
| `approved` | Да (приоритет) |
| `deprecated` | Нет (после invalidation) |
| `rejected` | Нет |

## Federated naming

Внешние tools из Registry экспонируются с префиксом:

```
{source_id}__{tool_name}
```

Пример: source `github`, tool `create_issue` → `github__create_issue`.

## Baseline builtins

Всегда доступны in-process (не требуют repository lookup для execution):

- `echo`, `fetch`, `parse`, `store`, `get_data`

Seed в repository: `make seed-tools`.

## REST для операторов

| Path | Назначение |
| :--- | :--- |
| `/api/v1/artifacts/*` | CRUD/read артефактов |
| `/api/v1/tool-sources/*` | Внешние источники |
| `/api/v1/ontology/*` | Типы сущностей |

## Документы по темам

| Тема | Файл |
| :--- | :--- |
| Static DSL | [static-dsl-tools.md](static-dsl-tools.md) |
| Builtins & scripts | [builtins-and-scripts.md](builtins-and-scripts.md) |
| External MCP | [external-mcp-federation.md](external-mcp-federation.md) |
| Skills / Routines / Reflexes | [skills-routines-reflexes.md](skills-routines-reflexes.md) |
| Seeding & evolution | [seeding-and-evolution.md](seeding-and-evolution.md) |

## Быстрый пример

```bash
# list tools
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}' | jq '.result.tools[].name'

# call builtin
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"fetch","arguments":{"url":"https://example.com"}}}'
```

## Ссылки

- [TRS §5.1 Artifact model](../../trs/TRS-AES-v2.md)
- [ADR-008 Artifact lifecycle](../../adr/ADR-008-artifact-lifecycle.md)
