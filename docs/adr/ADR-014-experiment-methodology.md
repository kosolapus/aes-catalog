# ADR-014: Experiment Methodology (Agent Benchmarks)

## Status
Accepted

## Context
AES needs a reproducible way to evaluate tool-using agents against the platform
and against external SOTA benchmarks (MCP-Atlas, BFCL, τ-bench, Toolathlon).
The experiment layer was added in Waves 0–5 of the gap-closure plan.

Key constraints:
- PR CI must stay deterministic (no LLM API keys, no flaky scores).
- Platform differentiation (projection, evolution) must be measurable separately
  from raw model capability.
- REFLEX runtime closure tracked in [ADR-013](ADR-013-implementation-closure.md) §7 (Wave 1).

## Decision

### Two execution contours

1. **Mock contour (PR-blocking)** — `MockAgent` in `pkg/harness` executes fixture
   tasks deterministically against the in-process gateway stack. No upstream LLM.
2. **LLM contour (nightly / manual)** — real models via `AES_EXPERIMENT_LLM_*`
   env vars; external benchmark wrappers in `experiments/*/run.sh`.

### Arms A/B/C

| Arm | Label | Mechanism |
|-----|-------|-----------|
| A | `direct` | Full catalog (`RepoToolSource`) or external benchmark baseline |
| B | `aes_projection` | `ProjectionToolSource` with context + budget |
| C | `aes_evolved` | B + post-evolution artifacts in repository (synthetic inject in tests) |

Reports use `ExperimentReport` v1 (`pkg/harness/report.go`); JSON artifacts
land in `experiments/results/` (gitignored).

### AC mapping

| AC | Test | Scope |
|----|------|-------|
| AC-1 | `TestAgentTaskViaProjection` | Mock agent via projected MCP tools |
| AC-4 (projection) | `TestTokenCostReduction` | Domain filtering ≥20% token reduction |
| AC-4 (reflex proxy) | `TestTokenCostReflex` | Compiled Skill ≥20%; upgrade when REFLEX runtime lands |
| AC-4 (A/B/C) | `TestProjectionABC` | Comparative arms on fixture suite |

### External benchmarks

- **Tier A (MCP-Atlas):** SOTA MCP orchestration baseline; nightly matrix 20 tasks × 3 arms.
- **Tier B (BFCL + τ-bench):** Function-calling regression + reliability (pass^k); nightly smoke matrix.
- **Tier C (Toolathlon):** Long-horizon hosted eval via `experiment-agent`; scheduled nightly
  (108 tasks, private WebSocket mode, 3 arms sequential, concurrency 1) plus manual `workflow_dispatch`.

### Matrix orchestration and compare gate

- **Runner:** `experiments/lib/run_matrix.sh` — loops `arm × repeat`, calls suite `run.sh` or
  `TestProjectionABC`, writes `<bench>-<arm>-<repeat>-<ts>.json`.
- **Preflight:** `scripts/benchmark-preflight.sh` — compose demo+experiment, seed static tools,
  `prep_evolved.sh` (synthetic `pricing_routine`).
- **Compare:** `experiments/lib/compare.py` + `pkg/harness/compare.go` — aggregate runs per arm,
  AC-4 gate: projection tokens ≤ 0.8× direct, pass_rate(B) ≥ pass_rate(A).
- **CI:** PR `benchmark-preflight`; nightly `experiments-nightly` (REPEATS=1, hard fail);
  weekly `experiments-full` (REPEATS=3).
- **DoD:** `make benchmark-ready` runs preflight, mock suite, aes-native matrix, compare gate.

### Results store (follow-up)

Experiment reports land in `experiments/results/` (gitignored JSON + summary MD).
Telemetry POST / Admin `/experiments` UI tracked separately (Wave 4).

### experiment-agent

Thin OpenAI-compatible proxy (`cmd/experiment-agent`) for benchmarks that accept
chat-completions APIs. Injects AES tools per arm; executes AES tool calls via
gateway MCP in a bounded loop.

## Consequences

### Positive
- PR CI validates AC-1 and projection value without API spend.
- Unified report schema enables cross-benchmark comparison.
- Clear upgrade path when REFLEX runtime is implemented.

### Negative
- `TestTokenCostReflex` uses Skill-artifact proxy, not real REFLEX eval.
- External benchmark scores depend on secrets; PR uses mock contour + preflight only.
- Toolathlon full runs depend on hosted eval infra and rate limits (mitigated via private mode + env concurrency).

## Alternatives Considered

| Alternative | Reason rejected |
|-------------|-----------------|
| LLM in every PR | Non-deterministic, costly, flaky |
| Only AES-native tests | No SOTA-comparable headline numbers |
| Embed all benchmarks in Go | Python ecosystems (bfcl, tau-bench) are upstream standard |

## References
- [docs/experiments/README.md](../experiments/README.md)
- [pkg/harness/](../../pkg/harness/)
- [ADR-013](ADR-013-implementation-closure.md)
- Plan: aes_experiment_tests (Waves 0–5)

## Review History

| Date | Author | Change |
|------|--------|--------|
| 2026-07-02 | AES team | Initial: mock/LLM contours, arms A/B/C, benchmark tiers |
| 2026-07-04 | AES team | Matrix runner, compare gate, CI nightly/weekly, Toolathlon scheduled |
