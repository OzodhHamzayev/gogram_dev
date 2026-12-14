package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gogram/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSessionNotFound = fmt.Errorf("session: %w", models.ErrNotFound)

type SessionRepository struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, subscriberID int, tokenHash []byte, userAgent, ip string, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO sessions (subscriber_id, token_hash, user_agent, ip, expires_at)
		 VALUES ($1, $2, $3, NULLIF($4, '')::inet, $5)`,
		subscriberID, tokenHash, userAgent, ip, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (r *SessionRepository) FindByTokenHash(ctx context.Context, tokenHash []byte) (int, error) {
	var subscriberID int
	err := r.db.QueryRow(ctx,
		`SELECT subscriber_id
		   FROM sessions
		  WHERE token_hash = $1
		    AND revoked_at IS NULL
		    AND expires_at > NOW()`,
		tokenHash,
	).Scan(&subscriberID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrSessionNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("find session: %w", err)
	}
	return subscriberID, nil
}

func (r *SessionRepository) Revoke(ctx context.Context, tokenHash []byte) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = NOW()
		  WHERE token_hash = $1 AND revoked_at IS NULL`,
		tokenHash,
	)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}
