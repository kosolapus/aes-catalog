# AES Platform — Сводный план исполнения

| Поле | Значение |
| :--- | :--- |
| **Версия** | 1.0 |
| **Дата** | 2026-07-02 |
| **ТЗ** | [TRS-AES-v2.md](../trs/TRS-AES-v2.md) |
| **DoR/DoD** | [DOR-DOD.md](DOR-DOD.md) |

---

## 1. Roadmap по фазам

| Phase | Срок | Эпики | Milestone | Критерий завершения |
| :--- | :--- | :--- | :--- | :--- |
| **Phase 1: Foundation** | Мес. 1–2 | E00, E01, E02, E03, E04 (partial) | M1: Static Tool Catalog | Agent получает tools/list через MCP Gateway → Projection; static DSL Tools в Repository |
| **Phase 2: Interception** | Мес. 3–4 | E05 | M2: Candidate Generation | Interceptor генерирует Skill candidates из trace logs; candidates в Repository со status=DRAFT |
| **Phase 3: Validation** | Мес. 5–6 | E06 | M3: Evolution Cycle | Полный цикл: candidate → validation → publish → available in projection |
| **Phase 4: Hardening** | Мес. 7–8 | E04 (full), E07 (full), E08 | M4: Production Ready | NFR pass; security audit; all TRS §14 AC green |
| **Phase 4b: E2E Execution** | ADR-018 | E03, E05, E08 | M4b: Task-Driven Evolution | `TestFullEvolutionE2E` (LLM/Ollama gate); synthetic regression optional |

---

## 2. Диаграмма зависимостей эпиков

```mermaid
flowchart TD
    E00[E00 Foundation] --> E01[E01 Ontology]
    E00 --> E02[E02 Repository]
    E01 --> E02
    E00 --> E03[E03 Gateway]
    E00 --> E04[E04 Projection]
    E01 --> E04
    E02 --> E04
    E04 --> E03
    E02 --> E03
    E03 --> E05[E05 Interceptor]
    E02 --> E05
    E01 --> E05
    E05 --> E06[E06 Validation]
    E02 --> E06
    E00 --> E07[E07 Deployment]
    E01 --> E07
    E02 --> E07
    E03 --> E07
    E04 --> E07
    E05 --> E07
    E06 --> E07
    E07 --> E08[E08 Hardening]
    E04 --> E08
    E05 --> E08
    E06 --> E08
```

---

## 3. Эпики — сводная таблица

| Эпик | Название | Phase | Оценка | Зависимости | Файл |
| :--- | :--- | :--- | :--- | :--- | :--- |
| E00 | Foundation & Repo Infrastructure | 1 | 3-4 нед | — | [E00-foundation.md](epics/E00-foundation.md) |
| E01 | Ontology & Schema Registry | 1 | 2-3 нед | E00 | [E01-ontology.md](epics/E01-ontology.md) |
| E02 | Execution Repository | 1 | 3-4 нед | E00, E01 | [E02-repository.md](epics/E02-repository.md) |
| E03 | MCP Gateway | 1 | 2-3 нед | E00, E02, E04 | [E03-gateway.md](epics/E03-gateway.md) |
| E04 | Projection Operator | 1, 4 | 3-4 нед | E00, E01, E02 | [E04-projection.md](epics/E04-projection.md) |
| E05 | Log Interceptor & Evolution | 2 | 3-4 нед | E00, E02, E03 | [E05-interceptor.md](epics/E05-interceptor.md) |
| E06 | Validation Pipeline | 3 | 4-5 нед | E00, E02, E05 | [E06-validation.md](epics/E06-validation.md) |
| E07 | Deployment & Distribution | 1, 4 | 2-3 нед | E00–E06 | [E07-deployment.md](epics/E07-deployment.md) |
| E08 | Hardening & Production | 4 | 3-4 нед | E00–E07 | [E08-hardening.md](epics/E08-hardening.md) |

**Общая оценка:** ~26-34 недели (6-8 месяцев) при команде 2-3 Go-разработчика.

---

## 4. Milestone Criteria

### M1: Static Tool Catalog (конец Phase 1)

| # | Критерий | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| M1-1 | docker-compose dev profile поднимает infra + сервисы | E00, E07 | TestComposeDevStartup |
| M1-2 | Ontology CRUD работает | E01 | TestEntityTypeCRUD |
| M1-3 | Repository хранит и отдаёт artifacts | E02 | TestGetArtifact |
| M1-4 | MCP tools/list возвращает tools | E03, E04 | TestMCPToolsList |
| M1-5 | Static DSL Tools seeded | E03 | TestStaticToolsAvailableViaMCP |

### M2: Candidate Generation (конец Phase 2)

| # | Критерий | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| M2-1 | Trace events consumed from Kafka | E05 | TestConsumeTraceEvent |
| M2-2 | Pattern mining находит повторяющиеся паттерны | E05 | TestNgramMining |
| M2-3 | Candidate Skill создан после N повторений | E05 | TestArtifactSynthesis |
| M2-4 | Candidate в Repository со status=DRAFT | E05, E02 | TestConsumeCandidateCreated |

