package storage

func (s *Storage) initSchema() error {
	if err := s.initUsersSchema(); err != nil {
		return err
	}	

	return nil
}

func (s *Storage) initUsersSchema() error {
	query := `CREATE TABLE users (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

		public_username TEXT NOT NULL UNIQUE,
		private_username TEXT UNIQUE,

		password_hash TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,

		role TEXT NOT NULL DEFAULT 'user',
		description TEXT,

		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	_, err := s.DB.Exec(query)
	if err != nil {
		return err
	}
	return nil
}