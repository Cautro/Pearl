package contact

import "context"

type ContactRepository interface {
	AddContact(ctx context.Context, ownerUserID int64, input CreateContactDTO) error
	GetContactsByUserID(ctx context.Context, ownerUserID int64) ([]Contact, error)
	GetContact(ctx context.Context, ownerUserID, contactUserID int64) (*Contact, error)
	UpdateContactName(ctx context.Context, ownerUserID int64, input UpdateContactDTO) error
	DeleteContact(ctx context.Context, ownerUserID, contactUserID int64) error
}