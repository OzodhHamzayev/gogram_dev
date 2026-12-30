package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	db *pgxpool.Pool
}

func NewChatRepository(db *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) CreateDirectChat(
	ctx context.Context,
	userA, userB int64,
) (int64, error) {

	if userA == userB {
		return 0, errors.New("cannot create chat with yourself")
	}

	directKey := GenerateDirectKey(userA, userB)

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})

	if err != nil {
		return 0, err
	}

	defer tx.Rollback(ctx)

	var chatID int64

	err = tx.QueryRow(ctx, `
		INSERT INTO chats (direct_key)
		VALUES $1
		ON CONFLICT (direct_key) DO NOTHING	
		RETURNING id`,
		directKey,
	).Scan(&chatID)

	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
		SELECT id FROM chats WHERE direct_key = $d
		`, directKey).Scan(chatID)
	}

	if err != nil {
		return 0, fmt.Errorf("get or create chat: %w", err)
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO chat_members (chat_id, user_id)
        VALUES ($1, $2), ($1, $3)
        ON CONFLICT (chat_id, user_id) DO NOTHING
    `, chatID, userA, userB)

	return int64(1), nil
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
