# AES Operations Runbook (E08-F06-T01)

Applies to the docker-compose demo stack and the Helm deployment
(`deploy/helm/aes-platform`). Service ports: HTTP probes/metrics `:8080`,
gRPC `:9090`, gateway MCP `:8090`.

## 1. Deploy

### docker-compose (dev/demo)

```bash
cp deploy/compose/.env.example deploy/compose/.env   # adjust as needed
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh                              # must print SMOKE PASS
# optional monitoring:
docker compose -f deploy/compose/docker-compose.yaml --profile observability up -d
```

Grafana: http://localhost:3000 (anonymous admin), Prometheus: http://localhost:9099.

### Helm (staging/prod)

```bash
helm upgrade --install aes deploy/helm/aes-platform \
  -n aes --create-namespace \
  -f deploy/helm/aes-platform/values-staging.yaml
kubectl -n aes rollout status deploy/aes-gateway
```

Database migrations run automatically as a `pre-install`/`pre-upgrade`
Job (`aes-migrate`). If the hook fails the release is aborted — fix the
migration, then retry the upgrade.

## 2. Rollback

### Helm

```bash
helm -n aes history aes
helm -n aes rollback aes <REVISION>
```

SQL migrations are forward-only in releases; a code rollback is safe
because migrations are additive (new tables/columns). To roll back the
last migration manually:

```bash
AES_MIGRATE_PG_DSN="$AES_PG_DSN" go run ./cmd/migrate down
```

### Artifact rollback (bad skill in production)

Deprecate the artifact — it disappears from projection within one cache
TTL (or instantly after `artifact.deprecated` invalidation):

```bash
grpcurl -d '{"artifact_id":"<uuid>"}' repository:9090 \
  repository.v1.RepositoryService/GetArtifact   # confirm target
# Canary rollback happens automatically; manual deprecation is done by
# publishing artifact.validated{new_status: DEPRECATED} or via SQL:
docker exec aes-postgres-1 psql -U aes -d aes \
  -c "UPDATE artifacts SET status='deprecated' WHERE id='<uuid>'"
```

## 3. Scaling

| Service | Signal | Action |
| :--- | :--- | :--- |
| gateway | CPU > 70%, MCP latency | HPA scales 2→10 automatically (prod values 3→20) |
| projection | p99 > 50ms (`aes-projection` dashboard) | HPA on CPU; check cache hit ratio first — a cold Redis hurts more than CPU |
| interceptor | consumer lag > 1000 (`aes-kafka` dashboard) | scale replicas; partitions of `agent.trace.completed` must be ≥ replicas |
| repository | slow vector search | scale vertically (pgvector is in PG); check `artifact_embeddings` index |
| validation | review queue backlog | add reviewers; tune risk thresholds, not replicas |

Kafka partitions are the interceptor scaling unit: `kafka-topics --alter
--topic agent.trace.completed --partitions <N>` before adding replicas.

## 4. Kafka lag troubleshooting

1. Locate the lagging group:
   `kafka-consumer-groups --bootstrap-server kafka:29092 --describe --all-groups`
2. Check the `AES / Kafka Health` dashboard: lag by group, DLQ rate.
3. If DLQ is growing: inspect `<topic>.dlq` messages — poison events land
   there with the original key. Fix the handler bug, then replay:
   `kafka-console-consumer --topic <topic>.dlq ... | kafka-console-producer --topic <topic> ...`
4. If lag grows without DLQ: the consumer is alive but slow — scale
   (see above) or check PG latency (repository writer blocks on Upsert).
5. Consumer stuck after rebalance: restart the pod; offsets are committed
   after each poll so at-least-once delivery plus per-event dedup makes
   restarts safe.

## 5. Database migrations

```bash
export AES_MIGRATE_PG_DSN="$AES_PG_DSN"
go run ./cmd/migrate up     # apply all pending
go run ./cmd/migrate down   # revert the last one
```

