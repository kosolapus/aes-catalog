// Command seed populates the repository with synthetic artifacts and
// embeddings for load testing (E08-F01-T03). Idempotent per name prefix.
//
// Usage: AES_PG_DSN=... seed -count 10000 [-prefix loadtest]
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
)

var (
	verbs   = []string{"fetch", "parse", "report", "sync", "merge", "rank", "index", "extract", "convert", "notify"}
	nouns   = []string{"orders", "invoices", "tickets", "users", "products", "logs", "metrics", "emails", "docs", "events"}
	domains = []string{"sales", "support", "billing", "ops", "hr"}
)

func main() {
	count := flag.Int("count", 10000, "number of artifacts to create")
	prefix := flag.String("prefix", "loadtest", "artifact name prefix")
	flag.Parse()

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
	store := repository.NewStore(db)
	embedder := projection.StaticEmbedder{}
	rng := rand.New(rand.NewSource(42)) // #nosec G404 -- deterministic test data

	statuses := []repository.Status{
		repository.StatusExperimental, repository.StatusVerified, repository.StatusApproved,
	}

	start := time.Now()
	created := 0
	for i := 0; i < *count; i++ {
		verb := verbs[rng.Intn(len(verbs))]
		noun := nouns[rng.Intn(len(nouns))]
		domain := domains[rng.Intn(len(domains))]
		name := fmt.Sprintf("%s-%s-%s-%04d", *prefix, verb, noun, i)
		desc := fmt.Sprintf("Auto-seeded skill: %s %s for %s", verb, noun, domain)

		emb, _ := embedder.Embed(ctx, desc)
		a := repository.Artifact{
			Name:        name,
			Description: desc,
			Type:        repository.TypeSkill,
			Status:      repository.StatusDraft,
			RiskLevel:   repository.RiskLow,
			OntologyRefs: []string{
				"entity:" + noun, "domain:" + domain,
			},
			Content: map[string]any{
				"steps": []any{
					map[string]any{"tool": verb + "_" + noun},
					map[string]any{"tool": "report_" + noun},
				},
			},
			ParametersSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"region": map[string]any{"type": "string"}},
			},
			Provenance: repository.Provenance{CreatedBy: "seed_v1"},
			Embedding:  emb,
		}

		stored, err := store.Upsert(ctx, a)
		if err != nil {
			log.Error("upsert failed", "name", name, "err", err)
			os.Exit(1)
		}
		// Projectable statuses only; DRAFT is filtered out by projection.
		target := statuses[rng.Intn(len(statuses))]
		if err := seedStatus(ctx, store, stored.ID, target); err != nil {
			log.Error("status failed", "name", name, "err", err)
			os.Exit(1)
		}
		created++
		if created%1000 == 0 {
			log.Info("progress", "created", created)
		}
	}

	log.Info("seed complete", "count", created, "elapsed", time.Since(start).String())
}

// seedStatus walks the legal lifecycle path to the target status.
func seedStatus(ctx context.Context, store *repository.Store, id string, target repository.Status) error {
	path := []repository.Status{repository.StatusExperimental}
	switch target {
	case repository.StatusVerified:
		path = append(path, repository.StatusVerified)
	case repository.StatusApproved:
		path = append(path, repository.StatusVerified, repository.StatusApproved)
	}
	for _, s := range path {
		if err := store.UpdateStatus(ctx, id, s); err != nil {
			return err
		}
	}
	return nil
}
