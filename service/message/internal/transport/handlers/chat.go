package handlers

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"mmk/service/message/internal/features/chat"
	"mmk/service/message/internal/features/shared"

	"github.com/HELP-Studio-D/mrc"
)

func NewDirectChat(uc *chat.ChatUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		if c == nil {
			return
		}

		if c.Request == nil || uc == nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Internal server error",
			})
			return
		}

		var input chat.CreateDirectChatDTO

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

		chatID, err := uc.NewDirectChat(
			c.Request.Context(),
			userID,
			input,
		)
		if err != nil {
			writeNewDirectChatError(c, err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"chat_id": chatID,
			"type":    chat.ChatTypeDirect,
		})
	}
}

func NewGroupChat(uc *chat.ChatUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		if c == nil {
			return
		}

		if c.Request == nil || uc == nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Internal server error",
			})
			return
		}

		var input chat.CreateGroupChatDTO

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

		chatID, err := uc.NewGroupChat(
			c.Request.Context(),
			userID,
			input,
		)
		if err != nil {
			writeNewGroupChatError(c, err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"chat_id": chatID,
			"type":    chat.ChatTypeGroup,
		})
	}
}

func GetChatsByUserID(uc *chat.ChatUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		if c == nil {
			return
		}

		if c.Request == nil || uc == nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Internal server error",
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

		chats, err := uc.GetChatsByUserID(
			c.Request.Context(),
			userID,
		)
		if err != nil {
			writeGetChatsError(c, err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status": "ok",
			"chats":  chats,
		})
	}
}

func DeleteChat(uc *chat.ChatUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		if c == nil {
			return
		}

		if c.Request == nil || uc == nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Internal server error",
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

		if err := uc.DeleteChat(
			c.Request.Context(),
			chatID,
			userID,
		); err != nil {
			writeDeleteChatError(c, err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"chat_id": chatID,
		})
	}
}

func writeNewDirectChatError(c *mrc.Context, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidUserID),
		errors.Is(err, chat.ErrCannotCreateChatWithSelf):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	default:
		slog.Error("create direct chat", "error", err)

		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}

func writeNewGroupChatError(c *mrc.Context, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidUserID),
		errors.Is(err, chat.ErrGroupTitleIsRequired),
		errors.Is(err, chat.ErrGroupMembersRequired):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	default:
		slog.Error("create group chat", "error", err)

		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}

func writeGetChatsError(c *mrc.Context, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidUserID):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	default:
		slog.Error("get chats by user ID", "error", err)

		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}

func writeDeleteChatError(c *mrc.Context, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidChatID),
		errors.Is(err, shared.ErrInvalidUserID):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	case errors.Is(err, shared.ErrChatNotFound),
		errors.Is(err, shared.ErrChatMemberNotFound):

		c.AbortWithStatusJSON(mrc.StatusNotFound, mrc.H{
			"error": "Chat not found",
		})

	default:
		slog.Error("delete chat", "error", err)

		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}
