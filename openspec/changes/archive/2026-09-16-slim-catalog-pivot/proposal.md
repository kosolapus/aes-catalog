# Proposal: Slim Catalog Pivot

## Why

AES was built as a self-evolving execution space for LLM agents. The evolution path (Interceptor n-gram mining, SessionEngine, Skill→Routine→Reflex) did not become usable default product behavior: vanilla MCP agents do not evolve without meta-tools, and the Kafka-heavy stack never “just worked” for operators.

Meanwhile the valuable core is already present: a versioned artifact catalog, ontology/taxonomy, tool federation, and Admin UI. The product promise must change explicitly — not by rewriting old TRS/ADR to match current code.

## What Changes

- Cut the evolution/runtime contour under the root: gateway MCP evolution protocol, interceptor, projection service, validation canary/sandbox, telemetry sessions, experiments/SOTA harness, Kafka, Redis (projection cache), MinIO (reflex blobs).
- Keep a slim catalog: Postgres + ontology + repository + registry + Admin.
- Add direct write RPCs to repository (Kafka was the only write path).
- Establish OpenSpec as the normative requirements store for this pivot (no parallel TRS-catalog-v1).
- After the cut is green: catalog kinds `rule` / `skill` / `prompt` / `tool`, OpenSpecChange artifact sets, Package + resolve, Cursor export (separate change).

## Capabilities

| Capability | Intent |
| :--- | :--- |
| `platform-cut` | Remove evolution/Kafka/runtime services and their tests/CI |
| `catalog` | Working read/write artifact catalog without Kafka |
| `openspec-artifacts` | OpenSpec change/spec artifacts as first-class catalog content (slice B) |
| `admin` | Operator UI limited to catalog surfaces |
| `export` | Package delivery to agent environments (Cursor first; slice B) |

## Out of Scope

- Role / Project meta-entities and slot composition
- Live MCP gateway as primary delivery channel
- Other SOTA export targets (Claude, Copilot, AGENTS.md) beyond `compat: unsupported`
- Merging ontology/repository/registry into one binary
- Keeping Kafka “just in case”
- Retroactive rewrite of TRS-AES-v2 / ADR-018 as if evolution were the catalog

## Approach

Two PRs:

1. **Slice A** (this change): OpenSpec artifacts → write-path → cut → verify → archive.
2. **Slice B** (`catalog-collections-export`): collections + OpenSpecChange + Package + Cursor export.
