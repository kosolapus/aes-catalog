# Cursor & IDE

Connect Cursor (or another MCP-compatible IDE) to a local AES Gateway instead of dozens of separate MCP servers.

## Prerequisites

1. Demo stack is running:

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

2. Gateway MCP is reachable on port **8090** (not `:8080`, which is health/metrics only).

Verify before configuring Cursor:

```bash
# Streamable HTTP (recommended — protocol 2025-03-26)
curl -sf -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Accept: application/json, text/event-stream" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}'
# expect: 200 JSON + Mcp-Session-Id header

# sync JSON-RPC (curl, harness — no dual Accept)
curl -sf -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"ping"}'
```

If `/mcp` returns `404` or `405`, rebuild the gateway image:

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build gateway
```

### Transport status

AES Gateway speaks **Streamable HTTP** (MCP protocol `2025-03-26`) on **`POST /mcp`**. Cursor and modern MCP clients connect here directly. Legacy HTTP+SSE (`GET /mcp/sse` + `POST /mcp/message`, protocol `2024-11-05`) remains for older clients. Sync `POST /mcp` without dual `Accept` headers works for curl and the Go harness.

## Cursor configuration

Cursor connects to remote MCP servers over **Streamable HTTP** (preferred) or legacy SSE. Use the single MCP endpoint:

| Scope | Path |
| :--- | :--- |
| Project (recommended for this repo) | `.cursor/mcp.json` in the repo root |
| Global | `~/.cursor/mcp.json` |

**Recommended — local docker-compose (Streamable HTTP):**

```json
{
  "mcpServers": {
    "aes": {
      "url": "http://localhost:8090/mcp",
      "headers": {
        "Authorization": "Bearer aes-dev"
      }
    }
  }
}
```

Copy from [`.cursor/mcp.json.example`](../../../../.cursor/mcp.json.example).

Alternative auth header:

```json
{
  "mcpServers": {
    "aes": {
      "url": "http://localhost:8090/mcp",
      "headers": {
        "X-API-Key": "aes-dev"
      }
    }
  }
}
```

After saving, restart Cursor or refresh MCP servers in settings. Check **Output → MCP Logs** if the server stays disconnected.

## Verify connection

1. Open a chat in Cursor Agent mode.
2. Confirm server `aes` shows as connected.
3. Ask the agent to call tool `echo`:

   > Call the echo tool with `{"test": "cursor"}` and show the result.

4. Gateway logs should show `tools/call`:

```bash
docker compose -f deploy/compose/docker-compose.yaml logs -f gateway
```

## Available tools

After `make seed-tools`, the agent sees baseline tools:

| Tool | Purpose |
| :--- | :--- |
| `echo` | Diagnostics — returns passed arguments |
| `fetch` | Read-only HTTP GET (mock in dev) |
| `parse` | Parse json/xml/csv |
| `store` / `get_data` | In-memory KV (sandbox mock) |

Federated tools appear with prefix `{source_id}__`, e.g. `github__create_issue`.

## Admin UI (optional)

To browse artifacts and the review queue:

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,admin up -d
```

Admin UI: http://localhost:3001

## Remote Gateway (staging/prod)

Replace the host with your Ingress and use a production API key. Helm ingress routes `/mcp` (prefix) to gateway port `8090`:

```json
{
  "mcpServers": {
    "aes-staging": {
      "url": "https://gateway.staging.example.com/mcp",
      "headers": {
        "Authorization": "Bearer <staging-agent-key>"
      }
    }
  }
}
```

TLS terminates at Ingress (see [kubernetes-helm.md](../deployment/kubernetes-helm.md)). Do not enable the compose `docker-compose.mtls.yaml` override for Cursor — it only adds mTLS between internal gRPC services; MCP `:8090` stays plain HTTP in dev.

## Legacy SSE (2024-11-05)

Older clients may still use `http://localhost:8090/mcp/sse`. New integrations should use `/mcp` instead.

## Troubleshooting

| Issue | Fix |
| :--- | :--- |
| Connection refused | Stack running? `docker compose -f deploy/compose/docker-compose.yaml --profile demo ps`; MCP is **8090**, not 8080 |
| 401 / `missing API key` | Add `Authorization: Bearer aes-dev` (or `X-API-Key: aes-dev`); match `AES_GATEWAY_API_KEYS` in `.env` |
| `/mcp` → 404 | Rebuild gateway: `docker compose ... up -d --build gateway` |
| Cursor stuck / no tools | Use **`http://localhost:8090/mcp`** (Streamable HTTP), not sync-only curl mode |
| Empty tools/list | Run `make seed-tools`; check projection logs |
| Federated tools missing | Registry running? `curl localhost:8086/healthz` |
| Still failing | Cursor **Output → MCP Logs**; gateway logs: `docker compose ... logs -f gateway` |

## Next steps

- [Local development](local-development.md) — tests without IDE
- [External MCP federation](../tools/external-mcp-federation.md) — attach external servers
- [Authentication](authentication.md) — roles and JWT
