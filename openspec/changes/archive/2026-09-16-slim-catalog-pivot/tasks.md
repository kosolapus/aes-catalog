# Tasks: Slim Catalog Pivot (Slice A)

## A0. OpenSpec change
- [x] 0.1 Initialize `openspec/` in repo
- [x] 0.2 Create `changes/slim-catalog-pivot/` with proposal, design, tasks, delta specs

## A1. Write path before mass delete
- [x] 1.1 Add repository write RPCs (Upsert/Update, TransitionStatus, UpdateOntologyRefs) + store/gRPC/REST
- [x] 1.2 Point Admin BFF status/ontology-refs to repository; host Audit REST on repository
- [x] 1.3 Move embedder out of `internal/projection`; move baseline builtins into `internal/federation`
- [x] 1.4 Remove Kafka from repository consumer/lifecycle, registry publisher/mirror, ontology schema publisher

## A2. Cut evolution/runtime
- [x] 2.1 Delete cut binaries, internal packages, protos, experiments, e2e/evolution tests
- [x] 2.2 Slim compose (postgres, migrate, ontology, repository, registry, admin)
- [x] 2.3 Slim Helm (ontology, repository, registry, admin only)
- [x] 2.4 Trim CI/Makefile; remove experiment/load/evolution jobs
- [x] 2.5 Strip Admin sessions/reviews/experiments/telemetry UI + BFF
- [x] 2.6 Squash migrations to catalog baseline
- [x] 2.7 Update README/user docs operational path; supersede old TRS/ADR via OpenSpec REMOVED

## A3. Verify
- [x] 3.1 Unit/integration green on keep packages
- [x] 3.2 coverage-gate on ontology/repository/registry
- [x] 3.3 Admin lint/typecheck/build + trimmed Playwright
- [x] 3.4 Compose demo up + seed + status transition via repository
- [x] 3.5 Helm lint for remaining charts
- [x] 3.6 Archive this change into `openspec/specs/` after green gate
- [x] 3.7 PR into `dev`

## Follow-up (Slice B — separate change)
- [x] B.0 Open `openspec/changes/catalog-collections-export/`
- [x] B.1 Catalog kinds + OpenSpecChange + Package + resolve
- [x] B.2 Admin directories
- [x] B.3 Cursor export + harness.lock
- [x] B.4 Verify + archive + PR
