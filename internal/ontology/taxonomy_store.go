package ontology

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ListTaxonomyDomains returns all taxonomy domain rows.
func (s *Store) ListTaxonomyDomains(ctx context.Context) ([]TaxonomyDomain, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT name, COALESCE(parent, ''), description
		FROM taxonomy_domains ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list taxonomy domains: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []TaxonomyDomain
	for rows.Next() {
		var d TaxonomyDomain
		if err := rows.Scan(&d.Name, &d.Parent, &d.Description); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// CreateTaxonomyDomain inserts a new domain row.
func (s *Store) CreateTaxonomyDomain(ctx context.Context, d TaxonomyDomain) (TaxonomyDomain, error) {
	d.Name = normalizeDomainName(d.Name)
	if d.Name == "" {
		return TaxonomyDomain{}, fmt.Errorf("domain name is required")
	}
	if d.Parent != "" {
		d.Parent = normalizeDomainName(d.Parent)
		ok, err := s.taxonomyDomainExists(ctx, d.Parent)
		if err != nil {
			return TaxonomyDomain{}, err
		}
		if !ok {
			return TaxonomyDomain{}, fmt.Errorf("parent domain %q not found", d.Parent)
		}
	}
	if err := s.UpsertTaxonomyDomain(ctx, d); err != nil {
		return TaxonomyDomain{}, err
	}
	return d, nil
}

// UpdateTaxonomyDomain updates label and parent for an existing domain.
func (s *Store) UpdateTaxonomyDomain(ctx context.Context, name, label, parent string) (TaxonomyDomain, error) {
	name = normalizeDomainName(name)
	if name == "" {
		return TaxonomyDomain{}, fmt.Errorf("domain id is required")
	}
	ok, err := s.taxonomyDomainExists(ctx, name)
	if err != nil {
		return TaxonomyDomain{}, err
	}
	if !ok {
		return TaxonomyDomain{}, ErrNotFound
	}
	if parent != "" {
		parent = normalizeDomainName(parent)
		if parent == name {
			return TaxonomyDomain{}, fmt.Errorf("domain cannot be its own parent")
		}
		parentOK, err := s.taxonomyDomainExists(ctx, parent)
		if err != nil {
			return TaxonomyDomain{}, err
		}
		if !parentOK {
			return TaxonomyDomain{}, fmt.Errorf("parent domain %q not found", parent)
		}
	}
	d := TaxonomyDomain{Name: name, Parent: parent, Description: label}
	if err := s.UpsertTaxonomyDomain(ctx, d); err != nil {
		return TaxonomyDomain{}, err
	}
	return d, nil
}

// DeleteTaxonomyDomain removes a domain when it has no children.
func (s *Store) DeleteTaxonomyDomain(ctx context.Context, name string) error {
	name = normalizeDomainName(name)
	var child int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM taxonomy_domains WHERE parent = $1 LIMIT 1`, name).Scan(&child)
	if err == nil {
		return fmt.Errorf("domain %q has child domains", name)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check taxonomy children: %w", err)
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM taxonomy_domains WHERE name = $1`, name)
	if err != nil {
		return fmt.Errorf("delete taxonomy domain: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func normalizeDomainName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if !strings.HasPrefix(name, "domain.") {
		return "domain." + name
	}
	return name
}
