# Static DSL Tools

Static DSL Tools are read-only primitives shipped with every AES deployment. They are defined in `internal/seed/static_tools.go` and executed in-process in the Gateway.

## Baseline tools

| Tool | Description | Required args |
| :--- | :--- | :--- |
| `echo` | Returns passed arguments (diagnostics) | — |
| `fetch` | Read-only HTTP GET | `url` (string) |
| `parse` | Parse structured data | `body` (string), `format` (json/xml/csv) |
| `store` | Persist key/value (sandbox mock) | `key`, `value` |
| `get_data` | Retrieve stored value | `key` (string) |

## Seed into repository

```bash
export AES_PG_DSN=postgres://aes:aes@localhost:5432/aes?sslmode=disable
make seed-tools
```

The command:

1. Creates ontology entity types `DSLTool` for each tool.
2. Upserts `reflex` artifacts with `APPROVED` status.
3. Is idempotent — safe to re-run.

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

## Invoke via MCP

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

Static DSL tools participate in projection as `APPROVED` reflex artifacts with ontology ref `tool.<name>`. Projection may include or exclude them by context and budget.

## Adding a custom static tool

1. Add an entry to `BaselineStaticTools` (`internal/seed/static_tools.go`).
2. Register a handler in `NewBaselineBuiltins()` (`internal/gateway/builtins.go`).
3. Re-run `make seed-tools`.
4. Rebuild the gateway image.

## References

- [Builtins & scripts](builtins-and-scripts.md) — execution details
- [Seeding & evolution](seeding-and-evolution.md) — promotion flow
