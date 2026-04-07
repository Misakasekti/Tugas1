package usecase

import (
	"context"
	"errors"

	"backend/internal/domain"
)

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{
		userRepo: repo,
	}
}

func (u *userUsecase) CreateUser(ctx context.Context, user *domain.User) error {
	if user.Name == "" || user.Email == "" {
		return errors.New("name and email are required")
	}
	return u.userRepo.Create(ctx, user)
}

func (u *userUsecase) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return u.userRepo.GetByID(ctx, id)
}

func (u *userUsecase) ListUsers(ctx context.Context) ([]*domain.User, error) {
	return u.userRepo.List(ctx)
}

func (u *userUsecase) UpdateUser(ctx context.Context, user *domain.User) error {
	if user.ID <= 0 {
		return errors.New("invalid id")
	}
	if user.Name == "" || user.Email == "" {
		return errors.New("name and email are required")
	}
	return u.userRepo.Update(ctx, user)
}

func (u *userUsecase) DeleteUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("invalid id")
	}
	return u.userRepo.Delete(ctx, id)
}
