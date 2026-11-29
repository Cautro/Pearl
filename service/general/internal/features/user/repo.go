package user

import "context"

type UserRepository interface {
	GetUserByID(ctx context.Context, id uint64, viewerRole Role) (*UserView, error)
	GetUserByPublicUsername(ctx context.Context, username string) (*User, error)
	IsEmailNotExist(ctx context.Context, email string) (bool, error)
}
