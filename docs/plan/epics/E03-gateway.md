# E03 — MCP Gateway / Adapter

| Поле | Значение |
| :--- | :--- |
| **Phase** | 1 |
| **Зависимости** | E00, E02, E04 (partial — Projection read path) |
| **ADR** | [ADR-004](../adr/ADR-004-contract-first-api.md), [ADR-010](../adr/ADR-010-security.md) |
| **Сервис** | `aes-gateway` |
| **Оценка** | 2-3 недели |

## DoR Эпика

- [x] E00 Done
- [x] E04-F01 (Projection gRPC read) ready or stubbed
- [x] ADR-004, ADR-010 accepted

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E03-AC-1 | MCP tools/list возвращает инструменты от Projection Operator | e2e: TestMCPToolsList |
| E03-AC-2 | MCP tools/call проксирует вызов к backend | e2e: TestMCPToolsCall |
| E03-AC-3 | Trace events публикуются в Kafka на каждый tools/call | integration: TestTraceEventPublish |
| E03-AC-4 | Auth: запрос без API-key → 401 | unit: TestAuthRequired |
| E03-AC-5 | PII scrubbed из trace events перед Kafka publish | unit: TestPIIScrubbing |
| E03-AC-6 | Coverage ≥ 80% | CI coverage report |

---

## F01 — MCP Protocol Implementation

**Описание:** Реализация MCP JSON-RPC over HTTP/SSE.

### E03-F01-T01: MCP JSON-RPC handler skeleton

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00 done |
| **TDD** | `TestMCPInitialize`, `TestMCPInvalidMethod`, `TestMCPMalformedJSON` |
| **AC** | HTTP handler parses JSON-RPC 2.0; supports initialize, ping methods |
| **Зависимости** | E00 |

### E03-F01-T02: MCP tools/list handler

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done; E04 Projection gRPC stub |
| **TDD** | `TestMCPToolsList`, `TestMCPToolsListEmpty`, `TestMCPToolsListWithContext` |
| **AC** | tools/list → gRPC call to Projection → return MCP tool descriptors |
| **Зависимости** | T01, E04 |

### E03-F01-T03: MCP tools/call handler

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `TestMCPToolsCall`, `TestMCPToolsCallNotFound`, `TestMCPToolsCallError` |
| **AC** | tools/call → proxy to backend / execution runtime; return result or error |
| **Зависимости** | T01 |

### E03-F01-T04: MCP resources/list + resources/read

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done; E02 Repository read API |
| **TDD** | `TestMCPResourcesList`, `TestMCPResourcesRead` |
| **AC** | resources/list → list artifacts; resources/read → get artifact by URI |
| **Зависимости** | T01, E02 |

---

## F02 — Authentication & Authorization

**Описание:** AuthN/AuthZ для агентов.

### E03-F02-T01: API-key authentication middleware

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-010 auth section |
| **TDD** | `TestAuthValidKey`, `TestAuthInvalidKey`, `TestAuthMissingKey`, `TestAuthExpiredJWT` |
| **AC** | Middleware validates API-key or JWT; rejects unauthorized with 401 |
| **Зависимости** | F01-T01 |

### E03-F02-T02: RBAC role enforcement

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | `TestRBACAgentRole`, `TestRBACAdminRole`, `TestRBACForbidden` |
| **AC** | agent role: tools/list, tools/call; admin role: all endpoints |
| **Зависимости** | T01 |

---

## F03 — Trace Event Publishing

**Описание:** Стриминг логов исполнения в Kafka.

### E03-F03-T01: Trace event builder

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F02-T02 event proto |
| **TDD** | `TestBuildTraceEvent`, `TestTraceEventFields`, `TestTraceEventCorrelationID` |
| **AC** | Build TraceEvent proto from tools/call request/response; correlation_id = session_id |
| **Зависимости** | F01-T03 |

### E03-F03-T02: PII scrubbing middleware

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-010 PII section |
| **TDD** | `TestScrubEmail`, `TestScrubPhone`, `TestScrubSSN`, `TestScrubPreservesNonPII` |
| **AC** | Regex-based scrubbing of email, phone, SSN patterns from trace event fields |
| **Зависимости** | T01 |

### E03-F03-T03: Kafka publisher for trace events

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01, T02 done; E00-F03-T03 kafka lib |
| **TDD** | `TestPublishTraceEvent`, `TestPublishAsync`, `TestPublishWithScrubbedPII` |
| **AC** | Async publish to agent.trace.completed topic; non-blocking; PII scrubbed |
| **Зависимости** | T01, T02, E00-F03-T03 |

---

## F04 — Service Integration

### E03-F04-T01: Wire service main.go

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | All F01-F03 done |
| **TDD** | `TestGatewayServiceStartup`, `TestGatewayHealthCheck`, `TestGatewayMCPEndToEnd` |
| **AC** | cmd/gateway/main.go wires MCP handler, auth, trace publisher, gRPC clients, observability |
| **Зависимости** | F01-F03 |

### E03-F04-T02: Static tools seed data

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | E02, E01 done |
| **TDD** | `TestSeedStaticTools`, `TestStaticToolsAvailableViaMCP` |
| **AC** | Seed script loads initial DSL Tools into Repository; available via tools/list |
| **Зависимости** | E02, E01 |
