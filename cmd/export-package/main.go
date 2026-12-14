// Command export-package resolves a package (draft or release) into a snapshot and
// writes the rendered harness files to disk.
//
// Usage:
//
//	AES_PG_DSN=... go run ./cmd/export-package -name <package> [-target cursor-plugin|cursor] -out ./out
//	AES_PG_DSN=... go run ./cmd/export-package -ref role.ai-sdlc -out ./out   # multi-plugin marketplace
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/pkg/config"
)

func main() {
	name := flag.String("name", "", "package artifact name")
	ref := flag.String("ref", "", "ontology ref: export every approved package tagged with it")
	target := flag.String("target", export.DefaultTarget, "export target")
	outDir := flag.String("out", "./out", "output directory")
	version := flag.String("version", "", "release version (semver range accepted); empty renders the package draft")
	flag.Parse()

	if (*name == "") == (*ref == "") {
		fatalf("exactly one of -name or -ref is required")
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
	releases := catalog.NewReleaseStore(db)
	opts := catalog.ResolveOptions{Releases: releases}

	if *ref != "" {
		out, err := export.ResolveAndRenderRef(ctx, store, *ref, *target, opts)
		if err != nil {
			fatalf("export ref %q: %v", *ref, err)
		}
		if err := writeBundle(*outDir, out.Bundle); err != nil {
			fatalf("%v", err)
		}
		fmt.Printf("exported %d files to %s (ref %s, %d packages, target=%s)\n",
			len(out.Bundle), *outDir, out.Ref, len(out.Packages), out.Target)
		for _, snap := range out.Packages {
			fmt.Printf("  %s@%s digest=%s\n", snap.Name, snap.Version, snap.Digest)
		}
		return
	}

	var (
		bundle export.Bundle
		snap   catalog.Snapshot
	)
	if *version != "" {
		rel, err := releases.Match(ctx, *name, *version)
		if err != nil {
			fatalf("release %s@%s: %v", *name, *version, err)
		}
		bundle, snap, err = export.RenderRelease(ctx, store, rel, *target)
		if err != nil {
			fatalf("export: %v", err)
		}
	} else {
		pkg, err := store.GetByName(ctx, *name)
		if err != nil {
			fatalf("load package %q: %v", *name, err)
		}
		bundle, snap, err = export.ResolveAndRender(ctx, store, pkg, *target, opts)
		if err != nil {
			fatalf("export: %v", err)
		}
	}
	if err := writeBundle(*outDir, bundle); err != nil {
		fatalf("%v", err)
	}

	fmt.Printf("exported %d files to %s (package %s@%s, target=%s, digest=%s)\n",
		len(bundle), *outDir, snap.Name, snap.Version, export.NormalizeTarget(*target), snap.Digest)
	for _, rel := range export.SortedPaths(bundle) {
		fmt.Printf("  %s\n", rel)
	}
}

func writeBundle(outDir string, bundle export.Bundle) error {
	for _, rel := range export.SortedPaths(bundle) {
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

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
