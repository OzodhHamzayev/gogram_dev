package auth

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

func (r *SessionRepository) FindByTokenHash(ctx context.Context, tokenHash []byte) (int64, int, error) {
	var sessionID int64
	var subscriberID int
	err := r.db.QueryRow(ctx,
		`SELECT id, subscriber_id
		   FROM sessions
		  WHERE token_hash = $1
		    AND revoked_at IS NULL
		    AND expires_at > NOW()`,
		tokenHash,
	).Scan(&sessionID, &subscriberID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, ErrSessionNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("find session: %w", err)
	}
	return sessionID, subscriberID, nil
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

func (r *SessionRepository) ListActive(ctx context.Context, subscriberID int) ([]Session, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id,
		        COALESCE(user_agent, ''),
		        COALESCE(host(ip), ''),
		        created_at,
		        last_seen_at
		   FROM sessions
		  WHERE subscriber_id = $1
		    AND revoked_at IS NULL
		    AND expires_at > NOW()
		  ORDER BY last_seen_at DESC`,
		subscriberID,
	)
	if err != nil {
		return nil, fmt.Errorf("list active sessions: %w", err)
	}
	defer rows.Close()

	sessions := []Session{}
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.UserAgent, &s.IP, &s.CreatedAt, &s.LastSeenAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}
	return sessions, nil
}

func (r *SessionRepository) RevokeOwned(ctx context.Context, id int64, subscriberID int) (bool, error) {
	tag, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = NOW()
		  WHERE id = $1
		    AND subscriber_id = $2
		    AND revoked_at IS NULL`,
		id, subscriberID,
	)
	if err != nil {
		return false, fmt.Errorf("revoke owned session: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *SessionRepository) TouchLastSeen(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET last_seen_at = NOW()
		  WHERE id = $1
		    AND last_seen_at < NOW() - INTERVAL '1 minute'`,
		id,
	)
	if err != nil {
		return fmt.Errorf("touch session last_seen: %w", err)
	}
	return nil
}
