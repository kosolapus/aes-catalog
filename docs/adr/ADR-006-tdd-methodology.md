# ADR-006: TDD как обязательная методология разработки

## Status
Accepted

## Context
AES — complex distributed system с 6 микросервисами, event-driven interactions, strict NFR (50ms p99, 1000 ev/s). Без системного подхода к тестированию:
- regressions в event pipeline обнаруживаются поздно;
- contract breaking changes проходят в production;
- NFR violations выявляются только на load test в конце Phase 4.

## Decision
1. **TDD (Test-Driven Development)** — обязательная методология для всего функционального кода AES.
2. **Red-Green-Refactor** cycle для каждого таска.
3. **Contract-first:** proto definitions + contract tests **до** service implementation.

### Пирамида тестов

```
         ┌─────────┐
         │  E2E    │  docker-compose full stack
         ├─────────┤
         │Contract │  proto validation, API compatibility
         ├─────────┤
         │Integr.  │  testcontainers-go (PG, Kafka, Redis, MinIO)
         ├─────────┤
         │  Unit   │  testify + mock (≥ 80% business logic)
         └─────────┘
```

### Инструменты

| Tool | Purpose |
| :--- | :--- |
| `testify` | Assertions, mocks, suites |
| `testcontainers-go` | Integration tests with real dependencies |
| `buf` | Proto lint + breaking change detection |
| `k6` | Load/performance tests (NFR validation) |
| `golangci-lint` | Static analysis (includes gosec) |
| `go test -cover` | Coverage reporting |
| `Trivy` | Container vulnerability scanning |

### CI Gates (mandatory)

| Gate | Threshold | Blocks |
| :--- | :--- | :--- |
| Unit test pass | 100% | Merge |
| Coverage (business logic) | ≥ 80% | Merge |
| Contract test pass | 100% | Merge |
| Integration test pass | 100% | Merge |
| golangci-lint | 0 errors | Merge |
| Trivy scan | 0 critical/high | Deploy |

### TDD Workflow per Task

1. **Read** task description + AC from plan.
2. **Write** failing unit test(s) for the behavior.
3. **Run** `go test` → RED.
4. **Implement** minimal code → GREEN.
5. **Refactor** if needed → still GREEN.
6. **Write** integration test(s) if task involves external deps.
7. **Update** proto/contracts if API changed → contract test first.
8. **Commit** with test + implementation together.

## Consequences

### Positive
- Regressions caught early; confidence in refactoring.
- Living documentation via tests.
- NFR validated incrementally (not just at end).
- Contract compatibility guaranteed by CI.

### Negative
- Initial velocity slower (tests first).
- Integration tests with testcontainers — slower CI (~2-3 min per service).
- Mock maintenance overhead for complex interactions.
- 80% coverage target may encourage low-value tests — mitigated by code review.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Test-after (write tests post-implementation) | Lower coverage quality; tests become afterthought |
| BDD (Cucumber/Godog) | Overhead for Go microservices; testify sufficient |
| 100% coverage target | Diminishing returns; 80% business logic is pragmatic |

## References
- [TRS-AES-v2.md §6](../trs/TRS-AES-v2.md)
- [DOR-DOD.md](../plan/DOR-DOD.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
