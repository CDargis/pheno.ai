package store

import (
	"context"
	"fmt"

	"github.com/ccdwi/pheno-ai/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductStore struct {
	pool *pgxpool.Pool
}

func NewProductStore(pool *pgxpool.Pool) *ProductStore {
	return &ProductStore{pool: pool}
}

func (s *ProductStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, manufacturer, product_name, product_type,
		        thc_mg, cbd_mg, cbg_mg, cbn_mg, cbga_mg,
		        enrichment_status, created_at
		 FROM products WHERE id = $1`,
		id,
	)

	return scanProduct(row)
}

func (s *ProductStore) FindByName(ctx context.Context, manufacturer, productName string) (*domain.Product, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, manufacturer, product_name, product_type,
		        thc_mg, cbd_mg, cbg_mg, cbn_mg, cbga_mg,
		        enrichment_status, created_at
		 FROM products
		 WHERE LOWER(manufacturer) = LOWER($1) AND LOWER(product_name) = LOWER($2)`,
		manufacturer, productName,
	)

	return scanProduct(row)
}

func (s *ProductStore) Create(ctx context.Context, product *domain.Product) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO products
		   (id, manufacturer, product_name, product_type,
		    thc_mg, cbd_mg, cbg_mg, cbn_mg, cbga_mg,
		    enrichment_status, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		product.ID,
		product.Manufacturer,
		product.ProductName,
		product.ProductType,
		product.CannabinoidsMgPer.THCMg,
		product.CannabinoidsMgPer.CBDMg,
		product.CannabinoidsMgPer.CBGMg,
		product.CannabinoidsMgPer.CBNMg,
		product.CannabinoidsMgPer.CBGAMg,
		product.EnrichmentStatus,
		product.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	return nil
}

func (s *ProductStore) Update(ctx context.Context, product *domain.Product) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE products SET
		   manufacturer = $2, product_name = $3, product_type = $4,
		   thc_mg = $5, cbd_mg = $6, cbg_mg = $7, cbn_mg = $8, cbga_mg = $9,
		   enrichment_status = $10
		 WHERE id = $1`,
		product.ID,
		product.Manufacturer,
		product.ProductName,
		product.ProductType,
		product.CannabinoidsMgPer.THCMg,
		product.CannabinoidsMgPer.CBDMg,
		product.CannabinoidsMgPer.CBGMg,
		product.CannabinoidsMgPer.CBNMg,
		product.CannabinoidsMgPer.CBGAMg,
		product.EnrichmentStatus,
	)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	return nil
}

func (s *ProductStore) AddStrain(ctx context.Context, link domain.ProductStrain) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO product_strains (product_id, strain_id, note)
		 VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING`,
		link.ProductID, link.StrainID, link.Note,
	)
	if err != nil {
		return fmt.Errorf("add product strain: %w", err)
	}

	return nil
}

func (s *ProductStore) ListStrains(ctx context.Context, productID uuid.UUID) ([]domain.ProductStrain, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT product_id, strain_id, note FROM product_strains WHERE product_id = $1`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("list product strains: %w", err)
	}
	defer rows.Close()

	var links []domain.ProductStrain
	for rows.Next() {
		var link domain.ProductStrain
		if err := rows.Scan(&link.ProductID, &link.StrainID, &link.Note); err != nil {
			return nil, fmt.Errorf("scan product strain: %w", err)
		}
		links = append(links, link)
	}

	return links, rows.Err()
}

func (s *ProductStore) ListPendingEnrichment(ctx context.Context, limit int) ([]*domain.Product, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, manufacturer, product_name, product_type,
		        thc_mg, cbd_mg, cbg_mg, cbn_mg, cbga_mg,
		        enrichment_status, created_at
		 FROM products
		 WHERE enrichment_status = 'pending'
		 ORDER BY created_at
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list pending products: %w", err)
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

func scanProduct(s scanner) (*domain.Product, error) {
	product := &domain.Product{}
	err := s.Scan(
		&product.ID,
		&product.Manufacturer,
		&product.ProductName,
		&product.ProductType,
		&product.CannabinoidsMgPer.THCMg,
		&product.CannabinoidsMgPer.CBDMg,
		&product.CannabinoidsMgPer.CBGMg,
		&product.CannabinoidsMgPer.CBNMg,
		&product.CannabinoidsMgPer.CBGAMg,
		&product.EnrichmentStatus,
		&product.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan product: %w", err)
	}

	return product, nil
}
