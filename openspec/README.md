# OpenSpec (normative)

Living requirements: [`specs/`](specs/).

Archived changes:
- [`changes/archive/2026-09-16-slim-catalog-pivot/`](changes/archive/2026-09-16-slim-catalog-pivot/) — cut to catalog
- [`changes/archive/2026-09-16-catalog-collections-export/`](changes/archive/2026-09-16-catalog-collections-export/) — collections, Package, Cursor export

Export a package locally:

```bash
AES_PG_DSN='postgres://aes:aes@localhost:5432/aes?sslmode=disable' \
  go run ./cmd/export-package -name <package> -target cursor -out ./out
```
