package handler

import (
	"mmk/service/general/internal/features/user"
	"mmk/service/general/internal/transport/authctx"
	"strconv"

	"github.com/HELP-Studio-D/mrc"
)

func GetUserByID(uc *user.UserUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		viewerRole, err := authctx.UserRole(c)
		if err != nil {
			c.AbortWithStatusJSON(mrc.StatusForbidden, mrc.H{
				"error": "Forbidden",
			})
			return
		}

		idStr, exists := c.Request.GetOption("id")
		if !exists {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Missing user ID",
			})
			return
		}

		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{
				"error": "Invalid user ID",
			})
			return
		}

		userData, err := uc.GetUserByID(
			c.Request.Context(),
			id,
			viewerRole,
		)
		if err != nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Internal server error",
			})
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status": "ok",
			"user":   userData,
		})
	}
}

func GetMe(uc *user.UserUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		claims := c.MustClaims()

		username := claims.GetString("public_username")
		if username == "" {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		userData, err := uc.GetUserByUsername(
			c.Request.Context(),
			username,
		)

		if err != nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{"error": "Internal server error"})
			return
		}

		c.JSON(mrc.StatusOK, mrc.H{"status": "ok", "user": userData})
	}
}
