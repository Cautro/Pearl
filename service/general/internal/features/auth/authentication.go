package auth

import (
    "github.com/HELP-Studio-D/mrc"
)

type Security struct {
    manager *mrc.AuthManager
}

func New(manager *mrc.AuthManager) (*Security, error) {
    if manager == nil {
        return nil, mrc.ErrAuthNotConfigured
    }

    return &Security{
        manager: manager,
    }, nil
}

func (s *Security) Hash(password string) (string, error) {
    return s.manager.HashPass(password)
}

func (s *Security) Compare(password, hash string) (bool, error) {
    return s.manager.CheckPass(password, hash)
}

func (s *Security) IssueAccessToken(input AccessClaims) (string, error) {
    claims := mrc.NewClaims(input.Subject)

    for _, role := range input.Roles {
        claims.AddRole(role)
    }

    for _, permission := range input.Permissions {
        claims.AddPermission(permission)
    }

    if input.PublicUsername != "" {
        claims.Set("public_username", input.PublicUsername)
    }

    return s.manager.GenerateToken(claims)
}

var (
    _ PasswordHasher = (*Security)(nil)
    _ TokenIssuer    = (*Security)(nil)
)
