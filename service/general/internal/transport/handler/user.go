package handler

import (
	"mmk/service/general/internal/features/user"
	"strconv"

	"github.com/HELP-Studio-D/mrc"
)

func GetUserByID(uc *user.UserUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		claims := c.MustClaims()
		idStr, exists := c.Request.GetOption("id")
		if !exists {
			c.AbortWithStatusJSON(mrc.StatusBadRequest, mrc.H{"error":"Bad Request"})
			return 
		}
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{"error":"Internal server error"})
			return 
		}
		
		role := claims.GetString("role")
		if role == "" {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		userData, err := uc.GetUserByID(
			c.Request.Context(),
			uint64(id),
			user.Role(role),
		)

		if err != nil {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{"error":"Internal server error"})
			return 
		}

		c.JSON(mrc.StatusOK, mrc.H{"status":"ok", "user":userData})
	}
}

func GetMe(uc *user.UserUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
		claims := c.MustClaims()

		username := claims.GetString("username")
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
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{"error":"Internal server error"})
			return 
		}

		c.JSON(mrc.StatusOK, mrc.H{"status":"ok", "user":userData})
	}
}