### M3: Evolution Cycle (конец Phase 3)

| # | Критерий | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| M3-1 | Canary validation: DRAFT → EXPERIMENTAL | E06 | TestCanaryFlow |
| M3-2 | Sandbox validation: DRAFT → VERIFIED | E06 | TestSandboxPass |
| M3-3 | Human review: VERIFIED → APPROVED | E06 | TestHumanReviewFlow |
| M3-4 | Published artifact available in tools/list | E06, E04 | TestFullEvolutionCycle |

### M4: Production Ready (конец Phase 4)

| # | Критерий | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| M4-1 | Projection p99 < 50ms (10K artifacts) | E04, E08 | projection_latency.js |
| M4-2 | Interceptor > 1000 ev/s | E05, E08 | interceptor_throughput.js |
| M4-3 | Token cost reduction ≥ 20% | E08 | TestTokenCostReduction |
| M4-4 | mTLS, PII scrubbing, sandbox isolation verified | E08 | Security audit |
| M4-5 | helm install staging succeeds | E07 | TestHelmInstall |
| M4-6 | All TRS §14 AC pass | E08 | acceptance-test.sh |

### M4b: E2E Execution (ADR-018)

| # | Критерий | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| M4b-1 | MCP task context → filtered tools/list | E03, E04 | TestSetTaskContextFiltersToolsList |
| M4b-2 | Skill→Routine→Reflex with real LLM agent | E03, E05 | TestFullEvolutionE2E |
| M4b-3 | Reflex decompose to Routine on failures | E03, E06 | TestFullEvolutionE2E |
| M4b-4 | Synthetic platform regression | E08 | TestFullEvolutionE2E_Synthetic |

---

## 5. Параллелизация работ

```mermaid
gantt
    title AES Platform Roadmap
    dateFormat YYYY-MM-DD
    axisFormat %b

    section Phase1
    E00 Foundation           :e00, 2026-07-07, 4w
    E01 Ontology             :e01, after e00, 3w
    E02 Repository           :e02, after e01, 4w
    E04 Projection partial   :e04, after e02, 3w
    E03 Gateway              :e03, after e04, 3w
    E07 Deployment partial   :e07p, after e00, 2w

    section Phase2
    E05 Interceptor          :e05, after e03, 4w

    section Phase3
    E06 Validation           :e06, after e05, 5w

    section Phase4
    E04 Projection full      :e04f, after e06, 2w
    E07 Deployment full      :e07f, after e06, 3w
    E08 Hardening            :e08, after e07f, 4w
```

**Параллельные треки:**
- E01 + E07 (deployment infra) — параллельно после E00.
- E04 (partial) + E03 — E04 gRPC stub enables E03 MCP integration.
- E07 (full) + E04 (full optimization) — параллельно в Phase 4.

---

## 6. ADR Index

| ADR | Title | Status | Phase |
| :--- | :--- | :--- | :--- |
| [ADR-001](../adr/ADR-001-go-stack.md) | Go stack | Accepted | 1 |
| [ADR-002](../adr/ADR-002-kafka-event-bus.md) | Kafka event bus | Accepted | 1 |
| [ADR-003](../adr/ADR-003-monorepo.md) | Monorepo | Accepted | 1 |
| [ADR-004](../adr/ADR-004-contract-first-api.md) | Contract-first API | Accepted | 1 |
| [ADR-005](../adr/ADR-005-storage-strategy.md) | Storage strategy | Accepted | 1 |
| [ADR-006](../adr/ADR-006-tdd-methodology.md) | TDD methodology | Accepted | 1 |
| [ADR-007](../adr/ADR-007-deployment-strategy.md) | Deployment strategy | Accepted | 1, 4 |
| [ADR-008](../adr/ADR-008-artifact-lifecycle.md) | Artifact lifecycle | Accepted | 1 |
| [ADR-009](../adr/ADR-009-validation-orchestration.md) | Validation orchestration | Accepted | 3 |
| [ADR-010](../adr/ADR-010-security.md) | Security | Accepted | 3, 4 |
| [ADR-011](../adr/ADR-011-observability.md) | Observability | Accepted | 1 |
| [ADR-012](../adr/ADR-012-projection-caching.md) | Projection caching | Accepted | 1, 4 |

---

## 7. Риски на уровне плана

| Риск | Вероятность | Митигация в плане |
| :--- | :--- | :--- |
| E04 latency NFR не достигнут без cache | Средняя | E04-F04 (cache) в Phase 1; E08-F01 load test в Phase 4 |
| E06 sandbox complexity | Высокая | E06-F03 поэтапно: mock server → docker sandbox → K8s Job |
| Kafka dev overhead | Средняя | E00-F04 infra profile; документированные resource requirements |
| Scope creep в E06 (UI) | Средняя | E06-F04 API-only; UI — optional stretch goal |
