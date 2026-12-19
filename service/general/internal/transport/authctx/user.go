package authctx

import (
	"mmk/service/general/internal/features/shared"
    "github.com/HELP-Studio-D/mrc"
    "mmk/service/general/internal/features/user"
)

func UserRole(c *mrc.Context) (user.Role, error) {
    claims := c.MustClaims()

    switch {
    case claims.HasRole(string(user.AdminRole)):
        return user.AdminRole, nil

    case claims.HasRole(string(user.ModeratorRole)):
        return user.ModeratorRole, nil

    case claims.HasRole(string(user.UserRole)):
        return user.UserRole, nil

    default:
        return "", shared.ErrInvalidRole
    }
}