package server

import (
	"context"
	"encoding/base64"
	"net/http"

	authService "bitbucket.org/kenasvarghese/ke_va/internal/auth/service"
	"bitbucket.org/kenasvarghese/ke_va/internal/constants"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
)

// AuthMiddleware validates the access token.
func AuthMiddleware(securityProvider security.Provider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(constants.AccessTokenCookieName)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			token := cookie.Value
			claims, err := securityProvider.VerifyJWT(token)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), constants.UserContextKey, claims))
			next.ServeHTTP(w, r)
		})
	}
}

// RefreshTokenMiddleware validates the refresh token.
func RefreshTokenMiddleware(authService authService.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(constants.RefreshTokenCookieName)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			token, err := base64.RawURLEncoding.DecodeString(cookie.Value)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			if err := authService.ValidateRefreshToken(r.Context(), token); err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), constants.RefreshTokenKey, token)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// InjectLogger injects the logger into the request context.
func InjectLogger(logger logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), constants.LoggerContextKey, logger)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}
