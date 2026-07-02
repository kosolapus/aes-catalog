# ADR-001: Единый стек Go для всех микросервисов

## Status
Accepted

## Context
Исходное ТЗ предполагало полиглот-стек: Python/Rust для Interceptor, Go/Rust для Projection, React/Vue для UI. Это создаёт:
- разнородную инфраструктуру CI/CD (несколько toolchain, несколько Docker base images);
- сложность найма и онбординга;
- overhead на межъязыковые контракты.

Параллельно обсуждалась идея all-in-one бинарника (один процесс, все сервисы). Решение отложено (deferred) — микросервисная декомпозиция сохраняется.

## Decision
1. **Все микросервисы AES реализуются на Go 1.22+**.
2. Stream-processing (Interceptor) — Kafka consumer groups на Go, без Flink/Kafka Streams.
3. Validation UI — минимальный API-first подход; фронтенд (React) — отдельный репозиторий/эпик, не блокирует backend.
4. All-in-one binary — **deferred**; зафиксировано как возможное будущее решение (ADR-revisit при Phase 4).

## Consequences

### Positive
- Единый CI pipeline: `go test`, `go vet`, `golangci-lint`, один Dockerfile pattern.
- Shared libraries (`pkg/`) для config, logging, kafka, grpc middleware.
- Предсказуемая производительность (нет GC pauses Python, нет FFI overhead).
- Простой cross-compilation для multi-arch Docker images.

### Negative
- Go менее выразителен для ML/statistics задач (parameter extraction) — компенсируется чистыми алгоритмами без ML на Phase 2.
- Нет нативной поддержки Flink-style windowing — реализуем in-process state + Kafka offset management.
- Human Review UI потребует отдельного frontend-стека.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Полиглот (Python Interceptor + Go Gateway) | Два CI pipeline, сложнее debug, overhead сериализации |
| Rust для hot-path (Projection) | Дольше time-to-market; Go достаточен для NFR (< 50ms p99) |
| All-in-one binary | Отложено; усложняет независимое масштабирование сервисов |

## References
- [TRS-AES-v2.md §3](../trs/TRS-AES-v2.md)
- [E00-foundation.md](../plan/epics/E00-foundation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
