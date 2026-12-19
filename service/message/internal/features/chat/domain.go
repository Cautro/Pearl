package chat

import "time"

type ChatType string

const (
	ChatTypeDirect ChatType = "direct"
	ChatTypeGroup  ChatType = "group"
)

type ChatRole string

const (
	ChatRoleOwner  ChatRole = "owner"
	ChatRoleAdmin  ChatRole = "admin"
	ChatRoleMember ChatRole = "member"
)

type Chat struct {
	ID        int64
	Type      ChatType
	Title     *string
	CreatedBy int64

	CreatedAt time.Time
	UpdatedAt time.Time

	LastMessageAt *time.Time
}

type ChatMember struct {
	ChatID int64
	UserID int64
	Role   ChatRole

	JoinedAt time.Time
	LeftAt   *time.Time
}

// DTOs

type CreateDirectChatDTO struct {
	UserID int64 `json:"user_id"`
}

type CreateGroupChatDTO struct {
	Title     string  `json:"title"`
	MemberIDs []int64 `json:"member_ids"`
}

type ChatDTO struct {
    ID        int64    `json:"id"`
    Type      ChatType `json:"type"`
    Title     *string  `json:"title,omitempty"`
    CreatedBy int64    `json:"created_by"`

    CreatedAt     time.Time  `json:"created_at"`
    LastMessageAt *time.Time `json:"last_message_at,omitempty"`
}