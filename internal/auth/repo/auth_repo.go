package repo

import (
	"context"
	"database/sql"
	"time"

	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
)

type Repo interface {
	CreateSession(ctx context.Context, session domain.Session) error
	RevokeSession(ctx context.Context, userId uint64, refreshTokenHash []byte) error
	GetSession(ctx context.Context, refreshTokenHash []byte) (*domain.Session, error)
	UpdateRefreshToken(ctx context.Context, oldRefreshTokenHash []byte, newRefreshTokenHash []byte, expiresAt time.Time) error
}

type repo struct {
	db db.DB
}

// NewRepo creates a new repository.
func NewRepo(db db.DB) Repo {
	return &repo{db: db}
}

// CreateSession creates a new session for the given user.
func (r *repo) CreateSession(ctx context.Context, session domain.Session) error {
	_, err := r.db.Exec(ctx, queryCreateSession,
		session.ID,
		session.UserID,
		session.RefreshTokenHash,
		session.ExpiresAt)
	if err != nil {
		return err
	}
	return nil
}

// RevokeSession revokes the given refresh token.
func (r *repo) RevokeSession(ctx context.Context, userId uint64, refreshTokenHash []byte) error {
	res, err := r.db.Exec(ctx, queryRevokeSession,
		userId,
		refreshTokenHash)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrSessionNotFound
	}
	return nil
}

// GetSession gets the session for the given refresh token hash.
func (r *repo) GetSession(ctx context.Context, refreshTokenHash []byte) (*domain.Session, error) {
	row := r.db.QueryRow(ctx, queryGetSession,
		refreshTokenHash)
	var session domain.SessionDAO
	err := row.Scan(
		&session.ID,
		&session.UserID,
		&session.RefreshTokenHash,
		&session.ExpiresAt,
		&session.IsRevoked,
		&session.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrSessionNotFound
		}
		return nil, err
	}
	var sessionDomain domain.Session
	session.MapToDomain(&sessionDomain)
	return &sessionDomain, nil
}

// UpdateRefreshToken updates the refresh token for the given session.
func (r *repo) UpdateRefreshToken(ctx context.Context, oldRefreshTokenHash []byte, newRefreshTokenHash []byte, expiresAt time.Time) error {
	res, err := r.db.Exec(ctx, queryUpdateRefreshToken,
		newRefreshTokenHash,
		expiresAt,
		oldRefreshTokenHash)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrSessionNotFound
	}
	return nil
}
