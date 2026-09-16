# Getting Started

Adaptive Execution Space (AES) is a tool orchestration platform for LLM agents. Connect agents to **one** MCP Gateway instead of dozens of separate MCP servers.

## Minimal setup (Docker Compose)

```bash
cp deploy/compose/.env.example deploy/compose/.env
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

After a successful smoke test:

| Service | URL | Purpose |
| :--- | :--- | :--- |
| MCP Gateway | http://localhost:8090/mcp | Agent entry point |
| Ontology REST | http://localhost:8081/api/v1/ontology/ | Admin: entity schemas |
| Repository REST | http://localhost:8082/api/v1/artifacts | Browse artifacts |
| Validation REST | http://localhost:8085/api/v1/reviews | Human review queue |
| Tool Registry REST | http://localhost:8086/api/v1/tool-sources | External tool sources |
| Admin UI | http://localhost:3001 | Operator web console |
| Grafana | http://localhost:3000 | Metrics (`observability` profile) |

## First MCP call

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## Next steps

1. [Connect Cursor](agents/cursor-and-ide.md)
2. [Deploy to Kubernetes](deployment/kubernetes-helm.md)
3. [External MCP federation](tools/external-mcp-federation.md)
4. [Architecture overview](02-architecture-overview.md)

## References

- Technical specification: [TRS-AES-v2.md](../../trs/TRS-AES-v2.md)
- Operations runbook: [runbook.md](../../runbook.md)
