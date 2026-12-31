package chat

import (
	"context"
	"errors"
	"fmt"
	"gogram/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	db *pgxpool.Pool
}

func NewChatRepository(db *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) CreateDirectChat(ctx context.Context, userA, userB int64, directKey string) (int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin direct chat: %w", err)
	}
	defer tx.Rollback(ctx)

	chatID, err := r.CreatePrivateChat(ctx, tx, directKey)
	if err != nil {
		return 0, err
	}

	if err := r.AddChatMember(ctx, tx, chatID, userA); err != nil {
		return 0, err
	}

	if err := r.AddChatMember(ctx, tx, chatID, userB); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit direct chat: %w", err)
	}

	return chatID, nil
}

func (r *ChatRepository) SearchUserFromDB(ctx context.Context, search string) ([]FoundUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, COALESCE(name, ''), user_name
		  FROM subscriber
		 WHERE starts_with(lower(user_name), lower($1))
		 ORDER BY user_name
		 LIMIT 20`,
		search,
	)
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	defer rows.Close()

	users := []FoundUser{}
	for rows.Next() {
		var u FoundUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Username); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *ChatRepository) UserExists(ctx context.Context, userID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM subscriber WHERE id = $1::bigint) 
	`,
		userID,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("check user exists: %w", err)
	}

	if !exists {
		return false, nil
	}

	return true, nil
}

func (r *ChatRepository) GetPrivateChat(ctx context.Context, directKey string) (int64, error) {
	var chatID int64
	err := r.db.QueryRow(ctx, `
		SELECT id FROM chats WHERE direct_key = $1	
	`,
		directKey,
	).Scan(&chatID)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, models.ErrNotFound
	}

	if err != nil {
		return 0, fmt.Errorf("get private chat: %w", err)
	}

	return chatID, nil
}

func (r *ChatRepository) CreatePrivateChat(ctx context.Context, tx pgx.Tx, directKey string) (int64, error) {
	var chatID int64

	err := tx.QueryRow(ctx, `
		INSERT INTO chats (direct_key)
		VALUES ($1)
		ON CONFLICT (direct_key) DO NOTHING
		RETURNING id
	`,
		directKey,
	).Scan(&chatID)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, models.ErrNotFound
	}

	if err != nil {
		return 0, fmt.Errorf("create private chat: %w", err)
	}

	return chatID, nil
}

func (r *ChatRepository) AddChatMember(ctx context.Context, tx pgx.Tx, chatID, userID int64) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2)
	`,
		chatID, userID,
	)
	if err != nil {
		return fmt.Errorf("add chat member: %w", err)
	}

	return nil
}
