package store

import (
	"context"
	"fmt"

	"github.com/ccdwi/pheno-ai/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionStore struct {
	pool *pgxpool.Pool
}

func NewSessionStore(pool *pgxpool.Pool) *SessionStore {
	return &SessionStore{pool: pool}
}

func (s *SessionStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Session, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, user_id, notes, session_at, duration_minutes, created_at
		 FROM sessions WHERE id = $1`,
		id,
	)

	return scanSession(row)
}

func (s *SessionStore) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Session, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, notes, session_at, duration_minutes, created_at
		 FROM sessions
		 WHERE user_id = $1
		 ORDER BY session_at DESC
		 LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions by user: %w", err)
	}
	defer rows.Close()

	var sessions []*domain.Session
	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

func (s *SessionStore) Create(ctx context.Context, session *domain.Session) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (id, user_id, notes, session_at, duration_minutes, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		session.ID,
		session.UserID,
		session.Notes,
		session.SessionAt,
		session.DurationMinutes,
		session.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (s *SessionStore) Update(ctx context.Context, session *domain.Session) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sessions SET
		   notes = $2, session_at = $3, duration_minutes = $4
		 WHERE id = $1`,
		session.ID,
		session.Notes,
		session.SessionAt,
		session.DurationMinutes,
	)
	if err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	return nil
}

func (s *SessionStore) AddStrain(ctx context.Context, entry domain.SessionStrain) error {
	var thcPct, cbdPct, cbgPct, cbnPct, cbgaPct *float64
	var thcMg, cbdMg, cbgMg, cbnMg, cbgaMg *float64

	if entry.CannabinoidPercents != nil {
		thcPct = entry.CannabinoidPercents.THCPercent
		cbdPct = entry.CannabinoidPercents.CBDPercent
		cbgPct = entry.CannabinoidPercents.CBGPercent
		cbnPct = entry.CannabinoidPercents.CBNPercent
		cbgaPct = entry.CannabinoidPercents.CBGAPercent
	}

	if entry.CannabinoidMg != nil {
		thcMg = entry.CannabinoidMg.THCMg
		cbdMg = entry.CannabinoidMg.CBDMg
		cbgMg = entry.CannabinoidMg.CBGMg
		cbnMg = entry.CannabinoidMg.CBNMg
		cbgaMg = entry.CannabinoidMg.CBGAMg
	}

	_, err := s.pool.Exec(ctx,
		`INSERT INTO session_strains
		   (id, session_id, strain_id, product_id, product_name,
		    thc_percent, cbd_percent, cbg_percent, cbn_percent, cbga_percent,
		    thc_mg, cbd_mg, cbg_mg, cbn_mg, cbga_mg,
		    method, dose)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
		entry.ID,
		entry.SessionID,
		entry.StrainID,
		entry.ProductID,
		entry.ProductName,
		thcPct, cbdPct, cbgPct, cbnPct, cbgaPct,
		thcMg, cbdMg, cbgMg, cbnMg, cbgaMg,
		entry.Method,
		entry.Dose,
	)
	if err != nil {
		return fmt.Errorf("add session strain: %w", err)
	}

	return nil
}

func (s *SessionStore) ListStrains(ctx context.Context, sessionID uuid.UUID) ([]domain.SessionStrain, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, session_id, strain_id, product_id, product_name,
		        thc_percent, cbd_percent, cbg_percent, cbn_percent, cbga_percent,
		        thc_mg, cbd_mg, cbg_mg, cbn_mg, cbga_mg,
		        method, dose
		 FROM session_strains
		 WHERE session_id = $1`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list session strains: %w", err)
	}
	defer rows.Close()

	var entries []domain.SessionStrain
	for rows.Next() {
		entry := domain.SessionStrain{}
		var thcPct, cbdPct, cbgPct, cbnPct, cbgaPct *float64
		var thcMg, cbdMg, cbgMg, cbnMg, cbgaMg *float64

		if err := rows.Scan(
			&entry.ID, &entry.SessionID, &entry.StrainID, &entry.ProductID, &entry.ProductName,
			&thcPct, &cbdPct, &cbgPct, &cbnPct, &cbgaPct,
			&thcMg, &cbdMg, &cbgMg, &cbnMg, &cbgaMg,
			&entry.Method, &entry.Dose,
		); err != nil {
			return nil, fmt.Errorf("scan session strain: %w", err)
		}

		if thcPct != nil || cbdPct != nil || cbgPct != nil || cbnPct != nil || cbgaPct != nil {
			entry.CannabinoidPercents = &domain.CannabinoidProfile{
				THCPercent: thcPct, CBDPercent: cbdPct,
				CBGPercent: cbgPct, CBNPercent: cbnPct, CBGAPercent: cbgaPct,
			}
		}

		if thcMg != nil || cbdMg != nil || cbgMg != nil || cbnMg != nil || cbgaMg != nil {
			entry.CannabinoidMg = &domain.CannabinoidProfileMg{
				THCMg: thcMg, CBDMg: cbdMg,
				CBGMg: cbgMg, CBNMg: cbnMg, CBGAMg: cbgaMg,
			}
		}

		entries = append(entries, entry)
	}

	return entries, rows.Err()
}

func scanSession(s scanner) (*domain.Session, error) {
	session := &domain.Session{}
	err := s.Scan(
		&session.ID,
		&session.UserID,
		&session.Notes,
		&session.SessionAt,
		&session.DurationMinutes,
		&session.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan session: %w", err)
	}

	return session, nil
}
