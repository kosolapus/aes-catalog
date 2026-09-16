# External MCP Federation

Tool Registry lets you attach external MCP servers and shell scripts without changing agent configuration. Gateway merges federated tools with projected tools in a single `tools/list`.

## Naming convention

```
{source_id}__{tool_name}
```

Implementation: `federation.NamespacedName(sourceID, toolName)`.

Examples:

| Source ID | External tool | Gateway name |
| :--- | :--- | :--- |
| `github` | `create_issue` | `github__create_issue` |
| `slack` | `post_message` | `slack__post_message` |

Parsing: `federation.ParseNamespacedName("github__create_issue")` → `github`, `create_issue`.

## Architecture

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

Registry background sync worker refreshes the cached catalog every 5 minutes (`AES_REGISTRY_SYNC_INTERVAL`).

## REST API (Registry)

Base URL: `http://localhost:8186/api/v1/tool-sources`

| Method | Path | Purpose |
| :--- | :--- | :--- |
| POST | `/api/v1/tool-sources` | Create source |
| GET | `/api/v1/tool-sources` | List sources |
| GET | `/api/v1/tool-sources/{id}` | Get source |
| PUT | `/api/v1/tool-sources/{id}` | Update source |
| DELETE | `/api/v1/tool-sources/{id}` | Delete source |
| POST | `/api/v1/tool-sources/{id}:sync` | Force sync |
| POST | `/api/v1/tool-sources/{id}:health-check` | Health check |
| GET | `/api/v1/tool-sources/{source_id}/tools` | List cached tools |

Registry health endpoint: `http://localhost:8086/healthz`

## Register an MCP HTTP source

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

The provider appends `/mcp` to the URL if the suffix is missing.

## Sync and verify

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

Federation is active when `AES_GATEWAY_REGISTRY_ADDR` is set:

```bash
AES_GATEWAY_REGISTRY_ADDR=registry:9090
```

Gateway creates `CompositeToolSource` (projection + federated) and `FederatedExecutor`.

## Provider kinds

| Kind | Description |
| :--- | :--- |
| `TOOL_SOURCE_KIND_MCP_HTTP` | External MCP over HTTP JSON-RPC |
| `TOOL_SOURCE_KIND_SCRIPT` | Local shell scripts |
| `TOOL_SOURCE_KIND_BUILTIN` | Baseline builtins catalog |
| `TOOL_SOURCE_KIND_REPOSITORY` | Repository-backed (health only) |

## Admin UI

Manage sources via Admin UI (http://localhost:3001, `admin` profile) or REST.

## Troubleshooting

| Symptom | Fix |
| :--- | :--- |
| Tool not in list | Run `:sync`; check source status |
| Call fails | `:health-check`; verify external MCP credentials |
| Duplicate names | Source IDs must be unique |

## References

- [Builtins & scripts](builtins-and-scripts.md)
- [Cursor & IDE](../agents/cursor-and-ide.md)
