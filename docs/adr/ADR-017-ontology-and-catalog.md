# ADR-017: Ontology as Schema Registry and Unified Catalog

> **Superseded (ontology & catalog sections):** see [ADR-019](ADR-019-ontology-graph-and-catalog-kinds.md) for graph model, catalog kinds, and federated tool typing.

## Status
Accepted

## Context
TRS §4.1–4.2 describe Ontology (schema registry) and Execution Repository (artifact catalog) as separate concerns. Implementation drift introduced parallel paths: baseline tools served from in-memory `BaselineTools()`, ontology rows duplicated artifact metadata, and federated tools lived only in the registry cache without repository rows.

Semantic remediation requires a single product model:
- **Ontology** defines types, relations, and taxonomy — not artifact instances.
- **Repository** is the unified catalog of all callable tool instances (baseline, evolved, federated).
- **Gateway** lists and executes tools from the repository, not from ad-hoc in-memory merges.
- **Projection** filters and ranks repository rows using ontology refs and relations.
- **Federation** mirrors external tool metadata into ontology + repository.

## Decision

### 1. Ontology = Schema Registry

Ontology service stores **schemas and taxonomy**, not artifact payloads:

| Entity | Storage | Purpose |
| :--- | :--- | :--- |
| `EntityType` | PostgreSQL (`entity_types`) | Named type definitions (DSL_TOOL, Skill, Routine, Reflex) with JSON Schema |
| Relations | PostgreSQL (`entity_relations`) | `requires`, `composed_of`, `evolves_to` between entity types |
| Taxonomy domains | PostgreSQL (`taxonomy_domains`, Wave 2) | Hierarchical domain labels for classification |

Ontology CRUD is admin-only (enforcement target: Wave 4, [ADR-010](ADR-010-security.md)).

### 2. Repository = Unified Catalog

Repository holds **all tool instances** agents can discover and call:

| Source | Row type | Status |
| :--- | :--- | :--- |
| Baseline seed (`static_seed_v2`) | `skill` artifacts | `APPROVED` |
| Evolution engine | Skill/Routine/Reflex candidates | lifecycle statuses per [ADR-008](ADR-008-artifact-lifecycle.md) |
| Tool federation | Federated artifact rows | `APPROVED` (synced from registry mirror) |

There is no separate "baseline tools" catalog outside the repository. Seed CLI reports `{created, updated, unchanged}` on upsert.

### 3. `ontology_refs` Convention

Every artifact carries `ontology_refs[]` — string tokens referencing ontology entries:

| Token pattern | Meaning | Example |
| :--- | :--- | :--- |
| `EntityType.name` | Primary entity type | `Skill`, `DSL_TOOL` |
| `domain.*` | Taxonomy domain from `taxonomy_domains` | `domain.devops`, `domain.data` |

Validation rules (Wave 2):
- `ValidateOntologyRefs` RPC rejects ingest when refs do not resolve to existing `EntityType` or `taxonomy_domains` rows.
- Repository Kafka consumer calls validation before persisting candidates and metadata updates.

Baseline seed sets `ontology_refs: ["DSL_TOOL"]` on static DSL tools and appropriate type + domain refs on skill artifacts.

### 4. Baseline Seed (`static_seed_v2`)

[`internal/seed/static_tools.go`](../../internal/seed/static_tools.go) (Wave 1):

1. Upsert ontology: ensure `DSL_TOOL` entity type and baseline taxonomy domains exist.
2. Upsert **APPROVED** skill artifacts into repository with correct `ontology_refs`, content hash, and metadata.
3. Idempotent: re-run updates metadata when seed definition changes; reports counts.

Gateway **must not** use in-memory `BaselineTools()` as the primary catalog source after Wave 1. A runtime handler map may remain for performance (direct dispatch by artifact ID).

### 5. Gateway: List and Call from Repository

| Operation | Source | Notes |
| :--- | :--- | :--- |
| `tools/list` | Projection → Repository | Context/budget filtering per [ADR-012](ADR-012-projection-caching.md) |
| `tools/call` | Repository artifact row → runtime executor | Skill/Routine interpreter; Reflex eval (Wave 1) |
| Federated tools | Repository row + registry cache | Composite name `{source_id}__{tool_name}` per [ADR-015](ADR-015-tool-federation-factory.md) |

### 6. Projection: Refs Filter + `composed_of` Expansion

Projection pipeline stages ([ADR-012](ADR-012-projection-caching.md)):

1. **Ontology filter (SQL pushdown):** match artifacts whose `ontology_refs` intersect the agent context domain/type set.
2. **`composed_of` expansion (mandatory, Wave 2):** for each matched artifact ref, expand one hop via ontology `ListRelations(composed_of)` and include composed entity types in the candidate set.
3. Vector search + status-priority ranking ([ADR-008](ADR-008-artifact-lifecycle.md)).

One-hop expansion is sufficient for Phase 1–4 scale; deeper traversal is out of scope.

### 7. Federation: Registry Mirror → Ontology + Repository

When Tool Registry syncs an external MCP source ([ADR-015](ADR-015-tool-federation-factory.md)):

1. Registry publishes `tool.source.updated` (Kafka).
2. Catalog mirror upserts federated tool definitions as ontology-compatible metadata.
3. Repository receives a **federated artifact row** (`APPROVED`, source attribution in metadata).
4. Gateway lists federated tools from repository rows; registry cache provides live call routing.

Federated rows participate in projection filtering like any other artifact.

## Consequences

### Positive
- Single source of truth for agents: repository catalog.
- Ontology remains a pure schema registry — no duplicate instance data.
- Baseline, evolved, and federated tools share lifecycle, provenance, and projection semantics.
- `ontology_refs` + `composed_of` enable context-aware tool discovery without hard-coded merges.

### Negative
- Seed and federation paths must stay idempotent — duplicate upsert logic to maintain.
- One-hop `composed_of` may miss deeply nested compositions — acceptable until scale demands more.
- Wave 1–2 migration removes in-memory baseline path — brief compatibility window during rollout.

## Alternatives Considered

| Alternative | Reason rejected |
| :--- | :--- |
| Keep in-memory `BaselineTools()` as primary | Drift from repository; dual catalog semantics |
| Store federated tools only in registry cache | No lifecycle, provenance, or projection parity |
| Ontology stores artifact instances | Violates schema-registry separation; duplicates repository |
| Unlimited `composed_of` graph traversal | Latency risk on projection hot path |

## References
- [TRS-AES-v2.md §4.1, §4.2, §4.5, §4.6](../trs/TRS-AES-v2.md)
- [ADR-005-storage-strategy.md](ADR-005-storage-strategy.md)
- [ADR-008-artifact-lifecycle.md](ADR-008-artifact-lifecycle.md)
- [ADR-012-projection-caching.md](ADR-012-projection-caching.md)
- [ADR-013-implementation-closure.md](ADR-013-implementation-closure.md)
- [ADR-015-tool-federation-factory.md](ADR-015-tool-federation-factory.md)

## Review History

| Date | Author | Change |
| :--- | :--- | :--- |
| 2026-07-03 | AES Team | Initial acceptance (Wave 0 semantic remediation) |
