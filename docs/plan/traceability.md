# Traceability Matrix — Требование → ADR → Эпик → Тест

Связь каждого требования ТЗ с архитектурным решением, эпиком/фичей и конкретным
тестом. Имена тестов соответствуют функциям `Test*` в кодовой базе.
Закрытие gaps — [ADR-013](../adr/ADR-013-implementation-closure.md) (все 15 пунктов `IMPLEMENTED`).

---

## 1. Функциональные требования (TRS §4)

### 4.1 Ontology & Schema Registry

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| CRUD entity types (DSLTool, Skill, Routine, Reflex) | ADR-004, ADR-005, ADR-017 | E01-F01 | TestIntegrationEntityTypeCRUD |
| Relations (requires, composed_of, evolves_to) | ADR-005, ADR-017 | E01-F02 | TestIntegrationRelations |
| `ontology_refs` validation (`EntityType.name`, `domain.*`) | ADR-017 | E01-F03 | TestValidateOntologyRefs |
| `taxonomy_domains` table | ADR-005, ADR-017 | E01-F03 | migration `000008`, TestValidateOntologyRefs |
| Schema versioning (semver, авто-инкремент) | ADR-004 | E01-F03 | TestIntegrationSchemaVersion, TestIntegrationSchemaVersionAutoBump |
| ValidateMetadata | ADR-004 | E01-F03 | TestValidateValidMetadata, TestValidateMissingRequired, TestValidateWrongType, TestTypeMatchesAllBranches |
| gRPC API | ADR-004 | E01-F01-T04 | TestIntegrationGRPCEntityTypeCRUD |
| REST admin API (grpc-gateway) | ADR-004 | E01-F04 | TestIntegrationRESTAdminAPI |

### 4.2 Execution Repository

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| Unified catalog (baseline + evolved + federated rows) | ADR-017 | E02, E09 | TestSeedCreatesApprovedArtifacts, TestStaticToolsAvailableViaMCP |
| Metadata storage (PostgreSQL) | ADR-005, ADR-017 | E02-F02 | TestIntegrationArtifactCRUDAndFilters |
| Semantic embeddings (pgvector) | ADR-005 | E02-F03 | TestIntegrationVectorSearch, TestIntegrationVectorSearchWithStatusFilter |
| SearchByEmbedding status_filter | ADR-004 | E02-F03-T02 | TestIntegrationVectorSearchWithStatusFilter |
| Reflex code (MinIO/S3) | ADR-005 | E02-F08 | TestIntegrationReflexStorage, TestIntegrationConsumePublishedStoresReflexInMinio |
| Versioning + SHA-256 | ADR-008 | E02-F04 | TestIntegrationVersioningAndDedup, TestContentHashDeterministic |
| Provenance chain (promotion_history) | ADR-008 | E02-F05 | TestIntegrationStatusTransitions |
| Lifecycle TTL/LRU/hard-delete + archive | ADR-008 | E02-F07 | TestIntegrationDraftTTL, TestIntegrationSweepPublishesDeprecated, TestIntegrationLifecycleRun, TestDeprecatedArchiveBeforeDelete |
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
| Sandbox executor (local + K8s Job) | ADR-009, ADR-010 | E06-F03 | TestIntegrationSandboxPassAndFail, TestLocalRunnerWithMocks, TestSandboxJobCreation, TestSandboxExecutionPass, TestSandboxExecutionFail, TestSandboxTimeout, TestSandboxNetworkIsolation |
| Sandbox idempotency re-run | ADR-009 | E06-F03 | TestSandboxIdempotencyRejectsDivergentResults |
| Sandbox NetworkPolicy isolation (kind) | ADR-010 | E08-F02 | TestSandboxNoEgress, TestSandboxNoHostAccess, TestSandboxResourceLimits |
| Side-effect detection | ADR-010 | E06-F03 | TestEvaluateSideEffectsReject |
| Human review queue (gRPC) | ADR-009, ADR-010 | E06-F04 | TestIntegrationHumanReviewFlow, TestIntegrationValidationGRPC |
| Slack/Jira review integrations | ADR-009 | E06-F04 | TestSlackJiraNotifierDelivery |
| Review card (call graph, diff) | ADR-009 | E06-F04 | TestReviewCardCallGraph |
| Edit-вердикт → повторная валидация | ADR-009 | E06-F04 | TestIntegrationEditVerdictRevalidates |
| Status transitions | ADR-008 | E06-F01 | TestStatusTransitions, TestIntegrationStatusTransitions |
| Admin lifecycle transitions (promote/deprecate) | ADR-008, ADR-009 | E06-F01 | TestAdminDeprecateApproved, TestAllTransitionsInAuditLog |
| Publish artifact.published | ADR-002 | E06-F05 | TestCanaryInstantPublish, TestIntegrationCanaryFlow |

