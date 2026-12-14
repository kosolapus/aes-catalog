# ADR-010: Безопасность платформы AES

## Status
Accepted

## Context
AES обрабатывает:
- trace logs агентов (могут содержать PII, credentials);
- исполняемый код рефлексов (potential code injection);
- human review data (confidential business logic).

Threats:
- Data exfiltration через sandbox.
- Unauthorized artifact publication.
- PII leakage в Kafka topics.
- Man-in-the-middle между сервисами.

## Decision

### 1. Network Security

| Layer | Mechanism |
| :--- | :--- |
| External (Agent → Gateway) | TLS 1.3; JWT/API-key auth |
| Internal (Service ↔ Service) | mTLS via cert-manager (K8s) or compose volume mounts (dev) |
| Sandbox | NetworkPolicy deny-all; no egress except mock endpoints |
| Kafka | SASL/SCRAM auth; TLS encryption in transit |

### 2. Authentication & Authorization

Authentication is **split by surface** — each entry point has an explicit method and enforcement wave:

| Surface | Auth method | Enforcement | Wave |
| :--- | :--- | :--- | :--- |
| Agent MCP (Gateway) | API-key or JWT (issued by Gateway) | Implemented | — |
| Validation gRPC | OIDC JWT (`AES_VALIDATION_OIDC_ISSUER`, `AES_VALIDATION_OIDC_AUDIENCE`); dev fallback API-key | Partial — gRPC only | W4 completes REST |
| Admin REST / BFF (Nuxt) | Full OIDC + API-key; role extraction in middleware | Required by remediation plan | W4 |
| Service-to-service | mTLS client certificates | Implemented (kind/compose) | — |

| Actor | Auth method | Roles |
| :--- | :--- | :--- |
| LLM Agent | API-key or JWT (issued by Gateway) | `agent` |
| Human Reviewer | OAuth2/OIDC (Keycloak) or API-key (dev) | `reviewer` |
| Admin | OAuth2/OIDC + API-key | `admin` |
| Service-to-Service | mTLS client certificates | `service` |

RBAC matrix:

| Action | agent | reviewer | admin |
| :--- | :--- | :--- | :--- |
| tools/list | ✓ | — | ✓ |
| tools/call | ✓ | — | ✓ |
| Review artifact | — | ✓ | ✓ |
| Manage ontology | — | — | ✓ (admin-only; target enforced Wave 4) |
| Deprecate artifact | — | — | ✓ |
| View traces | — | ✓ | ✓ |

### 3. Data Protection

- **PII Scrubbing:** Gateway middleware removes/masks PII fields (email, phone, SSN patterns) from trace events before Kafka publish.
- **Secrets:** Never in env plaintext in prod; use K8s Secrets / External Secrets Operator / Vault.
- **Reflex Code:** Stored in MinIO with bucket policy deny-public; accessed only by sandbox runner and gateway Reflex eval (Wave 1).
- **Audit Log:** Unified audit writer on **all** status transitions with actor, timestamp, reason, and trigger — required by remediation plan Wave 3 ([ADR-013](ADR-013-implementation-closure.md) §11). Partial coverage on `ApplyVerdict` today; lifecycle sweep and admin transitions included in Wave 3 scope.

### 4. Sandbox Isolation

- Ephemeral containers (K8s Job / docker run --rm).
- Read-only root filesystem.
- No host mounts, no privileged mode.
- CPU/memory limits enforced.
- Network: only mock server endpoints reachable.
- Container destroyed after execution (ttlSecondsAfterFinished: 3600).

### 5. Supply Chain

- Docker images scanned by Trivy in CI (0 critical/high to deploy).
- Go modules verified (`go mod verify`).
- Dependabot/Renovate for dependency updates.

## Consequences

### Positive
- Defense in depth: network, auth, data, sandbox layers.
- PII scrubbing at Gateway — single enforcement point.
- mTLS prevents lateral movement.
- Audit trail for compliance.

### Negative
- mTLS adds cert management overhead (cert-manager helps).
- PII scrubbing may remove useful context — configurable patterns.
- Sandbox isolation limits test realism (mocks required).

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| gVisor for sandbox | Additional runtime; K8s Job isolation sufficient for Phase 1-3 |
| API Gateway (Kong/Envoy) for auth | Overkill; Gateway service handles agent auth |
| End-to-end encryption of Kafka payloads | mTLS on transport sufficient; app-level encryption adds complexity |

## References
- [TRS-AES-v2.md §10](../trs/TRS-AES-v2.md)
- [ADR-013-implementation-closure.md](ADR-013-implementation-closure.md) — OIDC §10, audit §11
- [ADR-017-ontology-and-catalog.md](ADR-017-ontology-and-catalog.md) — ontology admin-only
- [E06-validation.md](../plan/epics/E06-validation.md)
- [E08-hardening.md](../plan/epics/E08-hardening.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
| 2026-07-03 | AES Team | Split auth surfaces, Wave 3/4 enforcement targets, audit scope |