Rules: migrations are embedded in the binary (`migrations/`), sequential,
and must be reversible. A `dirty` state after a crash requires manual
inspection of `schema_migrations` before re-running.

## 6. Health & diagnostics

- `GET :8080/healthz` — liveness (process up).
- `GET :8080/readyz` — readiness (PG/Kafka/Redis reachable).
- `GET :8080/metrics` — Prometheus.
- Logs are JSON on stdout; correlate by `correlation_id` (equals MCP
  session id across gateway → Kafka → interceptor).
- mTLS: enable per service with `AES_<SVC>_TLS_CERT/_TLS_KEY/_TLS_CA`;
  in Kubernetes mount cert-manager secrets and set the env vars in values.
  Staging/prod: `tls.enabled: true` in Helm values (see
  `templates/certificates.yaml`). Local smoke: `./scripts/gen-mtls-certs.sh`
  then compose with `docker-compose.mtls.yaml`.

## 7. Admin operations

Baseline catalog seed (ADR-017): upserts APPROVED skill artifacts for static DSL
tools (`fetch`, `parse`, `echo`, `store`, `get_data`):

```bash
make seed-tools
# or against a running stack:
docker compose -f deploy/compose/docker-compose.yaml exec repository \
  aes-seed-tools
```

Verify in Admin UI (`http://localhost:3001/artifacts`) or via MCP `tools/list`
after seed — all baseline tools appear as APPROVED repository rows.

**Promote / deprecate (no direct SQL):** use Validation admin RPCs or Admin UI.
Status changes flow Validation → Kafka → Repository consumer → audit log.

```bash
# gRPC (reviewer/admin role required in staging/prod)
grpcurl -H "Authorization: Bearer $ADMIN_JWT" \
  -d '{"artifact_id":"<uuid>","target_status":"DEPRECATED","reason":"bad rollout"}' \
  validation:9090 validation.v1.ValidationService/TransitionArtifactStatus
```

REST (grpc-gateway, OIDC or API-key per [ADR-010](../adr/ADR-010-security.md)):

```bash
curl -X POST -H "Authorization: Bearer $ADMIN_JWT" \
  -H "Content-Type: application/json" \
  -d '{"artifact_id":"<uuid>","target_status":"DEPRECATED","reason":"ops rollback"}' \
  http://validation:8080/v1/artifacts/transition
```

Deprecated artifacts disappear from projection within one cache TTL (or instantly
after an operator flush — see below). Hard delete after 90 days exports to
MinIO `aes-archives/` first ([ADR-008](../adr/ADR-008-artifact-lifecycle.md)).

## Operator platform ops (Admin UI / REST)

| Action | REST endpoint | Service |
| :--- | :--- | :--- |
| Flush projection cache | `POST /api/v1/projection/cache:flush` | projection `:8081` |
| Reindex artifact embeddings | `POST /api/v1/artifacts:reindex-embeddings` | repository `:8081` |
| Publish ontology schema bump | `POST /api/v1/ontology/schema:publish` | ontology `:8081` |
| Reconcile legacy federated reflex rows | `POST /api/v1/tool-sources:reconcile-legacy` | registry `:8081` |
| Create integration skill from MCP source | `POST /api/v1/tool-sources/{id}/integration-skill` | registry `:8081` |

**Demo MCP green path:** start compose with `--profile demo`, register tool source
`kind=mcp_http`, `url=http://fixture-mcp:8080/mcp`, `slug=demo`, then Sync.

**Verify legacy federated cleanup:**

```sql
SELECT id, name, type, content->>'catalog_kind'
FROM artifacts
WHERE content->>'federated' = 'true' AND status <> 'deprecated';
```

### Admin UI redeploy & revalidation

After changing Admin UI code or rebuilding the `aes-admin` image, redeploy and
run the mandatory UI gate (included at the end of `./scripts/smoke-test.sh`):

