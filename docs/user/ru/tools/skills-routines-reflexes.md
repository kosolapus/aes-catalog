# Skills, Routines и Reflexes

Три уровня процедурных артефактов в AES — от простых одношаговых Skills до auto-generated Reflexes.

## Сравнение

| Тип | Сложность | Создание | Risk default |
| :--- | :--- | :--- | :--- |
| **Skill** | Одно действие | Успешная задача / manual | medium |
| **Routine** | Multi-step graph | Подтверждения Skill / manual | medium–high |
| **Reflex** | Compiled pattern | Подтверждения Routine / static seed | low |

## Skill

Одношаговая процедура с typed parameters.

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

Композиция нескольких tools/skills с control flow.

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

Ontology relation: `composed_of` связывает Routine с component tools.

## Reflex

Скомпилированный паттерн — результат **лестницы session evolution** (ADR-018). Static DSL tools после seed — approved Skills.

Путь по умолчанию (Gateway `SessionEvolutionEngine`):

```
aes_task_end success  →  Skill candidate
Skill invoked N×      →  Routine promotion
Routine stable N×     →  Reflex compilation
Reflex failures N×    →  decompose → Routine (parent verified)
```

Legacy interceptor (`AES_EVOLUTION_LEGACY_MINER=1`) — только для regression.

## Ontology types

CRUD через REST:

```bash
curl http://localhost:8181/api/v1/ontology/entity-types
curl http://localhost:8181/api/v1/ontology/relations
```

Entity kinds: `DSLTool`, `Skill`, `Routine`, `Reflex`.

Relations: `requires`, `composed_of`, `evolves_to`.

## Lifecycle и validation

| Risk | Validation mode | Result status |
| :--- | :--- | :--- |
| low | Canary | `experimental` → auto-promote or rollback |
| medium | Sandbox Job | `verified` |
| high | Human review | `approved` / `rejected` |

Review queue: `GET /api/v1/reviews`

Admin UI (http://localhost:3001) показывает call graph, diff параметров, verdict buttons.

## Projection priority

При ranking в projection:

```
APPROVED > VERIFIED > EXPERIMENTAL > DRAFT (hidden)
```

Feedback loop: выбор tool из offered set учитывается в метриках evolution (`tool.selected.in_offered`).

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

## Ссылки

- [Seeding & evolution](seeding-and-evolution.md)
- [ADR-008 Artifact lifecycle](../../adr/ADR-008-artifact-lifecycle.md)
- [TRS §4.2–4.5](../../trs/TRS-AES-v2.md)
