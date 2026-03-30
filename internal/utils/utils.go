package utils

import (
	"context"
	"encoding/json"
	"net/http"

	"bitbucket.org/kenasvarghese/ke_va/internal/constants"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
)

// ApiSuccess writes a JSON response with the given data and status code.
func ApiSuccess(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

// ApiError writes a JSON response with the given status code and error message.
func ApiError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// DecodeJSON decodes the JSON from the request body into the given data.
func DecodeJSON(r *http.Request, data any) error {
	return json.NewDecoder(r.Body).Decode(data)
}

// GetLogger returns the logger from the context.
func GetLogger(ctx context.Context) logger.Logger {
	return ctx.Value(constants.LoggerContextKey).(logger.Logger)
}

// GetUser returns the user from the context.
func GetUser(ctx context.Context) *domain.AuthClaims {
	claims, ok := ctx.Value(constants.UserContextKey).(*domain.AuthClaims)
	if !ok {
		return nil
	}
	return claims
}
