package auth

import (
	"context"
	"database/sql"
	userDomain "mmk/service/general/internal/features/user"
	"time"
)

type postgresRepo struct {
	db *sql.DB
}

func NewPostgres(db *sql.DB) AuthRepository {
	return &postgresRepo{
		db: db,
	}
}

func (r *postgresRepo) Register(ctx context.Context, input userDomain.CreateUserInput) (userDomain.RegisteredUser, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		INSERT INTO users (
			public_username,
			private_username,
			password_hash,
			email
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, role
	`

	var created userDomain.RegisteredUser
	var role string

	err := r.db.QueryRowContext(
		dbCtx,
		query,
		input.Username,
		input.Username,
		input.PasswordHash,
		input.Email,
	).Scan(&created.ID, &role)

	if err != nil {
		return userDomain.RegisteredUser{}, err
	}

	created.Role = userDomain.Role(role)

	return created, nil
}

var (
	_ AuthRepository = (*postgresRepo)(nil)
)