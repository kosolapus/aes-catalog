# Tasks: Project Manifest + Registry

## A. Revisions and lifecycle
- [ ] A1 Migration: `artifact_revisions(artifact_id, hash, parent_hash, body, author, label, created_at)`; backfill from `artifact_versions`; published/draft revision pointers on `artifacts`
- [ ] A2 Status collapse to `draft | published | deprecated` with data migration (see design); drop ADR-008 transition table
- [ ] A3 Store: save-as-revision (idempotent by hash), publish, deprecate; `ifMatch` on revision hash
- [ ] A4 Admin: status chips and actions for three states; revision history shows hash + label

## B. Package releases
- [ ] B1 Package draft sources: atom pins with optional revision + includes with range
- [ ] B2 Publish: flatten includes, detect cycles and path collisions, suggest semver bump, store immutable release
- [ ] B3 Resolve by release / by revision from history (fixes exact-pin breakage)
- [ ] B4 Replace `seed-sdlc-role.py` role stitching with a `role.ai-sdlc` package including the four sibling packages; `presets/*/domain.json` layers → packages

## C. Atom contract
- [ ] C1 Contract fields in kinds + front matter parse/render
- [ ] C2 Importer infers `requires` (placeholders, env.example, MCP names), marked `inferred`
- [ ] C3 Admin: contract editor and "inferred — confirm" state

## D. Check
- [ ] D1 `internal/check`: layers format → deps → conflicts → applicability → coverage → budget → freshness
- [ ] D2 Waivers with reason and `until`
- [ ] D3 Unit tests per layer against an in-memory registry

## E. CLI and lock
- [ ] E1 `cmd/aes`: `init`, `add`, `remove`, `sync [--frozen]`, `outdated`, `check`, `diff`, `propose`
- [ ] E2 Lock v2 writer/reader; renderer driven by lock + `${project.*}` variables
- [ ] E3 Registry read API for releases, revisions and "latest matching range"
- [ ] E4 Convert `frontend-react-harness` preset: `project-settings.mdc` → variables in a sample `.aes/project.yaml`

## F. MCP
- [ ] F1 `registry_resolve`, `project_check` (stateless)
- [ ] F2 Retire `package_assess` in favour of `project_check` where they overlap

## G. Docs + verify
- [ ] G1 OpenAPI for registry reads and release publish
- [ ] G2 User guide: "Assemble a harness for your project"
- [ ] `go test ./...` short suite; e2e: `aes init → add → sync → check → diff → propose` against compose
