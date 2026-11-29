package handler

import (
	"errors"
	auth "mmk/service/general/internal/features/auth"
	"mmk/service/general/internal/features/shared"
	"mmk/service/general/internal/features/user"

	"github.com/HELP-Studio-D/mrc"
)

func Register(uc *auth.AuthUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		var in user.RegisterDTO
		if err := c.BindJSON(&in); err != nil {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
			return 
		}

		token, err := uc.Register(c.Request.Context(), in)
		if err != nil {
			if errors.Is(shared.ErrBadRequest, err) {
				c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
				return 
			} else if errors.Is(shared.ErrUserIsExists, err) {
				c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
				return 
			} else if errors.Is(shared.ErrEmailIsExists, err) {
				c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
				return 
			}

			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{"error":"Internal Server Status"})
			return 
		}

		c.JSON(mrc.StatusOK, mrc.H{
			"status":       "ok",
			"access_token": token,
		})
	}
}

func Login(uc *auth.AuthUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		var in user.LoginDTO
		if err := c.BindJSON(&in); err != nil {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
			return 
		}

		token, err := uc.Login(c.Request.Context(), in)
		if err != nil {
			if errors.Is(shared.ErrBadRequest, err) {
				c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
				return 
			} else if errors.Is(shared.ErrUserNotFound, err) {
				c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
				return 
			}
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{"error":"Internal server error"})
			return 
		}

		c.JSON(mrc.StatusOK, mrc.H{"Access token":token, "status":"ok"})
	}
}