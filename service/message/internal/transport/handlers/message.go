package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	config "mmk/service/message/internal/config"
	"mmk/service/message/internal/features/chat"
	"mmk/service/message/internal/features/message"
	"mmk/service/message/internal/features/shared"
	"mmk/service/message/internal/transport/channel"

	"github.com/HELP-Studio-D/mrc"
)

func NewMessage(sessions *channel.SessionRegistry, pool *channel.WorkerPool) mrc.ChannelHandlerFunc {
	return func(c *mrc.ChannelContext) {
		if c == nil || c.Request == nil || sessions == nil || pool == nil {
			return
		}

		reqID := c.Request.ReqID
		session, exists := sessions.Get(c.ConnectionID)
		if !exists {
			sendMessageError(c, reqID, "unauthorized")
			return
		}
		sessions.Touch(c.ConnectionID, time.Now())

		var input channel.SendMessageCommand
		if err := json.Unmarshal(c.Request.Payload, &input); err != nil {
			sendMessageError(c, reqID, "invalid_payload")
			return
		}

		job := channel.SendMessageJob{
			UserID:       session.UserID,
			ConnectionID: c.ConnectionID,
			ReqID:        reqID,
			ChatID:       input.ChatID,
			Input: message.CreateMessageDTO{
				Content: input.Content,
				ReplyID: input.ReplyID,
			},
		}

		if err := pool.Submit(job); err != nil {
			switch {
			case errors.Is(err, channel.ErrWorkerQueueFull):
				sendMessageError(c, reqID, "server_busy")
			case errors.Is(err, channel.ErrWorkerPoolClosed):
				sendMessageError(c, reqID, "server_shutting_down")
			default:
				sendMessageError(c, reqID, "request_not_accepted")
			}
		}
	}
}

func EditMessage(mesUC *message.MessageUseCase, chatUC *chat.ChatUseCase, delivery *channel.Delivery, cfg config.Config) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		if c == nil || c.Request == nil ||
			mesUC == nil || chatUC == nil || delivery == nil {
			if c != nil {
				c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
					"error": "Internal server error",
				})
			}
			return
		}

		var input message.EditMessageDTO

		if err := c.ShouldBindJSON(&input); err != nil {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid request",
			})
			return
		}

		claims := c.MustClaims()

		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || userID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		ctx := c.Request.Context()

		updated, err := mesUC.EditMessage(
			ctx,
			input.ChatID,
			input.MessageID,
			userID,
			int64(cfg.EditableDaysDuration),
			input.Content,
		)
		if err != nil {
			writeEditMessageError(c, err)
			return
		}

		memberIDs, err := chatUC.ListActiveMemberIDs(ctx, input.ChatID)
		if err != nil {
			slog.Error(
				"list chat members after message edit",
				"chat_id", input.ChatID,
				"error", err,
			)
		} else {
			if err := delivery.ToUsers(
				memberIDs,
				"message.edited",
				updated,
			); err != nil {
				slog.Error(
					"deliver message.edited",
					"chat_id", input.ChatID,
					"message_id", updated.ID,
					"error", err,
				)
			}
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"message": updated,
		})
	}
}

func DeleteMessage(mesUC *message.MessageUseCase, chatUC *chat.ChatUseCase, delivery *channel.Delivery, cfg config.Config) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		if c == nil {
			return
		}

		if c.Request == nil ||
			mesUC == nil ||
			chatUC == nil ||
			delivery == nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Internal server error",
			})
			return
		}

		messageIDStr, exists := c.Request.GetOption("MessageID")
		if !exists || strings.TrimSpace(messageIDStr) == "" {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Message ID in options is empty",
			})
			return
		}

		messageID, err := strconv.ParseInt(strings.TrimSpace(messageIDStr), 10, 64)
		if err != nil || messageID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid message ID",
			})
			return
		}

		chatIDStr, exists := c.Request.GetOption("ChatID")
		if !exists || strings.TrimSpace(chatIDStr) == "" {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Chat ID in options is empty",
			})
			return
		}

		chatID, err := strconv.ParseInt(strings.TrimSpace(chatIDStr), 10, 64)
		if err != nil || chatID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid chat ID",
			})
			return
		}

		claims := c.MustClaims()

		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || userID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		ctx := c.Request.Context()

		if err := mesUC.DeleteMessage(
			ctx,
			messageID,
			chatID,
			userID,
		); err != nil {
			writeDeleteMessageError(c, err)
			return
		}

		memberIDs, err := chatUC.ListActiveMemberIDs(ctx, chatID)
		if err != nil {
			slog.Error(
				"list chat members after message delete",
				"chat_id", chatID,
				"message_id", messageID,
				"error", err,
			)
		} else {
			event := message.MessageDeletedEvent{
				ChatID:    chatID,
				MessageID: messageID,
				DeletedBy: userID,
			}

			if err := delivery.ToUsers(
				memberIDs,
				"message.deleted",
				event,
			); err != nil {
				slog.Error(
					"deliver message.deleted",
					"chat_id", chatID,
					"message_id", messageID,
					"error", err,
				)
			}
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":     "ok",
			"chat_id":    chatID,
			"message_id": messageID,
		})
	}
}

