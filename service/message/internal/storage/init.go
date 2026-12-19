package storage

import (
	"context"
	"database/sql"
	config "mmk/service/message/internal/config"
)

type Storage struct {
	DB *sql.DB
}

func New(ctx context.Context, cfg config.Config) (*Storage, error) {
	db, err := openPostgres(cfg)
	if err != nil {
		return nil, err
	}

	st := &Storage{
		DB: db,
	}

	if err := st.initSchema(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return st, nil
}

func (s *Storage) Close() error {
	return s.DB.Close()
}