```bash
docker compose -f deploy/compose/docker-compose.yaml build admin
docker compose -f deploy/compose/docker-compose.yaml up -d admin
./scripts/smoke-test.sh          # includes admin revalidation
./scripts/admin-ui-revalidate.sh # explicit UI gate (lint, typecheck, build, nav smoke)
```

Optional Playwright e2e (requires running admin on `localhost:3001`):

```bash
ADMIN_REVALIDATE_E2E=1 ./scripts/admin-ui-revalidate.sh
# or: pnpm --dir web/admin e2e
```

Dev/demo compose leaves `NUXT_AES_AUTH_*` unset — dashboard is open without
login. Staging/prod Helm sets `NUXT_AES_AUTH_MODE=required` with OIDC (Keycloak).

**Slack/Jira notifications** on review events: set
`AES_VALIDATION_SLACK_WEBHOOK_URL`, `AES_VALIDATION_JIRA_URL`,
`AES_VALIDATION_JIRA_USER`, `AES_VALIDATION_JIRA_TOKEN` (Helm prod values or
ESO — see §8).

## 8. MCP Streamable HTTP

The gateway exposes MCP transports on port `:8090`:

| Transport | Endpoints | Use case |
| :--- | :--- | :--- |
| Streamable HTTP (2025-03-26) | `POST/GET/DELETE /mcp` | Cursor, modern MCP clients |
| Sync JSON | `POST /mcp` (no dual `Accept`) | curl, Go harness, smoke tests |
| Legacy SSE (2024-11-05) | `GET /mcp/sse` + `POST /mcp/message` | Older clients |

Streamable HTTP workflow:

1. `POST /mcp` with `Accept: application/json, text/event-stream`, agent auth, and JSON-RPC body.
2. `initialize` returns JSON + `Mcp-Session-Id` header; include it on subsequent requests.
3. `tools/call` may return `Content-Type: text/event-stream` with `notifications/progress` events before the final JSON-RPC response.
4. Optional: `GET /mcp` with `Mcp-Session-Id` opens a listen stream for `notifications/tools/list_changed`.

Compose/K8s: gateway MCP port `:8090` (Helm ingress may terminate TLS in front).
Tests: `go test ./tests/integration/ -run 'TestMCPStreamableHTTP|TestMCPSSEStreaming'`.

## 9. External Secrets Operator (ESO)

Staging/prod: `externalSecrets.enabled: true` in Helm values. The chart
renders an `ExternalSecret` (`templates/externalsecrets.yaml`) that syncs PG DSN,
Kafka SASL, OIDC issuer/audience, Slack/Jira credentials into a K8s Secret
consumed by platform pods.

```bash
# Verify template (no cluster)
go test ./tests/deploy/ -run TestExternalSecretsSync

# Prod install
helm upgrade --install aes deploy/helm/aes-platform \
  -n aes -f deploy/helm/aes-platform/values-prod.yaml
kubectl -n aes get externalsecret,secret
```

Prerequisites: ESO controller installed; `ClusterSecretStore` or
`SecretStore` referenced in `values-prod.yaml` (`externalSecrets.secretStoreRef`).
Local compose keeps plain `.env` secrets — ESO is K8s-only.

Per-service subcharts: `go test ./tests/deploy/ -run TestHelmSubchartInstall`.

## 10. Full reset (demo stack)

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo down -v
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
```

## 11. Local mTLS smoke (mkcert / openssl)

For a quick gateway → repository mTLS roundtrip without Kubernetes:

```bash
# Option A — repo script (openssl, all gRPC services)
./scripts/gen-mtls-certs.sh
docker compose -f deploy/compose/docker-compose.yaml \
  -f deploy/compose/docker-compose.mtls.yaml --profile dev up -d --build
curl -sf http://localhost:8080/healthz   # gateway still plain HTTP probes

# Option B — mkcert for MCP ingress TLS (browser-trusted)
brew install mkcert && mkcert -install
mkdir -p deploy/compose/certs/ingress
mkcert -cert-file deploy/compose/certs/ingress/gateway.pem \
  -key-file deploy/compose/certs/ingress/gateway-key.pem localhost 127.0.0.1