### 4.5 Projection Operator

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| Ontology filter (SQL pushdown) | ADR-005, ADR-017 | E04-F02 | TestIntegrationProjectTools, TestPipelineEndToEnd |
| `composed_of` 1-hop expansion | ADR-017 | E04-F02 | TestPipelineComposedOfExpansion |
| Vector search ranking | ADR-005 | E04-F02 | TestPipelineEndToEnd, TestIntegrationVectorSearch |
| Real embedding model (HTTPEmbedder) | ADR-005 | E04 | `HTTPEmbedder` (`AES_PROJECTION_EMBEDDER=http`; [ADR-013](../adr/ADR-013-implementation-closure.md) §8 IMPLEMENTED) |
| Business rules (status priority) | ADR-008 | E04-F02 | TestStatusPriority, TestDeprecatedAndDraftExcluded |
| Context budgeting | ADR-012 | E04-F03 | TestBudgetLimitsCount, TestBudgetLimitsTokens, TestBudgetZeroMeansDefaults |
| Redis caching | ADR-012 | E04-F04 | TestIntegrationCacheHitAndInvalidation, TestCacheStoreAndRetrieve, TestIntegrationRedisBackendOps, TestCacheHitRatio |
| Cache invalidation (event-driven) | ADR-012 | E04-F04 | TestIntegrationProjectionCacheInvalidationConsumer, TestCacheInvalidate |
| Feedback collection (gateway → gRPC → Kafka) | ADR-002 | E04-F05 | TestFeedbackPublish, TestIntegrationProjectionGRPC |
| p99 < 50ms | ADR-012 | E04-F06, E08-F01 | TestProjectionLatencyP99, projection_latency.js |

### 4.6 MCP Gateway

| Требование TRS | ADR | Эпик / Фича | Тест |
| :--- | :--- | :--- | :--- |
| MCP spec implementation | ADR-004 | E03-F01 | TestMCPInitialize, TestMCPToolsList, TestIntegrationMCPEndToEnd |
| tools/list → Projection (context/budget) | ADR-004 | E03-F01 | TestMCPToolsList, TestToolsListPassesContext |
| tools/call → Runtime (Skill/Routine интерпретатор) | ADR-004 | E03-F01 | TestMCPToolsCall, TestArtifactExecutorRunsSkillSteps, TestArtifactExecutorRefusesDraft |
| tools/call → Reflex eval | ADR-004, ADR-017 | E03-F01 | TestReflexExecutionE2E |
| Gateway list/call from repository catalog | ADR-017 | E03-F04 | TestSeedCreatesApprovedArtifacts, TestStaticToolsAvailableViaMCP |
| MCP Streamable HTTP + legacy SSE transport | ADR-004, ADR-013 | E03-F01 | TestMCPStreamableHTTP, TestMCPSSEStreaming |
| Admin OIDC + API-key enforcement | ADR-010 | E03, E06 | TestAdminOIDCEnforcement |
| Cursor pagination (ontology + reviews) | ADR-013 | E01, E06 | TestOntologyListPagination, TestReviewListPagination |
| Structured provenance API | ADR-013 | E02, E10 | TestProvenancePanelData |
| AuthN/AuthZ (API-key + JWT, RBAC c reviewer) | ADR-010 | E03-F02 | TestAuthValidKey, TestAuthValidJWT, TestAuthExpiredJWT, TestRBACReviewer, TestRBACAgentCannotAccessAdmin |
| Trace streaming → Kafka | ADR-002 | E03-F03 | TestIntegrationTraceEventPublish, TestBuildTraceEvent, TestBuildTraceEventIncludesContextSnapshot |
| Static DSL tools (seeded baseline) | ADR-004 | E03-F04-T02, M1-5 | TestStaticToolsAvailableViaMCP |
| PII scrubbing | ADR-010 | E03-F03 | TestScrubEmail, TestScrubPhone, TestScrubSSN, TestPIIScrubbingE2E |
| Circuit breaker + retry на gRPC-клиентах | ADR-001 | E03-F04 | TestBreakerOpensAfterConsecutiveFailures, TestRetryRecoversFromTransientFailure |

