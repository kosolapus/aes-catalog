// Command seed-tools loads baseline static DSL tools into the ontology registry
// and repository catalog as APPROVED skill artifacts (ADR-017).
//
// Usage: AES_PG_DSN=... go run ./cmd/seed-tools
package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"

	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/internal/seed"
	"github.com/aes-platform/aes/pkg/config"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg := config.New("")
	dsn := cfg.String("pg_dsn", "")
	if dsn == "" {
		log.Error("AES_PG_DSN is required")
		os.Exit(1)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Error("open postgres", "err", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	repo := repository.NewStore(db)
	ont := ontology.NewStore(db)

	report, err := seed.StaticTools(ctx, repo, ont)
	if err != nil {
		log.Error("seed static tools", "err", err)
		os.Exit(1)
	}
	log.Info("static DSL tools seeded",
		"tools", len(seed.BaselineStaticTools),
		"created", report.Created,
		"updated", report.Updated,
		"unchanged", report.Unchanged,
	)
}
