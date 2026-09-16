# ADR-008: Статусная модель и версионирование артефактов

## Status
Accepted

## Context
Артефакты AES проходят lifecycle от автоматически сгенерированного черновика до production-ready инструмента. Нужна формальная модель:
- статусов и допустимых переходов;
- версионирования (semver);
- content-addressing (SHA-256);
- политик устаревания.

## Decision

### 1. Status Model

```
                    ┌──────────┐
                    │  DRAFT   │ ← Interceptor creates
                    └────┬─────┘
                         │ validation routed
              ┌──────────┼──────────┐
              ▼          ▼          ▼
     ┌────────────┐ ┌─────────┐ ┌──────────────┐
     │EXPERIMENTAL│ │ VERIFIED│ │   REJECTED   │
     │  (canary)  │ │(sandbox)│ │   (terminal) │
     └─────┬──────┘ └────┬────┘ └──────────────┘
           │             │ human review (high risk)
           │             ▼
           │      ┌──────────┐
           │      │ APPROVED │
           │      └────┬─────┘
           │           │
           └─────┬─────┘
                 │ TTL / LRU / manual
                 ▼
          ┌────────────┐
          │ DEPRECATED │
          └────────────┘
```

### 2. Transition Rules

| From | To | Trigger | Actor |
| :--- | :--- | :--- | :--- |
| — | `DRAFT` | `artifact.candidate.created` | Interceptor |
| `DRAFT` | `EXPERIMENTAL` | Canary validation pass | Validation (auto) |
| `DRAFT` | `VERIFIED` | Sandbox validation pass | Validation (auto) |
| `DRAFT` | `REJECTED` | Validation fail / human reject | Validation / Human |
| `EXPERIMENTAL` | `VERIFIED` | Canary metrics OK after N uses | Validation (auto) |
| `EXPERIMENTAL` | `DEPRECATED` | error_rate > threshold | Validation (auto) |
| `VERIFIED` | `APPROVED` | Human review approve | Human Reviewer |
| `VERIFIED` | `REJECTED` | Human review reject | Human Reviewer |
| `APPROVED` | `DEPRECATED` | Manual / TTL / replaced by newer version | Admin / System |
| `EXPERIMENTAL` | `DEPRECATED` | TTL expired (default 30 days) | Repository (auto) |
| `DRAFT` | `DEPRECATED` | TTL expired (default 7 days) | Repository (auto) |

**Forbidden transitions (no backward degrade):**
- `APPROVED` → `VERIFIED`, `EXPERIMENTAL`, or `DRAFT` — demotion must go through `DEPRECATED`.
- Any transition that lowers trust level without explicit deprecation is rejected at the API layer.

**Admin transitions (Wave 3):** status changes initiated by admin/reviewer flow through Validation service → Kafka (`TransitionArtifactStatus`), not direct SQL. Repository consumer applies `UpdateStatus`, writes `promotion_history`, and triggers audit ([ADR-009](ADR-009-validation-orchestration.md), [ADR-010](ADR-010-security.md)).

### 3. Versioning

- **Semver:** `MAJOR.MINOR.PATCH`.
- `MAJOR` — breaking change in parameters_schema or behavior.
- `MINOR` — new parameters, backward-compatible behavior change.
- `PATCH` — metadata/fix without behavior change.
- Initial version: `0.1.0` (DRAFT/EXPERIMENTAL).
- **First APPROVED bump:** on the first transition to `APPROVED`, version is set to `1.0.0` (major release of a production-ready artifact). Subsequent APPROVED revisions follow semver rules above.

### 4. Content Addressing

- `content_hash = SHA-256(canonical_json(content))`.
- Same hash → dedup (no new version created).
- Different hash → new version appended to `artifact_versions`.

### 5. Lifecycle Policies (Repository)

| Status | TTL | LRU Max | Action on Expiry |
| :--- | :--- | :--- | :--- |
| `DRAFT` | 7 days | — | → `DEPRECATED` |
| `EXPERIMENTAL` | 30 days | 1000 active | → `DEPRECATED` if unused |
| `VERIFIED` | — | — | No auto-expiry |
| `APPROVED` | — | — | No auto-expiry |
| `DEPRECATED` | 90 days | — | Hard delete after archive (see §6) |

### 6. Hard Delete and Archive Policy

Before any `DELETE FROM artifacts WHERE status = DEPRECATED` (lifecycle sweep, Wave 3):

1. Export artifact JSON + all `artifact_versions` + provenance chain to MinIO bucket `aes-archives/{artifact_id}/{timestamp}.json`.
2. Verify upload success.
3. Only then execute PostgreSQL hard delete.

Active artifacts (`DRAFT` through `APPROVED`) are retained without TTL. `DEPRECATED` rows are purged 90 days after deprecation, **after** archive.

Lifecycle sweep **must** use `UpdateStatus` + unified audit writer + `promotion_history` — not raw SQL status updates ([ADR-013](ADR-013-implementation-closure.md) §11, §14).

## Consequences

### Positive
- Clear, auditable lifecycle for every artifact.
- Auto-deprecation prevents repository bloat.
- Content-addressing enables dedup and integrity verification.
- Status drives Projection ranking (APPROVED > VERIFIED > EXPERIMENTAL).

### Negative
- Complex transition matrix — must be thoroughly tested.
- TTL policies may deprecate useful EXPERIMENTAL artifacts — mitigated by promotion to VERIFIED.
- Semver enforcement adds validation overhead on write.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Flat status (active/inactive) | No granularity for validation levels |
| Git-like branching | Overkill for artifact lifecycle |
| No auto-deprecation | Repository grows unbounded |

## References
- [TRS-AES-v2.md §5.1](../trs/TRS-AES-v2.md)
- [ADR-005-storage-strategy.md](ADR-005-storage-strategy.md) — `aes-archives` bucket
- [ADR-009-validation-orchestration.md](ADR-009-validation-orchestration.md) — admin transitions
- [ADR-013-implementation-closure.md](ADR-013-implementation-closure.md) — archive, lifecycle admin
- [ADR-017-ontology-and-catalog.md](ADR-017-ontology-and-catalog.md)
- [E02-repository.md](../plan/epics/E02-repository.md)
- [E06-validation.md](../plan/epics/E06-validation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
| 2026-07-03 | AES Team | Archive-before-delete, APPROVED 1.0.0 bump, admin transitions, no backward degrade |
