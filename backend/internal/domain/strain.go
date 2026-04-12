package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type EnrichmentStatus string

const (
	EnrichmentPending  EnrichmentStatus = "pending"
	EnrichmentComplete EnrichmentStatus = "complete"
	EnrichmentFailed   EnrichmentStatus = "failed"
)

type CannabinoidProfile struct {
	THCPercent  *float64
	CBDPercent  *float64
	CBGPercent  *float64
	CBNPercent  *float64
	CBGAPercent *float64
}

type Strain struct {
	ID                uuid.UUID
	CanonicalName     string
	Aliases           []string
	IndicaSativaRatio *float64 // 0.0 = pure sativa, 1.0 = pure indica
	FamilyTags        []string
	Cannabinoids      CannabinoidProfile
	EnrichmentStatus  EnrichmentStatus
	EnrichedAt        *time.Time
	CreatedAt         time.Time
}

// StrainLineage represents a single parent relationship in the lineage DAG.
type StrainLineage struct {
	ChildStrainID  uuid.UUID
	ParentStrainID uuid.UUID
	Position       int // 1 (maternal) or 2 (paternal) — cosmetic only
}

// StrainAncestor is a strain with its depth from the starting node,
// used by the recommendation algorithm.
type StrainAncestor struct {
	Strain *Strain
	Depth  int
}

type StrainRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Strain, error)
	FindByName(ctx context.Context, name string) (*Strain, error)
	Create(ctx context.Context, strain *Strain) error
	Update(ctx context.Context, strain *Strain) error
	AddParent(ctx context.Context, lineage StrainLineage) error
	// ListAncestors returns all ancestors via BFS with minimum depth per node.
	// Used by the recommendation algorithm.
	ListAncestors(ctx context.Context, strainID uuid.UUID) ([]StrainAncestor, error)
	ListPendingEnrichment(ctx context.Context, limit int) ([]*Strain, error)
}
