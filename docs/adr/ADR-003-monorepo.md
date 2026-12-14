# ADR-003: Монорепозиторий с общими контрактами

## Status
Accepted

## Context
AES состоит из 6+ микросервисов, разделяющих:
- protobuf-контракты (gRPC API, Kafka event schemas);
- общие библиотеки (config, logging, middleware, kafka client);
- CI/CD pipeline, Docker/Helm templates;
- integration/e2e тесты, затрагивающие несколько сервисов.

Multi-repo подход создаёт versioning hell для shared contracts и усложняет atomic changes.

## Decision
1. **Единый монорепозиторий** `aes-platform`.
2. Структура каталогов:

```
aes-platform/
├── api/                    # protobuf definitions (source of truth)
│   ├── ontology/v1/
│   ├── repository/v1/
│   ├── projection/v1/
│   ├── gateway/v1/
│   ├── interceptor/v1/
│   ├── validation/v1/
│   └── events/v1/          # Kafka event schemas
├── pkg/                    # shared Go libraries
│   ├── config/
│   ├── logging/
│   ├── kafka/
│   ├── grpc/
│   ├── observability/
│   └── testutil/
├── cmd/                    # service entrypoints
│   ├── ontology/
│   ├── repository/
│   ├── gateway/
│   ├── projection/
│   ├── interceptor/
│   └── validation/
├── internal/               # service-specific packages
│   ├── ontology/
│   ├── repository/
│   └── ...
├── deploy/
│   ├── docker/
│   ├── compose/
│   └── helm/
├── tests/
│   ├── integration/
│   ├── contract/
│   └── e2e/
├── docs/                   # TRS, ADR, plan (this repo)
├── go.mod
├── Makefile
└── .github/workflows/
```

3. `go.work` не используется — single `go.mod` at root.
4. Proto generation: `buf` + `make proto`.
5. CI: path-based triggers (изменение в `cmd/ontology/` → build+test только ontology + integration).

## Consequences

### Positive
- Atomic changes: proto + service + test в одном PR.
- Единый CI, единый Makefile, единый go.mod.
- Shared libraries без publish/version overhead.
- E2E тесты в том же repo.

### Negative
- Repo растёт; нужен path-based CI для скорости.
- Все разработчики имеют доступ ко всему коду (acceptable для одной команды).
- Clone size растёт со временем.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Multi-repo + shared proto repo | Versioning overhead; atomic changes невозможны |
| Monorepo с go.work | Излишняя сложность для одной команды |

## References
- [ADR-004-contract-first-api.md](ADR-004-contract-first-api.md)
- [E00-foundation.md](../plan/epics/E00-foundation.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES Team | Initial acceptance |
