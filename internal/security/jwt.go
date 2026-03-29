package security

import (
	"fmt"
	"time"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type JWTConfig struct {
	Secret string        `required:"true" split_words:"true"`
	Expiry time.Duration `required:"true" split_words:"true"`
}
type jwtProvider struct {
	expiry time.Duration
	secret []byte
}
type claims struct {
	UserID uint64 `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func newJWTProvider(cfg JWTConfig) *jwtProvider {
	return &jwtProvider{
		expiry: cfg.Expiry,
		secret: []byte(cfg.Secret),
	}
}

// GenerateJWT generates a new JWT token for the given user.
func (p *jwtProvider) GenerateJWT(user domain.User) (string, error) {
	claims := claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "ke_va",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(p.expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.secret)
}

// VerifyJWT verifies the given JWT token.
func (p *jwtProvider) VerifyJWT(tokenString string) (*domain.AuthClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return p.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*claims); ok && token.Valid {
		return &domain.AuthClaims{
			UserID: claims.UserID,
			Email:  claims.Email,
		}, nil
	}
	return nil, fmt.Errorf("invalid token")
}
