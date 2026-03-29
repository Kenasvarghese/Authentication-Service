package service

import (
	"context"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
	userRepo "bitbucket.org/kenasvarghese/ke_va/internal/user/repo"
)

type Service interface {
	Login(ctx context.Context, email, password string) (string, error)
	Register(ctx context.Context, email, password string) error
}

type service struct {
	userRepo userRepo.Repo
}

// NewAuthService creates a new authentication service.
func NewAuthService(userRepo userRepo.Repo) Service {
	return &service{userRepo: userRepo}
}

// Login authenticates a user with the given email and password.
func (s *service) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", domain.ErrUserNotFound
	}
	if !security.VerifyPassword(password, user.PasswordHash) {
		return "", domain.ErrInvalidCredentials
	}
	return "", nil
}

// Register creates a new user with the given email and password.
func (s *service) Register(ctx context.Context, email, password string) error {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user != nil {
		return domain.ErrUserAlreadyExists
	}
	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return err
	}
	_, err = s.userRepo.CreateUserWithPassword(ctx, email, passwordHash)
	if err != nil {
		return err
	}
	return nil
}
