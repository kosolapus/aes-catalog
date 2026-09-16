# Local Development

Develop and debug AES integration without an IDE: curl, Go harness, and unit tests.

## MCP via curl

Full flow (same as smoke-test):

```bash
GATEWAY=http://localhost:8090
KEY=aes-dev

# initialize
curl -s -X POST "$GATEWAY/mcp" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'

# tools/list
curl -s -X POST "$GATEWAY/mcp" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | jq .

# tools/call echo
curl -s -X POST "$GATEWAY/mcp" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"msg":"dev"}}}' | jq .
```

## Smoke test

```bash
./scripts/smoke-test.sh
# SMOKE PASS
```

Variables: `AES_SMOKE_GATEWAY`, `AES_SMOKE_API_KEY`, `AES_SMOKE_TIMEOUT`.

## Go harness (`pkg/harness`)

Deterministic mock agent for CI and experiments:

```bash
make test-experiments-mock
```

Example MCP client usage in tests:

```go
client := harness.NewMCPClient("http://localhost:8090", "aes-dev")
tools, err := client.ListTools(ctx)
result, err := client.CallTool(ctx, "echo", map[string]any{"x": 1})
```

## Run services locally (without Docker)

```bash
# infra only
make compose-infra

# build binaries
make build

# migrations
export AES_PG_DSN=postgres://aes:aes@localhost:5432/aes?sslmode=disable
make migrate-up

# run individual services (separate terminals)
AES_PG_DSN=$AES_PG_DSN ./bin/aes-repository
AES_GATEWAY_REPOSITORY_ADDR=localhost:9090 \
AES_GATEWAY_PROJECTION_ADDR=localhost:9093 \
  ./bin/aes-gateway
```

Compose dev profile with gateway hot-reload:

```bash
make compose-dev
```

## Seed baseline tools

```bash
export AES_PG_DSN=postgres://aes:aes@localhost:5432/aes?sslmode=disable
make seed-tools
```

## REST API for debugging

| Endpoint | Example |
| :--- | :--- |
| Artifacts | `curl localhost:8182/api/v1/artifacts?status=approved` |
| Ontology | `curl localhost:8181/api/v1/ontology/entity-types` |
| Reviews | `curl localhost:8085/api/v1/reviews` |
| Tool sources | `curl localhost:8186/api/v1/tool-sources` |
| Audit | `curl localhost:8087/api/v1/audit/events` |

## Unit / integration tests

```bash
make test-short          # no Docker
make test                # full run
make coverage-gate       # ≥80% per service
```

Compose acceptance (opt-in):

```bash
AES_ACCEPTANCE_COMPOSE=1 go test ./tests/acceptance/ -run TestComposeDemoStartup -v
```

## Load tests

```bash
./scripts/seed-artifacts.sh 10000
AES_LOAD_PROJECTION_ADDR=localhost:9093 \
  go test ./tests/load/ -run TestProjectionLatencyP99 -v
```

## Next steps

- [Cursor & IDE](cursor-and-ide.md) — IDE integration
- [Seeding & evolution](../tools/seeding-and-evolution.md) — baseline and evolution
- [Configuration reference](../deployment/configuration-reference.md)
