# ADR-004: Contract-First API Design

## Status
Accepted

## Context
AES — микросервисная система с 6 сервисами, взаимодействующими через gRPC (sync) и Kafka (async). Без формализованных контрактов:
- breaking changes обнаруживаются только в runtime;
- невозможно параллельная разработка сервисов;
- contract testing невозможен.

## Decision
1. **Protobuf — единственный source of truth** для всех API (gRPC + Kafka events).
2. **Contract-first workflow:**
   - Proto definitions в `api/` → `make proto` → generated Go code.
   - Contract tests пишутся **до** реализации сервиса.
   - Breaking proto changes блокируют CI (buf breaking check).
3. **API layers:**

| Layer | Protocol | Format | Consumers |
| :--- | :--- | :--- | :--- |
| External (agents) | MCP Streamable HTTP (`2025-03-26`) | JSON-RPC (MCP spec) | LLM agents, Cursor |
| External (admin) | REST | JSON (generated from proto via grpc-gateway) | Admin UI, CLI |
| Internal (sync) | gRPC | Protobuf | All aes-services |
| Internal (async) | Kafka | Protobuf (Schema Registry) | Event consumers |

4. **MCP Gateway** — thin adapter: MCP JSON-RPC ↔ gRPC calls to internal services. Primary transport is **Streamable HTTP** on `POST/GET/DELETE /mcp` (protocol `2025-03-26`). Legacy HTTP+SSE (`GET /mcp/sse` + `POST /mcp/message`, protocol `2024-11-05`) remains for older clients. Sync `POST /mcp` without dual `Accept` headers serves JSON for harness/curl.
5. **Versioning:** proto packages versioned (`v1`, `v2`); backward-compatible changes only within version; new version = new package.

## Consequences

### Positive
- Parallel development: команда A пишет ontology proto, команда B пишет contract tests, команда C реализует service — всё параллельно.
- Auto-generated Go code, gRPC stubs, grpc-gateway REST handlers.
- Buf breaking change detection в CI.
- Kafka Schema Registry compatibility checks.

### Negative
- Learning curve buf/protoc для команды.
- MCP spec не map 1:1 на proto — gateway adapter adds complexity.
- grpc-gateway ограничен в HTTP features (no streaming REST).

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| OpenAPI-first | OpenAPI слабее для gRPC; нет native Kafka schema support |
| Code-first (generate proto from Go structs) | Proto теряет role of contract; breaking changes не detectable |
| GraphQL federation | Overkill для internal APIs; adds gateway complexity |

## References
- [ADR-003-monorepo.md](ADR-003-monorepo.md)
- [ADR-006-tdd-methodology.md](ADR-006-tdd-methodology.md)
- [TRS-AES-v2.md §4](../trs/TRS-AES-v2.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-06 | AES Team | Streamable HTTP (`2025-03-26`) as primary agent transport; legacy HTTP+SSE retained |
