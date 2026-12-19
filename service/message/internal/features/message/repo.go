package message

import (
	"context"
)

type MessageRepository interface {
    GetMessagesByChatID(ctx context.Context, chatID int64, before *MessageCursor, limit int) ([]Message, bool, error)
    NewMessage(ctx context.Context, input CreateMessageDTO, userID, chatID int64) (Message, error)
    DeleteMessage(ctx context.Context, messageID, chatID int64) error
    EditMessage(ctx context.Context, chatID, messageID, userID, days int64, content string) (Message, error)
}

type ChatAccess interface {
    CheckReadAccess(ctx context.Context, chatID, userID int64) error
    CheckWriteAccess(ctx context.Context, chatID, userID int64) error
    IsActiveMember(ctx context.Context, chatID, userID int64) (bool, error)
}