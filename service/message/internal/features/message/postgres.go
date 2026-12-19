package message

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mmk/service/message/internal/features/shared"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *postgresRepository {
	return &postgresRepository{
		db: db,
	}
}

func (r *postgresRepository) NewMessage(ctx context.Context, input CreateMessageDTO, userID, chatID int64) (Message, error) {
	postgresCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		INSERT INTO messages (
			chat_id,
			creator_id,
			content,
			reply_id
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, chat_id, creator_id, content, pinned,
		          reply_id, created_at, edited_at
	`

	var (
		msg       Message
		replyID   sql.NullInt64
		editedAt  sql.NullTime
	)

	err := r.db.QueryRowContext(
		postgresCtx,
		query,
		chatID,
		userID,
		input.Content,
		input.ReplyID,
	).Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.CreatorID,
		&msg.Content,
		&msg.Pinned,
		&replyID,
		&msg.CreatedAt,
		&editedAt,
	)

	if err != nil {
		if ctxErr := postgresCtx.Err(); ctxErr != nil {
			return Message{}, fmt.Errorf("create message: %w", ctxErr)
		}

		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) {
			return Message{}, fmt.Errorf("create message: %w", err)
		}

		switch pgErr.Code {
		case "23503":
			switch pgErr.ConstraintName {
			case "messages_chat_id_fk":
				return Message{}, shared.ErrChatNotFound
			case "messages_reply_same_chat_fk":
				return Message{}, shared.ErrReplyNotAvailable
			}

		case "23505":
			return Message{}, shared.ErrMessageConflict

		case "23502", "23514":
			return Message{}, shared.ErrInvalidMessage
		}

		return Message{}, fmt.Errorf(
			"create message: postgres error (SQLSTATE %s): %w",
			pgErr.Code,
			err,
		)
	}

	if replyID.Valid {
		value := replyID.Int64
		msg.ReplyID = &value
	}

	if editedAt.Valid {
		value := editedAt.Time
		msg.EditedAt = &value
	}

	return msg, nil
}

func (r *postgresRepository) GetMessagesByChatID(ctx context.Context, chatID int64, before *MessageCursor, limit int) ([]Message, bool, error) {
	if limit <= 0 {
		limit = defaultMessageLimit
	}
	if limit > maxMessageLimit {
		limit = maxMessageLimit
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const latestQuery = `
		SELECT id, chat_id, creator_id, content, pinned,
		       reply_id, created_at, edited_at
		FROM (
			SELECT id, chat_id, creator_id, content, pinned,
			       reply_id, created_at, edited_at
			FROM messages
			WHERE chat_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		) AS recent
		ORDER BY created_at ASC, id ASC
	`

	const olderQuery = `
		SELECT id, chat_id, creator_id, content, pinned,
		       reply_id, created_at, edited_at
		FROM (
			SELECT id, chat_id, creator_id, content, pinned,
			       reply_id, created_at, edited_at
			FROM messages
			WHERE chat_id = $1
			  AND (created_at, id) < ($2, $3)
			ORDER BY created_at DESC, id DESC
			LIMIT $4
		) AS recent
		ORDER BY created_at ASC, id ASC
	`

	var (
		query string
		args  []any
	)

	if before == nil {
		query = latestQuery
		args = []any{chatID, limit + 1}
	} else {
		query = olderQuery
		args = []any{
			chatID,
			before.CreatedAt,
			before.ID,
			limit + 1,
		}
	}

	rows, err := r.db.QueryContext(dbCtx, query, args...)
	if err != nil {
		return nil, false, fmt.Errorf("get messages: %w", err)
	}
	defer rows.Close()

	messages := make([]Message, 0, limit+1)

	for rows.Next() {
		var (
			m         Message
			replyID   sql.NullInt64
			editedAt  sql.NullTime
		)

		err := rows.Scan(
			&m.ID,
			&m.ChatID,
			&m.CreatorID,
			&m.Content,
			&m.Pinned,
			&replyID,
			&m.CreatedAt,
			&editedAt,
		)
		if err != nil {
			return nil, false, fmt.Errorf("scan message: %w", err)
		}

		if replyID.Valid {
			value := replyID.Int64
			m.ReplyID = &value
		}

		if editedAt.Valid {
			value := editedAt.Time
			m.EditedAt = &value
		}

		messages = append(messages, m)
	}

	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("iterate messages: %w", err)
	}

	hasMore := len(messages) > limit

	if hasMore {
		messages = messages[1:]
	}

	return messages, hasMore, nil
}

func (r *postgresRepository) DeleteMessage(ctx context.Context, messageID, chatID int64) error {
	postgresCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		DELETE 
			FROM messages 
		WHERE 
			id = $1
			AND chat_id = $2`

	if _, err := r.db.ExecContext(postgresCtx, query, messageID, chatID); err != nil {
		return err
	}

	return nil
}

func (r *postgresRepository) EditMessage(ctx context.Context, chatID, messageID, userID, days int64, content string) (Message, error) {
    dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    const query = `
        UPDATE messages
        SET
            content = $1,
            edited_at = NOW()
        WHERE
            id = $2
            AND chat_id = $3
            AND creator_id = $4
            AND created_at >= NOW() - make_interval(days => $5::int)
        RETURNING
            id,
            chat_id,
            creator_id,
            content,
            pinned,
            reply_id,
            created_at,
            edited_at;
    `

    var (
        updated  Message
        replyID  sql.NullInt64
        editedAt sql.NullTime
    )

    err := r.db.QueryRowContext(
        dbCtx,
        query,
        content,
        messageID,
        chatID,
        userID,
        days,
    ).Scan(
        &updated.ID,
        &updated.ChatID,
        &updated.CreatorID,
        &updated.Content,
        &updated.Pinned,
        &replyID,
        &updated.CreatedAt,
        &editedAt,
    )

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return Message{}, shared.ErrMessageNotEditable
        }

        if ctxErr := dbCtx.Err(); ctxErr != nil {
            return Message{}, fmt.Errorf("edit message: %w", ctxErr)
        }

        return Message{}, fmt.Errorf("edit message: %w", err)
    }

    if replyID.Valid {
        id := replyID.Int64
        updated.ReplyID = &id
    }

    if editedAt.Valid {
        at := editedAt.Time
        updated.EditedAt = &at
    }

    return updated, nil
}

func (r *postgresRepository) IsActiveMember(ctx context.Context, chatID, userID int64) (bool, error) {
	const query = `
        SELECT EXISTS (
            SELECT 1
            FROM chat_members
            WHERE chat_id = $1
              AND user_id = $2
              AND left_at IS NULL
        )
    `

	var isActive bool

	err := r.db.QueryRowContext(ctx, query, chatID, userID).Scan(&isActive)
	if err != nil {
		return false, err
	}

	return isActive, nil
}
