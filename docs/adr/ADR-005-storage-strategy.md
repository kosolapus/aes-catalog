# ADR-005: Стратегия хранения данных

## Status
Accepted

## Context
AES хранит разнородные данные:
- Структурированные метаданные артефактов (relational, queryable).
- Семантические эмбеддинги (vector search).
- Исходный код рефлексов (binary blobs).
- Онтологические схемы (JSON documents).
- Event dedup records (key-value, TTL).

Исходное ТЗ предлагало PostgreSQL + pgvector/Qdrant + S3. Отдельная Vector DB добавляет operational overhead.

## Decision

| Data Type | Storage | Justification |
| :--- | :--- | :--- |
| Artifact metadata, versions, provenance | **PostgreSQL 16** | ACID, complex queries, joins |
| Semantic embeddings | **pgvector** (extension) | Достаточно для 10K-100K vectors; один DB engine |
| Reflex source code | **MinIO / S3** | Binary blobs, content-addressable (SHA-256 key) |
| Ontology schemas | **PostgreSQL JSONB** | Schema validation + relational queries |
| Event dedup records | **PostgreSQL** (table with TTL) | Idempotency without extra store |
| Projection cache | **Redis 7** | Sub-ms reads, TTL, pub/sub for invalidation |

### PostgreSQL Schema (high-level)

```
artifacts          — id, type, status, version, content_hash, metadata JSONB, ontology_refs
artifact_versions  — artifact_id, version, content_hash, created_at
artifact_embeddings — artifact_id, embedding vector(1536), model_version
provenance         — artifact_id, source_session_id, parent_artifact_id
promotion_history  — artifact_id, from_status, to_status, actor, reason, trigger, created_at
entity_types       — id, name, schema JSONB, version
entity_relations   — from_id, to_id, relation_type
taxonomy_domains   — name, parent, description (Wave 2)
event_dedup        — event_id, processed_at (TTL index)
audit_log          — id, actor, action, resource_type, resource_id, payload JSONB, created_at
tool_sources       — registry federated source metadata (sync state, health)
telemetry_sessions — session_id, agent_id, started_at, metadata JSONB
telemetry_events   — session_id, event_type, payload JSONB, created_at
```

### MinIO Buckets

```
aes-reflexes/      — {content_hash}.tar.gz
aes-sandbox-logs/  — {job_id}/output.log (TTL 7 days)
aes-archives/      — {artifact_id}/{timestamp}.json (deprecated artifact exports before PG purge)
```

### Retention Policy

| Data class | Retention |
| :--- | :--- |
| Active artifacts (DRAFT → APPROVED) | Unlimited |
| DEPRECATED artifacts | 90 days in PostgreSQL, then hard delete **after** archive to `aes-archives/` |
| Archived exports (`aes-archives/`) | Operator-defined; default indefinite |
| Sandbox logs | 7 days |
| Telemetry sessions/events | Configurable; default 30 days |
| Audit log | Indefinite (compliance) |

## Consequences

### Positive
- Один relational engine (PostgreSQL) вместо PG + Qdrant — проще ops.
- pgvector достаточен для NFR (10K artifacts, < 50ms search).
- Content-addressable storage для рефлексов — dedup by hash.
- Redis только для hot cache — minimal dependency.

### Negative
- pgvector performance degrades > 1M vectors — revisit if scale demands.
- MinIO adds S3-compatible layer (acceptable; same API for AWS S3 in prod).
- JSONB queries slower than dedicated document DB — acceptable for ontology scale.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Qdrant / Pinecone (dedicated Vector DB) | Extra service to operate; pgvector sufficient for Phase 1-4 scale |
| MongoDB for artifacts | Weaker consistency guarantees; team expertise in PG |
| Embedded SQLite per service | No shared queries; complicates Repository as central store |

## References
- [TRS-AES-v2.md §4.2, §5](../trs/TRS-AES-v2.md)
- [ADR-008-artifact-lifecycle.md](ADR-008-artifact-lifecycle.md) — archive-before-delete
- [ADR-013-implementation-closure.md](ADR-013-implementation-closure.md)
- [ADR-016-telemetry-read-model-admin-ui-v2.md](ADR-016-telemetry-read-model-admin-ui-v2.md)
- [ADR-017-ontology-and-catalog.md](ADR-017-ontology-and-catalog.md)
- [E02-repository.md](../plan/epics/E02-repository.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
| 2026-07-03 | AES Team | audit_log, tool_sources, telemetry, taxonomy_domains, aes-archives, retention |
