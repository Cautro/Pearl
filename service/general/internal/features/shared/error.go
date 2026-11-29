package shared

import "errors"

var (
	ErrBadRequest error = errors.New("Bad request")
	ErrUserNotFound error = errors.New("User not found")
	ErrInvalidRole error = errors.New("invalid user role")
	ErrEmailNotExists error = errors.New("Email not exists")
	ErrUserIsExists error = errors.New("User is already exists")
	ErrEmailIsExists error = errors.New("Email is already exists")
	ErrInvalidCredentials error = errors.New("Invalid credentials")
	ErrServerInternalError error = errors.New("Internal server error")
)