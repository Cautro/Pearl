package handler

import (
	"mmk/service/general/internal/features/user"
	"strconv"

	"github.com/HELP-Studio-D/mrc"
)

func GetUserByID(uc *user.UserUseCase) mrc.HandlerFunc {
	return func(c *mrc.Context) {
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
		
		rawRole, ok := c.Get("role")
		if !ok {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		roleStr, ok := rawRole.(string)
		if !ok {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Invalid role type",
			})
			return
		}

		viewerRole := user.Role(roleStr)

		userData, err := uc.GetUserByID(
			c.Request.Context(),
			uint64(id),
			viewerRole,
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
		rawUsername, ok := c.Get("username")
		if !ok {
			c.AbortWithStatusJSON(mrc.StatusUnauthorized, mrc.H{
				"error": "Unauthorized",
			})
			return
		}

		username, ok := rawUsername.(string)
		if !ok {
			c.AbortWithStatusJSON(mrc.StatusInternalError, mrc.H{
				"error": "Invalid role type",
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