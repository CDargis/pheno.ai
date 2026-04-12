package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ProductType string

const (
	ProductTypeIndica ProductType = "indica"
	ProductTypeSativa ProductType = "sativa"
	ProductTypeHybrid ProductType = "hybrid"
	ProductTypeCBD    ProductType = "cbd"
)

type CannabinoidProfileMg struct {
	THCMg  *float64
	CBDMg  *float64
	CBGMg  *float64
	CBNMg  *float64
	CBGAMg *float64
}

type Product struct {
	ID                uuid.UUID
	Manufacturer      string
	ProductName       string
	ProductType       *ProductType
	CannabinoidsMgPer CannabinoidProfileMg // per unit (gummy, cap, etc.)
	EnrichmentStatus  EnrichmentStatus
	CreatedAt         time.Time
}

// ProductStrain links a manufactured product to one or more canonical strains.
// Zero rows = unknown genetics. Multiple rows = blend.
type ProductStrain struct {
	ProductID uuid.UUID
	StrainID  uuid.UUID
	Note      *string // "primary", "dominant", etc.
}

type ProductRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Product, error)
	FindByName(ctx context.Context, manufacturer, productName string) (*Product, error)
	Create(ctx context.Context, product *Product) error
	Update(ctx context.Context, product *Product) error
	AddStrain(ctx context.Context, link ProductStrain) error
	ListStrains(ctx context.Context, productID uuid.UUID) ([]ProductStrain, error)
	ListPendingEnrichment(ctx context.Context, limit int) ([]*Product, error)
}