---

## 2. Нефункциональные требования (TRS §7)

| NFR | Значение | ADR | Эпик | Тест |
| :--- | :--- | :--- | :--- | :--- |
| Latency (Projection) p99 | < 50 ms | ADR-012 | E04, E08 | TestProjectionLatencyP99, projection_latency.js |
| Throughput (Interceptor) | > 1000 ev/s | ADR-002 | E05, E08 | TestInterceptorThroughput, interceptor_throughput.js |
| Availability | 99.9% | ADR-007 | E07, E08 | Helm rollingUpdate (maxUnavailable 0); TestRollingUpdate (CI job `deploy-e2e`) |
| Data Retention (logs) | 30 days | ADR-002 | E00, E05 | TestIntegrationTopicRetentionConfig, Kafka retention config |
| Data Retention (artifacts) | Unlimited | ADR-005 | E02 | — |
| Security (mTLS) | Required | ADR-010 | E08 | TestMTLSConnectionAccepted, TestMTLSConnectionRejectedForForeignCA, TestIntegrationMTLSServicesRoundTrip (kind, `AES_KIND_TESTS=1`) |
| Security (Kafka TLS/SASL) | Required | ADR-010, ADR-002 | E00, E08 | TestIntegrationKafkaTLSConfigWiring |
| Security (RBAC) | Required | ADR-010 | E03, E06 | TestRBACAgentCannotAccessAdmin, TestRBACAdminAccessesAgentEndpoints, TestRBACReviewer |
| Scalability (HPA) | Horizontal | ADR-007 | E07 | helm HPA templates |
| Test Coverage | ≥ 80% per service + aggregate | ADR-006 | E00 | `make coverage-gate` — aggregate и 6 пакетов `internal/{repository,ontology,gateway,validation,projection,interceptor}` ≥80% (CI, блокирует merge) |
| Deploy Time (compose) | ≤ 5 min | ADR-007 | E07 | TestComposeDemoStartup (CI job `compose-demo`; локально — `AES_ACCEPTANCE_COMPOSE=1`) |
| Observability | 100% services | ADR-011 | E00, E08 | TestDashboardsExist |

---

## 3. Критерии приемки (TRS §14)

| AC | Описание | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| AC-1 | Agent task via projected tools | E03, E04, E08 | TestAgentTaskViaProjection |
| AC-2 | Task success → Skill → Routine → Reflex (LLM agent + MCP) | E03, E05, E08 | TestFullEvolutionE2E |
| AC-2-reg | Platform evolution pipeline (synthetic regression) | E03, E05, E08 | TestFullEvolutionE2E_Synthetic |
| AC-2-legacy | N traces → candidate Skill (legacy interceptor) | E05, E08 | TestLegacyNgramEvolution (`AES_EVOLUTION_LEGACY_MINER=1`) |
| AC-3 | Candidate → validation → available | E06, E08 | TestFullEvolutionE2E |
| AC-4 | Token cost reduction ≥ 20% (projection filtering) | E05, E08 | TestTokenCostReduction |
| AC-4b | Token cost reduction ≥ 20% (compiled routine proxy) | E05, E08 | TestTokenCostReflex |
| AC-5 | tools/list p99 ≤ 50ms (10K) | E04, E08 | TestProjectionLatencyP99, TestCacheHitRatio (nightly CI job `load-nightly`, `AES_LOAD_NIGHTLY=1`) |
| AC-D1 | compose demo up ≤ 5 min | E07 | TestComposeDemoStartup (`AES_ACCEPTANCE_COMPOSE=1`); dev hot-reload — TestComposeDevStartup |
| AC-D2 | helm install staging succeeds | E07 | TestHelmInstall (CI job `deploy-e2e` на kind); helm lint + template — CI job `helm-lint` |
| AC-D3 | All /healthz + /readyz | E07 | TestComposeDemoStartup (/readyz всех сервисов), scripts/smoke-test.sh |
| AC-D4 | Rolling update no downtime | E07, E08 | TestRollingUpdate (CI job `deploy-e2e`) |
| AC-CAT-1 | Unified catalog: seed → APPROVED artifacts visible via MCP | E02, E03 | TestSeedCreatesApprovedArtifacts, TestStaticToolsAvailableViaMCP |
| AC-ONT-1 | `ValidateOntologyRefs` + `composed_of` projection | E01, E04 | TestValidateOntologyRefs, TestPipelineComposedOfExpansion |
| AC-LC-1 | Admin promote/deprecate without SQL; archive before purge | E06, E02 | TestAdminDeprecateApproved, TestDeprecatedArchiveBeforeDelete |
| AC-PROV-1 | Structured provenance UI + lifecycle timeline | E10, E09 | TestProvenancePanelData |
| AC-Q1 | Coverage ≥ 80% per service | E00 | `make coverage-gate` — per-package gate для 6 сервисов (CI job `test`) |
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
| E2E (docker-compose) | ADR-006, ADR-018 | E08-F03 | TestFullEvolutionE2E (LLM gate), TestFullEvolutionE2E_Synthetic, TestLegacyNgramEvolution, TestComposeDemoStartup, TestComposeDevStartup |
| Load (k6 + Go) | ADR-006 | E08-F01 | projection_latency.js, TestProjectionLatencyP99, TestCacheHitRatio (nightly CI job load-nightly) |

