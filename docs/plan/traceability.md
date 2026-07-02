# Traceability Matrix — Требование → ADR → Эпик → Тест

Связь каждого требования ТЗ с архитектурным решением, эпиком/фичей и конкретным
тестом. Имена тестов соответствуют функциям `Test*` в кодовой базе; отложенные
проверки помечены ссылкой на [ADR-013](../adr/ADR-013-deferred-decisions.md).

---

## 1. Функциональные требования (TRS §4)

### 4.1 Ontology & Schema Registry

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| CRUD entity types (DSLTool, Skill, Routine, Reflex) | ADR-004, ADR-005 | E01-F01 | TestIntegrationEntityTypeCRUD |
| Relations (requires, composed_of, evolves_to) | ADR-005 | E01-F02 | TestIntegrationRelations |
| Schema versioning (semver, авто-инкремент) | ADR-004 | E01-F03 | TestIntegrationSchemaVersion, TestIntegrationSchemaVersionAutoBump |
| ValidateMetadata | ADR-004 | E01-F03 | TestValidateValidMetadata, TestValidateMissingRequired, TestValidateWrongType, TestTypeMatchesAllBranches |
| gRPC API | ADR-004 | E01-F01-T04 | TestIntegrationGRPCEntityTypeCRUD |
| REST admin API (grpc-gateway) | ADR-004 | E01-F04 | TestIntegrationRESTAdminAPI |

### 4.2 Execution Repository

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| Metadata storage (PostgreSQL) | ADR-005 | E02-F02 | TestIntegrationArtifactCRUDAndFilters |
| Semantic embeddings (pgvector) | ADR-005 | E02-F03 | TestIntegrationVectorSearch |
| Reflex code (MinIO/S3) | ADR-005 | E02-F08 | TestIntegrationReflexStorage, TestIntegrationConsumePublishedStoresReflexInMinio |
| Versioning + SHA-256 | ADR-008 | E02-F04 | TestIntegrationVersioningAndDedup, TestContentHashDeterministic |
| Provenance chain (promotion_history) | ADR-008 | E02-F05 | TestIntegrationStatusTransitions |
| Lifecycle TTL/LRU/hard-delete | ADR-008 | E02-F07 | TestIntegrationDraftTTL, TestIntegrationSweepPublishesDeprecated, TestIntegrationLifecycleRun |
| Read API (gRPC/REST) | ADR-004 | E02-F02 | TestIntegrationRESTGetArtifact, TestIntegrationVectorSearch (gRPC search) |
| Write via Kafka events | ADR-002 | E02-F06 | TestConsumeCandidateCreatesDraft, TestConsumeValidationResultUpdatesStatus, TestIntegrationConsumeDuplicateEventId |
| Метрики артефактов из трейсов | ADR-005 | E02-F06 | TestConsumeTraceRecordsUsage, TestIntegrationRecordUsage |

### 4.3 Log Interceptor & Evolution Engine

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| Consume agent.trace.completed | ADR-002 | E05-F01 | TestEngineEndToEnd, TestAggregatorSessionCompletion |
| Pattern mining (n-grams) | ADR-001 | E05-F02 | TestNgramExtraction3, TestCrossSessionAccumulation, TestPatternEmittedOnce |
| Parameter extraction | ADR-001 | E05-F03 | TestConstantParam, TestVariableParamTypes, TestGenerateSchema |
| Artifact synthesis (формат онтологии) | ADR-008 | E05-F04 | TestBuildSkillCandidate, TestBuildRoutineCandidate, TestEngineOntologyValidationBlocks, TestIntegrationOntologyValidatorForCandidates |
| Risk scoring (read-only/mutating, complexity, cost) | ADR-009 | E05-F04 | TestRiskScoreLowReadOnly, TestRiskScoreMediumMutating, TestRiskScoreHighDestructiveOrComplex, TestRiskScoreCostEscalation |
| Ontology refs у кандидатов | ADR-005 | E05-F04 | TestDeriveOntologyRefs, TestCandidateCarriesOntologyRefs |
| Semantic deduplication (merge, не skip) | ADR-005 | E05-F05 | TestEngineDeduplicationSkips, TestDeduplicationUpdatesExisting, TestIntegrationCandidatePublish |
| Publish artifact.candidate.created | ADR-002 | E05-F06 | TestIntegrationCandidatePublish |
| Feedback boost | ADR-002 | E05-F07 | TestFeedbackWeightLowersThreshold, TestEngineFeedbackBoost |

