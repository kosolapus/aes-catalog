# Deployment: Docker Compose

The local and demo AES stack is defined in `deploy/compose/docker-compose.yaml`. Profiles let you start only the components you need.

## Profiles

| Profile | Services |
| :--- | :--- |
| `infra` | Kafka, Schema Registry, PostgreSQL, Redis, MinIO |
| `demo` | All AES services + migrate + **Admin UI** (on top of `infra`) |
| `dev` | Same as `demo`, plus gateway hot-reload via `docker-compose.dev.yaml` |
| `observability` | Prometheus `:9099`, Grafana `:3000` |
| `experiment` | OpenAI-compatible `experiment-agent` `:8095` |

## Minimal demo stack

```bash
cp deploy/compose/.env.example deploy/compose/.env
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

For seed from the host (not inside a container), set `AES_PG_DSN`:

```bash
export AES_PG_DSN=postgres://aes:aes@localhost:5432/aes?sslmode=disable
make seed-tools
```

## Demo stack (includes Admin UI)

```bash
cp deploy/compose/.env.example deploy/compose/.env
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

The Admin UI starts automatically on **http://localhost:3001** (no separate profile).

| Component | URL |
| :--- | :--- |
| Admin UI | http://localhost:3001 |
| MCP Gateway | http://localhost:8090/mcp |
| Ontology REST | http://localhost:8181/api/v1/ontology/ |
| Artifacts REST | http://localhost:8182/api/v1/artifacts |
| Reviews REST | http://localhost:8185/api/v1/reviews |
| Tool Registry REST | http://localhost:8186/api/v1/tool-sources |
| Tool Registry health | http://localhost:8086/healthz |

Admin UI has no in-app login in the demo stack; restrict access via network (VPN, `localhost` only) or ingress auth in production.

## Full stack with monitoring

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,observability up -d --build
```

| Component | URL |
| :--- | :--- |
| Grafana | http://localhost:3000 (anonymous admin) |
| Prometheus | http://localhost:9099 |

## Health checks

The smoke test verifies `/healthz`, `/readyz`, and a basic MCP flow:

```bash
./scripts/smoke-test.sh
# expected output: SMOKE PASS
```

Manual MCP check:

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## Dev profile (hot-reload)

```bash
make compose-dev
# or
docker compose -f deploy/compose/docker-compose.yaml \
  -f deploy/compose/docker-compose.dev.yaml --profile dev up -d --build
```

Gateway rebuilds via `air` when Go sources change.

## Stop and reset

```bash
# stop services
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,admin down

# full reset with volume removal (PG/MinIO data)
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo down -v
```

## Environment variables

Copy `deploy/compose/.env.example` → `.env`. Key values:

| Variable | Purpose | Default |
| :--- | :--- | :--- |
| `AES_GATEWAY_API_KEYS` | `key:role` pairs | `aes-dev:agent` |
| `AES_GATEWAY_REPOSITORY_ADDR` | repository gRPC | `repository:9090` |
| `AES_GATEWAY_PROJECTION_ADDR` | projection gRPC | `projection:9090` |
| `AES_GATEWAY_REGISTRY_ADDR` | registry gRPC (federation) | `registry:9090` |
| `AES_PG_DSN` | PostgreSQL | `postgres://aes:aes@postgres:5432/aes?sslmode=disable` |

Full reference: [configuration-reference.md](configuration-reference.md).

## mTLS (optional)

To test mTLS between gRPC services:

```bash
./scripts/gen-mtls-certs.sh
docker compose -f deploy/compose/docker-compose.yaml \
  -f deploy/compose/docker-compose.mtls.yaml --profile dev up -d --build
```

The MCP endpoint `:8090` stays plain HTTP for local development.

## Next steps

- [Kubernetes / Helm](kubernetes-helm.md)
- [Observability](observability.md)
- [Cursor & IDE](../agents/cursor-and-ide.md)