func GetMessagesByChatID(mesUC *message.MessageUseCase) mrc.HandlerFunc {
    return func(c *mrc.Context) {
        if c == nil {
            return
        }

        if c.Request == nil || mesUC == nil {
            c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
                "error": "Internal server error",
            })
            return
        }

        var input message.GetMessagesByChatIDRequest

        if err := c.ShouldBindJSON(&input); err != nil {
            c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
                "error": "Invalid request",
            })
            return
        }

        claims := c.MustClaims()

        userID, err := strconv.ParseInt(claims.Subject, 10, 64)
        if err != nil || userID <= 0 {
            c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
                "error": "Unauthorized",
            })
            return
        }

        ctx := c.Request.Context()

        messages, hasMore, err := mesUC.GetMessagesByChatID(
            ctx,
            input.ChatID,
            userID,
            input.Before,
            input.Limit,
        )
        if err != nil {
            writeGetMessagesError(c, err)
            return
        }

        var nextCursor *message.MessageCursor

        if hasMore && len(messages) > 0 {
            oldest := messages[0]

            nextCursor = &message.MessageCursor{
                ID:        oldest.ID,
                CreatedAt: oldest.CreatedAt,
            }
        }

        c.JSON(mrc.StatusOK, mrc.H{
            "status":       "ok",
            "messages":     messages,
            "has_more":     hasMore,
            "next_cursor": nextCursor,
        })
    }
}

func writeGetMessagesError(c *mrc.Context, err error) {
    switch {
    case errors.Is(err, shared.ErrInvalidChatID),
        errors.Is(err, shared.ErrInvalidUserID),
        errors.Is(err, shared.ErrInvalidCursor),
        errors.Is(err, shared.ErrInvalidLimit),
        errors.Is(err, shared.ErrBadRequest):

        c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
            "error": "Invalid request",
        })

    case errors.Is(err, shared.ErrChatReadAccessDenied):

        c.AbortWithStatusJSON(mrc.StatusForbidden, mrc.H{
            "error": "Forbidden",
        })

    default:
        slog.Error("get messages by chat ID", "error", err)

        c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
            "error": "Internal server error",
        })
    }
}

func writeDeleteMessageError(c *mrc.Context, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidChatID),
		errors.Is(err, shared.ErrInvalidMessageID),
		errors.Is(err, shared.ErrInvalidUserID),
		errors.Is(err, shared.ErrBadRequest):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	case errors.Is(err, shared.ErrChatWriteAccessDenied),
		errors.Is(err, shared.ErrChatMemberNotFound):

		c.AbortWithStatusJSON(mrc.StatusForbidden, mrc.H{
			"error": "Forbidden",
		})

	default:
		slog.Error("delete message", "error", err)

		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}

func writeEditMessageError(c *mrc.Context, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidChatID),
		errors.Is(err, shared.ErrInvalidMessageID),
		errors.Is(err, shared.ErrInvalidUserID),
		errors.Is(err, shared.ErrContentIsRequired),
		errors.Is(err, shared.ErrBadRequest):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	case errors.Is(err, shared.ErrChatWriteAccessDenied):

		c.AbortWithStatusJSON(mrc.StatusForbidden, mrc.H{
			"error": "Forbidden",
		})

	case errors.Is(err, shared.ErrMessageNotEditable):

		c.AbortWithStatusJSON(mrc.StatusForbidden, mrc.H{
			"error": "Message cannot be edited",
		})

	default:
		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}

func sendMessageError(c *mrc.ChannelContext, reqID uint32, code string) {
	payload, _ := json.Marshal(channel.MessageFailure{Code: code})
	c.SendMessage(mrc.ChannelMessage{
		ReqID:   reqID,
		Route:   "message.failed",
		Payload: payload,
	})
}