---

## 5. Развертывание (TRS §8)

| Требование | ADR | Эпик | Тест |
| :--- | :--- | :--- | :--- |
| Docker per-service images | ADR-007 | E07-F01 | docker build CI (job `docker-build`) |
| docker-compose profiles (infra/dev/demo) | ADR-007 | E00-F04, E07-F02 | TestComposeDemoStartup, TestComposeDevStartup |
| kind deploy e2e (helm install + rollout) | ADR-007 | E07, E08 | CI job `deploy-e2e`: TestHelmInstall, TestRollingUpdate |
| Helm chart (umbrella subcharts) | ADR-007 | E07-F03 | helm lint (CI job `helm-lint`); TestHelmSubchartInstall, TestExternalSecretsSync |
| Values matrix (dev/staging/prod) | ADR-007 | E07-F03-T04 | helm template -f |
| 12-factor config | ADR-007 | E00-F03-T01 | TestLoadFromEnv, TestEnvOverridesFile |
| Confluent Schema Registry (protobuf serde) | ADR-002 | E00-F01 | TestSchemaRegisterAndRoundTrip, TestSchemaRegistryDisabledUsesRawProtobuf, TestIntegrationKafkaProduceConsume; compose `:8081`, Helm `AES_SCHEMA_REGISTRY_URL` |
| Kafka TLS/SASL client config | ADR-002, ADR-010 | E00, E08 | TestIntegrationKafkaTLSConfigWiring; env `AES_KAFKA_TLS_*`, `AES_KAFKA_SASL_*` |
| K8s sandbox runner (`AES_VALIDATION_SANDBOX_MODE`) | ADR-009 | E06-F03, E08 | TestSandboxJobCreation … TestSandboxResourceLimits; Helm `local\|k8s` |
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
| Функциональные (§4) | 60 | 60 | 60 |
| NFR (§7) | 12 | 12 | 11 (бессрочное хранение артефактов — политика, без отдельного автотеста) |
| Acceptance (§14) | 16 | 16 | 16 |
| TDD (§6) | 6 | 6 | 6 |
| Deployment (§8) | 12 | 12 | 12 |
| Observability (§9) | 6 | 6 | 6 |
| **Итого** | **112** | **112** | **111** |

Все пункты [ADR-013](../adr/ADR-013-implementation-closure.md) закрыты (`IMPLEMENTED`).
Семантика каталога и онтологии — [ADR-017](../adr/ADR-017-ontology-and-catalog.md).

---

## 8. Tool Federation & Admin UI (E09)

