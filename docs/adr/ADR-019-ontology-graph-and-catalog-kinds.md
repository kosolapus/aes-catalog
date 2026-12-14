# ADR-019: Ontology Graph, Catalog Kinds, and Artifact Hierarchy

## Status
Accepted — supersedes the ontology and catalog sections of [ADR-017](ADR-017-ontology-and-catalog.md).

## Context

ADR-017 conflated three distinct structures:

1. **Task-context taxonomy** (`taxonomy_domains`) — hierarchical labels for `ontology_refs` (`domain.*`, `stack.*`, …).
2. **Schema graph** (`entity_types` + `entity_relations`) — typed cross-links (`requires`, `composed_of`, `evolves_to`) between entity types.
3. **Catalog instances** (repository artifacts) — executable rows agents discover via projection.

Implementation drift added further confusion:

- Admin showed `taxonomy_domains` as an “ontology tree”, which cannot represent cross-type relations.
- Federated MCP tools were mirrored as `type=skill` (then briefly `type=reflex`) although they are **atomic callables** with no step sequence and no evolution lineage.

## Decision

### 1. Three layers (do not merge in UI or storage)

| Layer | Store | Operator view | Agent use |
| :--- | :--- | :--- | :--- |
| **Taxonomy** | `taxonomy_domains` | Domain editor (flat/hierarchical list, not “the ontology”) | `ontology_refs` tokens for task context |
| **Ontology graph** | `entity_types`, `entity_relations` | **Graph** of nodes and typed edges | Projection `composed_of` expansion, validation |
| **Catalog** | `artifacts` | Artifacts tabs by kind | `tools/list`, `tools/call` |

### 2. Artifact hierarchy (repository `type` + `content.catalog_kind`)

Evolution chain (task-driven only):

```
Tool  →  (observed usage)  →  Skill  →  (confirmations)  →  Routine  →  (confirmations)  →  Reflex
```

| Concept | `artifact.type` | `content.catalog_kind` | Content | Origin |
| :--- | :--- | :--- | :--- | :--- |
| **Tool** | `tool` | `baseline_dsl` / `federated_tool` | Schema + dispatch metadata; **no `steps[]`** | Static seed or federation sync |
| **Skill** | `skill` | `evolved_skill` | Non-empty `steps[]` — repeatable workflow | Session evolution / interceptor synthesis |
| **Routine** | `routine` | `routine` | Same `steps[]` as parent skill | Skill promoted after N successful runs |
| **Reflex** | `reflex` | `reflex` | Compiled eval body | **Only** from a confirmed routine |

**Rules:**

- Auto-imported federated MCP tools are **`type=tool`**. They do **not** describe any routine, skill, or reflex lineage.
- Baseline DSL builtins (`fetch`, `parse`, …) are **`type=tool`**, not skill/reflex.
- If an artifact has no `steps[]`, it MUST NOT be `type=skill` or `type=routine`.
- **Reflex MUST NOT** be created by federation sync or static seed — only by compiling a confirmed routine (`ReflexFromRoutine`).
- Integration skills that wrap federated tools remain `type=skill`, `catalog_kind=evolved_skill`, with `steps[{tool: …}]` — that is the operator-authored repeatable sequence.

### 3. Ontology graph API

`GET /api/v1/ontology/graph` returns all entity types and relations for operator visualization and tooling. Taxonomy domains are excluded from this graph.

### 4. Admin UX

- **Ontology → Graph** — primary view (nodes = entity types, edges = relation types).
- **Ontology → Schemas** — CRUD entity types and per-type relations.
- **Ontology → Domains** — task-context taxonomy only.
- **Artifacts → Tools** tab lists `type=tool` rows (baseline + federated).
- Page title appears **once** in the shell navbar, not duplicated in page body.

## Consequences

### Positive
- Federated and baseline primitives are semantically distinct from skills and reflexes.
- Reflex lineage is unambiguous: routine confirmation only.
- Operator sees the real cross-linked schema graph.

### Negative
- Migration `000014` rewrites federated/baseline rows to `type=tool`.
- Proto and API consumers must handle `ARTIFACT_TYPE_TOOL`.

## References
- [ADR-015](ADR-015-tool-federation-factory.md) — federation mirror
- [ADR-017](ADR-017-ontology-and-catalog.md) — superseded sections
- [ADR-018](ADR-018-task-driven-evolution-e2e.md) — task context taxonomy

## Review History

| Date | Author | Change |
| :--- | :--- | :--- |
| 2026-07-06 | Platform | Initial acceptance |
| 2026-07-06 | Platform | Add `tool` type; reflex only from routine confirmation |
