# E05 — Log Interceptor & Evolution Engine

| Поле | Значение |
| :--- | :--- |
| **Phase** | 2 |
| **Зависимости** | E00, E01, E02, E03 |
| **ADR** | [ADR-002](../adr/ADR-002-kafka-event-bus.md), [ADR-008](../adr/ADR-008-artifact-lifecycle.md) |
| **Сервис** | `aes-interceptor` |
| **NFR** | Throughput > 1000 events/sec |
| **Оценка** | 3-4 недели |

## DoR Эпика

- [x] E00, E02, E03 Done (trace events flowing)
- [x] ADR-002, ADR-008 accepted
- [x] Proto: `api/interceptor/v1/interceptor.proto`, `api/events/v1/trace.proto`

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E05-AC-1 | Consumer обрабатывает agent.trace.completed events | integration: TestConsumeTraceEvent |
| E05-AC-2 | Pattern mining находит n-gram patterns (n=3) после N повторений | unit: TestNgramMining |
| E05-AC-3 | Parameter extraction определяет variable vs constant params | unit: TestParameterExtraction |
| E05-AC-4 | Artifact synthesis генерирует Skill/Routine candidate | unit: TestArtifactSynthesis |
| E05-AC-5 | Risk scoring классифицирует low/medium/high | unit: TestRiskScoring |
| E05-AC-6 | Deduplication: similarity > threshold → update, not create | integration: TestDeduplication |
| E05-AC-7 | artifact.candidate.created published to Kafka | integration: TestCandidatePublish |
| E05-AC-8 | Throughput > 1000 events/sec | k6: interceptor_throughput.js |
| E05-AC-9 | Coverage ≥ 80% | CI coverage report |

---

## F01 — Trace Event Consumer

**Описание:** Kafka consumer для agent.trace.completed.

### E05-F01-T01: Trace event consumer

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F03-T03 kafka lib; E03 trace publishing |
| **TDD** | `TestConsumeTraceEvent`, `TestConsumeBatchEvents`, `TestConsumerGroupRebalance`, `TestDuplicateEventSkipped` |
| **AC** | Consumer group aes-interceptor-traces; batch processing; idempotent by event_id |
| **Зависимости** | E00, E03 |

### E05-F01-T02: Session trace aggregator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestAggregateSessionTraces`, `TestSessionCompletionDetection`, `TestIncompleteSessionIgnored` |
| **AC** | Aggregate trace events by session_id; detect session completion (timeout or explicit end) |
| **Зависимости** | T01 |

---

## F02 — Pattern Mining

**Описание:** Детерминированный анализ последовательностей вызовов инструментов.

### E05-F02-T01: N-gram extractor

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | F01-T02 done |
| **TDD** | `TestNgramExtraction3`, `TestNgramExtraction5`, `TestNgramNoPattern`, `TestNgramMultiplePatterns`, `TestNgramCrossSession` |
| **AC** | Extract repeating n-grams (configurable n=3..5) from completed session traces; min occurrence threshold |
| **Зависимости** | F01-T02 |

### E05-F02-T02: Cross-session pattern accumulator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestCrossSessionAccumulation`, `TestPatternThresholdMet`, `TestPatternThresholdNotMet` |
| **AC** | Accumulate pattern occurrences across sessions; trigger candidate generation when threshold (default N=5) met |
| **Зависимости** | T01 |

---

## F03 — Parameter Extraction

**Описание:** Статистический анализ аргументов вызовов.

### E05-F03-T01: Variable vs constant classifier

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F02-T01 done |
| **TDD** | `TestConstantParam`, `TestVariableParam`, `TestMixedParams`, `TestNestedParams` |
| **AC** | For each parameter in pattern: classify as constant (same value always) or variable (generates schema entry) |
| **Зависимости** | F02-T01 |

### E05-F03-T02: Parameters schema generator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; E01 ValidateMetadata |
| **TDD** | `TestSchemaGeneration`, `TestSchemaValidatesAgainstOntology`, `TestSchemaWithOptionalParams` |
| **AC** | Generate JSON Schema for variable params; validate against ontology entity type schema |
| **Зависимости** | T01, E01 |

---

## F04 — Artifact Synthesis

**Описание:** Генерация черновика Skill/Routine.

### E05-F04-T01: Skill/Routine candidate builder

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F02, F03 done |
| **TDD** | `TestBuildSkillCandidate`, `TestBuildRoutineCandidate`, `TestCandidateHasProvenance`, `TestCandidateStatusDraft` |
| **AC** | Build ArtifactCandidate proto from pattern + params; status=DRAFT; provenance populated |
| **Зависимости** | F02, F03 |

### E05-F04-T02: Risk scoring engine

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestRiskScoreLow`, `TestRiskScoreMedium`, `TestRiskScoreHigh`, `TestRiskScoreReadOnly`, `TestRiskScoreMutating` |
| **AC** | Score based on: read-only vs mutating tools, complexity (step count), estimated cost; output: low/medium/high |
| **Зависимости** | T01 |

---

## F05 — Deduplication

**Описание:** Семантический поиск для предотвращения дубликатов.

### E05-F05-T01: Semantic similarity check

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E02-F03 vector search |
| **TDD** | `TestDeduplicationExactMatch`, `TestDeduplicationSimilar`, `TestDeduplicationDifferent`, `TestDeduplicationUpdatesExisting` |
| **AC** | Search repository by embedding; if similarity > 0.9 → update existing artifact instead of creating new |
| **Зависимости** | E02-F03, F04-T01 |

---

## F06 — Candidate Publishing

**Описание:** Публикация artifact.candidate.created в Kafka.

### E05-F06-T01: Kafka publisher for candidates

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F04, F05 done |
| **TDD** | `TestPublishCandidate`, `TestPublishWithRiskLevel`, `TestPublishAfterDeduplication` |
| **AC** | Publish to artifact.candidate.created with risk_level, validation_mode hint |
| **Зависимости** | F04, F05 |

---

## F07 — Feedback Consumer

**Описание:** Обработка projection.feedback для улучшения pattern mining.

### E05-F07-T01: Feedback consumer

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | E04-F05 feedback publishing |
| **TDD** | `TestConsumeFeedback`, `TestFeedbackUpdatesPatternWeight` |
| **AC** | Consumer on projection.feedback; update pattern weights (selected tools get higher priority) |
| **Зависимости** | E04-F05 |

---

## F08 — Service Integration

### E05-F08-T01: Wire service main.go

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | All F01-F07 done |
| **TDD** | `TestInterceptorServiceStartup`, `TestInterceptorEndToEnd` |
| **AC** | cmd/interceptor/main.go wires consumers, mining pipeline, publisher, observability |
| **Зависимости** | F01-F07 |

### E05-F08-T02: Load test — 1000 events/sec

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | k6 script: `interceptor_throughput.js` — produce 1000 ev/s, assert consumer lag < 100 |
| **AC** | k6 test passes; consumer processes 1000 ev/s sustained |
| **Зависимости** | T01 |
