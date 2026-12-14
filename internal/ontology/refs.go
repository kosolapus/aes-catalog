package ontology

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// TaxonomyDomain is a hierarchical classification label for ontology_refs.
type TaxonomyDomain struct {
	Name        string
	Parent      string
	Description string
}

// IsDomainRef reports whether ref follows the domain.* taxonomy convention.
func IsDomainRef(ref string) bool {
	return strings.HasPrefix(ref, "domain.")
}

// ValidateOntologyRefs checks that each ref resolves to a taxonomy_domains
// row or an EntityType.name. Returns human-readable violations; empty means valid.
func (s *Store) ValidateOntologyRefs(ctx context.Context, refs []string) ([]string, error) {
	var errs []string
	for _, ref := range refs {
		if ref == "" {
			errs = append(errs, "empty ontology ref")
			continue
		}
		taxOK, err := s.taxonomyDomainExists(ctx, ref)
		if err != nil {
			return nil, err
		}
		if taxOK {
			continue
		}
		entOK, err := s.entityTypeNameExists(ctx, ref)
		if err != nil {
			return nil, err
		}
		if entOK {
			continue
		}
		if IsDomainRef(ref) {
			errs = append(errs, fmt.Sprintf("unknown taxonomy domain %q", ref))
		} else {
			errs = append(errs, fmt.Sprintf("unknown entity type %q", ref))
		}
	}
	return errs, nil
}

func (s *Store) entityTypeNameExists(ctx context.Context, name string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM entity_types WHERE name = $1`, name).Scan(&n)
	return scanExists(err)
}

func (s *Store) taxonomyDomainExists(ctx context.Context, name string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM taxonomy_domains WHERE name = $1`, name).Scan(&n)
	return scanExists(err)
}

func scanExists(err error) (bool, error) {
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return false, err
}

// UpsertTaxonomyDomain inserts or updates a taxonomy domain row.
func (s *Store) UpsertTaxonomyDomain(ctx context.Context, d TaxonomyDomain) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO taxonomy_domains (name, parent, description)
		VALUES ($1, NULLIF($2, ''), $3)
		ON CONFLICT (name) DO UPDATE SET
			parent = EXCLUDED.parent,
			description = EXCLUDED.description`,
		d.Name, d.Parent, d.Description)
	if err != nil {
		return fmt.Errorf("upsert taxonomy domain: %w", err)
	}
	return nil
}
