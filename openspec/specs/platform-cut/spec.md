# Platform Cut

Historical removals from the slim catalog pivot (formerly evolution/runtime platform features). These are no longer product requirements.

### Historical removal: Passive trace evolution via Interceptor
(Supersedes TRS-AES-v2 §4.3 Interceptor evolution and ADR-018 default SessionEngine path.)

The platform no longer mines agent traces into Skill candidates via Kafka interceptor or SessionEngine meta-tools as a product requirement.

### Historical removal: Kafka as write bus for artifacts
Repository writes MUST NOT depend on Kafka topics (`artifact.candidate.created`, `artifact.validated`, `artifact.published`, etc.).

### Historical removal: Validation canary / sandbox / K8s job pipeline
Canary, sandbox runner, and review-queue validation as the publication path are removed from the product.

### Historical removal: Telemetry MCP session read model
Persisted MCP session/trace explorer and product metrics from Kafka consumers are removed.

### Historical removal: SOTA experiment harness as platform feature
BFCL, τ-bench, MCP-Atlas, Toolathlon, experiment-agent, and related CI jobs are removed from the platform.

### Historical removal: Live MCP Gateway as required runtime
A live MCP gateway with task-context gating is not required for the slim catalog product (may return later as an optional delivery channel).

### Requirement: Explicit supersession of evolution TRS/ADR
TRS-AES-v2 evolution acceptance criteria and ADR-018 MUST be marked historical/superseded. Their text MUST NOT be rewritten to claim the catalog pivot was the original intent.

#### Scenario: Docs honesty
- GIVEN a reader of docs/trs/TRS-AES-v2.md or ADR-018
- WHEN the pivot lands
- THEN a clear superseded/historical banner points to OpenSpec specs
- AND the body is not silently rephrased as “catalog”