# Terminate TLS in front of :8090 (nginx/caddy) or use Helm ingress.tls in K8s.

# Verify in-process mTLS wiring (no cluster required)
AES_KIND_TESTS=1 go test ./tests/deploy/ -run TestIntegrationMTLSServicesRoundTrip -v
```

Against a kind cluster with Helm + cert-manager:

```bash
helm upgrade --install aes deploy/helm/aes-platform \
  -n aes -f deploy/helm/aes-platform/values-staging.yaml
kubectl -n aes wait certificate --all --for=condition=Ready --timeout=120s
AES_KIND_TESTS=1 \
  AES_KIND_MTLS_REPOSITORY_ADDR=aes-platform-repository:9090 \
  AES_KIND_MTLS_CLIENT_CERT=... AES_KIND_MTLS_CLIENT_KEY=... AES_KIND_MTLS_CA=... \
  go test ./tests/deploy/ -run TestIntegrationMTLSServicesRoundTrip -v
```

Kafka TLS/SASL (staging/prod Strimzi): mount cluster CA at
`AES_KAFKA_TLS_CA`, set `AES_KAFKA_SASL_MECHANISM=SCRAM-SHA-512` plus
username/password secrets. Helm: `kafka.tls.enabled` / `kafka.sasl.enabled`.

## 12. Experiments: BFCL

Opt-in Berkeley Function Calling Leaderboard baseline (Wave 3 Tier B,
see [`experiments/bfcl/README.md`](../experiments/bfcl/README.md)).
Runs in an isolated venv; costs real API tokens — nightly/manual only,
never PR CI.

```bash
export AES_EXPERIMENT_LLM_API_KEY=sk-...                    # required
export AES_EXPERIMENT_LLM_MODEL=gpt-4o-mini-2024-07-18-FC   # bfcl-eval model name

make experiment-bfcl                 # full: multi_turn_base,multi_turn_miss_func,multi_turn_long_context
./experiments/bfcl/run_smoke.sh      # smoke: 3 simple_python entries
```

Env vars: `BFCL_CATEGORIES` (comma-separated override),
`BFCL_API_KEY_VAR` (default `OPENAI_API_KEY`; set to e.g.
`ANTHROPIC_API_KEY` for Claude models), `BFCL_NUM_THREADS`,
`AES_EXPERIMENT_ARM` (arm selector: `direct` baseline or
`full|projected|evolved` via experiment-agent — see
[`experiments/bfcl/README.md`](../experiments/bfcl/README.md)).

Output: unified report `experiments/results/bfcl-<arm>-<repeat>-<ts>.json`
(ExperimentReport v1, `pkg/harness/report.go`); raw bfcl-eval artifacts
stay gitignored in `experiments/bfcl/{result,score}/`.

Matrix: `make experiment-matrix BENCH=bfcl REPEATS=1 ARMS="direct projected evolved"`.

Go smoke test: `AES_EXPERIMENT_BFCL=1 go test
./tests/experiments/bfcl/...` (script/converter checks only; add
`AES_EXPERIMENT_LLM=1` + key and `-timeout 30m` for a real run).

## 13. Experiments: τ-bench

Opt-in tau-bench reliability run (Wave 3 Tier B, see
[`experiments/taubench/README.md`](../experiments/taubench/README.md)).
Direct tau-bench from git (not Exgentic — rationale in the README),
retail subset, simulated user. Costs real API tokens.

```bash
export AES_EXPERIMENT_LLM_API_KEY=sk-...    # required
export AES_EXPERIMENT_LLM_MODEL=gpt-4o-mini

