package storage

import (
	"context"
	"time"
)

func (s *Storage) initSchema(ctx context.Context) error {
	if err := s.initUsersSchema(ctx); err != nil {
		return err
	}

	return nil
}

func (s *Storage) initUsersSchema(ctx context.Context) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `CREATE TABLE IF NOT EXISTS users (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

		public_username TEXT NOT NULL UNIQUE,
		private_username TEXT UNIQUE,

		password_hash TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,

		role TEXT NOT NULL DEFAULT 'user',
		description TEXT NOT NULL DEFAULT '',

		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	_, err := s.DB.ExecContext(dbCtx, query)
	if err != nil {
		return err
	}

	return nil
}
