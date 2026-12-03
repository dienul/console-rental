package service

import (
	"context"

	"game-console-rental/internal/domain"
)

type UserService struct {
	userRepo domain.UserRepository
}

func NewUserService(
	userRepo domain.UserRepository,
) *UserService {

	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) GetProfile(
	ctx context.Context,
	userID int64,
) (*domain.User, error) {

	if userID <= 0 {
		return nil, domain.ErrInvalidUserInput
	}

	return s.userRepo.FindByID(ctx, userID)
}
