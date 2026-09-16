# Builtins & Script Providers

The Gateway executes tools via two in-process mechanisms (builtins) and via the Script provider in Registry for federated sources.

## BuiltinExecutor (gateway)

Baseline builtins are registered in `NewBaselineBuiltins()`:

| Builtin | Handler |
| :--- | :--- |
| `echo` | Returns `{"echo": args}` |
| `fetch` | Validates `url`, returns mock content |
| `parse` | Validates `body`, returns parsed payload |
| `store` | In-memory KV store (per pod) |
| `get_data` | Reads from in-memory KV |

Routing in `tools/call`:

1. If the name contains `__` → FederatedExecutor (Registry).
2. Otherwise → ArtifactExecutor looks up the artifact in Repository.
3. Fallback to BuiltinExecutor for baseline static tools.

## Script provider (Registry)

Kind: `TOOL_SOURCE_KIND_SCRIPT`. Runs shell scripts with JSON args on stdin.

### Register a source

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

### Sync and health-check

```bash
# sync catalog
curl -X POST http://localhost:8186/api/v1/tool-sources/local-scripts:sync

# health check
curl -X POST http://localhost:8186/api/v1/tool-sources/local-scripts:health-check
```

### Invoke via Gateway

After sync, the tool is available as `local-scripts__hello`:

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

Kind: `TOOL_SOURCE_KIND_BUILTIN`. Exposes baseline builtins through Registry for health-check and catalog completeness.

## Security notes

- Script provider runs arbitrary commands — use only in trusted environments.
- Validation sandbox isolates mutating scripts in a dedicated container/K8s Job.
- Production: prefer MCP HTTP federation over script sources.

## References

- [Static DSL tools](static-dsl-tools.md)
- [External MCP federation](external-mcp-federation.md)
