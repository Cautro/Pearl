package storage

import (
	"database/sql"
	config "mmk/service/general/internal/config"
)

type Storage struct {
	DB *sql.DB
}

func New(cfg config.Config) (*Storage, error) {
	db, err := openPostgres(cfg)
	if err != nil {
		return nil, err
	}

	st := &Storage{
		DB: db,
	}

	if err := st.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return st, nil
}

func (s *Storage) Close() error {
	return s.DB.Close()
}
