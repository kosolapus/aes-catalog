# E06 — Validation Pipeline

| Поле | Значение |
| :--- | :--- |
| **Phase** | 3 |
| **Зависимости** | E00, E02, E05 |
| **ADR** | [ADR-008](../adr/ADR-008-artifact-lifecycle.md), [ADR-009](../adr/ADR-009-validation-orchestration.md), [ADR-010](../adr/ADR-010-security.md) |
| **Сервис** | `aes-validation` |
| **Оценка** | 4-5 недель |

## DoR Эпика

- [x] E00, E02, E05 Done (candidates flowing)
- [x] ADR-008, ADR-009, ADR-010 accepted
- [x] Proto: `api/validation/v1/validation.proto`

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E06-AC-1 | Risk router направляет low→canary, medium→sandbox, high→human review | unit: TestRiskRouter |
| E06-AC-2 | Canary: instant EXPERIMENTAL publish + monitoring | integration: TestCanaryFlow |
| E06-AC-3 | Canary auto-rollback при error_rate > threshold | integration: TestCanaryRollback |
| E06-AC-4 | Sandbox: K8s Job execution + pass → VERIFIED | integration: TestSandboxPass |
| E06-AC-5 | Sandbox: fail → REJECTED | integration: TestSandboxFail |
| E06-AC-6 | Human review: approve → APPROVED, reject → REJECTED | integration: TestHumanReviewFlow |
| E06-AC-7 | artifact.published event emitted on success | integration: TestPublishEvent |
| E06-AC-8 | Review card API returns call graph + param diff | unit: TestReviewCard |
| E06-AC-9 | Coverage ≥ 80% | CI coverage report |

---

## F01 — Risk Router & State Machine

**Описание:** Kafka-driven state machine для routing и orchestration.

### E06-F01-T01: Candidate consumer + risk router

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E05 candidate publishing; ADR-009 state machine |
| **TDD** | `TestRouteLowRisk`, `TestRouteMediumRisk`, `TestRouteHighRisk`, `TestRouteUnknownRisk` |
| **AC** | Consumer on artifact.candidate.created; route to canary/sandbox/human based on risk_level |
| **Зависимости** | E05 |

### E06-F01-T02: Validation state machine

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | T01 done; ADR-008 transitions |
| **TDD** | `TestStateTransitionDraftToExperimental`, `TestStateTransitionToVerified`, `TestStateTransitionToApproved`, `TestStateTransitionToRejected`, `TestStateTransitionToDeprecated`, `TestInvalidTransition` |
| **AC** | State machine enforces ADR-008 transition rules; rejects invalid transitions |
| **Зависимости** | T01 |

---

## F02 — Canary Validator

**Описание:** Мгновенная публикация с мониторингом метрик.

### E06-F02-T01: Canary publish (instant EXPERIMENTAL)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | `TestCanaryInstantPublish`, `TestCanaryStatusExperimental`, `TestCanaryPublishEvent` |
| **AC** | Low-risk candidate → immediate publish as EXPERIMENTAL; artifact.published event emitted |
| **Зависимости** | F01-T02 |

### E06-F02-T02: Canary metrics monitor

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestCanaryMonitorSuccess`, `TestCanaryMonitorFailure`, `TestCanaryAutoRollback`, `TestCanaryPromoteToVerified` |
| **AC** | Background goroutine monitors error_rate + latency; rollback (DEPRECATED) if thresholds exceeded; promote to VERIFIED after N successful uses |
| **Зависимости** | T01 |

---

## F03 — Sandbox Executor

**Описание:** Изолированный запуск арtefactов в контейнере.

### E06-F03-T01: Test case generator from trace

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E05 trace data available |
| **TDD** | `TestGenerateTestCases`, `TestTestCasesFromOriginalTrace`, `TestTestCasesWithMocks` |
| **AC** | Generate test cases from original session trace; include input params + expected outputs |
| **Зависимости** | E05 |

### E06-F03-T02: Sandbox runner (K8s Job / docker)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | T01 done; ADR-010 sandbox isolation |
| **TDD** | `TestSandboxJobCreation`, `TestSandboxExecutionPass`, `TestSandboxExecutionFail`, `TestSandboxTimeout`, `TestSandboxNetworkIsolation` |
| **AC** | Create K8s Job (or docker run in compose); execute artifact with test cases + mocks; collect results; timeout 300s |
| **Зависимости** | T01 |

### E06-F03-T03: Sandbox result evaluator

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done |
| **TDD** | `TestEvaluatePass`, `TestEvaluateFail`, `TestEvaluateIdempotency`, `TestEvaluateNoSideEffects` |
| **AC** | Evaluate: output matches expected, idempotent, no side effects detected; pass → VERIFIED, fail → REJECTED |
| **Зависимости** | T02 |

### E06-F03-T04: Mock server for external dependencies

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done |
| **TDD** | `TestMockServerHTTP`, `TestMockServerConfiguredEndpoints`, `TestMockServerRecordsCalls` |
| **AC** | Lightweight mock HTTP server; configurable responses; records all calls for side-effect detection |
| **Зависимости** | T02 |

---

## F04 — Human Review Queue

**Описание:** API и queue для human review.

### E06-F04-T01: Review queue storage

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T01 done |
| **TDD** | `TestEnqueueReview`, `TestDequeueReview`, `TestReviewQueueOrdering`, `TestReviewTimeout` |
| **AC** | PG table: review_queue (artifact_id, status, created_at, reviewer_id, verdict); FIFO ordering |
| **Зависимости** | F01-T01 |

### E06-F04-T02: Review card builder

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; E05 trace data |
| **TDD** | `TestReviewCardCallGraph`, `TestReviewCardParamDiff`, `TestReviewCardRiskDetails` |
| **AC** | Build review card: call graph visualization data, parameter diff, risk score breakdown |
| **Зависимости** | T01 |

### E06-F04-T03: Review verdict API

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01, T02 done |
| **TDD** | `TestVerdictApprove`, `TestVerdictReject`, `TestVerdictEdit`, `TestVerdictUnauthorized` |
| **AC** | REST API: POST /v1/reviews/{id}/verdict {approve\|reject\|edit}; RBAC: reviewer role required |
| **Зависимости** | T01, T02 |

---

## F05 — Status Publisher

**Описание:** Публикация validation results и artifact status changes.

### E06-F05-T01: Validation result publisher

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | `TestPublishValidated`, `TestPublishPublished`, `TestPublishDeprecated` |
| **AC** | Publish artifact.validated, artifact.published, artifact.deprecated events to Kafka |
| **Зависимости** | F01-T02 |

---

## F06 — Service Integration

### E06-F06-T01: Wire service main.go

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | All F01-F05 done |
| **TDD** | `TestValidationServiceStartup`, `TestValidationFullCycle` |
| **AC** | cmd/validation/main.go wires state machine, canary, sandbox, review queue, publisher, observability |
| **Зависимости** | F01-F05 |

### E06-F06-T02: E2E test — full validation cycle

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | T01 done; docker-compose demo profile |
| **TDD** | e2e: `TestFullValidationCycle` — candidate → canary → experimental → verified → approved → available in projection |
| **AC** | E2E test passes for all 3 validation modes |
| **Зависимости** | T01, E03, E04 |
