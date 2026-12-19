package storage

import (
	"context"
	"fmt"
	"time"
)

func (s *Storage) initSchema(ctx context.Context) error {
	if err := s.initChatSchema(ctx); err != nil {
		return err
	} else if err := s.initChatMembersSchema(ctx); err != nil {
		return err
	} else if err := s.initMessageSchema(ctx); err != nil {
		return err
	} else if err := s.initContactSchema(ctx); err != nil {
		return err
	}

	return nil
}

func (s *Storage) initMessageSchema(ctx context.Context) error {
	dbctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
	CREATE TABLE IF NOT EXISTS messages (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		chat_id BIGINT NOT NULL REFERENCES chats(id),
		creator_id BIGINT NOT NULL,

		content TEXT NOT NULL,
		pinned BOOLEAN NOT NULL DEFAULT FALSE,
		reply_id BIGINT,

		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		edited_at TIMESTAMPTZ,

		CONSTRAINT messages_chat_id_id_unique UNIQUE (chat_id, id),
		CONSTRAINT messages_reply_same_chat_fk
			FOREIGN KEY (chat_id, reply_id)
			REFERENCES messages (chat_id, id)
	);
	`

	if _, err := s.DB.ExecContext(dbctx, query); err != nil {
		return fmt.Errorf("create messages table: %w", err)
	}

	const indexQuery = `
	CREATE INDEX IF NOT EXISTS idx_messages_chat_created_at
	ON messages (chat_id, created_at DESC, id DESC);
	`

	if _, err := s.DB.ExecContext(dbctx, indexQuery); err != nil {
		return fmt.Errorf("create messages index: %w", err)
	}

	return nil
}

func (s *Storage) initChatSchema(ctx context.Context) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `CREATE TABLE IF NOT EXISTS chats (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

		chat_type VARCHAR(16) NOT NULL
			CHECK (chat_type IN ('direct', 'group')),

		title TEXT,

		created_by BIGINT NOT NULL CHECK (created_by > 0),

		direct_user_low_id BIGINT,
		direct_user_high_id BIGINT,

		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		last_message_at TIMESTAMPTZ,

		CONSTRAINT chats_direct_pair_check CHECK (
			(
				chat_type = 'direct'
				AND direct_user_low_id IS NOT NULL
				AND direct_user_high_id IS NOT NULL
				AND direct_user_low_id > 0
				AND direct_user_high_id > direct_user_low_id
				AND title IS NULL
			)
			OR
			(
				chat_type = 'group'
				AND direct_user_low_id IS NULL
				AND direct_user_high_id IS NULL
			)
		),

		CONSTRAINT chats_title_check CHECK (
			title IS NULL OR LENGTH(TRIM(title)) > 0
		)
	);`

	if _, err := s.DB.ExecContext(dbCtx, query); err != nil {
		return fmt.Errorf("create chats table: %w", err)
	}

	// NewDirectChat uses ON CONFLICT with this exact partial key.
	// Without the index, PostgreSQL rejects every direct-chat INSERT.
	const directPairIndexQuery = `
	CREATE UNIQUE INDEX IF NOT EXISTS idx_chats_direct_user_pair
	ON chats (direct_user_low_id, direct_user_high_id)
	WHERE chat_type = 'direct';
	`

	if _, err := s.DB.ExecContext(dbCtx, directPairIndexQuery); err != nil {
		return fmt.Errorf("create direct chat pair index: %w", err)
	}

	return nil
}

func (s *Storage) initChatMembersSchema(ctx context.Context) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `CREATE TABLE IF NOT EXISTS chat_members (
		chat_id BIGINT NOT NULL
			REFERENCES chats(id) ON DELETE CASCADE,

		user_id BIGINT NOT NULL CHECK (user_id > 0),

		role VARCHAR(16) NOT NULL DEFAULT 'member'
			CHECK (role IN ('owner', 'admin', 'member', 'read_only', 'banned')),

		joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		left_at TIMESTAMPTZ,

		PRIMARY KEY (chat_id, user_id),

		CONSTRAINT chat_members_left_at_check CHECK (
			left_at IS NULL OR left_at >= joined_at
		)
	);`

	if _, err := s.DB.ExecContext(dbCtx, query); err != nil {
		return err
	}

	if _, err := s.DB.ExecContext(dbCtx, `CREATE UNIQUE INDEX IF NOT EXISTS idx_chat_members_chat_user ON chat_members (chat_id, user_id);`); err != nil {
		return err
	}
	return nil
}

func (s *Storage) initContactSchema(ctx context.Context) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `CREATE TABLE IF NOT EXISTS contacts (
		owner_user_id BIGINT NOT NULL CHECK (owner_user_id > 0),
		contact_user_id BIGINT NOT NULL CHECK (contact_user_id > 0),

		display_name TEXT,

		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

		CONSTRAINT contacts_pkey
		 	PRIMARY KEY (owner_user_id, contact_user_id),

		CONSTRAINT contacts_not_self
			CHECK (owner_user_id <> contact_user_id),

		CONSTRAINT contacts_display_name_check
			CHECK (
				display_name IS NULL
				OR LENGTH(TRIM(display_name)) > 0
			)
	);

	CREATE INDEX IF NOT EXISTS idx_contacts_owner_created_at
	ON contacts (owner_user_id, created_at DESC, contact_user_id DESC);`

	_, err := s.DB.ExecContext(dbCtx, query)
	return err
}
