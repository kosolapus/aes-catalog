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

### 3. Versioning

- **Semver:** `MAJOR.MINOR.PATCH`.
- `MAJOR` — breaking change in parameters_schema or behavior.
- `MINOR` — new parameters, backward-compatible behavior change.
- `PATCH` — metadata/fix without behavior change.
- Initial version: `0.1.0` (DRAFT/EXPERIMENTAL), `1.0.0` (first APPROVED).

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
| `DEPRECATED` | 90 days | — | Hard delete (archive to S3) |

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
- [E02-repository.md](../plan/epics/E02-repository.md)
- [E06-validation.md](../plan/epics/E06-validation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
