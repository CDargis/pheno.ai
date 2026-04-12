package store

import (
	"context"
	"fmt"

	"github.com/ccdwi/pheno-ai/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OutcomeStore struct {
	pool *pgxpool.Pool
}

func NewOutcomeStore(pool *pgxpool.Pool) *OutcomeStore {
	return &OutcomeStore{pool: pool}
}

func (s *OutcomeStore) GetBySessionID(ctx context.Context, sessionID uuid.UUID) (*domain.Outcome, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT session_id,
		        pain_relief, anxiety_relief, stress_relief, nausea_relief,
		        euphoria, mood, focus, creativity,
		        energy,
		        sleep_onset, sleep_quality,
		        couch_lock, appetite,
		        paranoia, dry_mouth
		 FROM outcomes WHERE session_id = $1`,
		sessionID,
	)

	return scanOutcome(row)
}

// Save upserts an outcome record for a session.
func (s *OutcomeStore) Save(ctx context.Context, outcome *domain.Outcome) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO outcomes
		   (session_id,
		    pain_relief, anxiety_relief, stress_relief, nausea_relief,
		    euphoria, mood, focus, creativity,
		    energy,
		    sleep_onset, sleep_quality,
		    couch_lock, appetite,
		    paranoia, dry_mouth)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		 ON CONFLICT (session_id) DO UPDATE SET
		   pain_relief    = EXCLUDED.pain_relief,
		   anxiety_relief = EXCLUDED.anxiety_relief,
		   stress_relief  = EXCLUDED.stress_relief,
		   nausea_relief  = EXCLUDED.nausea_relief,
		   euphoria       = EXCLUDED.euphoria,
		   mood           = EXCLUDED.mood,
		   focus          = EXCLUDED.focus,
		   creativity     = EXCLUDED.creativity,
		   energy         = EXCLUDED.energy,
		   sleep_onset    = EXCLUDED.sleep_onset,
		   sleep_quality  = EXCLUDED.sleep_quality,
		   couch_lock     = EXCLUDED.couch_lock,
		   appetite       = EXCLUDED.appetite,
		   paranoia       = EXCLUDED.paranoia,
		   dry_mouth      = EXCLUDED.dry_mouth`,
		outcome.SessionID,
		outcome.PainRelief, outcome.AnxietyRelief, outcome.StressRelief, outcome.NauseaRelief,
		outcome.Euphoria, outcome.Mood, outcome.Focus, outcome.Creativity,
		outcome.Energy,
		outcome.SleepOnset, outcome.SleepQuality,
		outcome.CouchLock, outcome.Appetite,
		outcome.Paranoia, outcome.DryMouth,
	)
	if err != nil {
		return fmt.Errorf("save outcome: %w", err)
	}

	return nil
}

func scanOutcome(s scanner) (*domain.Outcome, error) {
	outcome := &domain.Outcome{}
	err := s.Scan(
		&outcome.SessionID,
		&outcome.PainRelief, &outcome.AnxietyRelief, &outcome.StressRelief, &outcome.NauseaRelief,
		&outcome.Euphoria, &outcome.Mood, &outcome.Focus, &outcome.Creativity,
		&outcome.Energy,
		&outcome.SleepOnset, &outcome.SleepQuality,
		&outcome.CouchLock, &outcome.Appetite,
		&outcome.Paranoia, &outcome.DryMouth,
	)
	if err != nil {
		return nil, fmt.Errorf("scan outcome: %w", err)
	}

	return outcome, nil
}
