# Skills, Routines & Reflexes

Three levels of procedural artifacts in AES — from simple single-step Skills to auto-generated Reflexes.

## Comparison

| Type | Complexity | Creation | Default risk |
| :--- | :--- | :--- | :--- |
| **Skill** | Single action | Task success / manual | medium |
| **Routine** | Multi-step graph | Skill confirmations / manual | medium–high |
| **Reflex** | Compiled pattern | Routine confirmations / static seed | low |

## Skill

Single-step procedure with typed parameters.

```json
{
  "type": "skill",
  "name": "http_get_json",
  "ontology_refs": ["domain.web", "action.read"],
  "parameters_schema": {
    "type": "object",
    "properties": {"url": {"type": "string"}},
    "required": ["url"]
  },
  "content": {
    "steps": [{"tool": "fetch", "args": {"url": "{{url}}"}}]
  }
}
```

## Routine

Composition of multiple tools/skills with control flow.

```json
{
  "type": "routine",
  "name": "fetch_and_parse_json",
  "content": {
    "steps": [
      {"tool": "fetch", "output": "raw"},
      {"tool": "parse", "args": {"body": "{{raw.content}}", "format": "json"}}
    ]
  }
}
```

Ontology relation: `composed_of` links Routine to component tools.

## Reflex

Compiled pattern — output of the **session evolution ladder** (ADR-018). Static DSL tools (`echo`, `fetch`, …) are stored as approved Skills after seed.

Default evolution path (Gateway `SessionEvolutionEngine`):

```
aes_task_end success  →  Skill candidate
Skill invoked N×      →  Routine promotion
Routine stable N×     →  Reflex compilation
Reflex failures N×    →  decompose back to Routine (parent verified)
```

Legacy interceptor n-gram mining (`AES_EVOLUTION_LEGACY_MINER=1`) remains for regression only.

## Ontology types

CRUD via REST:

```bash
curl http://localhost:8181/api/v1/ontology/entity-types
curl http://localhost:8181/api/v1/ontology/relations
```

Entity kinds: `DSLTool`, `Skill`, `Routine`, `Reflex`.

Relations: `requires`, `composed_of`, `evolves_to`.

## Lifecycle and validation

| Risk | Validation mode | Result status |
| :--- | :--- | :--- |
| low | Canary | `experimental` → auto-promote or rollback |
| medium | Sandbox Job | `verified` |
| high | Human review | `approved` / `rejected` |

Review queue: `GET /api/v1/reviews`

Admin UI (http://localhost:3001) shows call graph, parameter diff, verdict buttons.

## Projection priority

When ranking in projection:

```
APPROVED > VERIFIED > EXPERIMENTAL > DRAFT (hidden)
```

Feedback loop: when an agent selects a tool that was in the offered set, Gateway records selection for evolution metrics (`tool.selected.in_offered`).

## Browse artifacts

```bash
curl "http://localhost:8182/api/v1/artifacts?status=approved&type=skill"
curl "http://localhost:8182/api/v1/artifacts/{id}"
```

## Deprecation

```bash
# via SQL (runbook) or publish artifact.deprecated event
# artifact disappears from projection after cache TTL invalidation
```

## References

- [Seeding & evolution](seeding-and-evolution.md)
- [ADR-008 Artifact lifecycle](../../adr/ADR-008-artifact-lifecycle.md)
- [TRS §4.2–4.5](../../trs/TRS-AES-v2.md)
