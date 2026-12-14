# E08 — Hardening & Production Readiness

| Поле | Значение |
| :--- | :--- |
| **Phase** | 4 |
| **Зависимости** | E00–E07 (all services + deployment) |
| **ADR** | [ADR-010](../adr/ADR-010-security.md), [ADR-011](../adr/ADR-011-observability.md) |
| **Оценка** | 3-4 недели |

## DoR Эпика

- [x] E00–E07 Done
- [x] docker-compose demo profile working
- [x] ADR-010, ADR-011 accepted

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E08-AC-1 | Projection p99 < 50ms при 10K artifacts | k6: projection_latency.js |
| E08-AC-2 | Interceptor throughput > 1000 ev/s | k6: interceptor_throughput.js |
| E08-AC-3 | mTLS между сервисами в staging/prod | security: TestMTLSConnection |
| E08-AC-4 | PII scrubbing verified end-to-end | security: TestPIIScrubbingE2E |
| E08-AC-5 | Full evolution cycle E2E test passes | e2e: TestFullEvolutionCycle |
| E08-AC-6 | Token cost reduction ≥ 20% with Reflex | benchmark: TestTokenCostReduction |
| E08-AC-7 | Grafana dashboards operational | smoke: TestDashboardsExist |
| E08-AC-8 | Auto-deprecation policies working | integration: TestAutoDeprecation |
| E08-AC-9 | All TRS §14 acceptance criteria pass | acceptance test suite |

---

## F01 — Load & Performance Testing

**Описание:** k6 load tests для NFR validation.

### E08-F01-T01: Projection latency load test

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E04 done; 10K artifacts seeded |
| **TDD** | k6: `tests/load/projection_latency.js` — 100 VUs, 5min, assert p99 < 50ms |
| **AC** | Test passes with 10K artifacts; results exported to JSON for CI |
| **Зависимости** | E04 |

### E08-F01-T02: Interceptor throughput load test

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E05 done |
| **TDD** | k6: `tests/load/interceptor_throughput.js` — produce 1000 ev/s, assert lag < 100 |
| **AC** | Test passes; consumer keeps up with 1000 ev/s sustained for 10 min |
| **Зависимости** | E05 |

### E08-F01-T03: Seed data generator (10K artifacts)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E02 done |
| **TDD** | Script: `scripts/seed-artifacts.sh` — creates 10K artifacts with embeddings |
| **AC** | Seed script populates repository; verified count via API |
| **Зависимости** | E02 |

---

## F02 — Security Hardening

**Описание:** mTLS, PII scrubbing verification, security audit.

### E08-F02-T01: mTLS between services

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | ADR-010 mTLS section; E07 Helm chart |
| **TDD** | `TestMTLSConnectionAccepted`, `TestMTLSConnectionRejected`, `TestMTLSWithoutCertFails` |
| **AC** | cert-manager issues certs; gRPC clients use mTLS; plain connection rejected |
| **Зависимости** | E07 |

### E08-F02-T02: PII scrubbing E2E verification

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E03-F03-T02 PII scrubbing |
| **TDD** | e2e: `TestPIIScrubbingE2E` — send trace with PII → verify Kafka message has no PII |
| **AC** | Email, phone, SSN patterns not present in Kafka messages |
| **Зависимости** | E03 |

### E08-F02-T03: Sandbox isolation verification

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E06-F03 sandbox |
| **TDD** | `TestSandboxNoEgress`, `TestSandboxNoHostAccess`, `TestSandboxResourceLimits` |
| **AC** | Sandbox container cannot reach external network; no host mounts; CPU/memory limits enforced |
| **Зависимости** | E06 |

### E08-F02-T04: Security audit checklist

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F02-T01..T03 done |
| **TDD** | Checklist review: all ADR-010 items verified |
| **AC** | Document: security audit results; all items pass or have mitigation plan |
| **Зависимости** | T01, T02, T03 |

---

## F03 — E2E Acceptance Tests

**Описание:** Полные сценарии из TRS §14.

### E08-F03-T01: E2E — Agent task via projected tools

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | E03, E04 done; demo profile |
| **TDD** | e2e: `TestAgentTaskViaProjection` — MCP tools/list → tools/call → success (AC-1) |
| **AC** | Agent completes task using only projected tools |
| **Зависимости** | E03, E04 |

### E08-F03-T02: E2E — Full evolution cycle

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | E05, E06 done |
| **TDD** | e2e: `TestFullEvolutionCycle` — N traces → candidate → validation → publish → available (AC-2, AC-3) |
| **AC** | Full cycle completes without manual intervention (canary mode) |
| **Зависимости** | E05, E06 |

### E08-F03-T03: Benchmark — Token cost reduction

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E05 reflex compilation |
| **TDD** | benchmark: `TestTokenCostReduction` — same task before/after reflex; assert ≥ 20% reduction (AC-4) |
| **AC** | Measurable token cost reduction ≥ 20% |
| **Зависимости** | E05 |

---

## F04 — Observability Dashboards

**Описание:** Grafana dashboards и alerting.

### E08-F04-T01: Grafana dashboards

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-011 dashboards list |
| **TDD** | Smoke: dashboards exist and render in Grafana |
| **AC** | 5 dashboards: Overview, Projection, Interceptor, Validation, Kafka Health |
| **Зависимости** | E00-F03-T05 |

### E08-F04-T02: Alerting rules

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | Test alert rules fire on threshold breach (promtool check rules) |
| **AC** | Alerts: projection p99 > 50ms, interceptor lag > 1000, validation queue > 100 |
| **Зависимости** | T01 |

---

## F05 — Auto-Deprecation & Lifecycle

**Описание:** Verification of lifecycle policies.

### E08-F05-T01: Auto-deprecation integration test

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E02-F07 TTL engine |
| **TDD** | integration: `TestAutoDeprecation` — create DRAFT > 7d → verify DEPRECATED |
| **AC** | TTL policies execute correctly; deprecated artifacts removed from projection |
| **Зависимости** | E02 |

### E08-F05-T02: Canary auto-rollback test

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E06-F02 canary monitor |
| **TDD** | integration: `TestCanaryAutoRollback` — simulate high error rate → DEPRECATED |
| **AC** | Canary artifact auto-deprecated when error_rate exceeds threshold |
| **Зависимости** | E06 |

---

## F06 — Documentation & Runbooks

### E08-F06-T01: Operations runbook

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | All epics done |
| **TDD** | Doc review: runbook covers deploy, rollback, scaling, troubleshooting |
| **AC** | Runbook: deploy, rollback, scale, Kafka lag troubleshooting, DB migration |
| **Зависимости** | E07 |

### E08-F06-T02: Acceptance test suite

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | F03 done |
| **TDD** | Script: `scripts/acceptance-test.sh` — runs all AC from TRS §14 |
| **AC** | All TRS §14 acceptance criteria pass in single test run |
| **Зависимости** | F03 |
