package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
)

type Repo interface {
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id uint64) (*domain.User, error)
	GetUserByToken(ctx context.Context, refreshTokenHash []byte) (*domain.User, error)
	CreateUserWithPassword(ctx context.Context, email, passwordHash string) (uint64, error)
	CreateUserWithGoogle(ctx context.Context, email, googleID string) (uint64, error)
	UpdateProfile(ctx context.Context, userID uint64, req domain.UpdateProfileRequest) error
}

type repo struct {
	db db.DB
}

// NewRepo creates a new user repository.
func NewRepo(db db.DB) Repo {
	return &repo{db: db}
}

// GetUserByEmail returns the user with the given email.
// returns nil if user is not found
func (r *repo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.UserDAO
	err := r.db.QueryRow(ctx, queryGetUserByEmail, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Phone,
		&user.GoogleID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var domainUser domain.User
	user.MapToDomain(&domainUser)
	return &domainUser, nil
}

// GetUserByID returns the user with the given ID.
// returns nil if user is not found
func (r *repo) GetUserByID(ctx context.Context, id uint64) (*domain.User, error) {
	var user domain.UserDAO
	err := r.db.QueryRow(ctx, queryGetUserByID, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Phone,
		&user.GoogleID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var domainUser domain.User
	user.MapToDomain(&domainUser)
	return &domainUser, nil
}

// GetUserByToken returns the user with the given token.
func (r *repo) GetUserByToken(ctx context.Context, refreshTokenHash []byte) (*domain.User, error) {
	var user domain.UserDAO
	err := r.db.QueryRow(ctx, queryGetUserByToken, refreshTokenHash).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Phone,
		&user.GoogleID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var domainUser domain.User
	user.MapToDomain(&domainUser)
	return &domainUser, nil
}

// CreateUserWithPassword creates a new user with the given email and password hash.
func (r *repo) CreateUserWithPassword(ctx context.Context, email, passwordHash string) (uint64, error) {
	result, err := r.db.Exec(ctx, queryCreateUser, email, passwordHash)
	if err != nil {
		return 0, err
	}
	lastInsertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(lastInsertID), nil
}

// CreateUserWithGoogle creates a new user with the given email and google ID.
func (r *repo) CreateUserWithGoogle(ctx context.Context, email, googleID string) (uint64, error) {
	result, err := r.db.Exec(ctx, queryCreateUserWithGoogle, email, googleID)
	if err != nil {
		return 0, err
	}
	lastInsertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(lastInsertID), nil
}

// UpdateProfile updates the user profile.
func (r *repo) UpdateProfile(ctx context.Context, userID uint64, req domain.UpdateProfileRequest) error {
	var query string
	var updateFields = make([]string, 0, 3)
	var args []any
	query = queryUpdateProfile
	if req.FullName != "" {
		updateFields = append(updateFields, "full_name = ?")
		args = append(args, req.FullName)
	}
	if req.Phone != "" {
		updateFields = append(updateFields, "phone = ?")
		args = append(args, req.Phone)
	}
	if req.Email != "" {
		updateFields = append(updateFields, "email = ?")
		args = append(args, req.Email)
	}
	if len(updateFields) == 0 {
		return errors.New("no fields to update")
	}
	query = fmt.Sprintf(queryUpdateProfile, strings.Join(updateFields, ","))
	args = append(args, userID)
	_, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil
}
