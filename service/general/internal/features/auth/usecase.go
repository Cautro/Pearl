package auth

import (
	"context"
	"database/sql"
	"errors"
	"mmk/service/general/internal/features/shared"
	userDomain "mmk/service/general/internal/features/user"
	"net/mail"
	"strconv"
	"strings"
)

type AuthUseCase struct {
	repository AuthRepository
	users      userDomain.UserRepository
	passwords  PasswordHasher
	tokens     TokenIssuer
}

func NewAuthUseCase(repository AuthRepository, users userDomain.UserRepository, passwords PasswordHasher, tokens TokenIssuer) *AuthUseCase {
	return &AuthUseCase{
		repository: repository,
		users:      users,
		passwords:  passwords,
		tokens:     tokens,
	}
}

func (u *AuthUseCase) Register(ctx context.Context, input userDomain.RegisterDTO) (string, error) {
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	input.Username = strings.TrimSpace(input.Username)

	if !isValidRegisterInput(input) {
		return "", shared.ErrBadRequest
	}

	existUser, err := u.users.GetUserByPublicUsername(ctx, input.Username)

	switch {
	case err == nil && existUser != nil:
		return "", shared.ErrUserIsExists

	case errors.Is(err, sql.ErrNoRows):
		emailNotExists, err := u.users.IsEmailNotExist(ctx, input.Email)

		if err != nil {
			return "", shared.ErrServerInternalError
		}

		if !emailNotExists {
			return "", shared.ErrEmailIsExists
		}

		passwordHash, err := u.passwords.Hash(input.Password)
		if err != nil {
			return "", shared.ErrServerInternalError
		}

		user := userDomain.CreateUserInput{
			Username:     input.Username,
			Email:        input.Email,
			PasswordHash: passwordHash,
		}

		created, err := u.repository.Register(ctx, user)
		if err != nil {
			return "", shared.ErrServerInternalError
		}

		claims := AccessClaims{
			Subject:        strconv.FormatUint(created.ID, 10),
			Roles:          []string{string(created.Role)},
			Permissions:    permissionsForRole(created.Role),
			PublicUsername: input.Username,
		}

		token, err := u.tokens.IssueAccessToken(claims)
		if err != nil {
			return "", shared.ErrServerInternalError
		}

		return token, nil

	case err != nil:
		return "", shared.ErrServerInternalError
	}

	return "", shared.ErrServerInternalError
}

func (u *AuthUseCase) Login(ctx context.Context, input userDomain.LoginDTO) (string, error) {
	if input.Username == "" || input.Password == "" {
		return "", shared.ErrBadRequest
	}

	user, err := u.users.GetUserByPublicUsername(ctx, input.Username)
	if err != nil {
		if errors.Is(err, shared.ErrUserNotFound) {
			return "", shared.ErrUserNotFound
		} else if errors.Is(err, sql.ErrNoRows) {
			return "", shared.ErrUserNotFound
		}

		return "", shared.ErrServerInternalError
	}

	ok, err := u.passwords.Compare(input.Password, user.PasswordHash)
	if err != nil {
		return "", shared.ErrServerInternalError
	}

	if !ok {
		return "", shared.ErrInvalidCredentials
	}

	claims := AccessClaims{
		Subject:        strconv.FormatInt(int64(user.ID), 10),
		Roles:          []string{string(user.Role)},
		Permissions:    permissionsForRole(user.Role),
		PublicUsername: user.PublicUsername,
	}

	token, err := u.tokens.IssueAccessToken(claims)
	if err != nil {
		return "", shared.ErrServerInternalError
	}

	return token, nil
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	return addr.Address == email
}

func isValidRegisterInput(input userDomain.RegisterDTO) bool {
	if input.Username == "" || input.Password == "" || input.Email == "" {
		return false
	} else if !isValidEmail(input.Email) {
		return false
	} else if len(input.Password) < 8 || len(input.Password) > 72 {
		return false
	} else if len(input.Username) < 3 || len(input.Username) > 32 {
		return false
	} else if len([]byte(input.Password)) < 18 || len([]byte(input.Password)) > 72 {
		return false
	}

	hasInvalidChars := strings.IndexFunc(input.Username, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_')
	}) != -1

	if hasInvalidChars {
		return false
	}

	return true
}

func permissionsForRole(role userDomain.Role) []string {
	switch role {
	case userDomain.UserRole:
		return []string{
			string(userDomain.UserPermission),
		}

	case userDomain.ModeratorRole:
		return []string{
			string(userDomain.ModeratorPermission),
		}

	case userDomain.AdminRole:
		return []string{
			string(userDomain.AdminPermission),
		}

	default:
		return nil
	}
}
