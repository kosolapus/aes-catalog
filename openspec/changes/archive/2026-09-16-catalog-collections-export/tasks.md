# Tasks: Catalog Collections + Export (Slice B)

## B0. OpenSpec change
- [x] 0.1 Create `openspec/changes/catalog-collections-export/`
- [x] 0.2 proposal, design, tasks, delta specs

## B1. Domain + catalog package
- [x] 1.1 Extend Type/Status + transitions in `internal/repository/domain.go`
- [x] 1.2 Proto enums + grpc type/status maps (already present; mappings updated)
- [x] 1.3 Migration CHECKs already allow new types/statuses
- [x] 1.4 `internal/catalog` kinds + Parse helpers
- [x] 1.5 ResolvePackage + Store getter
- [x] 1.6 Review comments store
- [x] 1.7 Cursor export + Compat
- [x] 1.8 Unit tests (resolve, export) with fake getter

## B2. Admin collections
- [x] 2.1 Pages: rules, prompts, packages, openspec; skills filter by type
- [x] 2.2 Sidebar + i18n
- [x] 2.3 Broaden `/artifacts` tabs

## B3. CLI
- [x] 3.1 `cmd/export-package` (-name, -target, -out)

## B4. Verify
- [x] 4.1 `go test ./internal/catalog/... ./internal/repository/... -count=1`
- [x] 4.2 `go build ./cmd/...`
- [x] 4.3 Archive change + PR (separate; not this agent)
