package authctx

import (
    "errors"
    "strconv"

    "github.com/HELP-Studio-D/mrc"
)

var (
    ErrRequestUnavailable = errors.New("auth: request unavailable")
    ErrInvalidUserID      = errors.New("auth: invalid user id")
)

type Authenticator struct {
    auth *mrc.AuthManager
}

func New(auth *mrc.AuthManager) *Authenticator {
    return &Authenticator{
        auth: auth,
    }
}

func (a *Authenticator) Authenticate(req *mrc.Request) (*mrc.Claims, int64, error) {
    if a == nil || a.auth == nil || req == nil {
        return nil, 0, ErrRequestUnavailable
    }

    authorization, exists := req.GetOption("authorization")
    if !exists {
        return nil, 0, mrc.ErrTokenMissing
    }

    token, err := mrc.ExtractBearerToken(authorization)
    if err != nil {
        return nil, 0, err
    }

    claims, err := a.auth.ParseToken(token)
    if err != nil {
        return nil, 0, err
    }

    userID, err := strconv.ParseInt(claims.Subject, 10, 64)
    if err != nil || userID <= 0 {
        return nil, 0, ErrInvalidUserID
    }

    return claims, userID, nil
}