package message

import "time"

type Message struct {
	ID        int64
	ChatID    int64
	CreatorID int64

	Content string
	Pinned  bool
	ReplyID *int64

	CreatedAt time.Time
	EditedAt  *time.Time
}

const (
	defaultMessageLimit = 50
	maxMessageLimit     = 100
)

// DTOs

type MessageCursor struct {
	ID        int64
	CreatedAt time.Time
}

type CreateMessageDTO struct {
	Content string `json:"content"`
	ReplyID *int64 `json:"reply_id,omitempty"`
}

type EditMessageDTO struct {
    ChatID    int64  `json:"chat_id"`
    MessageID int64  `json:"message_id"`
    Content   string `json:"content"`
}

type MessageDTO struct {
	ID        int64 `json:"id"`
	ChatID    int64 `json:"chat_id"`
	CreatorID int64 `json:"creator_id"`

	Content string `json:"content"`
	Pinned  bool   `json:"pinned"`
	ReplyID *int64 `json:"reply_id,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	EditedAt  *time.Time `json:"edited_at,omitempty"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type MessageDeletedEvent struct {
    ChatID    int64 `json:"chat_id"`
    MessageID int64 `json:"message_id"`
    DeletedBy int64 `json:"deleted_by"`
}

type GetMessagesByChatIDRequest struct {
    ChatID int64                   `json:"chat_id"`
    Before *MessageCursor `json:"before,omitempty"`
    Limit  int                     `json:"limit,omitempty"`
}