# ADR-009: Оркестрация Validation Pipeline

## Status
Accepted

## Context
Validation Pipeline — multi-step процесс: routing by risk score → canary / sandbox / human review → status update → publish event. Исходное ТЗ предлагало Temporal/Airflow для оркестрации.

Temporal/Airflow добавляют:
- отдельный operational component;
- learning curve;
- overhead для 3 validation modes.

## Decision
1. **Kafka-driven state machine** — основной orchestrator Validation Pipeline.
2. **Kubernetes Jobs** — для Sandbox Executor (isolated container runs).
3. **In-process workers** — для Canary monitoring и Human Review queue.

### Architecture

```mermaid
stateDiagram-v2
    [*] --> ReceiveCandidate: artifact.candidate.created
    ReceiveCandidate --> RouteByRisk: parse risk_score
    
    RouteByRisk --> Canary: risk=low
    RouteByRisk --> Sandbox: risk=medium
    RouteByRisk --> HumanReview: risk=high
    
    Canary --> PublishExperimental: instant
    PublishExperimental --> MonitorCanary: background goroutine
    MonitorCanary --> PromoteVerified: metrics OK
    MonitorCanary --> Deprecate: metrics FAIL
    
    Sandbox --> CreateK8sJob: generate test cases
    CreateK8sJob --> WaitJobComplete: poll status
    WaitJobComplete --> PublishVerified: pass
    WaitJobUpComplete --> Reject: fail
    
    HumanReview --> WaitVerdict: create review card
    WaitVerdict --> PublishApproved: approve
    WaitVerdict --> Reject: reject
    WaitVerdict --> ReValidate: edit
    
    PromoteVerified --> [*]: artifact.published
    PublishVerified --> [*]: artifact.published
    PublishApproved --> [*]: artifact.published
    Deprecate --> [*]: artifact.deprecated
    Reject --> [*]: artifact.validated (rejected)
```

### Components

| Component | Implementation | Trigger |
| :--- | :--- | :--- |
| Risk Router | Kafka consumer → switch by `risk_level` | `artifact.candidate.created` |
| Canary Monitor | Background goroutine + **repository usage metrics** | After EXPERIMENTAL publish |
| Sandbox Runner | K8s Job creation via client-go | risk=medium |
| Review Queue | PostgreSQL table + REST API | risk=high |
| Status Publisher | Kafka producer | On any terminal transition |

### Sandbox Job Spec

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: aes-sandbox-{artifact_id}-{timestamp}
spec:
  ttlSecondsAfterFinished: 3600
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: sandbox
          image: aes-sandbox-runner:latest
          env:
            - name: ARTIFACT_ID
              value: "{artifact_id}"
            - name: TEST_CASES
              value: "{test_cases_json}"
          resources:
            limits:
              cpu: "1"
              memory: 512Mi
      activeDeadlineSeconds: 300
```

For docker-compose (no K8s): sandbox runs as `docker run --rm --network=sandbox-net`.

### Canary Metrics Source

Canary auto-promote and auto-rollback read **repository artifact usage metrics** (call count, error rate, latency aggregates from trace ingestion) — not Prometheus queries. This keeps canary decisions consistent with the catalog's ground truth ([ADR-005](ADR-005-storage-strategy.md)).

### Admin Command Surface (Kafka-only Writes)

Admin and reviewer mutations that change artifact state **must** publish Kafka events; direct repository gRPC writes for lifecycle are forbidden:

| RPC | Event / effect | Wave |
| :--- | :--- | :--- |
| `TransitionArtifactStatus` | `artifact.metadata.updated` / status transition | W3 |
| `UpdateArtifactOntologyRefs` | `artifact.metadata.updated` | W3 |

Validation service is the sole publisher for these admin commands. Repository consumer applies changes idempotently.

### High-Risk Path

For `risk=high` candidates, a single human verdict may advance the artifact through review in one step:

```
DRAFT → (review queued) → VERIFIED + APPROVED
```

When the reviewer approves a high-risk card, Validation publishes both sandbox-equivalent verification and APPROVED status in one atomic verdict flow. Reject and edit paths unchanged.

### External Notifiers (Wave 3 — required)

Slack incoming webhook and Jira REST issue creation **must** be implemented in [`internal/validation/notify.go`](../../internal/validation/notify.go) — not optional stubs:

- Env: `AES_VALIDATION_SLACK_WEBHOOK_URL`, `AES_VALIDATION_JIRA_*`
- Notify on: review queued, verdict applied, canary rollback
- Blocking test: `TestSlackJiraNotifierDelivery` ([ADR-013](ADR-013-implementation-closure.md) §9)

## Consequences

### Positive
- No external orchestrator dependency (Temporal/Airflow).
- Kafka-native: validation events are first-class citizens.
- K8s Jobs provide natural isolation for sandbox.
- Simpler ops: one less system to maintain.

### Negative
- Custom state machine — must handle failures, retries, timeouts manually.
- No visual workflow editor (Temporal UI).
- Long-running human review requires polling/timeout logic.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Temporal | Extra service; overkill for 3 modes |
| Apache Airflow | Python dependency; heavy for microservice |
| Camunda/Zeebe | BPMN overhead; team has no expertise |

## References
- [TRS-AES-v2.md §4.4](../trs/TRS-AES-v2.md)
- [ADR-008-artifact-lifecycle.md](ADR-008-artifact-lifecycle.md)
- [ADR-010-security.md](ADR-010-security.md)
- [ADR-013-implementation-closure.md](ADR-013-implementation-closure.md)
- [E06-validation.md](../plan/epics/E06-validation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
| 2026-07-03 | AES Team | Repository canary metrics, admin Kafka commands, high-risk path, Slack/Jira required |
