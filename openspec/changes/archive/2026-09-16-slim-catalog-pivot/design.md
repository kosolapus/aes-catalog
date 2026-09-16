# Design: Slim Catalog Pivot

## Target topology

```
Admin (Nuxt) → ontology :8181 / repository :8182 / registry :8186
                    └──────────── Postgres ────────────┘
registry → internal/federation (MCP/script sync, no Kafka invalidation)
```

Three catalog binaries remain. No Kafka, schema-registry, Redis, MinIO, gateway, interceptor, projection, validation, telemetry, experiment-agent.

## Write path (blocker)

Today `repository.proto` documents Kafka-only writes; Admin mutates via validation BFF (`status.post`, `ontology-refs.put`). After cut, repository MUST expose:

- `UpsertArtifact` / `UpdateArtifact`
- `TransitionStatus`
- `UpdateOntologyRefs`

Audit REST moves from validation binary onto repository (`internal/audit` already standalone).

## Extractions dependencies before delete

| From | To | Why |
| :--- | :--- | :--- |
| `internal/projection/embedder.go` | `internal/repository` or `internal/embedder` | reindex + seed |
| `gateway.NewBaselineBuiltins` | `internal/federation` | registry health/sync |

## Kafka removal in keep packages

- Delete `internal/repository/consumer.go` and lifecycle Kafka publisher.
- Registry `catalog_mirror` keeps direct PG upsert; drop `PublishArtifactPublished/Deprecated`.
- Cut `internal/ontology/schema_publisher.go` and `internal/registry/publisher.go`.

## Migrations

Squash to `000001_catalog.up.sql`: ontology, artifacts, versions, embeddings, audit, tool_sources, taxonomy. Drop `event_dedup`, review_queue, telemetry, projection_cache_stats, experiment_reports.

## Admin

Remove sessions / reviews / experiments / telemetry metrics. Index → `/artifacts`. Settings: keep reindex on repository; drop projection cache flush.

## Normative docs

Requirements live in OpenSpec (`openspec/changes/*` → archived `openspec/specs/*`). Mark TRS-AES-v2 and ADR-018 superseded in delta REMOVED; do not rewrite them in place. README/user docs: operational path only.
