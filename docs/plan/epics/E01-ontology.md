# E01 — Ontology & Schema Registry

| Поле | Значение |
| :--- | :--- |
| **Phase** | 1 |
| **Зависимости** | E00 |
| **ADR** | [ADR-004](../adr/ADR-004-contract-first-api.md), [ADR-005](../adr/ADR-005-storage-strategy.md) |
| **Сервис** | `aes-ontology` |
| **Оценка** | 2-3 недели |

## DoR Эпика

- [x] E00 Done (shared libs, infra, proto tooling)
- [x] ADR-004, ADR-005 accepted
- [x] Proto: `api/ontology/v1/ontology.proto` defined

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E01-AC-1 | CRUD entity types (DSLTool, Skill, Routine, Reflex) via gRPC | integration: TestEntityTypeCRUD |
| E01-AC-2 | Relations (requires, composed_of, evolves_to) создаются и queryable | integration: TestRelations |
| E01-AC-3 | ValidateMetadata отклоняет invalid metadata по schema | unit: TestValidateMetadata |
| E01-AC-4 | Schema versioning: GetSchemaVersion возвращает текущую версию | unit: TestSchemaVersioning |
| E01-AC-5 | REST admin API работает (grpc-gateway) | integration: TestRESTAdminAPI |
| E01-AC-6 | Coverage ≥ 80% | CI coverage report |

---

## F01 — Entity Type CRUD

**Описание:** CRUD операции для типов сущностей онтологии.

### E01-F01-T01: Proto definition — OntologyService

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F02-T03 done |
| **TDD** | Contract: `TestOntologyServiceProtoCompile`, `TestCreateEntityTypeRequestFields` |
| **AC** | `api/ontology/v1/ontology.proto` with CreateEntityType, GetEntityType, ListEntityTypes, UpdateEntityType, DeleteEntityType |
| **Зависимости** | E00 |

### E01-F01-T02: Domain model — EntityType

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestEntityTypeValidation`, `TestEntityTypeKindEnum`, `TestEntityTypeSchemaJSON` |
| **AC** | Go struct with validation; kinds: DSLTool, Skill, Routine, Reflex |
| **Зависимости** | T01 |

### E01-F01-T03: Repository layer — EntityType CRUD (PostgreSQL)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done; E00-F04-T02 migrations |
| **TDD** | `TestCreateEntityType`, `TestGetEntityType`, `TestListEntityTypes`, `TestUpdateEntityType`, `TestDeleteEntityType`, `TestEntityTypeNotFound` |
| **AC** | PG repository with JSONB schema storage; integration tests with testcontainers |
| **Зависимости** | T02, E00-F04-T02 |

### E01-F01-T04: gRPC handler — EntityType CRUD

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T03 done |
| **TDD** | `TestGRPCEntityTypeCRUD` (integration with testcontainers PG) |
| **AC** | gRPC handlers delegate to repository; proper error codes |
| **Зависимости** | T03 |

---

## F02 — Entity Relations

**Описание:** Управление отношениями между типами сущностей.

### E01-F02-T01: Domain model — Relation

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | F01-T02 done |
| **TDD** | `TestRelationTypes`, `TestRelationValidation`, `TestCircularRelationDetection` |
| **AC** | Relation types: requires, composed_of, evolves_to; validation prevents invalid relations |
| **Зависимости** | F01-T02 |

### E01-F02-T02: Repository layer — Relation CRUD

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestCreateRelation`, `TestGetRelationsByEntity`, `TestDeleteRelation`, `TestRelationDuplicate` |
| **AC** | PG repository; foreign key to entity_types |
| **Зависимости** | T01, F01-T03 |

### E01-F02-T03: gRPC handler — Relation CRUD + query

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T02 done |
| **TDD** | `TestGRPCRelationCRUD`, `TestGRPCGetRelatedEntities` |
| **AC** | CreateRelation, GetRelations, ListRelationsByEntity gRPC endpoints |
| **Зависимости** | T02 |

---

## F03 — Schema Validation & Versioning

**Описание:** Валидация метаданных артефактов и версионирование схемы.

### E01-F03-T01: JSON Schema validator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | `TestValidateValidMetadata`, `TestValidateMissingRequired`, `TestValidateWrongType`, `TestValidateUnknownEntityType` |
| **AC** | ValidateMetadata gRPC endpoint; validates artifact metadata against entity type schema |
| **Зависимости** | F01-T02 |

### E01-F03-T02: Schema versioning

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestSchemaVersionIncrement`, `TestGetSchemaVersion`, `TestBackwardCompatibility` |
| **AC** | GetSchemaVersion returns current semver; schema changes increment version |
| **Зависимости** | T01 |

---

## F04 — REST Admin API

**Описание:** REST endpoints через grpc-gateway для admin UI/CLI.

### E01-F04-T01: grpc-gateway setup

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T04, F02-T03, F03 done |
| **TDD** | `TestRESTCreateEntityType`, `TestRESTListEntityTypes`, `TestRESTCreateRelation` |
| **AC** | REST endpoints: GET/POST /v1/entity-types, GET/POST /v1/relations, GET /v1/schema/version |
| **Зависимости** | F01-T04, F02-T03, F03-T01 |

---

## F05 — Service Integration

**Описание:** Сборка сервиса, Docker, compose integration.

### E01-F05-T01: Wire service main.go

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | All F01-F04 done |
| **TDD** | `TestOntologyServiceStartup`, `TestOntologyHealthCheck` |
| **AC** | cmd/ontology/main.go wires config, PG, gRPC, REST, observability |
| **Зависимости** | F01-F04 |

### E01-F05-T02: DB migration for ontology tables

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | F01-T03 done |
| **TDD** | `TestOntologyMigrationUpDown` |
| **AC** | Migration creates entity_types, entity_relations tables |
| **Зависимости** | F01-T03 |
