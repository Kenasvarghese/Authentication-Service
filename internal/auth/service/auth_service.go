package service

import (
	"context"
	"fmt"
	"time"

	authRepo "bitbucket.org/kenasvarghese/ke_va/internal/auth/repo"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
	userRepo "bitbucket.org/kenasvarghese/ke_va/internal/user/repo"
	"bitbucket.org/kenasvarghese/ke_va/internal/utils"
	"github.com/google/uuid"
)

type Service interface {
	Login(ctx context.Context, email, password string) (string, []byte, error)
	LoginWithGoogle(ctx context.Context, email, googleID string) (string, []byte, bool, error)
	Register(ctx context.Context, email, password string) (string, []byte, error)
	ValidateRefreshToken(ctx context.Context, refreshToken []byte) error
	Refresh(ctx context.Context, oldRefreshToken []byte) (string, []byte, error)
	Logout(ctx context.Context, authClaims domain.AuthClaims, refreshToken []byte) error
	GoogleAuth(ctx context.Context) (string, string)
	GoogleCallback(ctx context.Context, code string) (*domain.GoogleUserInfo, error)
}

type service struct {
	securityProvider security.Provider
	userRepo         userRepo.Repo
	authRepo         authRepo.Repo
}

// NewService creates a new authentication service.
func NewService(userRepo userRepo.Repo, securityProvider security.Provider, authRepo authRepo.Repo) Service {
	return &service{userRepo: userRepo, securityProvider: securityProvider, authRepo: authRepo}
}

// Login authenticates a user with the given email and password.
func (s *service) Login(ctx context.Context, email, password string) (string, []byte, error) {
	logger := utils.GetLogger(ctx)
	if email == "" || password == "" {
		logger.Error("auth_service:Login:Email or password is empty", "error", "Email or password is empty")
		return "", nil, domain.ErrInvalidCredentials
	}
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		logger.Error("auth_service:Login:Failed to get user by email", "error", err)
		return "", nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	if user == nil {
		logger.Error("auth_service:Login:User not found", "error", "User not found")
		return "", nil, domain.ErrUserNotFound
	}
	if user.GoogleID != "" {
		logger.Error("auth_service:Login:User is registered with Google", "error", "User is registered with Google")
		return "", nil, domain.ErrUserIsGoogleUser
	}
	if !s.securityProvider.VerifyPassword(password, user.PasswordHash) {
		logger.Error("auth_service:Login:Invalid credentials", "error", "Invalid credentials")
		return "", nil, domain.ErrInvalidCredentials
	}
	token, refreshToken, hashRefreshToken, sessionID, expiry, err := s.generateTokens(ctx, user)
	if err != nil {
		logger.Error("auth_service:Login:Failed to generate tokens", "error", err)
		return "", nil, fmt.Errorf("failed to generate tokens: %w", err)
	}
	session := domain.Session{
		ID:               sessionID,
		UserID:           user.ID,
		RefreshTokenHash: hashRefreshToken,
		ExpiresAt:        expiry,
	}
	err = s.authRepo.CreateSession(ctx, session)
	if err != nil {
		logger.Error("auth_service:Login:Failed to create session", "error", err)
		return "", nil, fmt.Errorf("failed to create session: %w", err)
	}
	return token, refreshToken, nil
}

