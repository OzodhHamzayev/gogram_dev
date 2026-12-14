package repository

import (
	"context"
	"errors"
	"fmt"

	"gogram/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEmailNotVerified = errors.New("google email not verified")

// UserRepository — subscriber va oauth_accounts jadvallari bilan ishlaydi.
type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindOrCreateGoogleUser(ctx context.Context, gu *models.GoogleUser) (int, error) {
	var id int

	// 1. QIDIRISH: bu Google akkaunt oldin bog'langanmi?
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

	// 2. TOPILMADI: yangi foydalanuvchi yaratamiz
	if !gu.EmailVerified {
		return 0, ErrEmailNotVerified
	}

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
		gu.Email, gu.Name, gu.Picture,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert subscriber: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO oauth_accounts (subscriber_id, provider, provider_user_id, email, last_login_at)
		 VALUES ($1, 'google', $2, $3, NOW())`,
		id, gu.Sub, gu.Email,
	)
	if err != nil {
		return 0, fmt.Errorf("insert oauth account: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return id, nil
}

// GetByID subscriber'ni id bo'yicha qaytaradi. Topilmasa models.ErrNotFound.
// NULL bo'lishi mumkin bo'lgan ustunlar COALESCE bilan "" ga aylantiriladi.
func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx,
		`SELECT id, COALESCE(email, ''), COALESCE(name, ''), COALESCE(avatar_url, '')
		   FROM subscriber
		  WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.AvatarURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get subscriber: %w", err)
	}
	return &u, nil



}

