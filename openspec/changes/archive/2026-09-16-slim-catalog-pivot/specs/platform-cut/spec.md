# Delta for Platform Cut

## REMOVED Requirements

### Requirement: Passive trace evolution via Interceptor
(Supersedes TRS-AES-v2 §4.3 Interceptor evolution and ADR-018 default SessionEngine path.)

The platform no longer mines agent traces into Skill candidates via Kafka interceptor or SessionEngine meta-tools as a product requirement.

### Requirement: Kafka as write bus for artifacts
Repository writes MUST NOT depend on Kafka topics (`artifact.candidate.created`, `artifact.validated`, `artifact.published`, etc.).

### Requirement: Validation canary / sandbox / K8s job pipeline
Canary, sandbox runner, and review-queue validation as the publication path are removed from the product.

### Requirement: Telemetry MCP session read model
Persisted MCP session/trace explorer and product metrics from Kafka consumers are removed.

### Requirement: SOTA experiment harness as platform feature
BFCL, τ-bench, MCP-Atlas, Toolathlon, experiment-agent, and related CI jobs are removed from the platform.

### Requirement: Live MCP Gateway as required runtime
A live MCP gateway with task-context gating is not required for the slim catalog product (may return later as an optional delivery channel).

## ADDED Requirements

### Requirement: Explicit supersession of evolution TRS/ADR
TRS-AES-v2 evolution acceptance criteria and ADR-018 MUST be marked historical/superseded. Their text MUST NOT be rewritten to claim the catalog pivot was the original intent.

#### Scenario: Docs honesty
- GIVEN a reader of docs/trs/TRS-AES-v2.md or ADR-018
- WHEN the pivot lands
- THEN a clear superseded/historical banner points to OpenSpec specs
- AND the body is not silently rephrased as “catalog”
