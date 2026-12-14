# E02 — Execution Repository

| Поле | Значение |
| :--- | :--- |
| **Phase** | 1 |
| **Зависимости** | E00, E01 |
| **ADR** | [ADR-005](../adr/ADR-005-storage-strategy.md), [ADR-008](../adr/ADR-008-artifact-lifecycle.md) |
| **Сервис** | `aes-repository` |
| **Оценка** | 3-4 недели |

## DoR Эпика

- [x] E00, E01 Done
- [x] ADR-005, ADR-008 accepted
- [x] Proto: `api/repository/v1/repository.proto`, `api/events/v1/artifact.proto`

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E02-AC-1 | GetArtifact возвращает artifact по ID с metadata | integration: TestGetArtifact |
| E02-AC-2 | ListArtifacts фильтрует по status, type, ontology_ref | integration: TestListArtifactsFilter |
| E02-AC-3 | SearchByEmbedding возвращает top-K similar artifacts | integration: TestVectorSearch |
| E02-AC-4 | Kafka consumer upsert artifact on artifact.candidate.created | integration: TestKafkaUpsert |
| E02-AC-5 | Version auto-created on content change; SHA-256 stored | unit: TestVersioning |
| E02-AC-6 | Provenance chain recorded and queryable | unit: TestProvenance |
| E02-AC-7 | DRAFT artifacts auto-deprecated after TTL (7 days) | integration: TestDraftTTL |
| E02-AC-8 | Reflex code stored/retrieved from MinIO | integration: TestReflexStorage |
| E02-AC-9 | Coverage ≥ 80% | CI coverage report |

---

## F01 — Artifact Domain Model

**Описание:** Core domain model для артефактов.

### E02-F01-T01: Proto definition — RepositoryService + Artifact model

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F02 done |
| **TDD** | Contract: `TestRepositoryServiceProto`, `TestArtifactModelFields` |
| **AC** | Proto with GetArtifact, ListArtifacts, SearchByEmbedding, GetVersionHistory |
| **Зависимости** | E00 |

### E02-F01-T02: Domain model — Artifact, Version, Provenance

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; ADR-008 status model |
| **TDD** | `TestArtifactValidation`, `TestStatusTransitions`, `TestContentHash`, `TestSemverValidation`, `TestProvenanceChain` |
| **AC** | Go structs with validation; status enum; content_hash = SHA-256; semver parsing |
| **Зависимости** | T01 |

### E02-F01-T03: DB migration — artifacts schema

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done; ADR-005 schema |
| **TDD** | `TestArtifactsMigrationUpDown` |
| **AC** | Tables: artifacts, artifact_versions, artifact_embeddings, provenance, event_dedup; pgvector extension enabled |
| **Зависимости** | T02, E00-F04-T02 |

---

## F02 — Artifact Read API (gRPC + REST)

**Описание:** Read-only API для получения артефактов.

### E02-F02-T01: Repository layer — Artifact CRUD (PostgreSQL)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | F01-T03 done |
| **TDD** | `TestCreateArtifact`, `TestGetArtifact`, `TestListArtifacts`, `TestListArtifactsByStatus`, `TestListArtifactsByType`, `TestListArtifactsByOntologyRef`, `TestArtifactNotFound` |
| **AC** | PG repository with JSONB metadata, status index, type index |
| **Зависимости** | F01-T03 |

### E02-F02-T02: gRPC handler — Read endpoints

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestGRPCGetArtifact`, `TestGRPCListArtifacts`, `TestGRPCGetVersionHistory` |
| **AC** | gRPC handlers for GetArtifact, ListArtifacts (with filters), GetVersionHistory |
| **Зависимости** | T01 |

### E02-F02-T03: REST read endpoints (grpc-gateway)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T02 done |
| **TDD** | `TestRESTGetArtifact`, `TestRESTListArtifacts` |
| **AC** | GET /v1/artifacts/{id}, GET /v1/artifacts?status=&type=&ontology_ref= |
| **Зависимости** | T02 |

---

## F03 — Vector Search (pgvector)

**Описание:** Семантический поиск артефактов по эмбеддингам.

### E02-F03-T01: Embedding storage and indexing

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T03 done |
| **TDD** | `TestStoreEmbedding`, `TestSearchByEmbedding`, `TestSearchTopK`, `TestSearchWithThreshold` |
| **AC** | pgvector cosine similarity search; top-K results; similarity threshold filter |
| **Зависимости** | F01-T03 |

### E02-F03-T02: gRPC SearchByEmbedding handler

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestGRPCSearchByEmbedding` |
| **AC** | SearchByEmbedding gRPC endpoint with query vector, top_k, threshold params |
| **Зависимости** | T01 |

