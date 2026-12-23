package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEmailNotVerified = errors.New("google email not verified")

type OAuthRepository struct {
	db *pgxpool.Pool
}

func NewOAuthRepository(db *pgxpool.Pool) *OAuthRepository {
	return &OAuthRepository{db: db}
}

func (r *OAuthRepository) FindOrCreateGoogleUser(ctx context.Context, gu *GoogleUser) (int, error) {
	var id int

	err := r.db.QueryRow(ctx,
		`SELECT subscriber_id
		   FROM oauth_accounts
		  WHERE provider = $1 AND provider_user_id = $2`,
		"google", gu.Sub,
	).Scan(&id)

	switch {
	case err == nil:
		_, err = r.db.Exec(ctx,
			`UPDATE oauth_accounts SET last_login_at = NOW()
			  WHERE provider = 'google' AND provider_user_id = $1`, gu.Sub)
		if err != nil {
			return 0, fmt.Errorf("update last_login_at: %w", err)
		}
		return id, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return 0, fmt.Errorf("find oauth account: %w", err)
	}

	if !gu.EmailVerified {
		return 0, ErrEmailNotVerified
	}

	email := strings.ToLower(gu.Email)

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) // Commit bo'lgan bo'lsa hech narsa qilmaydi

	err = tx.QueryRow(ctx,
		`INSERT INTO subscriber (email, name, avatar_url, email_verified_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (email) DO UPDATE SET updated_at = NOW()
		 RETURNING id`,
		email, gu.Name, gu.Picture,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert subscriber: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO oauth_accounts (subscriber_id, provider, provider_user_id, email, last_login_at)
		 VALUES ($1, 'google', $2, $3, NOW())`,
		id, gu.Sub, email,
	)
	if err != nil {
		return 0, fmt.Errorf("insert oauth account: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return id, nil
}
