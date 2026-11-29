package user

import (
	"context"
	"database/sql"
	"fmt"
	"mmk/service/general/internal/features/shared"
)

type postgres struct {
	db *sql.DB
}

func New(db *sql.DB) *postgres {
	return &postgres{db: db}
}

func (p *postgres) GetUserByID(ctx context.Context, id uint64, viewerRole Role) (*UserView, error) {
	var (
		user UserView
		err  error
	)

	switch viewerRole {
	case UserRole:
		const query = `
			SELECT id, public_username, description, created_at
			FROM users
			WHERE id = $1
		`

		err = p.db.QueryRowContext(ctx, query, id).Scan(
			&user.ID,
			&user.PublicUsername,
			&user.Description,
			&user.CreatedAt,
		)
	case ModeratorRole, AdminRole:
		const query = `
			SELECT id, public_username, private_username, role, description, email, created_at
			FROM users
			WHERE id = $1
		`

		err = p.db.QueryRowContext(ctx, query, id).Scan(
			&user.ID,
			&user.PublicUsername,
			&user.PrivateUsername,
			&user.Role,
			&user.Description,
			&user.Email,
			&user.CreatedAt,
		)
	default:
		return nil, shared.ErrBadRequest
	}

	if err != nil {
		return nil, err
	}

	return &user, nil 
}


func (p *postgres) GetUserByPublicUsername(ctx context.Context, username string) (*User, error) {
	const query = `
		SELECT id, public_username, private_username, password_hash, role, description, email, created_at
		FROM users 
		WHERE public_username = $1`
	var user User

	err := p.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.PublicUsername,
		&user.PrivateUsername,
		&user.PasswordHash,
		&user.Role,
		&user.Description,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (p *postgres) IsEmailNotExist(ctx context.Context, email string) (bool, error) {
    const query = `
        SELECT NOT EXISTS (
            SELECT 1 FROM users WHERE email = $1
        )
    `

    var notExists bool

    err := p.db.QueryRowContext(ctx, query, email).Scan(&notExists)
    if err != nil {
        return false, fmt.Errorf("check email existence: %w", err)
    }

    return notExists, nil
}

var (
	_ UserRepository = (*postgres)(nil)
)