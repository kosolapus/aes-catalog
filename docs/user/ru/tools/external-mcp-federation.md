# Федерация внешних MCP

Tool Registry позволяет подключать внешние MCP-серверы и shell-скрипты без изменения конфигурации агента. Gateway объединяет federated tools с projected tools в единый `tools/list`.

## Naming convention

```
{source_id}__{tool_name}
```

Реализация: `federation.NamespacedName(sourceID, toolName)`.

Примеры:

| Source ID | External tool | Gateway name |
| :--- | :--- | :--- |
| `github` | `create_issue` | `github__create_issue` |
| `slack` | `post_message` | `slack__post_message` |

Parsing: `federation.ParseNamespacedName("github__create_issue")` → `github`, `create_issue`.

## Архитектура

```
Agent ──tools/call github__create_issue──▶ Gateway
                                              │
                                              ▼
                                         FederatedExecutor
                                              │
                                              ▼
                                         Registry (gRPC)
                                              │
                                              ▼
                                         MCPHTTPProvider ──▶ external MCP /mcp
```

Background sync worker в Registry обновляет cached catalog каждые 5 минут (`AES_REGISTRY_SYNC_INTERVAL`).

## REST API (Registry)

Base URL: `http://localhost:8186/api/v1/tool-sources`

| Method | Path | Назначение |
| :--- | :--- | :--- |
| POST | `/api/v1/tool-sources` | Create source |
| GET | `/api/v1/tool-sources` | List sources |
| GET | `/api/v1/tool-sources/{id}` | Get source |
| PUT | `/api/v1/tool-sources/{id}` | Update source |
| DELETE | `/api/v1/tool-sources/{id}` | Delete source |
| POST | `/api/v1/tool-sources/{id}:sync` | Force sync |
| POST | `/api/v1/tool-sources/{id}:health-check` | Health check |
| GET | `/api/v1/tool-sources/{source_id}/tools` | List cached tools |

Health endpoint Registry: `http://localhost:8086/healthz`

## Регистрация MCP HTTP source

```bash
curl -s -X POST http://localhost:8186/api/v1/tool-sources \
  -H "Content-Type: application/json" \
  -d '{
    "id": "my-mcp",
    "name": "My External MCP",
    "kind": "TOOL_SOURCE_KIND_MCP_HTTP",
    "config": {
      "url": "http://host.docker.internal:3000",
      "api_key": "optional-bearer-token"
    }
  }'
```

Provider автоматически добавляет `/mcp` к URL, если suffix отсутствует.

## Sync и verify

```bash
# sync tool catalog from external MCP
curl -X POST http://localhost:8186/api/v1/tool-sources/my-mcp:sync

# list cached tools
curl http://localhost:8186/api/v1/tool-sources/my-mcp/tools | jq .

# verify via gateway
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}' \
  | jq '.result.tools[] | select(.name | startswith("my-mcp__"))'
```

## Gateway configuration

Federation активна, когда задан `AES_GATEWAY_REGISTRY_ADDR`:

```bash
AES_GATEWAY_REGISTRY_ADDR=registry:9090
```

Gateway создаёт `CompositeToolSource` (projection + federated) и `FederatedExecutor`.

## Provider kinds

| Kind | Описание |
| :--- | :--- |
| `TOOL_SOURCE_KIND_MCP_HTTP` | External MCP over HTTP JSON-RPC |
| `TOOL_SOURCE_KIND_SCRIPT` | Local shell scripts |
| `TOOL_SOURCE_KIND_BUILTIN` | Baseline builtins catalog |
| `TOOL_SOURCE_KIND_REPOSITORY` | Repository-backed (health only) |

## Admin UI

Управление sources через Admin UI (http://localhost:3001, profile `admin`) или REST.

## Troubleshooting

| Symptom | Fix |
| :--- | :--- |
| Tool not in list | Run `:sync`; check source status |
| Call fails | `:health-check`; verify external MCP credentials |
| Duplicate names | Source IDs must be unique |

## Ссылки

- [Builtins & scripts](builtins-and-scripts.md)
- [Cursor & IDE](../agents/cursor-and-ide.md)