make experiment-taubench                              # 20 retail tasks, pass@1
AES_EXPERIMENT_TAU_TRIALS=3 make experiment-taubench  # + pass^3 (3 trials/task)
./experiments/taubench/run_smoke.sh                   # smoke: 5 tasks
```

Env vars: `NUM_TASKS` (default 20; `SMOKE_TASKS` for the smoke script),
`TAU_ENV` (`retail`|`airline`), `TAU_MODEL_PROVIDER` /
`TAU_API_KEY_VAR` for non-OpenAI providers, `TAU_MAX_CONCURRENCY`,
`AES_EXPERIMENT_ARM` (arm selector — see
[`experiments/taubench/README.md`](../experiments/taubench/README.md)).

Output: unified report `experiments/results/taubench-<arm>-<repeat>-<ts>.json` with
`pass_rate` (pass@1), `pass_k` (pass^k per trial count) and
`avg_tool_calls`; raw results stay gitignored in
`experiments/taubench/results/`.

Matrix: `NUM_TASKS=5 make experiment-matrix BENCH=taubench REPEATS=1`.

Go smoke test: `AES_EXPERIMENT_TAUBENCH=1 go test
./tests/experiments/taubench/...` (add `AES_EXPERIMENT_LLM=1` + key and
`-timeout 30m` for a real run).

## 14. Experiments: MCP-Atlas

Opt-in MCP-Atlas SOTA baseline (Wave 2 Tier A, methodology in
[`experiments/mcp-atlas/aes_overlay.md`](../experiments/mcp-atlas/aes_overlay.md)).
Runs the dockerized [scaleapi/mcp-atlas](https://github.com/scaleapi/mcp-atlas)
benchmark (36 MCP servers, 500 public tasks from HuggingFace
`ScaleAI/MCP-Atlas`) and converts the scored results into the unified
ExperimentReport. Needs Docker (>=8GB memory), `uv`, `curl` and real API
tokens — nightly/manual only, never PR CI.

```bash
cp experiments/mcp-atlas/env.template experiments/mcp-atlas/.env
# edit .env: AES_EXPERIMENT_LLM_MODEL + AES_EXPERIMENT_LLM_API_KEY (model
# under test), AES_EXPERIMENT_EVAL_LLM_API_KEY (judge, default judge model
# gemini/gemini-2.5-pro), optional per-MCP-server keys

make experiment-mcp-atlas               # full: 500 public tasks
./experiments/mcp-atlas/run_subset.sh   # smoke: NUM_TASKS=20
```

Env vars: `AES_EXPERIMENT_LLM_MODEL` / `AES_EXPERIMENT_LLM_API_KEY`
(required), `AES_EXPERIMENT_EVAL_LLM_API_KEY` /
`AES_EXPERIMENT_EVAL_LLM_MODEL` (judge), `AES_EXPERIMENT_LLM_BASE_URL`,
`NUM_TASKS` (default 500), `CONCURRENCY` (default 10), `PASS_THRESHOLD`
(default 0.75), `MCP_ATLAS_REF` (pinned upstream commit). 20 of 36 MCP
servers need no keys (~18% of tasks); optional per-server keys
(`EXA_API_KEY`, `GITHUB_TOKEN`, ... — full list in
[`experiments/mcp-atlas/env.template`](../experiments/mcp-atlas/env.template))
are passed through to unlock more tasks.

Output: unified report `experiments/results/mcp-atlas-<arm>-<repeat>-<ts>.json`
(ExperimentReport v1, `pkg/harness/report.go`; converter:
`go run ./experiments/mcp-atlas/convert`); the upstream checkout and raw
CSVs stay gitignored in `experiments/mcp-atlas/.workdir/`.

Matrix: `NUM_TASKS=20 make experiment-matrix BENCH=mcp-atlas REPEATS=1`.

Go smoke test: `AES_EXPERIMENT_MCP_ATLAS=1 go test
./tests/experiments/mcp_atlas/...` (script/docker/converter checks only;
add `AES_EXPERIMENT_LLM=1` + keys and `-timeout 2h` for a real 20-task
run).

## 15. Experiments: Toolathlon

Opt-in long-horizon benchmark (Wave 4 Tier C). Uses the hosted evaluation
service from [hkust-nlp/Toolathlon](https://github.com/hkust-nlp/Toolathlon)
with the local [`experiment-agent`](../../cmd/experiment-agent/) as the
OpenAI-compatible model endpoint. Scheduled nightly CI runs the full 108-task
matrix (private WebSocket mode, 3 arms sequential, `TOOLATHLON_WORKERS=1`);
manual runs via `workflow_dispatch` remain available.

```bash
make benchmark-preflight
export AES_EXPERIMENT_LLM_API_KEY=...
export AES_EXPERIMENT_LLM_MODEL=gpt-4o

