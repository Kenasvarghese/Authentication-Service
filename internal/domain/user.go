package domain

import (
	"errors"
	"time"
)

type User struct {
	ID           uint64
	Email        string
	PasswordHash string
	FullName     string
	Phone        string
	GoogleID     string
	CreatedAt    *time.Time
	UpdatedAt    *time.Time
}

var ErrUserNotFound = errors.New("user not found")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUserAlreadyExists = errors.New("user already exists")
var ErrUserIsGoogleUser = errors.New("user is registered with Google")
var ErrUserCannotUpdateEmail = errors.New("user cannot update email")
