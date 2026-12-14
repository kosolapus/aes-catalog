# E04 — Projection Operator

| Поле | Значение |
| :--- | :--- |
| **Phase** | 1 (partial), 4 (full optimization) |
| **Зависимости** | E00, E01, E02 |
| **ADR** | [ADR-005](../adr/ADR-005-storage-strategy.md), [ADR-012](../adr/ADR-012-projection-caching.md) |
| **Сервис** | `aes-projection` |
| **NFR** | p99 latency < 50ms при 10 000 артефактов |
| **Оценка** | 3-4 недели |

## DoR Эпика

- [x] E00, E01, E02 Done
- [x] ADR-012 accepted
- [x] Proto: `api/projection/v1/projection.proto`

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E04-AC-1 | ProjectTools возвращает релевантные инструменты по context | integration: TestProjectTools |
| E04-AC-2 | Ontology filter (SQL pushdown) сокращает candidate set | unit: TestOntologyFilter |
| E04-AC-3 | Vector search ранжирует по semantic similarity | integration: TestVectorRanking |
| E04-AC-4 | Business rules: APPROVED > VERIFIED > EXPERIMENTAL | unit: TestStatusPriority |
| E04-AC-5 | Context budgeting: result ≤ budget | unit: TestContextBudgeting |
| E04-AC-6 | Cache hit ratio > 70% при повторных запросах | integration: TestCacheHitRatio |
| E04-AC-7 | Cache invalidated on artifact.published | integration: TestCacheInvalidation |
| E04-AC-8 | Feedback event published on tool selection | integration: TestFeedbackPublish |
| E04-AC-9 | p99 < 50ms при 10K artifacts | k6: projection_latency.js |
| E04-AC-10 | Coverage ≥ 80% | CI coverage report |

---

## F01 — Projection gRPC API

**Описание:** Core API для проекции инструментов.

### E04-F01-T01: Proto definition — ProjectionService

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F02 done |
| **TDD** | Contract: `TestProjectionServiceProto`, `TestProjectToolsRequestFields` |
| **AC** | Proto: ProjectTools(context, history, budget) → repeated ToolDescriptor |
| **Зависимости** | E00 |

### E04-F01-T02: gRPC handler — ProjectTools (stub)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestGRPCProjectTools`, `TestGRPCProjectToolsEmpty` |
| **AC** | gRPC handler returns empty list (stub); compiles and serves |
| **Зависимости** | T01 |

---

## F02 — Multi-Stage Retrieval Pipeline

**Описание:** Трёхэтапный pipeline: ontology filter → vector search → business rules.

### E04-F02-T01: Stage 1 — Ontology filter (SQL pushdown)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E01 ontology API, E02 repository |
| **TDD** | `TestOntologyFilterByDomain`, `TestOntologyFilterByAction`, `TestOntologyFilterEmpty`, `TestOntologyFilterCombined` |
| **AC** | Filter artifacts by ontology_refs from agent context; SQL pushdown to PG |
| **Зависимости** | E01, E02 |

### E04-F02-T02: Stage 2 — Vector search ranking

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E02-F03 vector search |
| **TDD** | `TestVectorRanking`, `TestVectorRankingTopK`, `TestVectorRankingEmpty` |
| **AC** | Rank filtered candidates by cosine similarity to context embedding |
| **Зависимости** | E02-F03, F02-T01 |

### E04-F02-T03: Stage 3 — Business rules ranking

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | ADR-008 status model |
| **TDD** | `TestStatusPriorityApproved`, `TestStatusPriorityVerified`, `TestStatusPriorityExperimental`, `TestDeprecatedExcluded` |
| **AC** | Sort by status priority: APPROVED > VERIFIED > EXPERIMENTAL; exclude DEPRECATED/REJECTED/DRAFT |
| **Зависимости** | F02-T02 |

### E04-F02-T04: Pipeline orchestrator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01, T02, T03 done |
| **TDD** | `TestPipelineEndToEnd`, `TestPipelineEmptyResult`, `TestPipelineMetrics` |
| **AC** | Orchestrator runs 3 stages sequentially; records stage latencies in metrics |
| **Зависимости** | T01, T02, T03 |

---

## F03 — Context Budgeting

**Описание:** Ограничение количества возвращаемых инструментов.

### E04-F03-T01: Budget calculator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F02-T04 done |
| **TDD** | `TestBudgetLimitsCount`, `TestBudgetLimitsTokenSize`, `TestBudgetFillsToMax`, `TestBudgetZero` |
| **AC** | Given budget (max tools + max token size), return top-N tools fitting budget |
| **Зависимости** | F02-T04 |

---

## F04 — Redis Cache Layer

**Описание:** Кэширование результатов проекции (ADR-012).

### E04-F04-T01: Cache key generation and storage

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-012 accepted; E00-F04-T01 Redis in compose |
| **TDD** | `TestCacheKeyDeterministic`, `TestCacheStoreAndRetrieve`, `TestCacheTTL`, `TestCacheMiss` |
| **AC** | Key = SHA-256(agent_id + context_hash + history_hash + budget); TTL = 5min |
| **Зависимости** | F02-T04 |

### E04-F04-T02: Cache invalidation consumer

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; E00-F03-T03 kafka lib |
| **TDD** | `TestCacheInvalidationOnPublish`, `TestCacheInvalidationOnDeprecate` |
| **AC** | Kafka consumer on artifact.published + artifact.deprecated → FLUSHDB |
| **Зависимости** | T01, E00-F03-T03 |

### E04-F04-T03: Fallback strategies

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestFallbackRedisDown`, `TestFallbackTimeout`, `TestFallbackStaticList`, `TestStaleWhileRevalidate` |
| **AC** | Redis down → bypass cache; timeout → stale cache or static list; circuit breaker on Redis |
| **Зависимости** | T01 |

---

## F05 — Feedback Collection

**Описание:** Запись факта выбора инструмента агентом.

### E04-F05-T01: Feedback event publisher

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | E00-F02-T02 event proto |
| **TDD** | `TestPublishFeedback`, `TestFeedbackFields` |
| **AC** | Publish projection.feedback event with session_id, selected_tool_id, context |
| **Зависимости** | E00-F03-T03 |

---

## F06 — Service Integration

### E04-F06-T01: Wire service main.go

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | All F01-F05 done |
| **TDD** | `TestProjectionServiceStartup`, `TestProjectionHealthCheck`, `TestProjectionEndToEnd` |
| **AC** | cmd/projection/main.go wires pipeline, cache, feedback, gRPC, observability |
| **Зависимости** | F01-F05 |

### E04-F06-T02: Load test — 10K artifacts, p99 < 50ms

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; seed 10K artifacts |
| **TDD** | k6 script: `projection_latency.js` — 100 VUs, 5min, assert p99 < 50ms |
| **AC** | k6 test passes with 10K artifacts seeded; p99 < 50ms |
| **Зависимости** | T01, E08 (seed data) |
