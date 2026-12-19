package chat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mmk/service/message/internal/features/shared"
	"strings"
	"time"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *postgresRepository {
	return &postgresRepository{
		db: db,
	}
}

func (r *postgresRepository) NewDirectChat(ctx context.Context, creatorID int64, input CreateDirectChatDTO) (int64, error) {
	if creatorID <= 0 || input.UserID <= 0 {
		return 0, fmt.Errorf("create direct chat: invalid user ID")
	}

	if creatorID == input.UserID {
		return 0, fmt.Errorf("create direct chat: cannot create chat with yourself")
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.BeginTx(dbCtx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	userLow, userHigh := creatorID, input.UserID
	if userLow > userHigh {
		userLow, userHigh = userHigh, userLow
	}

	const insertChatQuery = `
		INSERT INTO chats (
			chat_type,
			created_by,
			direct_user_low_id,
			direct_user_high_id
		)
		VALUES ('direct', $1, $2, $3)
		ON CONFLICT (direct_user_low_id, direct_user_high_id)
			WHERE chat_type = 'direct'
		DO NOTHING
		RETURNING id
	`

	var chatID int64

	err = tx.QueryRowContext(
		dbCtx,
		insertChatQuery,
		creatorID,
		userLow,
		userHigh,
	).Scan(&chatID)

	if errors.Is(err, sql.ErrNoRows) {
		const selectChatQuery = `
			SELECT id
			FROM chats
			WHERE chat_type = 'direct'
			  AND direct_user_low_id = $1
			  AND direct_user_high_id = $2
		`

		err = tx.QueryRowContext(
			dbCtx,
			selectChatQuery,
			userLow,
			userHigh,
		).Scan(&chatID)

		if err != nil {
			return 0, fmt.Errorf("get existing direct chat: %w", err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("create direct chat: %w", err)
	}

	const upsertCreatorQuery = `
		INSERT INTO chat_members (chat_id, user_id, role)
		VALUES ($1, $2, 'member')
		ON CONFLICT (chat_id, user_id)
		DO UPDATE SET left_at = NULL
		WHERE chat_members.role <> 'banned'
	`

	result, err := tx.ExecContext(
		dbCtx,
		upsertCreatorQuery,
		chatID,
		creatorID,
	)
	if err != nil {
		return 0, fmt.Errorf("restore direct chat creator membership: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("get creator membership rows: %w", err)
	}

	if affected == 0 {
		return 0, shared.ErrChatMemberNotFound
	}

	const insertOtherMemberQuery = `
		INSERT INTO chat_members (chat_id, user_id, role)
		VALUES ($1, $2, 'member')
		ON CONFLICT (chat_id, user_id) DO NOTHING
	`

	_, err = tx.ExecContext(
		dbCtx,
		insertOtherMemberQuery,
		chatID,
		input.UserID,
	)
	if err != nil {
		return 0, fmt.Errorf("add direct chat recipient: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit direct chat: %w", err)
	}

	return chatID, nil
}

func (r *postgresRepository) NewGroupChat(ctx context.Context, creatorID int64, input CreateGroupChatDTO) (int64, error) {
	if creatorID <= 0 {
		return 0, fmt.Errorf("create group chat: invalid creator ID")
	}

	if strings.TrimSpace(input.Title) == "" {
		return 0, fmt.Errorf("create group chat: empty title")
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.BeginTx(dbCtx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	const insertChatQuery = `
		INSERT INTO chats (chat_type, title, created_by)
		VALUES ('group', $1, $2)
		RETURNING id
	`

	var chatID int64

	err = tx.QueryRowContext(
		dbCtx,
		insertChatQuery,
		strings.TrimSpace(input.Title),
		creatorID,
	).Scan(&chatID)
	if err != nil {
		return 0, fmt.Errorf("create group chat: %w", err)
	}

	const insertOwnerQuery = `
		INSERT INTO chat_members (chat_id, user_id, role)
		VALUES ($1, $2, 'owner')
	`

	_, err = tx.ExecContext(dbCtx, insertOwnerQuery, chatID, creatorID)
	if err != nil {
		return 0, fmt.Errorf("add group owner: %w", err)
	}

	const insertMemberQuery = `
		INSERT INTO chat_members (chat_id, user_id, role)
		VALUES ($1, $2, 'member')
		ON CONFLICT (chat_id, user_id) DO NOTHING
	`

	seen := map[int64]struct{}{
		creatorID: {},
	}

	for _, userID := range input.MemberIDs {
		if userID <= 0 {
			return 0, fmt.Errorf("add group member: invalid user ID")
		}

		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}

		_, err = tx.ExecContext(dbCtx, insertMemberQuery, chatID, userID)
		if err != nil {
			return 0, fmt.Errorf("add group member %d: %w", userID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit group chat: %w", err)
	}

	return chatID, nil
}

func (r *postgresRepository) GetChatsByUserID(ctx context.Context, userID int64) ([]Chat, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		SELECT
			c.id,
			c.chat_type,
			c.title,
			c.created_by,
			c.created_at,
			c.updated_at,
			c.last_message_at
		FROM chats c
		INNER JOIN chat_members cm ON cm.chat_id = c.id
		WHERE cm.user_id = $1
		  AND cm.left_at IS NULL
		ORDER BY
			COALESCE(c.last_message_at, c.created_at) DESC,
			c.id DESC
	`

	rows, err := r.db.QueryContext(dbCtx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get user chats: %w", err)
	}
	defer rows.Close()

	chats := make([]Chat, 0)

	for rows.Next() {
		var (
			chat          Chat
			title         sql.NullString
			lastMessageAt sql.NullTime
		)

		if err := rows.Scan(
			&chat.ID,
			&chat.Type,
			&title,
			&chat.CreatedBy,
			&chat.CreatedAt,
			&chat.UpdatedAt,
			&lastMessageAt,
		); err != nil {
			return nil, fmt.Errorf("scan chat: %w", err)
		}

		if title.Valid {
			chat.Title = &title.String
		}

		if lastMessageAt.Valid {
			chat.LastMessageAt = &lastMessageAt.Time
		}

		chats = append(chats, chat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chats: %w", err)
	}

	return chats, nil
}

func (r *postgresRepository) DeleteChat(ctx context.Context, chatID, userID int64) error {
    dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    tx, err := r.db.BeginTx(dbCtx, nil)
    if err != nil {
        return fmt.Errorf("begin delete chat transaction: %w", err)
    }
    defer tx.Rollback()

    var chatType ChatType

    err = tx.QueryRowContext(
        dbCtx,
        `SELECT chat_type FROM chats WHERE id = $1 FOR UPDATE`,
        chatID,
    ).Scan(&chatType)

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return shared.ErrChatNotFound
        }

        return fmt.Errorf("get chat before delete: %w", err)
    }

    var (
        role   ChatRole
        leftAt sql.NullTime
    )

    err = tx.QueryRowContext(
        dbCtx,
        `
            SELECT role, left_at
            FROM chat_members
            WHERE chat_id = $1 AND user_id = $2
            FOR UPDATE
        `,
        chatID,
        userID,
    ).Scan(&role, &leftAt)

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return shared.ErrChatMemberNotFound
        }

        return fmt.Errorf("get chat member before delete: %w", err)
    }

    if leftAt.Valid || role == ChatRole("banned") {
        return shared.ErrChatMemberNotFound
    }

    if chatType == ChatTypeGroup && role == ChatRoleOwner {
        if _, err := tx.ExecContext(
            dbCtx,
            `DELETE FROM messages WHERE chat_id = $1`,
            chatID,
        ); err != nil {
            return fmt.Errorf("delete group messages: %w", err)
        }

        result, err := tx.ExecContext(
            dbCtx,
            `DELETE FROM chats WHERE id = $1`,
            chatID,
        )
        if err != nil {
            return fmt.Errorf("delete group chat: %w", err)
        }

        affected, err := result.RowsAffected()
        if err != nil {
            return fmt.Errorf("get deleted chat rows: %w", err)
        }

        if affected == 0 {
            return shared.ErrChatNotFound
        }
    } else {
        result, err := tx.ExecContext(
            dbCtx,
            `
                UPDATE chat_members
                SET left_at = NOW()
                WHERE chat_id = $1
                  AND user_id = $2
                  AND left_at IS NULL
                  AND role <> 'banned'
            `,
            chatID,
            userID,
        )
        if err != nil {
            return fmt.Errorf("leave chat: %w", err)
        }

        affected, err := result.RowsAffected()
        if err != nil {
            return fmt.Errorf("get affected chat members: %w", err)
        }

        if affected == 0 {
            return shared.ErrChatMemberNotFound
        }
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit delete chat: %w", err)
    }

    return nil
}

func (r *postgresRepository) GetChatMember(ctx context.Context, chatID, userID int64) (*ChatMember, error) {
	const query = `
        SELECT chat_id, user_id, role, left_at
        FROM chat_members
        WHERE chat_id = $1 AND user_id = $2 AND role <> 'banned'
    `

	var (
		member ChatMember
		leftAt sql.NullTime
	)

	err := r.db.QueryRowContext(ctx, query, chatID, userID).Scan(
		&member.ChatID,
		&member.UserID,
		&member.Role,
		&leftAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, shared.ErrChatMemberNotFound
		}

		return nil, fmt.Errorf("get chat member: %w", err)
	}

	if leftAt.Valid {
		member.LeftAt = &leftAt.Time
	}

	return &member, nil
}

func (r *postgresRepository) ListActiveMemberIDs(ctx context.Context, chatID int64) ([]int64, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		SELECT user_id
		FROM chat_members
		WHERE chat_id = $1
		  AND left_at IS NULL
		  AND role <> 'banned'
		ORDER BY user_id
	`

	rows, err := r.db.QueryContext(dbCtx, query, chatID)
	if err != nil {
		return nil, fmt.Errorf("list active chat members: %w", err)
	}
	defer rows.Close()

	userIDs := make([]int64, 0)
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("scan active chat member: %w", err)
		}
		userIDs = append(userIDs, userID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active chat members: %w", err)
	}

	return userIDs, nil
}

func (r *postgresRepository) LoadChatAccess(ctx context.Context, chatID, userID int64) (ChatAccess, error) {
    const query = `
		SELECT
			COALESCE(
				bool_or(
					left_at IS NULL
					AND role <> 'banned'
				),
				FALSE
			) AS is_member,

			COALESCE(
				bool_or(
					left_at IS NULL
					AND role IN ('owner', 'admin', 'member', 'read_only')
				),
				FALSE
			) AS can_read,

			COALESCE(
				bool_or(
					left_at IS NULL
					AND role IN ('owner', 'admin', 'member')
				),
				FALSE
			) AS can_write

		FROM chat_members
		WHERE chat_id = $1 AND user_id = $2;
	`

    var access ChatAccess

    err := r.db.QueryRowContext(ctx, query, chatID, userID).Scan(
        &access.IsMember,
        &access.CanRead,
        &access.CanWrite,
    )
    if err != nil {
        return ChatAccess{}, fmt.Errorf(
            "load chat access: %w", err,
        )
    }

    return access, nil
}