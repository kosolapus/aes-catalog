# Static DSL Tools

Static DSL Tools — read-only примитивы, которые поставляются с каждым deployment AES. Они определены в `internal/seed/static_tools.go` и исполняются in-process в Gateway.

## Baseline tools

| Tool | Описание | Required args |
| :--- | :--- | :--- |
| `echo` | Возвращает переданные аргументы (диагностика) | — |
| `fetch` | Read-only HTTP GET | `url` (string) |
| `parse` | Парсинг structured data | `body` (string), `format` (json/xml/csv) |
| `store` | Persist key/value (sandbox mock) | `key`, `value` |
| `get_data` | Retrieve stored value | `key` (string) |

## Seed в repository

```bash
export AES_PG_DSN=postgres://aes:aes@localhost:5432/aes?sslmode=disable
make seed-tools
```

Команда:

1. Создаёт ontology entity types `DSLTool` для каждого tool.
2. Upsert артефактов типа `reflex` со статусом `APPROVED`.
3. Идемпотентна — повторный запуск безопасен.

## JSON Schema (fetch)

```json
{
  "type": "object",
  "properties": {
    "url": { "type": "string" }
  },
  "required": ["url"]
}
```

## Вызов через MCP

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc":"2.0","id":1,
    "method":"tools/call",
    "params":{
      "name":"parse",
      "arguments":{"format":"json","body":"{\"a\":1}"}
    }
  }'
```

## Dev vs production behavior

| Tool | Dev (compose) | Production |
| :--- | :--- | :--- |
| `fetch` | Mock: returns `fetched:<url>` | Phase 4: real HTTP with allowlist |
| `store`/`get_data` | In-memory per gateway pod | Sandbox-only in validation |
| `echo`/`parse` | Fully functional | Fully functional |

## Projection

Static DSL tools участвуют в projection как `APPROVED` reflex artifacts с ontology ref `tool.<name>`. Projection может включать или исключать их по контексту и budget.

## Добавление custom static tool

1. Добавить entry в `BaselineStaticTools` (`internal/seed/static_tools.go`).
2. Register handler в `NewBaselineBuiltins()` (`internal/gateway/builtins.go`).
3. Re-run `make seed-tools`.
4. Rebuild gateway image.

## Ссылки

- [Builtins & scripts](builtins-and-scripts.md) — execution details
- [Seeding & evolution](seeding-and-evolution.md) — promotion flow