### 4.4 Validation Pipeline

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| Canary validator | ADR-009 | E06-F02 | TestIntegrationCanaryFlow, TestCanaryInstantPublish, TestCanaryRunMonitorDecides |
| Canary auto-rollback (error rate + latency) | ADR-009 | E06-F02 | TestCanaryAutoRollback, TestCanaryRollbackOnLatency |
| Sandbox executor | ADR-009, ADR-010 | E06-F03 | TestIntegrationSandboxPassAndFail, TestLocalRunnerWithMocks |
| Side-effect detection | ADR-010 | E06-F03 | TestEvaluateSideEffectsReject |
| Human review queue (gRPC) | ADR-009, ADR-010 | E06-F04 | TestIntegrationHumanReviewFlow, TestIntegrationValidationGRPC |
| Review card (call graph, diff) | ADR-009 | E06-F04 | TestReviewCardCallGraph |
| Edit-вердикт → повторная валидация | ADR-009 | E06-F04 | TestIntegrationEditVerdictRevalidates |
| Status transitions | ADR-008 | E06-F01 | TestStatusTransitions, TestIntegrationStatusTransitions |
| Publish artifact.published | ADR-002 | E06-F05 | TestCanaryInstantPublish, TestIntegrationCanaryFlow |

### 4.5 Projection Operator

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| Ontology filter (SQL pushdown) | ADR-005 | E04-F02 | TestIntegrationProjectTools, TestPipelineEndToEnd |
| Vector search ranking | ADR-005 | E04-F02 | TestPipelineEndToEnd, TestIntegrationVectorSearch |
| Business rules (status priority) | ADR-008 | E04-F02 | TestStatusPriority, TestDeprecatedAndDraftExcluded |
| Context budgeting | ADR-012 | E04-F03 | TestBudgetLimitsCount, TestBudgetLimitsTokens, TestBudgetZeroMeansDefaults |
| Redis caching | ADR-012 | E04-F04 | TestIntegrationCacheHitAndInvalidation, TestCacheStoreAndRetrieve, TestIntegrationRedisBackendOps |
| Cache invalidation (event-driven) | ADR-012 | E04-F04 | TestIntegrationProjectionCacheInvalidationConsumer, TestCacheInvalidate |
| Feedback collection (gateway → gRPC → Kafka) | ADR-002 | E04-F05 | TestFeedbackPublish, TestIntegrationProjectionGRPC |
| p99 < 50ms | ADR-012 | E04-F06, E08-F01 | TestProjectionLatencyP99, projection_latency.js |

### 4.6 MCP Gateway

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| MCP spec implementation | ADR-004 | E03-F01 | TestMCPInitialize, TestMCPToolsList, TestIntegrationMCPEndToEnd |
| tools/list → Projection (context/budget) | ADR-004 | E03-F01 | TestMCPToolsList, TestToolsListPassesContext |
| tools/call → Runtime (Skill/Routine интерпретатор) | ADR-004 | E03-F01 | TestMCPToolsCall, TestArtifactExecutorRunsSkillSteps, TestArtifactExecutorRefusesDraft |
| AuthN/AuthZ (API-key + JWT, RBAC c reviewer) | ADR-010 | E03-F02 | TestAuthValidKey, TestAuthValidJWT, TestAuthExpiredJWT, TestRBACReviewer, TestRBACAgentCannotAccessAdmin |
| Trace streaming → Kafka | ADR-002 | E03-F03 | TestIntegrationTraceEventPublish, TestBuildTraceEvent |
| PII scrubbing | ADR-010 | E03-F03 | TestScrubEmail, TestScrubPhone, TestScrubSSN, TestPIIScrubbingE2E |
| Circuit breaker + retry на gRPC-клиентах | ADR-001 | E03-F04 | TestBreakerOpensAfterConsecutiveFailures, TestRetryRecoversFromTransientFailure |

---

## 2. Нефункциональные требования (TRS §7)

| NFR | Значение | ADR | Эпик | Тест |
| :--- | :--- | :--- | :--- | :--- |
| Latency (Projection) p99 | < 50 ms | ADR-012 | E04, E08 | TestProjectionLatencyP99, projection_latency.js |
| Throughput (Interceptor) | > 1000 ev/s | ADR-002 | E05, E08 | TestInterceptorThroughput, interceptor_throughput.js |
| Availability | 99.9% | ADR-007 | E07, E08 | Helm rollingUpdate (maxUnavailable 0); авто-тест deferred — ADR-013 п.4 |
| Data Retention (logs) | 30 days | ADR-002 | E00, E05 | Kafka retention config |
| Data Retention (artifacts) | Unlimited | ADR-005 | E02 | — |
| Security (mTLS) | Required | ADR-010 | E08 | TestMTLSConnectionAccepted, TestMTLSConnectionRejectedForForeignCA |
| Security (RBAC) | Required | ADR-010 | E03, E06 | TestRBACAgentCannotAccessAdmin, TestRBACAdminAccessesAgentEndpoints, TestRBACReviewer |
| Scalability (HPA) | Horizontal | ADR-007 | E07 | helm HPA templates |
| Test Coverage | ≥ 80% | ADR-006 | E00 | `make coverage-gate` (CI, блокирует merge) |
| Deploy Time (compose) | ≤ 5 min | ADR-007 | E07 | TestComposeDemoStartup (CI job `compose-demo`; локально — `AES_ACCEPTANCE_COMPOSE=1`) |
| Observability | 100% services | ADR-011 | E00, E08 | TestDashboardsExist |

