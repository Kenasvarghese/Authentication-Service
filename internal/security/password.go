package security

import (
	"crypto/rand"
	"crypto/sha256"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type passwordProvider struct {
	expiry time.Duration
}

// HashPassword hashes the given password.
func (p *passwordProvider) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword verifies the given password against the hash.
func (p *passwordProvider) VerifyPassword(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateRefreshToken generates a random refresh token.
func (p *passwordProvider) GenerateRefreshToken() ([]byte, *time.Time, error) {
	b := make([]byte, 32)

	_, err := rand.Read(b)
	if err != nil {
		return nil, nil, err
	}

	expiry := time.Now().Add(p.expiry)
	return b, &expiry, nil
}

// HashRefreshToken hashes the given refresh token.
func (p *passwordProvider) HashRefreshToken(refreshToken []byte) []byte {
	hash := sha256.Sum256(refreshToken)
	return hash[:]
}

// newPasswordProvider creates a new password provider.
func newPasswordProvider(expiry time.Duration) *passwordProvider {
	return &passwordProvider{
		expiry: expiry,
	}
}
