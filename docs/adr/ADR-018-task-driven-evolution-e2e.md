# ADR-018: Task-Driven Evolution & E2E Execution Closure

## Status
Superseded / Historical — replaced by the slim catalog pivot ([OpenSpec change](../../openspec/changes/slim-catalog-pivot/)). SessionEngine/meta-tool evolution is out of product scope.

## Context
ADR-013 closed infrastructure gaps, but evolution semantics did not match the agent model:
task context via MCP `tools/list_changed`, ontology filtering (not semantic search),
task-bound skill synthesis, Skill→Routine→Reflex ladder with reflex decompose,
and unified `agent.events` telemetry.

## Decision
See implementation in:
- `internal/agentsession` — session state
- `internal/gateway` — `aes_set_task_context`, `aes_task_begin/end`, meta tools, list_changed
- `internal/evolution/session_engine.go` — inline evolution in MCP stream
- `api/events/v1/agent_event.proto` — unified agent event model

### E2E acceptance gate

**Primary (blocking):** `TestFullEvolutionE2E` — full MCP scenario driven by a **real LLM agent** (`pkg/harness.LLMAgent` → Ollama). CI sets `AES_E2E_REQUIRE_LLM=1` and fails if Ollama is unavailable.

**Regression only:** `TestFullEvolutionE2E_Synthetic` — deterministic script via `pkg/harness.Client`; fast pipeline check, **not** the acceptance gate.

Legacy n-gram interceptor mining is disabled by default (`AES_EVOLUTION_LEGACY_MINER=1` to enable).

## Consequences
### Positive
- Acceptance proves real agent UX (LLM tool selection), not only platform wiring
- Synthetic regression remains for fast local/CI debugging

### Negative
- CI requires Ollama; LLM runs may flake — use retries and explicit phase prompts
- Breaking change for agents using free-text `tools/list.context` as primary API
- Dual-publish `agent.trace.completed` during migration

## References
- ADR-013, ADR-014, ADR-017
- TRS §14 AC-2/AC-3 (task-driven, LLM E2E gate)
- `tests/e2e/evolution_llm_test.go` — `TestFullEvolutionE2E`
- `tests/e2e/evolution_full_test.go` — `TestFullEvolutionE2E_Synthetic`

## Review History
| Date | Author | Change |
|------|--------|--------|
| 2026-07-04 | AES Team | Gate switched to real LLM E2E |
| 2026-07-03 | AES Team | Initial ADR-018 |