---

## F04 — Versioning & Content Addressing

**Описание:** Автоматическое версионирование и SHA-256 content hashing.

### E02-F04-T01: Version management

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | `TestAutoVersionOnChange`, `TestNoVersionOnSameHash`, `TestGetVersionHistory`, `TestSemverIncrement` |
| **AC** | New version created only when content_hash differs; semver auto-increment |
| **Зависимости** | F01-T02, F02-T01 |

### E02-F04-T02: Content hash computation

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | F01-T02 done |
| **TDD** | `TestContentHashDeterministic`, `TestContentHashChanges`, `TestDeduplicationByHash` |
| **AC** | SHA-256 of canonical JSON; same hash → no new version |
| **Зависимости** | F01-T02 |

---

## F05 — Provenance Tracking

**Описание:** Запись цепочки происхождения артефактов.

### E02-F05-T01: Provenance repository

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | `TestRecordProvenance`, `TestGetProvenanceChain`, `TestProvenanceMultipleSessions` |
| **AC** | Record source_session_id, parent_artifact_id, created_by; queryable chain |
| **Зависимости** | F01-T02, F02-T01 |

---

## F06 — Kafka Event Consumer (Write Path)

**Описание:** Запись артефактов через Kafka events (не direct API).

### E02-F06-T01: Event consumer — artifact.candidate.created

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | F02-T01 done; E00-F03-T03 kafka lib |
| **TDD** | `TestConsumeCandidateCreated`, `TestConsumeCandidateUpsert`, `TestConsumeDuplicateEventId`, `TestConsumeInvalidPayload` |
| **AC** | Consumer upserts artifact with status DRAFT; idempotent by event_id; DLQ on invalid |
| **Зависимости** | F02-T01, E00-F03-T03 |

### E02-F06-T02: Event consumer — artifact.validated + artifact.published

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; ADR-008 transitions |
| **TDD** | `TestConsumeValidated`, `TestConsumePublished`, `TestStatusTransition` |
| **AC** | Consumer updates artifact status per ADR-008 transition rules |
| **Зависимости** | T01 |

---

## F07 — Lifecycle Management (TTL/LRU)

**Описание:** Автоматическое устаревание арtefactов.

### E02-F07-T01: TTL policy engine

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-008 lifecycle policies |
| **TDD** | `TestDraftTTLExpiry`, `TestExperimentalTTLExpiry`, `TestApprovedNoExpiry`, `TestDeprecatedHardDelete` |
| **AC** | Background job: DRAFT > 7d → DEPRECATED; EXPERIMENTAL > 30d unused → DEPRECATED; DEPRECATED > 90d → archive to S3 + delete |
| **Зависимости** | F02-T01 |

---

## F08 — Reflex Code Storage (MinIO)

**Описание:** Хранение исходного кода рефлексов в object storage.

### E02-F08-T01: MinIO client wrapper

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F04-T01 MinIO in compose |
| **TDD** | `TestStoreReflexCode`, `TestRetrieveReflexCode`, `TestContentAddressedKey`, `TestReflexNotFound` |
| **AC** | Store/retrieve by content_hash key; bucket: aes-reflexes |
| **Зависимости** | E00-F04-T01 |

---

## F09 — Service Integration

### E02-F09-T01: Wire service main.go

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | All F01-F08 done |
| **TDD** | `TestRepositoryServiceStartup`, `TestRepositoryHealthCheck`, `TestRepositoryKafkaConsumer` |
| **AC** | cmd/repository/main.go wires config, PG, MinIO, Kafka consumer, gRPC, REST, lifecycle job, observability |
| **Зависимости** | F01-F08 |
