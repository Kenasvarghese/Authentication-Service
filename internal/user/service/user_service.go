package service

import (
	"context"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	userRepo "bitbucket.org/kenasvarghese/ke_va/internal/user/repo"
	"bitbucket.org/kenasvarghese/ke_va/internal/utils"
)

type Service interface {
	GetUser(ctx context.Context, id uint64) (*domain.User, error)
	UpdateProfile(ctx context.Context, userID uint64, req domain.UpdateProfileRequest) error
}

type service struct {
	userRepo userRepo.Repo
}

// NewService creates a new user service.
func NewService(userRepo userRepo.Repo) Service {
	return &service{userRepo: userRepo}
}

// GetUser retrieves a user by their ID.
func (s *service) GetUser(ctx context.Context, id uint64) (*domain.User, error) {
	logger := utils.GetLogger(ctx)
	user, err := s.userRepo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("user_service:GetUser:Failed to get user", "error", err)
		return nil, err
	}
	if user == nil {
		logger.Error("user_service:GetUser:User not found", "error", err)
		return nil, domain.ErrUserNotFound
	}
	return user, nil
}

// UpdateProfile updates a user's profile.
func (s *service) UpdateProfile(ctx context.Context, userID uint64, req domain.UpdateProfileRequest) error {
	logger := utils.GetLogger(ctx)
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Error("user_service:UpdateProfile:Failed to get user", "error", err)
		return err
	}
	if user == nil {
		logger.Error("user_service:UpdateProfile:User not found", "error", err)
		return domain.ErrUserNotFound
	}
	if user.GoogleID != "" && req.Email != user.Email {
		logger.Error("user_service:UpdateProfile:Google user cannot update email", "error", err)
		return domain.ErrUserCannotUpdateEmail
	}
	if err := s.userRepo.UpdateProfile(ctx, userID, req); err != nil {
		logger.Error("user_service:UpdateProfile:Failed to update profile", "error", err)
		return err
	}
	return nil
}
