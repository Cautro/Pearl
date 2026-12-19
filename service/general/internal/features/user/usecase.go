package user

import "context"

type UserUseCase struct {
	repo UserRepository
}

func NewUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{
		repo: repo,
	}
}

func (uc *UserUseCase) GetUserByID(ctx context.Context, id uint64, role Role) (*UserView, error) {
	return uc.repo.GetUserByID(ctx, id, role)
}

func (uc *UserUseCase) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return uc.repo.GetUserByPublicUsername(ctx, username)
}