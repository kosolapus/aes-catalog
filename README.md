# AES Catalog Platform

Corporate catalog of agent resources: rules, skills, prompts, tools, OpenSpec
change sets, and versioned packages — with export to Cursor (and later other targets).

Normative requirements live in OpenSpec (`openspec/`). The former evolution TRS
([docs/trs/TRS-AES-v2.md](docs/trs/TRS-AES-v2.md)) is **superseded**.

## Stack

| Component | Role |
| :--- | :--- |
| Postgres + pgvector | Ontology, artifacts, embeddings, audit |
| `ontology` | Schema / entity types |
| `repository` | Artifact CRUD, status transitions, search |
| `registry` | Tool sources / federation mirror |
| Admin UI `:3001` | Operator console |

No Kafka, Redis, MinIO, gateway, or evolution runtime in this cut.

## Quick start

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
make seed-demo
# Admin UI: http://localhost:3001
# APIs: ontology :8081/:8181, repository :8082/:8182, registry :8086/:8186
```

```bash
make proto          # regenerate gRPC/REST stubs
make test-short     # unit tests (no Docker)
make coverage-gate  # service coverage gate
make build
```

## OpenSpec

Active change for the pivot: [`openspec/changes/slim-catalog-pivot/`](openspec/changes/slim-catalog-pivot/).
Collections / Package / Cursor export: `openspec/changes/catalog-collections-export/` (slice B).

## Docs

| Document | Description |
| :--- | :--- |
| [docs/user/README.md](docs/user/README.md) | User guides (RU / EN) |
| [docs/user/openapi.yaml](docs/user/openapi.yaml) | Admin REST OpenAPI |
| [openspec/](openspec/) | Normative specs and changes |

Historical ADRs under `docs/adr/` describe the former evolution platform; treat
them as archive unless referenced by an active OpenSpec requirement.
