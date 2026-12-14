# ADR-002: Apache Kafka как шина событий

## Status
Accepted

## Context
AES — event-driven платформа. Сервисы взаимодействуют асинхронно: Gateway публикует trace events, Interceptor генерирует candidates, Validation публикует validated artifacts, Projection инвалидирует кэш.

Требования к шине:
- throughput > 1000 events/sec (Interceptor);
- at-least-once delivery с idempotent consumers;
- schema evolution (protobuf payloads);
- compacted topics для state events;
- production deployment в K8s (Strimzi).

## Decision
1. **Apache Kafka** — единственная шина событий AES.
2. Protobuf payloads, зарегистрированные в Schema Registry.
3. Consumer groups для horizontal scaling каждого consumer-сервиса.
4. DLQ topics (`*.dlq`) для poison messages.

### Топология Topics

| Topic | Partitions | Retention | Cleanup Policy | Key |
| :--- | :--- | :--- | :--- | :--- |
| `agent.trace.completed` | 12 | 30 days | delete | `session_id` |
| `artifact.candidate.created` | 6 | unlimited | compact | `artifact_id` |
| `artifact.validated` | 6 | unlimited | compact | `artifact_id` |
| `artifact.published` | 6 | unlimited | compact | `artifact_id` |
| `artifact.deprecated` | 3 | unlimited | compact | `artifact_id` |
| `projection.feedback` | 6 | 7 days | delete | `session_id` |

### Consumer Groups

| Group ID | Service | Topics |
| :--- | :--- | :--- |
| `aes-interceptor-traces` | aes-interceptor | `agent.trace.completed` |
| `aes-validation-candidates` | aes-validation | `artifact.candidate.created` |
| `aes-repository-writer` | aes-repository | `artifact.candidate.created`, `artifact.validated`, `artifact.published` |
| `aes-projection-cache` | aes-projection | `artifact.published`, `artifact.deprecated` |
| `aes-interceptor-feedback` | aes-interceptor | `projection.feedback` |

## Consequences

### Positive
- Industry standard; богатая экосистема (Strimzi, Confluent, kafkactl).
- Compacted topics идеальны для state events (artifact lifecycle).
- Horizontal scaling через partitions + consumer groups.
- Schema Registry обеспечивает contract compatibility.

### Negative
- Невозможен embedded mode (в отличие от NATS) — Kafka обязательна даже в dev.
- Operational overhead: ZooKeeper/KRaft, broker tuning.
- Latency выше NATS (~5-10ms vs ~1ms) — acceptable для async pipeline.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| NATS JetStream | Embedded mode удобен, но менее mature для high-throughput; пользователь выбрал Kafka |
| RabbitMQ | Нет compacted topics; сложнее replay |
| Абстракция Kafka/NATS | Premature abstraction; YAGNI на Phase 1 |

## References
- [TRS-AES-v2.md §5.3](../trs/TRS-AES-v2.md)
- [E00-foundation.md](../plan/epics/E00-foundation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
