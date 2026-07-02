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
| Canary Monitor | Background goroutine + Prometheus query | After EXPERIMENTAL publish |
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
- [E06-validation.md](../plan/epics/E06-validation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
