# Tools: Overview

AES manages **executable artifacts** — typed tools that agents discover via MCP `tools/list` and invoke via `tools/call`.

## Type hierarchy

| Type | Ontology kind | Description | Example |
| :--- | :--- | :--- | :--- |
| **Static DSL Tool** | `DSLTool` | Read-only primitive built into gateway | `fetch`, `parse`, `echo` |
| **Skill** | `Skill` | Single-step procedure with parameters | HTTP GET wrapper |
| **Routine** | `Routine` | Multi-step workflow (composed tools) | «fetch → parse → store» |
| **Reflex** | `Reflex` | Compiled pattern from trace logs | Auto-generated from interceptor |

## Tool sources

```
tools/list
    ├── Projection (repository artifacts, ranked by context)
    ├── Baseline builtins (in-process: echo, fetch, …)
    └── Federation (registry: {source_id}__{tool_name})
```

## Lifecycle statuses

| Status | Visible in projection |
| :--- | :--- |
| `draft` | No |
| `experimental` | Yes (canary) |
| `verified` | Yes |
| `approved` | Yes (priority) |
| `deprecated` | No (after invalidation) |
| `rejected` | No |

## Federated naming

External tools from Registry are exposed with a prefix:

```
{source_id}__{tool_name}
```

Example: source `github`, tool `create_issue` → `github__create_issue`.

## Baseline builtins

Always available in-process (no repository lookup needed for execution):

- `echo`, `fetch`, `parse`, `store`, `get_data`

Seed into repository: `make seed-tools`.

## REST for operators

| Path | Purpose |
| :--- | :--- |
| `/api/v1/artifacts/*` | Artifact read/CRUD |
| `/api/v1/tool-sources/*` | External sources |
| `/api/v1/ontology/*` | Entity types |

## Topic documents

| Topic | File |
| :--- | :--- |
| Static DSL | [static-dsl-tools.md](static-dsl-tools.md) |
| Builtins & scripts | [builtins-and-scripts.md](builtins-and-scripts.md) |
| External MCP | [external-mcp-federation.md](external-mcp-federation.md) |
| Skills / Routines / Reflexes | [skills-routines-reflexes.md](skills-routines-reflexes.md) |
| Seeding & evolution | [seeding-and-evolution.md](seeding-and-evolution.md) |

## Quick example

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

## References

- [TRS §5.1 Artifact model](../../trs/TRS-AES-v2.md)
- [ADR-008 Artifact lifecycle](../../adr/ADR-008-artifact-lifecycle.md)
