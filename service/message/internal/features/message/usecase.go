package message

import (
	"context"
	"mmk/service/message/internal/features/shared"
	"strings"
	"time"
)

type MessageUseCase struct {
	repo       MessageRepository
	chatAccess ChatAccess
}

func NewUseCase(repo MessageRepository, chatAccess ChatAccess) *MessageUseCase {
	return &MessageUseCase{
		repo:       repo,
		chatAccess: chatAccess,
	}
}

func (uc *MessageUseCase) GetMessagesByChatID(ctx context.Context, chatID, userID int64, before *MessageCursor, limit int) ([]MessageDTO, bool, error) {
    if chatID <= 0 {
        return nil, false, shared.ErrInvalidChatID
    }

    if userID <= 0 {
        return nil, false, shared.ErrInvalidUserID
    }

    if before != nil && (before.ID <= 0 || before.CreatedAt.IsZero()) {
        return nil, false, shared.ErrInvalidCursor
    }

    if limit < 0 {
        return nil, false, shared.ErrInvalidLimit
    }

    if limit == 0 {
        limit = defaultMessageLimit
    } else if limit > maxMessageLimit {
        limit = maxMessageLimit
    }

    if err := uc.chatAccess.CheckReadAccess(ctx, chatID, userID); err != nil {
        return nil, false, err
    }

    messages, hasMore, err := uc.repo.GetMessagesByChatID(
        ctx,
        chatID,
        before,
        limit,
    )
    if err != nil {
        return nil, false, err
    }

    result := make([]MessageDTO, 0, len(messages))

    for _, msg := range messages {
        result = append(result, MessageDTO{
            ID:        msg.ID,
            ChatID:    msg.ChatID,
            CreatorID: msg.CreatorID,
            Content:   msg.Content,
            Pinned:    msg.Pinned,
            ReplyID:   msg.ReplyID,
            CreatedAt: msg.CreatedAt,
            EditedAt:  msg.EditedAt,
        })
    }

    return result, hasMore, nil
}

func (uc *MessageUseCase) DeleteMessage(ctx context.Context, messageID, chatID, userID int64) error {
    if messageID <= 0 {
        return shared.ErrInvalidMessageID
    }

    if chatID <= 0 {
        return shared.ErrInvalidChatID
    }

    if userID <= 0 {
        return shared.ErrInvalidUserID
    }

    if err := uc.chatAccess.CheckWriteAccess(ctx, chatID, userID); err != nil {
        return err
    }

    return uc.repo.DeleteMessage(ctx, messageID, chatID)
}

func (uc *MessageUseCase) EditMessage(ctx context.Context, chatID, messageID, userID, messageEditWindowDays int64, content string) (MessageDTO, error) {
    if chatID <= 0 {
        return MessageDTO{}, shared.ErrInvalidChatID
    }

    if messageID <= 0 {
        return MessageDTO{}, shared.ErrInvalidMessageID
    }

    if userID <= 0 {
        return MessageDTO{}, shared.ErrInvalidUserID
    }

    if strings.TrimSpace(content) == "" {
        return MessageDTO{}, shared.ErrContentIsRequired
    }

    if err := uc.chatAccess.CheckWriteAccess(ctx, chatID, userID); err != nil {
        return MessageDTO{}, err
    }

    updated, err := uc.repo.EditMessage(
        ctx,
        chatID,
        messageID,
        userID,
        messageEditWindowDays,
        content,
    )
    if err != nil {
        return MessageDTO{}, err
    }

    return MessageDTO{
        ID:        updated.ID,
        ChatID:    updated.ChatID,
        CreatorID: updated.CreatorID,
        Content:   updated.Content,
        Pinned:    updated.Pinned,
        ReplyID:   updated.ReplyID,
        CreatedAt: updated.CreatedAt,
        EditedAt:  updated.EditedAt,
    }, nil
}

func (uc *MessageUseCase) NewMessage(ctx context.Context, input CreateMessageDTO, userID, chatID int64) (MessageDTO, error) {
	ucCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := validateCreateNewMessage(input, userID, chatID); err != nil {
		return MessageDTO{}, err
	}

	if err := uc.chatAccess.CheckWriteAccess(ucCtx, chatID, userID); err != nil {
		return MessageDTO{}, err
	}

	msg, err := uc.repo.NewMessage(ucCtx, input, userID, chatID)
	if err != nil {
		return MessageDTO{}, err
	}

	return MessageDTO{
		ID:        msg.ID,
		ChatID:    msg.ChatID,
		CreatorID: msg.CreatorID,
		Content:   msg.Content,
		Pinned:    msg.Pinned,
		ReplyID:   msg.ReplyID,
		CreatedAt: msg.CreatedAt,
		EditedAt:  msg.EditedAt,
	}, nil
}

func (uc *MessageUseCase) IsActiveMember(ctx context.Context, chatID, userID int64) (bool, error) {
	return uc.chatAccess.IsActiveMember(ctx, chatID, userID)
}

func validateCreateNewMessage(input CreateMessageDTO, userID, chatID int64) error {
	if input.Content == "" {
		return shared.ErrContentIsRequired
	} else if input.ReplyID != nil && *input.ReplyID <= 0 {
		return shared.ErrInvalidReplyID
	} else if userID <= 0 {
		return shared.ErrInvalidUserID
	} else if chatID <= 0 {
		return shared.ErrInvalidChatID
	}

	return nil
}
