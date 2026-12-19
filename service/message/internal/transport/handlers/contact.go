
package handlers

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"mmk/service/message/internal/features/contact"
	"mmk/service/message/internal/features/shared"

	"github.com/HELP-Studio-D/mrc"
)

func AddContact(uc *contact.ContactUseCase) mrc.HandlerFunc {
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

		var input contact.CreateContactDTO

		if err := c.ShouldBindJSON(&input); err != nil {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid request",
			})
			return
		}

		claims := c.MustClaims()

		ownerUserID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || ownerUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		if err := uc.AddContact(
			c.Request.Context(),
			ownerUserID,
			input,
		); err != nil {
			writeContactError(c, "add contact", err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":   "ok",
			"user_id":  input.UserID,
		})
	}
}

func GetContactsByUserID(uc *contact.ContactUseCase) mrc.HandlerFunc {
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

		ownerUserID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || ownerUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		contacts, err := uc.GetContactsByUserID(
			c.Request.Context(),
			ownerUserID,
		)
		if err != nil {
			writeContactError(c, "get contacts", err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":   "ok",
			"contacts": contacts,
		})
	}
}

func GetContact(uc *contact.ContactUseCase) mrc.HandlerFunc {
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

		userIDStr, exists := c.Request.GetOption("UserID")
		if !exists || strings.TrimSpace(userIDStr) == "" {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "User ID in options is empty",
			})
			return
		}

		targetUserID, err := strconv.ParseInt(
			strings.TrimSpace(userIDStr),
			10,
			64,
		)
		if err != nil || targetUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid user ID",
			})
			return
		}

		claims := c.MustClaims()

		ownerUserID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || ownerUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		result, err := uc.GetContact(
			c.Request.Context(),
			ownerUserID,
			targetUserID,
		)
		if err != nil {
			writeContactError(c, "get contact", err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"contact": result,
		})
	}
}

func UpdateContactName(uc *contact.ContactUseCase) mrc.HandlerFunc {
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

		var input contact.UpdateContactDTO

		if err := c.ShouldBindJSON(&input); err != nil {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid request",
			})
			return
		}

		claims := c.MustClaims()

		ownerUserID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || ownerUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		if err := uc.UpdateContactName(
			c.Request.Context(),
			ownerUserID,
			input,
		); err != nil {
			writeContactError(c, "update contact name", err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"user_id": input.UserID,
		})
	}
}

func DeleteContact(uc *contact.ContactUseCase) mrc.HandlerFunc {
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

		userIDStr, exists := c.Request.GetOption("UserID")
		if !exists || strings.TrimSpace(userIDStr) == "" {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "User ID in options is empty",
			})
			return
		}

		targetUserID, err := strconv.ParseInt(
			strings.TrimSpace(userIDStr),
			10,
			64,
		)
		if err != nil || targetUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid user ID",
			})
			return
		}

		claims := c.MustClaims()

		ownerUserID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || ownerUserID <= 0 {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		if err := uc.DeleteContact(
			c.Request.Context(),
			ownerUserID,
			targetUserID,
		); err != nil {
			writeContactError(c, "delete contact", err)
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":  "ok",
			"user_id": targetUserID,
		})
	}
}

func writeContactError(c *mrc.Context, operation string, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidUserID),
		errors.Is(err, shared.ErrCannotAddSelf),
		errors.Is(err, shared.ErrInvalidContactName),
		errors.Is(err, shared.ErrBadRequest):

		c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
			"error": "Invalid request",
		})

	case errors.Is(err, shared.ErrContactAlreadyExists):

		c.AbortWithStatusJSON(mrc.StatusConflict, mrc.H{
			"error": "Contact already exists",
		})

	case errors.Is(err, shared.ErrContactNotFound):

		c.AbortWithStatusJSON(mrc.StatusNotFound, mrc.H{
			"error": "Contact not found",
		})

	default:
		slog.Error(operation, "error", err)

		c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
			"error": "Internal server error",
		})
	}
}
