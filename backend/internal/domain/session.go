package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ConsumptionMethod string

const (
	MethodDryHerbVape   ConsumptionMethod = "dry_herb_vape"
	MethodFlower        ConsumptionMethod = "flower"
	MethodInfusedFlower ConsumptionMethod = "infused_flower"
	MethodVape          ConsumptionMethod = "vape"
	MethodGummy         ConsumptionMethod = "gummy"
	MethodEdible        ConsumptionMethod = "edible"
	MethodTincture      ConsumptionMethod = "tincture"
	MethodConcentrate   ConsumptionMethod = "concentrate"
	MethodTopical       ConsumptionMethod = "topical"
)

type Session struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	Notes           *string
	SessionAt       time.Time
	DurationMinutes *int
	CreatedAt       time.Time
}

// SessionStrain represents one strain/product entry within a session.
// Supports three resolution tiers:
//   - Tier 1: StrainID set — canonical strain, full lineage available
//   - Tier 2: ProductID set — manufactured product, lineage via ProductStrain
//   - Tier 3: ProductName set — unclassified, cannabinoid data from label only
//
// At least one of StrainID, ProductID, or ProductName must be non-nil.
type SessionStrain struct {
	ID          uuid.UUID
	SessionID   uuid.UUID
	StrainID    *uuid.UUID // tier 1
	ProductID   *uuid.UUID // tier 2
	ProductName *string    // tier 3

	// Tier 3 only — user-supplied from packaging
	CannabinoidPercents *CannabinoidProfile
	CannabinoidMg       *CannabinoidProfileMg

	Method ConsumptionMethod
	Dose   *string
}

type SessionRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Session, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*Session, error)
	Create(ctx context.Context, session *Session) error
	Update(ctx context.Context, session *Session) error

	AddStrain(ctx context.Context, entry SessionStrain) error
	ListStrains(ctx context.Context, sessionID uuid.UUID) ([]SessionStrain, error)
}
