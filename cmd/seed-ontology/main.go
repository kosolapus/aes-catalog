// Command seed-ontology loads demo technology stack entities into the ontology graph
// and tags baseline artifacts with stack.* refs for stack resolution.
//
// Usage: AES_PG_DSN=... go run ./cmd/seed-ontology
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
	ont := ontology.NewStore(db)
	repo := repository.NewStore(db)

	report, err := seed.StackOntology(ctx, ont, repo)
	if err != nil {
		log.Error("seed stack ontology", "err", err)
		os.Exit(1)
	}
	log.Info("stack ontology seeded",
		"entities_created", report.EntitiesCreated,
		"relations_created", report.RelationsCreated,
		"artifacts_tagged", report.ArtifactsTagged,
	)
}
