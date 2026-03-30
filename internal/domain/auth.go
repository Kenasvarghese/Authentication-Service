package domain

import (
	"errors"
	"time"
)

type AuthClaims struct {
	UserID       uint64
	Email        string
	IsGoogleUser bool
}

type GoogleUserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type Session struct {
	ID               []byte
	UserID           uint64
	RefreshTokenHash []byte
	CreatedAt        *time.Time
	ExpiresAt        *time.Time
	IsRevoked        bool
}

var ErrSessionNotFound = errors.New("session not found")
var ErrSessionRevoked = errors.New("session revoked")
var ErrSessionExpired = errors.New("session expired")
