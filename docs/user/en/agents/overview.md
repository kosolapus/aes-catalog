# Agents: Overview

AES is not an LLM — it is an **execution environment** for agents. Any client supporting MCP (Model Context Protocol) over HTTP can connect to a single Gateway and access all platform tools.

## Connection model

AES supports MCP transports on a single endpoint (default protocol `2025-03-26`):

| Transport | Endpoints | Use case |
| :--- | :--- | :--- |
| **Streamable HTTP** | `POST/GET/DELETE /mcp` | Cursor, modern MCP clients |
| **Sync JSON-RPC** | `POST /mcp` (no dual `Accept`) | curl, Go harness |
| **Legacy HTTP + SSE** | `GET /mcp/sse` + `POST /mcp/message` | Older clients (`2024-11-05`) |

```
┌─────────────┐   POST /mcp              ┌──────────────┐
│  LLM Agent  │ ─────────────────────▶ │ MCP Gateway  │
│ (Cursor,    │   (Streamable HTTP)    │   :8090      │
│  CLI, SDK)  │   Bearer aes-dev       └──────────────┘
└─────────────┘
```

Streamable HTTP clients send `Accept: application/json, text/event-stream`. `initialize` returns JSON with a `Mcp-Session-Id` header. `tools/call` may stream `notifications/progress` over SSE before the final JSON-RPC response.

Agents **do not call** repository, projection, or registry directly — only through Gateway.

## Supported MCP methods

| Method | Purpose |
| :--- | :--- |
| `initialize` | Handshake, protocol version `2025-03-26` (legacy `2024-11-05` negotiated) |
| `ping` | Health check |
| `tools/list` | Available tools (projection + federation) |
| `tools/call` | Execute a tool |
| `resources/list` | Artifacts as MCP resources |
| `resources/read` | Read resource content |

## Agent types

| Type | Examples | Document |
| :--- | :--- | :--- |
| IDE agent | Cursor, VS Code + MCP extension | [cursor-and-ide.md](cursor-and-ide.md) |
| Local dev | curl, `pkg/harness` mock agent | [local-development.md](local-development.md) |
| Remote / benchmark | experiment-agent, CI harness | [remote-agents.md](remote-agents.md) |

## Authentication

All MCP requests require credentials:

```http
Authorization: Bearer aes-dev
```

or header `X-API-Key: aes-dev`. Roles: `agent`, `reviewer`, `admin`. Details: [authentication.md](authentication.md).

## What agents see in `tools/list`

The catalog is **context-gated** (ADR-018). On connect you see only `aes_set_task_context`.

| Phase | Visible tools |
| :--- | :--- |
| Connected (no context) | `aes_set_task_context` only |
| Context set | Matching catalog tools + `aes_set_task_context` + `aes_task_begin` |
| Task active | Matching catalog tools + `aes_set_task_context` + `aes_task_end` |
| Task finished (`aes_task_end`) | Back to `aes_set_task_context` only |

After `aes_set_task_context`, the gateway emits `notifications/tools/list_changed`; the client should call native `tools/list` again (or listen on the Streamable HTTP GET stream).

**Session isolation:** each `Mcp-Session-Id` has its own task context and tool catalog. Session A with `stack:["go"]` and session B with `stack:["python"]` receive different `tools/list` results when artifacts are tagged for those technologies. Calls without `Mcp-Session-Id` (except `initialize`) are rejected.

**Important:** `stack` is the project **technology stack** (languages, databases, frameworks) — not MCP tool names. Agents discover tool names only from `tools/list` after setting context; do not pass tool names in `stack`.

**Resources** (`resources/list`) are not advertised at connect and return an empty list until task context is set. Prefer tools over resources for agent workflows.

1. **Projected tools** — relevant artifacts from Repository (Tools, Skills, Routines, Reflexes, static DSL) after context is set.
2. **Federated tools** — external MCP/scripts with namespaced names `{source_id}__{tool_name}`.
3. **Baseline builtins** — `echo`, `fetch`, `parse`, `store`, `get_data` (when matched by context).

## Task context (ADR-018)

Before listing tools, set context with the built-in meta-tool (not free-text `tools/list.context`):

```json
{"name":"aes_set_task_context","arguments":{
  "domain":"data","stack":["go","postgres"],
  "skill_level":"mid","risk_tolerance":"low","responsibility":"read"
}}
```

Gateway stores resolved ontology refs on the session, emits `notifications/tools/list_changed`, then the agent calls native `tools/list`. **`aes_set_task_context` returns only `catalog_ready` counts** (tools/skills/routines/reflexes) — not tool names. Task boundaries use `aes_task_begin` / `aes_task_end`.

### Technology stack resolution

Each `stack` item (e.g. `react`, `react-hook-form`) is resolved independently:

1. **Vector match** against ontology entity types and taxonomy domains
2. **Graph expansion** one hop via `composed_of` / `requires`
3. Matching catalog artifacts are filtered by expanded refs; agents discover names only via `tools/list`

Unknown stack tokens are reported in `stack_unknown` and may yield `catalog_ready.total: 0` — that is normal.

## Traces and evolution

Every `tools/call` emits `agent.events` (`tool.invoked` and related kinds). **SessionEvolutionEngine** in Gateway synthesizes Skills from successful tasks and promotes Skill→Routine→Reflex inline. Legacy n-gram interceptor mining is off by default (`AES_EVOLUTION_LEGACY_MINER=1` to enable).

## Admin UI

Operators manage artifacts, the review queue, and tool sources via the web console:

- URL: http://localhost:3001 (`admin` profile)
- REST API: `/api/v1/ontology/*`, `/api/v1/artifacts/*`, `/api/v1/reviews`, `/api/v1/tool-sources/*`

## Quick test

Sync JSON-RPC:

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"hello":"world"}}}'
```

SSE transport (open stream, then POST to the endpoint URI from the first event):

```bash
curl -N -H "Authorization: Bearer aes-dev" -H "Accept: text/event-stream" \
  http://localhost:8090/mcp/sse
```

## Next steps

- [Cursor & IDE](cursor-and-ide.md) — Cursor configuration
- [Tools overview](../tools/overview.md) — tool types
- [Getting started](../01-getting-started.md) — first run
