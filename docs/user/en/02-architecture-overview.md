# Architecture Overview

Adaptive Execution Space (AES) is an event-driven tool orchestration platform for LLM agents. Agents connect to **one** MCP Gateway; the platform selects relevant tools, executes calls, and evolves artifacts from execution logs.

## High-level diagram

```mermaid
flowchart TB
    Agent[LLM Agent] -->|MCP HTTP :8090| Gateway[MCP Gateway]
    Gateway -->|tools/list| Projection[Projection Operator]
    Gateway -->|tools/call| Runtime[Execution Runtime]
    Gateway -->|agent.trace.completed| Kafka[(Kafka)]
    Projection --> Repository[Execution Repository]
    Projection --> Ontology[Ontology Registry]
    Projection --> Redis[(Redis Cache)]
    Kafka --> Interceptor[Log Interceptor]
    Interceptor --> Repository
    Interceptor -->|artifact.candidate.created| Kafka
    Kafka --> Validation[Validation Pipeline]
    Validation --> Repository
    Gateway -->|federated tools| Registry[Tool Registry]
    Registry -->|MCP HTTP / Script| External[External Sources]
    Repository --> PG[(PostgreSQL + pgvector)]
    Repository --> S3[(MinIO/S3)]
```

## Microservices

| Service | Purpose | Ports (compose demo) |
| :--- | :--- | :--- |
| **gateway** | MCP JSON-RPC, auth, trace publishing | HTTP `:8080`, MCP `:8090` |
| **ontology** | Entity types (`DSLTool`, `Skill`, `Routine`, `Reflex`) | HTTP `:8081`, REST `:8181`, gRPC `:9091` |
| **repository** | Artifact storage, embeddings, provenance | HTTP `:8082`, REST `:8182`, gRPC `:9095` |
| **projection** | Context-aware tool selection for agents | HTTP `:8083`, gRPC `:9093` |
| **interceptor** | Pattern mining from trace events | HTTP `:8084` |
| **validation** | Canary / sandbox / human review | HTTP `:8085`, REST reviews `:8185` |
| **registry** | External MCP and script federation | HTTP health `:8086`, REST `:8186`, gRPC `:9096` |

## Data flows

### 1. Agent tool invocation

1. The agent sends `tools/list` or `tools/call` to `http://localhost:8090/mcp` with `Authorization: Bearer aes-dev`.
2. Gateway authenticates and routes:
   - `tools/list` → Projection (gRPC) + cached federated tools from Registry;
   - `tools/call` → ArtifactExecutor (repository-backed) or FederatedExecutor for names like `{source_id}__{tool_name}`.
3. Gateway publishes `agent.trace.completed` to Kafka with `correlation_id` = MCP session id.

### 2. Artifact evolution

1. Interceptor consumes trace events and detects repeating call n-grams.
2. When a pattern is found, a candidate is created (`artifact.candidate.created`).
3. Validation Pipeline scores risk:
   - **low** → canary, `EXPERIMENTAL` status;
   - **medium** → sandbox Job;
   - **high** → human review queue (`/api/v1/reviews`).
4. After publication, Projection invalidates the Redis cache and starts offering the new tool.

### 3. External MCP federation

Tool Registry stores sources (`/api/v1/tool-sources/*`), syncs catalogs, and exposes tools with namespaced names `{source_id}__{tool_name}`. Gateway merges projected and federated tools in a single `tools/list`.

## REST API (admin / operator)

| Path | Service | Purpose |
| :--- | :--- | :--- |
| `/api/v1/ontology/*` | ontology | Entity type CRUD, relations, schema version |
| `/api/v1/artifacts/*` | repository | Browse and search artifacts |
| `/api/v1/reviews` | validation | Human review queue |
| `/api/v1/audit/events` | audit | Audit log (Phase 4; REST contract ready) |
| `/api/v1/tool-sources/*` | registry | External source CRUD, sync, health-check |

OpenAPI spec: [openapi.yaml](../openapi.yaml) (generate with `make openapi`).

## Kafka topics

| Topic | Producer | Consumer |
| :--- | :--- | :--- |
| `agent.trace.completed` | gateway | interceptor |
| `artifact.candidate.created` | interceptor | validation, repository |
| `artifact.validated` | validation | repository |
| `artifact.published` | validation | projection, repository |
| `artifact.deprecated` | repository | projection |
| `projection.feedback` | projection | interceptor |

## Security principles

- Agents **do not write** directly to Repository — only through the Validation Pipeline.
- Gateway RBAC: `agent`, `reviewer`, `admin` roles (API key or JWT).
- gRPC between services can use mTLS (Helm staging/prod).
- Sandbox validation isolates mutating artifacts in a dedicated container/K8s Job.

## Next steps

- [Docker Compose](deployment/docker-compose.md) — local setup
- [Tools overview](tools/overview.md) — tool types
- [Cursor & IDE](agents/cursor-and-ide.md) — connect an agent

## References

- [TRS-AES-v2.md](../../trs/TRS-AES-v2.md) — full specification
- [runbook.md](../../runbook.md) — operational procedures
