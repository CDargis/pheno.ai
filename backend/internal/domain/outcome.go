package domain

import (
	"context"

	"github.com/google/uuid"
)

// Outcome captures scored effect dimensions for a session.
// All dimensions are nullable — users score only what's relevant.
// Scores are 0–10.
type Outcome struct {
	SessionID uuid.UUID

	// Relief
	PainRelief    *int
	AnxietyRelief *int
	StressRelief  *int
	NauseaRelief  *int

	// Mental / mood
	Euphoria   *int
	Mood       *int
	Focus      *int
	Creativity *int

	// Energy — single axis: 0 = fully sedated, 10 = very energetic
	Energy *int

	// Sleep
	SleepOnset   *int
	SleepQuality *int

	// Other
	CouchLock *int
	Appetite  *int

	// Adverse
	Paranoia *int
	DryMouth *int
}

type OutcomeRepository interface {
	GetBySessionID(ctx context.Context, sessionID uuid.UUID) (*Outcome, error)
	Save(ctx context.Context, outcome *Outcome) error // upsert
}
