package service

import (
	"context"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	userRepo "bitbucket.org/kenasvarghese/ke_va/internal/user/repo"
)

type Service interface {
	GetUser(ctx context.Context, id uint64) (*domain.User, error)
	UpdateProfile(ctx context.Context, userID uint64, req domain.UpdateProfileRequest) error
}

type service struct {
	userRepo userRepo.Repo
}

func NewService(userRepo userRepo.Repo) Service {
	return &service{userRepo: userRepo}
}

func (s *service) GetUser(ctx context.Context, id uint64) (*domain.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

func (s *service) UpdateProfile(ctx context.Context, userID uint64, req domain.UpdateProfileRequest) error {
	return s.userRepo.UpdateProfile(ctx, userID, req)
}
