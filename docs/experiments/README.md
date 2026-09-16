# AES Agent Experiments

Experiment harness and SOTA benchmark integration for evaluating tool-using
agents against the AES platform. See [ADR-014](../adr/ADR-014-experiment-methodology.md)
for methodology (mock vs LLM, arms A/B/C, matrix gates).

## Quick start (benchmark readiness)

```bash
make benchmark-preflight              # compose + seed + evolved prep
make test-experiments-mock            # deterministic AES-native suite
make experiment-matrix BENCH=aes-native REPEATS=3
python3 experiments/lib/compare.py gate --bench aes-native
make benchmark-ready                  # full DoD script (above + more)
```

Matrix orchestration: [`experiments/lib/run_matrix.sh`](../../experiments/lib/run_matrix.sh).
Compare/aggregate: [`experiments/lib/compare.py`](../../experiments/lib/compare.py) and
[`pkg/harness/compare.go`](../../pkg/harness/compare.go).

## Two execution contours

| Contour | When | API keys | CI |
|---------|------|----------|-----|
| **Mock** | Every PR | None | `go test ./tests/experiments/aes/...` |
| **LLM** | Nightly / manual | `AES_EXPERIMENT_LLM_API_KEY` | `experiments-nightly` matrix job |

## AES-native experiments (platform value)

Located in [`tests/experiments/aes/`](../../tests/experiments/aes/) and
[`pkg/harness/`](../../pkg/harness/).

| Test | AC | What it proves |
|------|-----|----------------|
| `TestAgentTaskViaProjection` | AC-1 | Mock agent completes fixture tasks via projected MCP tools |
| `TestProjectionABC` | AC-4 ext | Arm B ≥20% token reduction vs full catalog; C ≥ B after evolution |
| `TestTokenCostReflex` | AC-4b | Compiled Skill proxy reduces repeated-task footprint ≥20% |
| `TestFullEvolutionE2E` | ADR-018 | **LLM agent** full MCP evolution (Ollama gate) |
| `TestFullEvolutionE2E_Synthetic` | ADR-018 | Platform regression (mock script, not gate) |
| `TestLegacyNgramEvolution` | AC-2 legacy | Interceptor n-gram path (`AES_EVOLUTION_LEGACY_MINER=1`) |
| `TestAutoDeprecation` | E08-F05 | Stale artifacts swept to DEPRECATED, excluded from tools/list |

```bash
make test-experiments-mock    # deterministic, no LLM
make experiment-all-mock      # alias
make experiment-matrix BENCH=aes-native REPEATS=3
make benchmark-compare BENCH=aes-native
```

Optional: `AES_EXPERIMENT_WRITE_RESULTS=1` writes A/B/C reports to
[`experiments/results/`](../../experiments/results/) with matrix filenames
`<benchmark>-<arm>-<repeat>-<timestamp>.json`.

## External SOTA benchmarks (Tier A+B+C)

All produce unified [`ExperimentReport` v1](../../pkg/harness/report.go) JSON.

| Benchmark | Tier | Directory | Matrix | Opt-in env |
|-----------|------|-----------|--------|------------|
| MCP-Atlas | A | [`experiments/mcp-atlas/`](../../experiments/mcp-atlas/) | `BENCH=mcp-atlas` | `AES_EXPERIMENT_MCP_ATLAS=1` |
| BFCL | B | [`experiments/bfcl/`](../../experiments/bfcl/) | `BENCH=bfcl` | `AES_EXPERIMENT_BFCL=1` |
| τ-bench | B | [`experiments/taubench/`](../../experiments/taubench/) | `BENCH=taubench` | `AES_EXPERIMENT_TAUBENCH=1` |
| Toolathlon | C | [`experiments/toolathlon/`](../../experiments/toolathlon/) | `BENCH=toolathlon` | `AES_EXPERIMENT_TOOLATHLON=1` |

Shared converter: [`experiments/lib/report.py`](../../experiments/lib/report.py).