| Требование | ADR | Эпик | Тест / артефакт |
| :--- | :--- | :--- | :--- |
| Tool Registry CRUD + sync | ADR-015 | E09 | `registry.v1` proto, migration `000006`, smoke registry REST |
| Kafka `tool.source.updated` → projection cache flush | ADR-015 | E09 | `TopicToolSourceUpdated`, projection invalidation consumer |
| MCP stdio provider | ADR-015 | E09 | `internal/federation/mcp_stdio.go` |
| Federation factory (mcp_http, builtin, script) | ADR-015 | E09 | `internal/federation/mcp_http_test.go` (Accept, session, call), `TestIntegrationToolRegistryMCPHTTPSync` (builtin + mcp_http sync) |
| Gateway federated tools `{id}__{name}` | ADR-015 | E09 | `TestIntegrationGatewayFederatedToolCall`, smoke MCP |
| Sync errors → FailedPrecondition (not Internal 13) | ADR-015 | E09 | `internal/registry/grpc_test.go` |
| Validation + Audit REST | ADR-015 | E09 | `validation.proto` HTTP, `audit.proto` |
| Baseline builtins in gateway | ADR-015 | E09 | `NewBaselineBuiltins`, smoke `tools/call echo` |
| Admin UI (Nuxt 4 + Nuxt UI v4) | ADR-015 | E09 | `web/admin/`, compose `demo` profile `:3001` |
| User docs RU/EN | ADR-015 | E09 | `docs/user/` |

## 9. Telemetry & Session Explorer (E10)

| Требование | ADR | Эпик | Тест / артефакт |
| :--- | :--- | :--- | :--- |
| Telemetry read model tables | ADR-016 | E10 | migration `000007`, `internal/telemetry/store.go` |
| Kafka → PostgreSQL ingest | ADR-016 | E10 | `internal/telemetry/consumer.go`, `cmd/telemetry` |
| Sessions REST API | ADR-016 | E10 | `api/telemetry/v1/telemetry.proto`, `TestIntegrationTelemetryAPI` |
| Product KPI `/metrics/product` | ADR-016 | E10 | Admin dashboard `KpiGrid`, BFF `/api/metrics/product` |
| Admin UI v2 scoped features | ADR-016 | E10 | `web/admin/app/features/`, eslint/smoke no `:deep/:global` |
| Session trace timeline UI | ADR-016 | E10 | `/sessions/:id`, `TraceTimeline`, `EvolutionRail` |

## 10. Operator Platform Alignment (E11)

| Operator AC | Wave | Тест / артефакт |
| :--- | :--- | :--- |
| Federated tools never listed as Reflex; `catalog_kind=federated_tool` | W1 | migration `000012`, `TestExcludeFederatedCatalog`, `POST /tool-sources:reconcile-legacy` |
| Source slug namespacing `{slug}__{tool}` | W1 | `tool_sources.slug`, `ToolSource.NamespaceKey()` |
| Federated step routing in skill execution | W1 | `cmd/gateway` FederatedExecutor as step delegate, `TestIntegrationGatewayFederatedToolCall` |
| Taxonomy domains CRUD | W2 | `ListTaxonomyDomains` REST, `TestTaxonomyDomainCRUD`, Admin `TaxonomyPanel` |
| Ontology hub tabs (Taxonomy / Types / Relations / Lifecycle) | W2 | `web/admin/app/pages/ontology/index.vue` |
| Unified catalog tabs by `catalog_kind` | W2 | `ListArtifacts` filter, Admin `/artifacts` tabs |
| Context-gated `tools/list` (meta + baseline only by default) | W3 | `TestToolsListDefaultMinimal`, `internal/gateway/mcp.go` |
| Projection cache flush + embedding reindex ops | W3 | `POST /projection/cache:flush`, `POST /artifacts:reindex-embeddings`, Settings ops |
| Integration skill wizard | W4 | `POST /tool-sources/{id}/integration-skill`, Admin cached tools page |
| Compose demo MCP fixture | W4 | `cmd/fixture-mcp`, compose `fixture-mcp` service (`demo` profile) |
| Split session agent vs lifecycle telemetry | W5 | `GetSessionAgentEvents`, `GetSessionLifecycle`, `/sessions/:id` |
| Session → review → artifact deep links | W5 | `sessions/[id].vue` lifecycle rail |
| Provenance empty state (baseline/federated) | W5 | `artifacts/[id].vue` |
| Experiments nav hidden when no reports | W6 | `AppSidebar.vue` |