---

## 3. Критерии приемки (TRS §14)

| AC | Описание | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| AC-1 | Agent task via projected tools | E03, E04, E08 | TestIntegrationMCPEndToEnd |
| AC-2 | N traces → candidate Skill | E05, E08 | TestFullEvolutionCycle |
| AC-3 | Candidate → validation → available | E06, E08 | TestFullEvolutionCycle |
| AC-4 | Token cost reduction ≥ 20% | E05, E08 | TestTokenCostReduction |
| AC-5 | tools/list p99 ≤ 50ms (10K) | E04, E08 | TestProjectionLatencyP99 (nightly CI), projection_latency.js |
| AC-D1 | compose demo up ≤ 5 min | E07 | TestComposeDemoStartup |
| AC-D2 | helm install staging succeeds | E07 | helm lint + template всех overlay-ов в CI; полный install deferred — ADR-013 п.5 |
| AC-D3 | All /healthz + /readyz | E07 | TestComposeDemoStartup (/readyz всех сервисов), scripts/smoke-test.sh |
| AC-D4 | Rolling update no downtime | E07, E08 | Deferred — ADR-013 п.4 |
| AC-Q1 | Coverage ≥ 80% per service | E00 | `make coverage-gate` в CI |
| AC-Q2 | Contract tests green | E00 | CI job test (tests/contract в coverage-gate) |
| AC-Q3 | Trivy 0 critical/high | E07 | CI trivy-scan job |

---

## 4. Методология TDD (TRS §6)

| Требование | ADR | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| Red-Green-Refactor cycle | ADR-006 | E00 (all) | CI test gate |
| Contract-first (proto before code) | ADR-004, ADR-006 | E00-F02 | buf lint + buf breaking (CI, против origin/main) |
| Unit tests ≥ 80% | ADR-006 | All epics | `make coverage-gate` |
| Integration (testcontainers) | ADR-006 | E00-F03-T06 | TestIntegration* (tests/integration) |
| E2E (docker-compose) | ADR-006 | E08-F03 | TestFullEvolutionCycle, TestComposeDemoStartup |
| Load (k6 + Go) | ADR-006 | E08-F01 | projection_latency.js, TestProjectionLatencyP99 (nightly CI job load-nightly) |

---

## 5. Развертывание (TRS §8)

| Требование | ADR | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| Docker per-service images | ADR-007 | E07-F01 | docker build CI |
| docker-compose profiles | ADR-007 | E00-F04, E07-F02 | TestComposeDemoStartup |
| Helm chart (flat, см. ADR-013 п.2) | ADR-007 | E07-F03 | helm lint |
| Values matrix (dev/staging/prod) | ADR-007 | E07-F03-T04 | helm template -f |
| 12-factor config | ADR-007 | E00-F03-T01 | TestLoadFromEnv, TestEnvOverridesFile |
| DB migrations | ADR-007 | E00-F04-T02 | TestIntegrationMigrationUpDownIdempotent |
| Health/readiness probes | ADR-007 | E00-F05 | TestHealthEndpoints, TestReadinessReflectsChecks |
| HPA | ADR-007 | E07-F03-T05 | helm template HPA |

---

## 6. Observability (TRS §9)

| Требование | ADR | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| OpenTelemetry traces | ADR-011 | E00-F03-T05 | TestInitAndShutdown, TestTraceIDInjection |
| Prometheus metrics | ADR-011 | E00-F03-T05 | TestMetricsEndpointServesPrometheus, TestMetricsMiddlewareCounts |
| Structured JSON logs | ADR-011 | E00-F03-T02 | TestJSONFormat |
| correlation_id = session_id | ADR-011 | E03-F03 | TestCorrelationIDPropagation |
| Grafana dashboards | ADR-011 | E08-F04 | TestDashboardsExist |
| Alerting rules | ADR-011 | E08-F04 | promtool check rules (scripts/acceptance-test.sh) |

---

## 7. Покрытие — Summary

| Категория | Всего требований | Покрыто эпиками | Покрыто автотестами |
| :--- | :--- | :--- | :--- |
| Функциональные (§4) | 41 | 41 | 41 |
| NFR (§7) | 11 | 11 | 9 (availability и retention artifacts — без автотеста, ADR-013) |
| Acceptance (§14) | 12 | 12 | 10 (AC-D2 частично, AC-D4 deferred — ADR-013) |
| TDD (§6) | 6 | 6 | 6 |
| Deployment (§8) | 8 | 8 | 8 |
| Observability (§9) | 6 | 6 | 6 |
| **Итого** | **84** | **84** | **80** |

Непокрытые автотестами пункты перечислены явно и зафиксированы в
[ADR-013](../adr/ADR-013-deferred-decisions.md) с условиями пересмотра.