func (s *service) LoginWithGoogle(ctx context.Context, email, googleID string) (string, []byte, bool, error) {
	logger := utils.GetLogger(ctx)
	isNewUser := false
	if email == "" || googleID == "" {
		logger.Error("auth_service:LoginWithGoogle:Email or googleID is empty", "error", "Email or googleID is empty")
		return "", nil, false, domain.ErrInvalidCredentials
	}
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		logger.Error("auth_service:LoginWithGoogle:Failed to get user by email", "error", err)
		return "", nil, false, fmt.Errorf("failed to get user by email: %w", err)
	}
	if user != nil && user.PasswordHash != "" {
		logger.Error("auth_service:LoginWithGoogle:User already exists", "error", "User already exists")
		return "", nil, false, domain.ErrUserAlreadyExists
	}
	if user == nil {
		logger.Info("auth_service:LoginWithGoogle:User not found, creating new user")
		userID, err := s.userRepo.CreateUserWithGoogle(ctx, email, googleID)
		if err != nil {
			logger.Error("auth_service:LoginWithGoogle:Failed to create user", "error", err)
			return "", nil, false, fmt.Errorf("failed to create user: %w", err)
		}
		isNewUser = true
		user = &domain.User{
			ID:       userID,
			Email:    email,
			GoogleID: googleID,
		}
	}
	token, refreshToken, hashRefreshToken, sessionID, expiry, err := s.generateTokens(ctx, user)
	if err != nil {
		logger.Error("auth_service:LoginWithGoogle:Failed to generate tokens", "error", err)
		return "", nil, false, fmt.Errorf("failed to generate tokens: %w", err)
	}
	session := domain.Session{
		ID:               sessionID,
		UserID:           user.ID,
		RefreshTokenHash: hashRefreshToken,
		ExpiresAt:        expiry,
	}
	err = s.authRepo.CreateSession(ctx, session)
	if err != nil {
		logger.Error("auth_service:LoginWithGoogle:Failed to create session", "error", err)
		return "", nil, false, fmt.Errorf("failed to create session: %w", err)
	}
	return token, refreshToken, isNewUser, nil
}

func (s *service) generateTokens(ctx context.Context, user *domain.User) (string, []byte, []byte, []byte, *time.Time, error) {
	logger := utils.GetLogger(ctx)
	token, err := s.securityProvider.GenerateJWT(*user)
	if err != nil {
		logger.Error("auth_service:generateTokens:Failed to generate JWT", "error", err)
		return "", nil, nil, nil, nil, fmt.Errorf("failed to generate JWT: %w", err)
	}
	refreshToken, expiry, err := s.securityProvider.GenerateRefreshToken()
	if err != nil {
		logger.Error("auth_service:generateTokens:Failed to generate refresh token", "error", err)
		return "", nil, nil, nil, nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}
	hashRefreshToken := s.securityProvider.HashRefreshToken(refreshToken)
	id, err := uuid.NewV7()
	if err != nil {
		logger.Error("auth_service:generateTokens:Failed to generate session ID", "error", err)
		return "", nil, nil, nil, nil, fmt.Errorf("failed to generate session ID: %w", err)
	}
	idBytes, err := id.MarshalBinary()
	if err != nil {
		logger.Error("auth_service:generateTokens:Failed to generate session ID", "error", err)
		return "", nil, nil, nil, nil, fmt.Errorf("failed to generate session ID: %w", err)
	}
	return token, refreshToken, hashRefreshToken, idBytes, expiry, nil
}

// Register creates a new user with the given email and password.
func (s *service) Register(ctx context.Context, email, password string) (string, []byte, error) {
	logger := utils.GetLogger(ctx)
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		logger.Error("auth_service:Register:Failed to get user by email", "error", err)
		return "", nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	if user != nil {
		logger.Error("auth_service:Register:User already exists", "error", "User already exists")
		return "", nil, domain.ErrUserAlreadyExists
	}
	passwordHash, err := s.securityProvider.HashPassword(password)
	if err != nil {
		logger.Error("auth_service:Register:Failed to hash password", "error", err)
		return "", nil, fmt.Errorf("failed to hash password: %w", err)
	}
	userID, err := s.userRepo.CreateUserWithPassword(ctx, email, passwordHash)
	if err != nil {
		logger.Error("auth_service:Register:Failed to create user", "error", err)
		return "", nil, fmt.Errorf("failed to create user: %w", err)
	}
	user = &domain.User{
		ID:    userID,
		Email: email,
	}
	token, refreshToken, hashRefreshToken, sessionID, expiry, err := s.generateTokens(ctx, user)
	if err != nil {
		logger.Error("auth_service:Register:Failed to generate tokens", "error", err)
		return "", nil, fmt.Errorf("failed to generate tokens: %w", err)
	}
	session := domain.Session{
		ID:               sessionID,
		UserID:           userID,
		RefreshTokenHash: hashRefreshToken,
		ExpiresAt:        expiry,
	}
	err = s.authRepo.CreateSession(ctx, session)
	if err != nil {
		logger.Error("auth_service:Register:Failed to create session", "error", err)
		return "", nil, fmt.Errorf("failed to create session: %w", err)
	}
	return token, refreshToken, nil
}

