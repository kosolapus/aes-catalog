# Tasks: Harness Plugin Round-trip

## A. Repository
- [x] A1 Create artifact / package from Admin (`ArtifactCreateModal`, templates per kind)
- [x] A2 Package pins with approved-atom picker (`PackagePinsEditor` → `artifact.package.pin.pick`)
- [x] A3 Typed editors for `tool` and `openspec_change`
- [x] A4 `bump` (patch|minor|major) + `ifMatch` on upsert; 409 on mismatch; problem+json
- [x] A5 `archived` transition from approved + list filters hide archived by default

## B. Import
- [x] B1 `internal/catalog/importer`: plugin / marketplace / workspace / agent-plugin parsers, `Apply` with dry-run and report; `POST /api/v1/import`
- [x] B2 Admin import upload with dry-run report (`ImportArchiveModal`)
- [x] B3 Round-trip acceptance: export → import → re-export byte-equal (`importer_test.go`)

## C. Export
- [x] C1 Set file → source atom link via `harness.lock` atom IDs
- [x] C2 `cursor-plugin` target (default) + `export.Validate` + `${VAR}` declarations
- [x] C3 Agents → `agents/*.md`, other prompts → `commands/*.md` (`delivery`)
- [x] C4 Export by ontology ref → marketplace zip (HTTP + `export-package -ref`)
- [x] C5 `seed-sdlc-role.py --check` completeness report
- [x] C6 Packages page: Sets vs Imports, show-archived toggle

## D. Docs + tests
- [x] D1 OpenSpec delta specs (this change)
- [x] D2 `docs/user/openapi.yaml`: export, export-by-ref, import, upsert `bump`/`ifMatch`, problem+json components
- [x] D3 Admin use-cases + Playwright specs (`artifact-detail.spec.ts`, `packages.spec.ts`)

## E. Verify
- [x] `go test ./internal/catalog/... ./internal/repository/... ./internal/ontology/... ./internal/seed/...`
- [x] `pnpm -C web/admin exec nuxt typecheck && eslint`
- [x] `pnpm -C web/admin e2e -- e2e/pages/artifact-detail.spec.ts e2e/pages/packages.spec.ts`
- [ ] Rebuild compose, verify on :3001 with the seeded AI SDLC role
