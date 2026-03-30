package security

import (
	"time"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
)

type Provider interface {
	HashPassword(password string) (string, error)
	VerifyPassword(password string, hash string) bool
	GenerateJWT(user domain.User) (string, error)
	VerifyJWT(tokenString string) (*domain.AuthClaims, error)
	GenerateRefreshToken() ([]byte, *time.Time, error)
	HashRefreshToken(refreshToken []byte) []byte
	GoogleAuth
}
type SecurityConfig struct {
	RefreshTokenExpiry time.Duration `default:"24h" split_words:"true"`
	JWT                JWTConfig
	Google             GoogleAuthConfig
}
type provider struct {
	*jwtProvider
	*passwordProvider
	GoogleAuth
}

// NewProvider creates a new security provider.
func NewProvider(cfg SecurityConfig) Provider {
	return &provider{
		jwtProvider:      newJWTProvider(cfg.JWT),
		passwordProvider: newPasswordProvider(cfg.RefreshTokenExpiry),
		GoogleAuth:       newGoogleAuthProvider(cfg.Google),
	}
}
