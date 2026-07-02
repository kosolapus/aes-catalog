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

| Actor | Auth Method | Roles |
| :--- | :--- | :--- |
| LLM Agent | API-key or JWT (issued by Gateway) | `agent` |
| Human Reviewer | OAuth2/OIDC (Keycloak) | `reviewer` |
| Admin | OAuth2/OIDC | `admin` |
| Service-to-Service | mTLS client certificates | `service` |

RBAC matrix:

| Action | agent | reviewer | admin |
| :--- | :--- | :--- | :--- |
| tools/list | ✓ | — | ✓ |
| tools/call | ✓ | — | ✓ |
| Review artifact | — | ✓ | ✓ |
| Manage ontology | — | — | ✓ |
| Deprecate artifact | — | — | ✓ |
| View traces | — | ✓ | ✓ |

### 3. Data Protection

- **PII Scrubbing:** Gateway middleware removes/masks PII fields (email, phone, SSN patterns) from trace events before Kafka publish.
- **Secrets:** Never in env plaintext in prod; use K8s Secrets / External Secrets Operator / Vault.
- **Reflex Code:** Stored in MinIO with bucket policy deny-public; accessed only by sandbox runner.
- **Audit Log:** All status transitions logged with actor, timestamp, reason.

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
- [E06-validation.md](../plan/epics/E06-validation.md)
- [E08-hardening.md](../plan/epics/E08-hardening.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
