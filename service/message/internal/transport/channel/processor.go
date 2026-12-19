package channel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mmk/service/message/internal/features/chat"
	"mmk/service/message/internal/features/message"
	"mmk/service/message/internal/features/shared"
)

type MessageProcessor struct {
	messages *message.MessageUseCase
	chats    *chat.ChatUseCase
	delivery *Delivery
}

func NewMessageProcessor(
	messages *message.MessageUseCase,
	chats *chat.ChatUseCase,
	delivery *Delivery,
) (*MessageProcessor, error) {
	if messages == nil {
		return nil, errors.New("message use case is required")
	}
	if chats == nil {
		return nil, errors.New("chat use case is required")
	}
	if delivery == nil {
		return nil, errors.New("channel delivery is required")
	}

	return &MessageProcessor{
		messages: messages,
		chats:    chats,
		delivery: delivery,
	}, nil
}

// ProcessSendMessage is called by a worker, not by the MRC callback.
func (p *MessageProcessor) ProcessSendMessage(
	ctx context.Context,
	job SendMessageJob,
) error {
	created, err := p.messages.NewMessage(ctx, job.Input, job.UserID, job.ChatID)
	if err != nil {
		deliveryErr := p.delivery.ToConnection(
			job.ConnectionID,
			job.ReqID,
			"message.failed",
			MessageFailure{Code: publicMessageErrorCode(err)},
		)
		return errors.Join(fmt.Errorf("create message: %w", err), deliveryErr)
	}

	// Acknowledge persistence to the originating device. This is separate from
	// message.created, which is a fan-out event and therefore has ReqID == 0.
	ackErr := p.delivery.ToConnection(
		job.ConnectionID,
		job.ReqID,
		"message.accepted",
		MessageAccepted{
			MessageID: created.ID,
			ChatID:    created.ChatID,
			CreatedAt: created.CreatedAt,
		},
	)

	memberIDs, err := p.chats.ListActiveMemberIDs(ctx, created.ChatID)
	if err != nil {
		return errors.Join(
			fmt.Errorf("list active members for chat %d: %w", created.ChatID, err),
			ackErr,
		)
	}

	fanoutErr := p.delivery.ToUsers(memberIDs, "message.created", created)
	return errors.Join(ackErr, fanoutErr)
}

type MessageAccepted struct {
	MessageID int64     `json:"message_id"`
	ChatID    int64     `json:"chat_id"`
	CreatedAt time.Time `json:"created_at"`
}

type MessageFailure struct {
	Code string `json:"code"`
}

func publicMessageErrorCode(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timed_out"
	case errors.Is(err, shared.ErrChatWriteAccessDenied),
		errors.Is(err, shared.ErrChatMemberNotFound):
		return "forbidden"
	case errors.Is(err, shared.ErrContentIsRequired),
		errors.Is(err, shared.ErrInvalidReplyID),
		errors.Is(err, shared.ErrInvalidChatID),
		errors.Is(err, shared.ErrInvalidUserID):
		return "invalid_request"
	default:
		return "internal_error"
	}
}