make experiment-matrix BENCH=toolathlon REPEATS=1 ARMS="direct projected evolved"
./experiments/toolathlon/run_smoke.sh  # single task smoke
```

Env vars: `AES_EXPERIMENT_AGENT_URL` (default `http://localhost:8095`),
`TOOLATHLON_MODE` (`private`|`public`, default `private`), `TOOLATHLON_MODEL_NAME`,
`TOOLATHLON_SERVER_HOST` (default public eval host), `TOOLATHLON_WORKERS`,
`AES_EXPERIMENT_ARM`. GitHub environment `toolathlon` enforces concurrency 1.
See [`experiments/toolathlon/README.md`](../../experiments/toolathlon/README.md).

Output: `experiments/results/toolathlon-<arm>-<repeat>-<ts>.json` (ExperimentReport v1).

Go smoke: `AES_EXPERIMENT_TOOLATHLON=1 go test ./tests/experiments/toolathlon/...`.
GitHub Actions: nightly `experiments-nightly` or workflow `CI` with `toolathlon: true`.

## 16. Experiments: matrix, compare gate, benchmark-ready

Preflight + arms × repeats orchestration for all suites:

```bash
make benchmark-preflight                         # compose + seed + evolved prep
make experiment-matrix BENCH=aes-native REPEATS=3
make experiment-matrix-all REPEATS=3             # + external smokes when LLM key set
python3 experiments/lib/compare.py gate --bench aes-native
make benchmark-ready                             # full Definition-of-Done script
```

| Script / target | Purpose |
|-----------------|---------|
| `scripts/benchmark-preflight.sh` | Demo+experiment compose, health, `seed-tools`, `prep_evolved` |
| `experiments/lib/run_matrix.sh` | Loop arms × repeats, write reports, run compare summary |
| `experiments/lib/compare.py` | Aggregate, arm deltas, AC-4 gate (`gate` / `summary`) |
| `make seed-evolved` | Promote synthetic `pricing_routine` for arm C |
| `make benchmark-compare` | Latest summary for `BENCH=` (default aes-native) |

CI: PR job `benchmark-preflight`; nightly `experiments-nightly` (REPEATS=1, hard fail, no `|| true`);
weekly `experiments-full` (REPEATS=3). Artifacts: `experiments/results/*.json` + `summary-*.md`.

Overview of all experiments: [`docs/experiments/README.md`](../experiments/README.md).

## ADR-018 evolution E2E (Ollama — **required gate**)

```bash
ollama pull gemma4:12b-mlx
export AES_E2E_REQUIRE_LLM=1
export AES_EXPERIMENT_LLM_BASE_URL=http://127.0.0.1:11434/v1
export AES_EXPERIMENT_LLM_MODEL=gemma4:12b-mlx
go test -count=1 ./tests/e2e/ -run '^TestFullEvolutionE2E$' -timeout 15m
```

Synthetic regression (platform only, not acceptance):

```bash
go test -count=1 ./tests/e2e/ -run TestFullEvolutionE2E_Synthetic -timeout 5m
```

Ontology LLM tagger (repository ingest): `AES_ONTOLOGY_TAGGER_URL` (defaults to experiment LLM URL), model `gemma4:12b-mlx`.

