// Command export-package resolves an approved package into a snapshot and
// writes the rendered harness files to disk.
//
// Usage: AES_PG_DSN=... go run ./cmd/export-package -name <package> -target cursor -out ./out
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
)

func main() {
	name := flag.String("name", "", "package artifact name")
	target := flag.String("target", export.TargetCursor, "export target")
	outDir := flag.String("out", "./out", "output directory")
	allowExperimental := flag.Bool("allow-experimental-tools", false,
		"also export experimental tool artifacts")
	flag.Parse()

	if *name == "" {
		fatalf("-name is required")
	}
	if compat := export.Compat(*target); !compat.Supported {
		fatalf("target %q: %s (%s); supported: %v",
			compat.Target, compat.Compat, compat.Reason, export.Targets())
	}
	dsn := config.New("").String("pg_dsn", "")
	if dsn == "" {
		fatalf("AES_PG_DSN is required")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fatalf("open postgres: %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		fatalf("ping postgres: %v", err)
	}

	store := repository.NewStore(db)
	pkg, err := store.GetByName(ctx, *name)
	if err != nil {
		fatalf("load package %q: %v", *name, err)
	}

	atoms, err := catalog.ResolvePackage(ctx, store, pkg, catalog.ResolveOptions{
		AllowExperimentalTools: *allowExperimental,
	})
	if err != nil {
		fatalf("resolve: %v", err)
	}
	snap := catalog.NewSnapshot(pkg, atoms)
	bundle, err := export.Render(*target, snap)
	if err != nil {
		fatalf("render: %v", err)
	}
	if err := writeBundle(*outDir, bundle); err != nil {
		fatalf("%v", err)
	}

	fmt.Printf("exported %d files to %s (package %s@%s, target=%s, digest=%s)\n",
		len(bundle), *outDir, snap.Name, snap.Version, *target, snap.Digest)
	for _, rel := range sortedPaths(bundle) {
		fmt.Printf("  %s\n", rel)
	}
}

func writeBundle(outDir string, bundle export.Bundle) error {
	for _, rel := range sortedPaths(bundle) {
		dest := filepath.Join(outDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
			return fmt.Errorf("mkdir %s: %w", filepath.Dir(dest), err)
		}
		if err := os.WriteFile(dest, bundle[rel], 0o600); err != nil {
			return fmt.Errorf("write %s: %w", dest, err)
		}
	}
	return nil
}

func sortedPaths(bundle export.Bundle) []string {
	paths := make([]string, 0, len(bundle))
	for rel := range bundle {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	return paths
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