// Refresh generates a new refresh token for the given old refresh token.
func (s *service) Refresh(ctx context.Context, oldRefreshToken []byte) (string, []byte, error) {
	logger := utils.GetLogger(ctx)
	oldHashRefreshToken := s.securityProvider.HashRefreshToken(oldRefreshToken)
	user, err := s.userRepo.GetUserByToken(ctx, oldHashRefreshToken)
	if err != nil {
		logger.Error("auth_service:Refresh:Failed to get user by token", "error", err)
		return "", nil, fmt.Errorf("failed to get user by token: %w", err)
	}
	if user == nil {
		logger.Error("auth_service:Refresh:User not found", "error", "User not found")
		return "", nil, domain.ErrUserNotFound
	}
	newRefreshToken, expiry, err := s.securityProvider.GenerateRefreshToken()
	if err != nil {
		logger.Error("auth_service:Refresh:Failed to generate refresh token", "error", err)
		return "", nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}
	newHashRefreshToken := s.securityProvider.HashRefreshToken(newRefreshToken)
	if err = s.authRepo.UpdateRefreshToken(ctx, oldHashRefreshToken, newHashRefreshToken, *expiry); err != nil {
		logger.Error("auth_service:Refresh:Failed to update refresh token", "error", err)
		return "", nil, fmt.Errorf("failed to update refresh token: %w", err)
	}
	token, err := s.securityProvider.GenerateJWT(*user)
	if err != nil {
		logger.Error("auth_service:Refresh:Failed to generate JWT", "error", err)
		return "", nil, fmt.Errorf("failed to generate JWT: %w", err)
	}
	return token, newRefreshToken, nil
}

// ValidateRefreshToken validates the refresh token.
func (s *service) ValidateRefreshToken(ctx context.Context, refreshToken []byte) error {
	logger := utils.GetLogger(ctx)
	hashRefreshToken := s.securityProvider.HashRefreshToken(refreshToken)
	session, err := s.authRepo.GetSession(ctx, hashRefreshToken)
	if err != nil {
		logger.Error("auth_service:ValidateRefreshToken:Failed to get session", "error", err)
		return fmt.Errorf("failed to get session: %w", err)
	}
	if session == nil {
		logger.Error("auth_service:ValidateRefreshToken:Session not found", "error", "Session not found")
		return domain.ErrSessionNotFound
	}
	if session.IsRevoked {
		logger.Error("auth_service:ValidateRefreshToken:Session revoked", "error", "Session revoked")
		return domain.ErrSessionRevoked
	}
	if session.ExpiresAt.Before(time.Now()) {
		logger.Error("auth_service:ValidateRefreshToken:Session expired", "error", "Session expired")
		return domain.ErrSessionExpired
	}
	return nil
}

// Logout revokes the given refresh token.
func (s *service) Logout(ctx context.Context, authClaims domain.AuthClaims, refreshToken []byte) error {
	logger := utils.GetLogger(ctx)
	hashRefreshToken := s.securityProvider.HashRefreshToken(refreshToken)
	if err := s.authRepo.RevokeSession(ctx, authClaims.UserID, hashRefreshToken); err != nil {
		logger.Error("auth_service:Logout:Failed to revoke session", "error", err)
		return fmt.Errorf("failed to revoke session: %w", err)
	}
	return nil
}

func (s *service) GoogleAuth(ctx context.Context) (string, string) {
	return s.securityProvider.GetAuthURL()
}

func (s *service) GoogleCallback(ctx context.Context, code string) (*domain.GoogleUserInfo, error) {
	logger := utils.GetLogger(ctx)
	userInfo, err := s.securityProvider.GetUserInfo(code)
	if err != nil {
		logger.Error("auth_service:GoogleCallback:Failed to get user info", "error", err)
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	return userInfo, nil
}
