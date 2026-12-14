# ADR-013: Implementation Closure Registry

## Status
Accepted

## Context
Prior audits identified gaps between TRS-AES-v2 and the running platform. The former ADR-013 ("deferred decisions") legitimized incomplete work with DEFERRED/PARTIAL status and "revisit conditions." That framing is removed under the **Zero Deferred** remediation policy: every gap is assigned to a wave, a blocking test, and tracked here until `IMPLEMENTED`.

Waves 0–8 of the semantic remediation plan are complete. All rows below are `IMPLEMENTED` with green CI tests.

## Decision

Each row tracks one implementation gap. **Status** is `IMPLEMENTED` once the assigned wave lands with a green blocking test. No row may remain `DEFERRED`, `PARTIAL`, or `PENDING`.

| # | Item | Former status | Wave | Test | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | MCP Streamable HTTP + legacy SSE transport | DEFERRED | W6 | `TestMCPStreamableHTTP`, `TestMCPSSEStreaming` | IMPLEMENTED |
| 2 | Helm umbrella chart with per-service subcharts | DEFERRED | W7 | `TestHelmSubchartInstall` | IMPLEMENTED |
| 3 | External Secrets Operator / Vault integration | DEFERRED | W7 | `TestExternalSecretsSync` | IMPLEMENTED |
| 4 | Rolling update availability (AC-D4) | — | W5 (kind CI) | `TestRollingUpdate` | IMPLEMENTED |
| 5 | Helm install smoke (AC-D2) | — | W5 (kind CI) | `TestHelmInstall` | IMPLEMENTED |
| 6 | Compose dev profile with hot-reload | — | W5 | `TestComposeDevStartup` | IMPLEMENTED |
| 7 | REFLEX execution in gateway runtime | DEFERRED | W1 | `TestReflexExecutionE2E` | IMPLEMENTED |
| 8 | Real embedding model (HTTPEmbedder) | — | W5 | `HTTPEmbedder` integration (`AES_PROJECTION_EMBEDDER=http`) | IMPLEMENTED |
| 9 | Slack/Jira human review notifiers | DEFERRED | W3 | `TestSlackJiraNotifierDelivery` | IMPLEMENTED |
| 10 | Full OIDC + API-key on admin REST/BFF | PARTIAL | W4 | `TestAdminOIDCEnforcement` | IMPLEMENTED |
| 11 | Unified audit writer on all status transitions | PARTIAL | W3 | `TestAllTransitionsInAuditLog` | IMPLEMENTED |
| 12 | Cursor pagination on ontology + validation lists | PARTIAL | W2+W3 | `TestOntologyListPagination`, `TestReviewListPagination` | IMPLEMENTED |
| 13 | Unified catalog (seed → APPROVED repository artifacts) | drift | W1 | `TestSeedCreatesApprovedArtifacts` | IMPLEMENTED |
| 14 | Admin lifecycle transitions (promote/deprecate) | missing | W3 | `TestAdminDeprecateApproved` | IMPLEMENTED |
| 15 | Structured provenance UI | missing | W5 | `TestProvenancePanelData` | IMPLEMENTED |

**Closure gate (Wave 8):** all 15 rows are `IMPLEMENTED` with green CI tests. Remediation complete.

## Consequences

### Positive
- Single registry of platform gaps with wave ownership and test accountability.
- Documentation and traceability align with implementable targets, not aspirational deferrals.
- CI blocking tests provide objective done criteria per item.

### Negative
- Waves 1–7 carried significant delivery load — merge order was enforced.
- Partial implementations (OIDC on validation gRPC only, audit on some transitions) were completed, not documented away.

## Alternatives Considered

| Alternative | Reason rejected |
| :--- | :--- |
| Keep "deferred decisions" framing | Undermines traceability; gaps never close |
| Mark items IMPLEMENTED without tests | Violates Zero Deferred gate |
| Defer closure to "Phase 2" without customer sign-off | Explicitly forbidden by remediation policy |

## References
- [TRS-AES-v2.md](../trs/TRS-AES-v2.md) §4.4, §4.6, §8.2, §8.3, §10, §14
- [ADR-007-deployment-strategy.md](ADR-007-deployment-strategy.md)
- [ADR-010-security.md](ADR-010-security.md)
- [ADR-017-ontology-and-catalog.md](ADR-017-ontology-and-catalog.md)

## Review History

| Date | Author | Change |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial draft (former deferred-decisions registry) |
| 2026-07-03 | AES Team | Renamed to implementation-closure; Zero Deferred policy; added items 13–15 |
| 2026-07-03 | AES Team | Wave 8 closure: all 15 rows IMPLEMENTED |
