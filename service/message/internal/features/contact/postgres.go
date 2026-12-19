
package contact

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"mmk/service/message/internal/features/shared"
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

func (r *postgresRepository) AddContact(ctx context.Context, ownerUserID int64, input CreateContactDTO) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		INSERT INTO contacts (
			owner_user_id,
			contact_user_id,
			display_name
		)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.ExecContext(
		dbCtx,
		query,
		ownerUserID,
		input.UserID,
		input.DisplayName,
	)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505": // unique_violation
				return shared.ErrContactAlreadyExists
			}
		}

		return fmt.Errorf("add contact: %w", err)
	}

	return nil
}

func (r *postgresRepository) GetContactsByUserID(ctx context.Context, ownerUserID int64) ([]Contact, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		SELECT
			owner_user_id,
			contact_user_id,
			display_name,
			created_at,
			updated_at
		FROM contacts
		WHERE owner_user_id = $1
		ORDER BY created_at DESC, contact_user_id DESC
	`

	rows, err := r.db.QueryContext(dbCtx, query, ownerUserID)
	if err != nil {
		return nil, fmt.Errorf("get contacts: %w", err)
	}
	defer rows.Close()

	contacts := make([]Contact, 0)

	for rows.Next() {
		var (
			contact Contact
			name    sql.NullString
		)

		if err := rows.Scan(
			&contact.OwnerUserID,
			&contact.ContactUserID,
			&name,
			&contact.CreatedAt,
			&contact.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan contact: %w", err)
		}

		if name.Valid {
			contact.DisplayName = &name.String
		}

		contacts = append(contacts, contact)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contacts: %w", err)
	}

	return contacts, nil
}

func (r *postgresRepository) GetContact(ctx context.Context, ownerUserID, contactUserID int64) (*Contact, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		SELECT
			owner_user_id,
			contact_user_id,
			display_name,
			created_at,
			updated_at
		FROM contacts
		WHERE owner_user_id = $1
		  AND contact_user_id = $2
	`

	var (
		contact Contact
		name    sql.NullString
	)

	err := r.db.QueryRowContext(
		dbCtx,
		query,
		ownerUserID,
		contactUserID,
	).Scan(
		&contact.OwnerUserID,
		&contact.ContactUserID,
		&name,
		&contact.CreatedAt,
		&contact.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, shared.ErrContactNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get contact: %w", err)
	}

	if name.Valid {
		contact.DisplayName = &name.String
	}

	return &contact, nil
}

func (r *postgresRepository) UpdateContactName(ctx context.Context, ownerUserID int64, input UpdateContactDTO) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		UPDATE contacts
		SET
			display_name = $3,
			updated_at = NOW()
		WHERE owner_user_id = $1
		  AND contact_user_id = $2
	`

	result, err := r.db.ExecContext(
		dbCtx,
		query,
		ownerUserID,
		input.UserID,
		input.DisplayName,
	)
	if err != nil {
		return fmt.Errorf("update contact name: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}

	if affected == 0 {
		return shared.ErrContactNotFound
	}

	return nil
}

func (r *postgresRepository) DeleteContact(ctx context.Context, ownerUserID, contactUserID int64) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		DELETE FROM contacts
		WHERE owner_user_id = $1
		  AND contact_user_id = $2
	`

	result, err := r.db.ExecContext(
		dbCtx,
		query,
		ownerUserID,
		contactUserID,
	)
	if err != nil {
		return fmt.Errorf("delete contact: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}

	if affected == 0 {
		return shared.ErrContactNotFound
	}

	return nil
}
