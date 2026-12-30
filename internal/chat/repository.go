package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)


func CreateDirectChat(
	ctx context.Context,
	db *pgxpool.Pool,
	userA, userB int64,
) (int64, error) {

	if userA == userB {
		return 0, errors.New("cannot create chat with yourself")
	}

	directKey := GenerateDirectKey(userA, userB)

	tx, err := db.BeginTx(ctx, pgx.TxOptions{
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
		err = tx.QueryRow(ctx,`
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


func SearchUserFromDB(ctx context.Context, db *pgxpool.Pool,  name string) ([]string, error) { 
	if name == "" {
		return []string{}, fmt.Errorf("search table is empty")	
	}

	rows, err := db.Query(ctx,`
		SELECT name FROM users WHERE name ILIKE $1 ORDER BY name LIMIT 20`,
		"%"+name+"%",
	)

	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	defer rows.Close()

	users := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, n)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}