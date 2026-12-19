package contact

import "time"

type Contact struct {
	OwnerUserID   int64
	ContactUserID int64

	DisplayName *string

	CreatedAt time.Time
	UpdatedAt time.Time
}

// DTOs

// userID - the user who is being changed

type CreateContactDTO struct {
	UserID      int64   `json:"user_id"`
	DisplayName *string `json:"display_name,omitempty"`
}

type UpdateContactDTO struct {
	UserID      int64   `json:"user_id"`
	DisplayName *string `json:"display_name,omitempty"`
}

type ContactDTO struct {
	UserID      int64   `json:"user_id"`
	DisplayName *string `json:"display_name,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}
