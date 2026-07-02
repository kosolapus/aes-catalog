// Command migrate applies database migrations embedded into the binary.
// Usage: migrate [up|down]  (default: up)
// DSN comes from AES_MIGRATE_PG_DSN.
package main

import (
	"errors"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/config"
	"github.com/aes-platform/aes/pkg/logging"
)

func main() {
	log := logging.New(os.Getenv("AES_LOG_LEVEL"), "aes-migrate")
	cfg := config.New("migrate")

	if err := cfg.Require("pg_dsn"); err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}
	dsn := cfg.String("pg_dsn", "")

	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		log.Error("load embedded migrations", "err", err)
		os.Exit(1)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		log.Error("init migrate", "err", err)
		os.Exit(1)
	}
	defer func() { _, _ = m.Close() }()

	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}

	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	default:
		log.Error("unknown direction, want up|down", "arg", direction)
		os.Exit(2)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Error("migration failed", "direction", direction, "err", err)
		os.Exit(1)
	}
	log.Info("migrations applied", "direction", direction)
}
