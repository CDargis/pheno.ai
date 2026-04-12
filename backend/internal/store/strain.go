package store

import (
	"context"
	"fmt"

	"github.com/ccdwi/pheno-ai/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StrainStore struct {
	pool *pgxpool.Pool
}

func NewStrainStore(pool *pgxpool.Pool) *StrainStore {
	return &StrainStore{pool: pool}
}

func (s *StrainStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Strain, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, canonical_name, aliases, indica_sativa_ratio, family_tags,
		        thc_percent, cbd_percent, cbg_percent, cbn_percent, cbga_percent,
		        enrichment_status, enriched_at, created_at
		 FROM strains WHERE id = $1`,
		id,
	)

	return scanStrain(row)
}

func (s *StrainStore) FindByName(ctx context.Context, name string) (*domain.Strain, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, canonical_name, aliases, indica_sativa_ratio, family_tags,
		        thc_percent, cbd_percent, cbg_percent, cbn_percent, cbga_percent,
		        enrichment_status, enriched_at, created_at
		 FROM strains WHERE LOWER(canonical_name) = LOWER($1)`,
		name,
	)

	return scanStrain(row)
}

func (s *StrainStore) Create(ctx context.Context, strain *domain.Strain) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO strains
		   (id, canonical_name, aliases, indica_sativa_ratio, family_tags,
		    thc_percent, cbd_percent, cbg_percent, cbn_percent, cbga_percent,
		    enrichment_status, enriched_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		strain.ID,
		strain.CanonicalName,
		strain.Aliases,
		strain.IndicaSativaRatio,
		strain.FamilyTags,
		strain.Cannabinoids.THCPercent,
		strain.Cannabinoids.CBDPercent,
		strain.Cannabinoids.CBGPercent,
		strain.Cannabinoids.CBNPercent,
		strain.Cannabinoids.CBGAPercent,
		strain.EnrichmentStatus,
		strain.EnrichedAt,
		strain.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create strain: %w", err)
	}

	return nil
}

func (s *StrainStore) Update(ctx context.Context, strain *domain.Strain) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE strains SET
		   canonical_name = $2, aliases = $3, indica_sativa_ratio = $4,
		   family_tags = $5, thc_percent = $6, cbd_percent = $7,
		   cbg_percent = $8, cbn_percent = $9, cbga_percent = $10,
		   enrichment_status = $11, enriched_at = $12
		 WHERE id = $1`,
		strain.ID,
		strain.CanonicalName,
		strain.Aliases,
		strain.IndicaSativaRatio,
		strain.FamilyTags,
		strain.Cannabinoids.THCPercent,
		strain.Cannabinoids.CBDPercent,
		strain.Cannabinoids.CBGPercent,
		strain.Cannabinoids.CBNPercent,
		strain.Cannabinoids.CBGAPercent,
		strain.EnrichmentStatus,
		strain.EnrichedAt,
	)
	if err != nil {
		return fmt.Errorf("update strain: %w", err)
	}

	return nil
}

func (s *StrainStore) AddParent(ctx context.Context, lineage domain.StrainLineage) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO strain_lineage (child_strain_id, parent_strain_id, position)
		 VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING`,
		lineage.ChildStrainID,
		lineage.ParentStrainID,
		lineage.Position,
	)
	if err != nil {
		return fmt.Errorf("add parent strain: %w", err)
	}

	return nil
}

// ListAncestors returns all ancestors of a strain using a recursive CTE,
// with the minimum depth recorded for each ancestor (handles DAG correctly).
func (s *StrainStore) ListAncestors(ctx context.Context, strainID uuid.UUID) ([]domain.StrainAncestor, error) {
	rows, err := s.pool.Query(ctx,
		`WITH RECURSIVE ancestors AS (
		   SELECT parent_strain_id, 1 AS depth
		   FROM strain_lineage
		   WHERE child_strain_id = $1

		   UNION ALL

		   SELECT sl.parent_strain_id, a.depth + 1
		   FROM strain_lineage sl
		   JOIN ancestors a ON sl.child_strain_id = a.parent_strain_id
		   WHERE a.depth < 15
		 ),
		 min_depths AS (
		   SELECT parent_strain_id, MIN(depth) AS depth
		   FROM ancestors
		   GROUP BY parent_strain_id
		 )
		 SELECT s.id, s.canonical_name, s.aliases, s.indica_sativa_ratio, s.family_tags,
		        s.thc_percent, s.cbd_percent, s.cbg_percent, s.cbn_percent, s.cbga_percent,
		        s.enrichment_status, s.enriched_at, s.created_at,
		        md.depth
		 FROM min_depths md
		 JOIN strains s ON s.id = md.parent_strain_id
		 ORDER BY md.depth`,
		strainID,
	)
	if err != nil {
		return nil, fmt.Errorf("list ancestors: %w", err)
	}
	defer rows.Close()

	var ancestors []domain.StrainAncestor
	for rows.Next() {
		strain := &domain.Strain{}
		var depth int
		if err := rows.Scan(
			&strain.ID, &strain.CanonicalName, &strain.Aliases,
			&strain.IndicaSativaRatio, &strain.FamilyTags,
			&strain.Cannabinoids.THCPercent, &strain.Cannabinoids.CBDPercent,
			&strain.Cannabinoids.CBGPercent, &strain.Cannabinoids.CBNPercent,
			&strain.Cannabinoids.CBGAPercent,
			&strain.EnrichmentStatus, &strain.EnrichedAt, &strain.CreatedAt,
			&depth,
		); err != nil {
			return nil, fmt.Errorf("scan ancestor: %w", err)
		}
		ancestors = append(ancestors, domain.StrainAncestor{Strain: strain, Depth: depth})
	}

	return ancestors, rows.Err()
}

func (s *StrainStore) ListPendingEnrichment(ctx context.Context, limit int) ([]*domain.Strain, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, canonical_name, aliases, indica_sativa_ratio, family_tags,
		        thc_percent, cbd_percent, cbg_percent, cbn_percent, cbga_percent,
		        enrichment_status, enriched_at, created_at
		 FROM strains
		 WHERE enrichment_status = 'pending'
		 ORDER BY created_at
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list pending enrichment: %w", err)
	}
	defer rows.Close()

	var strains []*domain.Strain
	for rows.Next() {
		strain, err := scanStrain(rows)
		if err != nil {
			return nil, err
		}
		strains = append(strains, strain)
	}

	return strains, rows.Err()
}

// scanner is satisfied by both pgx.Row and pgx.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func scanStrain(s scanner) (*domain.Strain, error) {
	strain := &domain.Strain{}
	err := s.Scan(
		&strain.ID,
		&strain.CanonicalName,
		&strain.Aliases,
		&strain.IndicaSativaRatio,
		&strain.FamilyTags,
		&strain.Cannabinoids.THCPercent,
		&strain.Cannabinoids.CBDPercent,
		&strain.Cannabinoids.CBGPercent,
		&strain.Cannabinoids.CBNPercent,
		&strain.Cannabinoids.CBGAPercent,
		&strain.EnrichmentStatus,
		&strain.EnrichedAt,
		&strain.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan strain: %w", err)
	}

	return strain, nil
}
