package auth

import (
	"context"
	userDomain "mmk/service/general/internal/features/user"
)

type AuthRepository interface {
	Register(ctx context.Context, input userDomain.CreateUserInput) (userDomain.RegisteredUser, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(password, hash string) (bool, error)
}

type TokenIssuer interface {
	IssueAccessToken(input AccessClaims) (string, error)
}

type AccessClaims struct {
	Subject        string
	Roles          []string
	Permissions    []string
	PublicUsername string
}
