
package contact

import (
	"context"
	"strings"

	"mmk/service/message/internal/features/shared"
)

type ContactUseCase struct {
	repo ContactRepository
}

func NewUseCase(repo ContactRepository) *ContactUseCase {
	return &ContactUseCase{
		repo: repo,
	}
}

func (uc *ContactUseCase) AddContact(ctx context.Context, ownerUserID int64, input CreateContactDTO) error {
	if ownerUserID <= 0 || input.UserID <= 0 {
		return shared.ErrInvalidUserID
	}

	if ownerUserID == input.UserID {
		return shared.ErrCannotAddSelf
	}

	if input.DisplayName != nil {
		name := strings.TrimSpace(*input.DisplayName)
		if name == "" {
			return shared.ErrInvalidContactName
		}

		input.DisplayName = &name
	}

	return uc.repo.AddContact(ctx, ownerUserID, input)
}

func (uc *ContactUseCase) GetContactsByUserID(ctx context.Context, ownerUserID int64) ([]ContactDTO, error) {
	if ownerUserID <= 0 {
		return nil, shared.ErrInvalidUserID
	}

	contacts, err := uc.repo.GetContactsByUserID(ctx, ownerUserID)
	if err != nil {
		return nil, err
	}

	result := make([]ContactDTO, 0, len(contacts))

	for _, contact := range contacts {
		result = append(result, ContactDTO{
			UserID:      contact.ContactUserID,
			DisplayName: contact.DisplayName,
			CreatedAt:   contact.CreatedAt,
		})
	}

	return result, nil
}

func (uc *ContactUseCase) GetContact(ctx context.Context, ownerUserID, contactUserID int64) (*ContactDTO, error) {
	if ownerUserID <= 0 || contactUserID <= 0 {
		return nil, shared.ErrInvalidUserID
	}

	if ownerUserID == contactUserID {
		return nil, shared.ErrCannotAddSelf
	}

	contact, err := uc.repo.GetContact(ctx, ownerUserID, contactUserID)
	if err != nil {
		return nil, err
	}

	return &ContactDTO{
		UserID:      contact.ContactUserID,
		DisplayName: contact.DisplayName,
		CreatedAt:   contact.CreatedAt,
	}, nil
}

func (uc *ContactUseCase) UpdateContactName(ctx context.Context, ownerUserID int64, input UpdateContactDTO) error {
	if ownerUserID <= 0 || input.UserID <= 0 {
		return shared.ErrInvalidUserID
	}

	if ownerUserID == input.UserID {
		return shared.ErrCannotAddSelf
	}

	if input.DisplayName != nil {
		name := strings.TrimSpace(*input.DisplayName)
		if name == "" {
			return shared.ErrInvalidContactName
		}

		input.DisplayName = &name
	}

	return uc.repo.UpdateContactName(ctx, ownerUserID, input)
}

func (uc *ContactUseCase) DeleteContact(ctx context.Context, ownerUserID, contactUserID int64) error {
	if ownerUserID <= 0 || contactUserID <= 0 {
		return shared.ErrInvalidUserID
	}

	if ownerUserID == contactUserID {
		return shared.ErrCannotAddSelf
	}

	return uc.repo.DeleteContact(ctx, ownerUserID, contactUserID)
}
