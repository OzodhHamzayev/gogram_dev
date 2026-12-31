package user

import (
	"context"
	"errors"
	"fmt"

	"gogram/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByID(ctx context.Context, id int) (*User, error) {
	var u User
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

func (r *Repository) FindOrCreateByEmail(ctx context.Context, email string) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO subscriber (email, email_verified_at)
	VALUES ($1, NOW())
	ON CONFLICT (email) DO UPDATE
		SET email_verified_at = COALESCE(subscriber.email_verified_at, NOW()),
			updated_at = NOW()
	RETURNING id`,
		email,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("find or create subscriber: %w", err)

	}
	return id, nil
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	err := r.db.QueryRow(ctx,
		`SELECT id, COALESCE(name, ''), user_name, COALESCE(bio, '')
		   FROM subscriber
		  WHERE user_name = $1`,
		username,
	).Scan(&u.ID, &u.Name, &u.Username, &u.Bio)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get subscriber by username: %w", err)
	}
	return &u, nil
}
