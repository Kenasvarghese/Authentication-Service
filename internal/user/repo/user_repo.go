package repo

import (
	"context"
	"database/sql"

	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
)

type Repo interface {
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id uint64) (*domain.User, error)
	GetUserByToken(ctx context.Context, refreshTokenHash []byte) (*domain.User, error)
	CreateUserWithPassword(ctx context.Context, email, passwordHash string) (uint64, error)
	CreateUserWithGoogle(ctx context.Context, email, googleID string) (uint64, error)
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
