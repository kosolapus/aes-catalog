# Builtins и Script-провайдеры

Gateway исполняет tools через два in-process механизма (builtins) и через Script provider в Registry для federated sources.

## BuiltinExecutor (gateway)

Baseline builtins регистрируются в `NewBaselineBuiltins()`:

| Builtin | Handler |
| :--- | :--- |
| `echo` | Returns `{"echo": args}` |
| `fetch` | Validates `url`, returns mock content |
| `parse` | Validates `body`, returns parsed payload |
| `store` | In-memory KV store (per pod) |
| `get_data` | Reads from in-memory KV |

Routing в `tools/call`:

1. Если имя содержит `__` → FederatedExecutor (Registry).
2. Иначе → ArtifactExecutor ищет артефакт в Repository.
3. Fallback на BuiltinExecutor для baseline static tools.

## Script provider (Registry)

Kind: `TOOL_SOURCE_KIND_SCRIPT`. Запускает shell-скрипты с JSON args на stdin.

### Регистрация source

```bash
curl -s -X POST http://localhost:8186/api/v1/tool-sources \
  -H "Content-Type: application/json" \
  -d '{
    "id": "local-scripts",
    "name": "Local Scripts",
    "kind": "TOOL_SOURCE_KIND_SCRIPT",
    "config": {
      "tools": [
        {
          "name": "hello",
          "description": "Say hello",
          "input_schema": {
            "type": "object",
            "properties": {"name": {"type": "string"}},
            "required": ["name"]
          },
          "command": "/scripts/hello.sh"
        }
      ]
    }
  }'
```

### Sync и health-check

```bash
# sync catalog
curl -X POST http://localhost:8186/api/v1/tool-sources/local-scripts:sync

# health check
curl -X POST http://localhost:8186/api/v1/tool-sources/local-scripts:health-check
```

### Вызов через Gateway

После sync tool доступен как `local-scripts__hello`:

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc":"2.0","id":1,
    "method":"tools/call",
    "params":{
      "name":"local-scripts__hello",
      "arguments":{"name":"AES"}
    }
  }'
```

## Builtin provider (Registry)

Kind: `TOOL_SOURCE_KIND_BUILTIN`. Экспонирует baseline builtins через Registry для health-check и catalog completeness.

## Security notes

- Script provider выполняет произвольные команды — используйте только в trusted environments.
- Validation sandbox изолирует mutating scripts в отдельном контейнере/K8s Job.
- Production: prefer MCP HTTP federation over script sources.

## Ссылки

- [Static DSL tools](static-dsl-tools.md)
- [External MCP federation](external-mcp-federation.md)