### Matrix runner

```bash
export AES_EXPERIMENT_LLM_API_KEY=sk-...
make benchmark-preflight
make experiment-matrix BENCH=bfcl REPEATS=1 ARMS="direct projected evolved"
make experiment-matrix-all REPEATS=3   # aes-native + external smokes
```

Evolved arm: `make seed-evolved` or [`prep_evolved.sh`](../../experiments/lib/prep_evolved.sh)
promotes synthetic `pricing_routine` (same as `TestProjectionABC`).

### Arms (AES differentiation)

External benchmarks share the [`experiment-agent`](../../cmd/experiment-agent/)
OpenAI-compatible proxy ([`experiments/lib/proxy.sh`](../../experiments/lib/proxy.sh)). The
agent injects AES tools per arm and executes AES tool calls via gateway MCP.

| Config (`AES_EXPERIMENT_ARM`) | Report `arm` | Meaning |
|-------------------------------|--------------|---------|
| `direct` | `direct` | Pure external baseline (no experiment-agent) |
| `full` | `direct` | experiment-agent, full AES catalog |
| `projected` | `aes_projection` | experiment-agent, Projection Operator + budget |
| `evolved` | `aes_evolved` | experiment-agent, post-evolution repository state |

MCP-Atlas `direct` remains the SOTA baseline number; set
`AES_EXPERIMENT_ARM=projected` to route the completion model through
experiment-agent (see [`experiments/mcp-atlas/aes_overlay.md`](../../experiments/mcp-atlas/aes_overlay.md)).
AES-native fixture arms run in [`tests/experiments/aes/`](../../tests/experiments/aes/).

## AC-4 compare gate

After a matrix run, validate projection value:

```bash
python3 experiments/lib/compare.py gate --bench aes-native
# or
make benchmark-compare BENCH=aes-native
```

Checks (see [`pkg/harness/compare.go`](../../pkg/harness/compare.go)):

- `pass_rate(aes_projection) >= pass_rate(direct)`
- `tokens.input(aes_projection) <= 0.8 × tokens.input(direct)`
- optional: `pass_rate(aes_evolved) >= pass_rate(aes_projection)`

Summary artifacts: `experiments/results/summary-<bench>-<ts>.json|.md`.

## experiment-agent

OpenAI-compatible endpoint (`POST /v1/chat/completions`) that injects AES
tools into any benchmark accepting a chat-completions API:

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo --profile experiment up -d
curl http://localhost:8095/healthz
```

Env: `AES_EXPERIMENT_GATEWAY_URL`, `AES_EXPERIMENT_API_KEY`, `AES_EXPERIMENT_ARM`,
`AES_EXPERIMENT_LLM_*`.

## CI jobs

| Job | When | What |
|-----|------|------|
| `benchmark-preflight` | PR | `make benchmark-preflight` + synthetic E2E |
| `experiments-nightly` | daily 02:00 UTC | matrix REPEATS=1, Toolathlon 108×3 arms, compare gate |
| `experiments-full` | Sunday 03:00 UTC | matrix REPEATS=3 for statistics |

Operational details: [docs/runbook.md §12–16](../runbook.md).

## Quick reference

```bash
# Mock (CI-safe)
go test -race ./tests/experiments/aes/... ./cmd/experiment-agent/...

# LLM smoke (local)
export AES_EXPERIMENT_LLM_API_KEY=sk-...
AES_EXPERIMENT_LLM=1 AES_EXPERIMENT_BFCL=1 go test ./tests/experiments/bfcl/... -timeout 30m
AES_EXPERIMENT_LLM=1 AES_EXPERIMENT_MCP_ATLAS=1 go test ./tests/experiments/mcp_atlas/... -timeout 2h

# Matrix orchestrators
make experiment-matrix BENCH=bfcl REPEATS=1
make experiment-matrix-all REPEATS=3
make benchmark-ready
```
